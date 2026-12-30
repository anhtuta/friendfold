package main

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"

	"github.com/anhtuta/friendfold/backend/internal/notification"
	httpx "github.com/anhtuta/friendfold/backend/internal/platform/http"
	"github.com/anhtuta/friendfold/backend/internal/platform/session"
)

// instance is the notification module of one API replica.
func (f *feedFixture) instance(t *testing.T, addr string) *notification.Service {
	t.Helper()
	logger := slog.New(slog.DiscardHandler)
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	hub := notification.NewHub(rdb, logger)
	t.Cleanup(func() {
		hub.Close()
		_ = rdb.Close()
	})
	deps := f.notifyDeps
	deps.Hub, deps.Logger = hub, logger
	return notification.NewService(deps)
}

// stream opens a stream on another instance and returns its data lines.
func (f *feedFixture) stream(t *testing.T, user int64) <-chan string {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	r := chi.NewRouter()
	notification.NewHandler(f.instance(t, f.redis.Addr()), f.sess, testOrigin).Mount(r)
	srv := httptest.NewServer(r)
	t.Cleanup(func() {
		cancel()
		srv.Close()
	})
	sid, err := f.sess.Create(ctx, session.Record{UserID: user, UserAgent: "t", IP: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/v1/notifications/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(&http.Cookie{Name: httpx.SessionCookieName, Value: sid})
	res, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })
	data := make(chan string, 100)
	go func() {
		defer close(data)
		for s := bufio.NewScanner(res.Body); s.Scan(); {
			if line := s.Text(); len(line) > 5 && line[:5] == "data:" {
				data <- line
			}
		}
	}()
	return data
}

func TestChangesReachStreamsOnOtherInstances(t *testing.T) {
	t.Parallel()
	f := newNotifyFixture(t)
	f.useNotify(f.instance(t, f.redis.Addr()))
	stream := f.stream(t, writer)
	wait := func(step string, unread int) {
		t.Helper()
		want := fmt.Sprintf(`data: {"unreadCount":%d}`, unread)
		timeout := time.After(5 * time.Second)
		for {
			select {
			case got, ok := <-stream:
				if got == want {
					return
				}
				if !ok {
					t.Fatalf("%s: stream ended", step)
				}
			case <-timeout:
				t.Fatalf("%s: no %s", step, want)
			}
		}
	}
	wait("connected", 0)
	var request string
	for _, s := range []struct {
		name   string
		do     func()
		unread int
	}{
		{"like", func() { f.like(t, lan, 10) }, 1},
		{"comment", func() { f.ok(t, hoa, http.MethodPost, "/v1/posts/10/comments", `{"body":"hi"}`) }, 2},
		{"friend request", func() { request = f.request(t, an, writer) }, 3},
		{"cancelled request", func() { f.ok(t, an, http.MethodPost, request+"/cancel", "") }, 2},
		{"unlike", func() { f.ok(t, lan, http.MethodDelete, "/v1/posts/10/like", "") }, 1},
		{"deleted post", func() { f.ok(t, writer, http.MethodDelete, "/v1/posts/10", "") }, 0},
		{"accepted request", func() { f.ok(t, hoa, http.MethodPost, f.request(t, writer, hoa)+"/accept", "") }, 1},
		{"block", func() { f.ok(t, writer, http.MethodPost, "/v1/blocks", `{"username":"user3"}`) }, 0},
	} {
		s.do()
		f.deliver(t)
		wait(s.name, s.unread)
	}
}

func TestActionsWorkWithoutPubSub(t *testing.T) {
	t.Parallel()
	f := newNotifyFixture(t)
	f.useNotify(f.instance(t, "127.0.0.1:1")) // nothing listens there
	f.like(t, lan, 10)
	f.ok(t, hoa, http.MethodPost, "/v1/posts/10/comments", `{"body":"hi"}`)
	f.request(t, an, writer)
	f.deliver(t)
	if got := f.stored(t, writer); len(got) != 3 {
		t.Errorf("stored = %v, want 3 notifications", got)
	}
	if got := f.ok(t, writer, http.MethodPost, "/v1/notifications/read-all", ""); got != `{"unreadCount":0}`+"\n" && got != `{"unreadCount":0}` {
		t.Errorf("read all = %s", got)
	}
}
