// Command api is the Friendfold HTTP process: one binary that loads config,
// opens Postgres and Redis, mounts feature modules on the platform mux, and
// serves /v1 until SIGINT or SIGTERM.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/anhtuta/friendfold/backend/internal/auth"
	"github.com/anhtuta/friendfold/backend/internal/comment"
	"github.com/anhtuta/friendfold/backend/internal/feed"
	"github.com/anhtuta/friendfold/backend/internal/friend"
	"github.com/anhtuta/friendfold/backend/internal/notification"
	"github.com/anhtuta/friendfold/backend/internal/platform/blob"
	"github.com/anhtuta/friendfold/backend/internal/platform/config"
	"github.com/anhtuta/friendfold/backend/internal/platform/db"
	httpx "github.com/anhtuta/friendfold/backend/internal/platform/http"
	"github.com/anhtuta/friendfold/backend/internal/platform/id"
	"github.com/anhtuta/friendfold/backend/internal/platform/imaging"
	platformlog "github.com/anhtuta/friendfold/backend/internal/platform/log"
	"github.com/anhtuta/friendfold/backend/internal/platform/mail"
	"github.com/anhtuta/friendfold/backend/internal/platform/outbox"
	"github.com/anhtuta/friendfold/backend/internal/platform/ratelimit"
	redisx "github.com/anhtuta/friendfold/backend/internal/platform/redis"
	"github.com/anhtuta/friendfold/backend/internal/platform/session"
	"github.com/anhtuta/friendfold/backend/internal/post"
	"github.com/anhtuta/friendfold/backend/internal/profile"
	"github.com/anhtuta/friendfold/backend/internal/reaction"
)

func main() {
	// run owns defers (pool/Redis Close). os.Exit from main would skip those.
	os.Exit(run())
}

func run() int {
	cfg, err := config.Load()
	if err != nil {
		// Logger is not up yet (and LOG_LEVEL may be the thing that failed).
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		return 1
	}

	logger := platformlog.New(cfg.LogLevel)

	// IDs are minted in-process (ADR 0006). A worker ID outside 0–1023 cannot
	// generate; fail here instead of returning 500 on every register.
	gen, err := id.NewGenerator(cfg.SnowflakeWorkerID)
	if err != nil {
		logger.Error("snowflake generator", slog.String("error", err.Error()))
		return 1
	}

	// Argon2id is memory-hard (~19 MiB per job). Cap in-flight hashes at
	// GOMAXPROCS(0) (query, not set) so a login flood cannot OOM the process.
	// NewHasher also precomputes the dummy hash used to pad unknown-email
	// logins; if that fails, CompareDummy cannot run and login would leak
	// whether an email exists.
	hasher, err := auth.NewHasher(runtime.GOMAXPROCS(0))
	if err != nil {
		logger.Error("password hasher", slog.String("error", err.Error()))
		return 1
	}

	// Pools are opened without a ping so a down database still lets /v1/health
	// answer (liveness). Readiness is GET /v1/ready via ReadyDeps below.
	pools, err := db.New(context.Background(), cfg)
	if err != nil {
		logger.Error("db pools", slog.String("error", err.Error()))
		return 1
	}
	defer pools.Close()

	// Sessions and auth rate limits live in Redis. Like Postgres, New does not
	// ping so liveness stays independent of Redis.
	rdb, err := redisx.New(cfg.RedisURL)
	if err != nil {
		logger.Error("redis client", slog.String("error", err.Error()))
		return 1
	}
	defer func() {
		if err := rdb.Close(); err != nil {
			logger.Error("redis close", slog.String("error", err.Error()))
		}
	}()

	// Avatars and covers live in ObjectStore (fs locally, S3 in production).
	// GET /v1/ready does not ping the bucket or disk.
	blobs, err := blob.Open(context.Background(), blob.Config{
		Driver:        cfg.MediaDriver,
		Dir:           cfg.MediaDir,
		PublicBaseURL: cfg.MediaPublicBaseURL,
		S3: blob.S3Config{
			Endpoint:  cfg.MediaS3Endpoint,
			Region:    cfg.MediaS3Region,
			Bucket:    cfg.MediaS3Bucket,
			AccessKey: cfg.MediaS3AccessKey,
			SecretKey: cfg.MediaS3SecretKey,
			UseSSL:    cfg.MediaS3UseSSL,
			PathStyle: cfg.MediaS3PathStyle,
		},
	})
	if err != nil {
		logger.Error("object store", slog.String("error", err.Error()))
		return 1
	}
	if cfg.MediaDriver == blob.DriverFS && strings.HasPrefix(strings.ToLower(cfg.WebOrigin), "https://") {
		logger.Warn("MEDIA_DRIVER=fs with an https WEB_ORIGIN; production should use s3")
	}

	// Decoding an image can take hundreds of MB, so every upload path (avatars,
	// covers, post photos) shares one processor: at most imaging.DefaultSlots
	// images at once in this process, each caller waiting imaging.DefaultWait.
	images := imaging.NewProcessor(imaging.DefaultSlots, imaging.DefaultWait)

	// ReadyDeps are the backends GET /v1/ready must ping: write Postgres and
	// Redis. Nothing queries the read pool yet, so it is left out.
	// Orchestrators use that to withhold traffic until the process can actually
	// serve; /v1/health stays a no-dependency liveness check. NewRouter also
	// applies CORS for cfg.WebOrigin.
	mux := httpx.NewRouter(cfg, logger, httpx.ReadyDeps{
		Write: pools.Write,
		Redis: rdb,
	})

	mailCtx, mailCancel := context.WithCancel(context.Background())
	defer mailCancel()
	mailer := mail.NewQueue(&mail.SMTP{
		Host:     cfg.SMTPHost,
		Port:     cfg.SMTPPort,
		Username: cfg.SMTPUsername,
		Password: cfg.SMTPPassword,
		From:     cfg.SMTPFrom,
		StartTLS: cfg.SMTPStartTLS,
	}, logger, 8, mailCtx)

	// Modules save their events through this, in the same transaction as the
	// change (ADR 0014).
	eventWriter := outbox.NewWriter(gen)

	authStore := auth.NewStore(pools.Write)
	sessStore := session.NewStore(rdb.Cmdable())
	limiter := ratelimit.New(rdb.Cmdable())

	// Mount auth before ListenAndServe so the first accepted connection already
	// has /v1/auth. CookieSecure is the session cookie Secure flag: off for
	// local HTTP (COOKIE_SECURE=false or http WEB_ORIGIN), on for HTTPS so
	// browsers will not attach friendfold_session to cleartext requests.
	// WebOrigin is the Next.js origin: mutating /v1/auth routes RequireOrigin
	// against it (CSRF) in addition to mux-level CORS.
	auth.NewHandler(
		auth.NewService(
			authStore,
			sessStore,
			hasher,
			gen,
			limiter,
			mailer,
			cfg.WebOrigin,
			logger,
		),
		cfg.CookieSecure,
		cfg.WebOrigin,
	).Mount(mux)

	// Profile uses the same session cookie. Display name stays on users and is
	// updated through profileAccounts so this module does not SELECT auth
	// tables. BlockChecker is friend.Service.Blocked (one direction; profile
	// still checks both in denyIfBlocked).
	profileStore := profile.NewStore(pools.Write)
	people := friendPeople{
		profiles:   profileStore,
		users:      authStore,
		publicBase: cfg.MediaPublicBaseURL,
	}
	friendSvc := friend.NewService(
		friend.NewStore(pools.Write, eventWriter),
		people,
		gen,
		limiter,
		logger,
	)
	profile.NewHandler(
		profile.NewService(
			profileStore,
			profileAccounts{users: authStore},
			friendSvc,
			rdb.Cmdable(),
			limiter,
			cfg.MediaPublicBaseURL,
			logger,
		).WithMedia(blobs, gen, images),
		sessStore,
		cfg.WebOrigin,
	).Mount(mux)

	// Friend graphs, requests, and blocks. People cards are loaded through
	// friendPeople so this module does not SELECT profile or auth tables.
	friend.NewHandler(
		friendSvc,
		sessStore,
		cfg.WebOrigin,
	).Mount(mux)

	// Posts check visibility through friendSvc (friends and blocks, both
	// directions) and load author cards through postPeople, so this module
	// does not SELECT graph, profile, or auth tables. PostCreated and
	// PostPrivacyChanged are no-op: nothing follows them yet. Post photos share
	// blobs and the image processor with profiles.
	reactionStore := reaction.NewStore(pools.Write, eventWriter)
	commentStore := comment.NewStore(pools.Write, eventWriter)
	postSvc := post.NewService(
		post.NewStore(pools.Write, eventWriter),
		friendSvc,
		postPeople{people: people},
		post.NoopEvents{},
		gen,
		limiter,
		logger,
	).WithMedia(blobs, images, cfg.MediaPublicBaseURL).WithLikes(reactionStore).WithComments(commentStore)
	post.NewHandler(postSvc, sessStore, cfg.WebOrigin).Mount(mux)

	// Likes ask postSvc who may see a post, and postSvc reads its like counts
	// from reactionStore.
	reaction.NewHandler(
		reaction.NewService(
			reactionStore,
			postSvc,
			postPeople{people: people},
			limiter,
			logger,
		),
		sessStore,
		cfg.WebOrigin,
	).Mount(mux)

	// Comments work the same way, and ask friendSvc about blocks.
	comment.NewHandler(
		comment.NewService(
			commentStore,
			postSvc,
			friendSvc,
			postPeople{people: people},
			gen,
			limiter,
			logger,
		),
		sessStore,
		cfg.WebOrigin,
	).Mount(mux)

	// The home feed owns no tables: friendSvc says whose posts to show and
	// postSvc loads them (ADR 0012).
	feed.NewHandler(
		feed.NewService(friendSvc, postSvc, limiter, logger),
		sessStore,
		cfg.MediaPublicBaseURL,
	).Mount(mux)

	// Tells open streams, on every replica, that notifications changed (ADR 0013).
	notificationHub := notification.NewHub(rdb.PubSub(), logger)
	defer notificationHub.Close()

	// Notifications ask the other modules whether an event still holds, and whom
	// to name, so this module does not SELECT their tables.
	notifications := notification.NewService(notification.Deps{
		Store:    notification.NewStore(pools.Write),
		Posts:    postSvc,
		Friends:  friendSvc,
		Likes:    reactionStore,
		Comments: commentStore,
		People:   postPeople{people: people},
		IDs:      gen,
		Hub:      notificationHub,
		Limiter:  limiter,
		Logger:   logger,
	})
	notification.NewHandler(notifications, sessStore, cfg.WebOrigin).Mount(mux)

	// Handles events that modules save together with their changes (ADR 0014).
	// It starts after every module exists, because handlers call them.
	events := outbox.NewWorker(pools.Write, notifications.Handlers(), logger)
	events.Start(context.Background())

	srv := newServer(cfg.APIAddr, mux)
	// Streams never finish by themselves, so a shutdown would wait for them.
	srv.RegisterOnShutdown(notificationHub.Close)

	// Buffered so ListenAndServe can still send after Shutdown takes the
	// signal path and run() is already leaving the select.
	errCh := make(chan error, 1)
	go func() {
		logger.Info("api listening", slog.String("addr", cfg.APIAddr))
		errCh <- srv.ListenAndServe()
	}()

	// SIGINT/SIGTERM cancel ctx so we Shutdown instead of dying mid-request.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("listen", slog.String("error", err.Error()))
			return 1
		}
	case <-ctx.Done():
		// Drain in-flight requests, mail and the current event instead of dropping
		// them.
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := shutdown(shutdownCtx, srv, events, mailer, mailCancel); err != nil {
			logger.Error("shutdown", slog.String("error", err.Error()))
			return 1
		}
	}
	return 0
}
