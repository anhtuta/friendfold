package notification

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/anhtuta/friendfold/backend/internal/platform/dbtest"
	httpx "github.com/anhtuta/friendfold/backend/internal/platform/http"
	"github.com/anhtuta/friendfold/backend/internal/platform/ratelimit"
	"github.com/anhtuta/friendfold/backend/internal/platform/session"
	"github.com/anhtuta/friendfold/backend/internal/post"
	"github.com/anhtuta/friendfold/backend/internal/reaction"
)

const (
	webOrigin       = "http://localhost:3000"
	minh      int64 = 1
	lan       int64 = 2
)

var errDown = errors.New("down")

// fakes stands in for the other modules. Nobody is blocked, and everyone
// exists.
type fakes struct {
	Friends
	Likes
	blocksErr, peopleErr, likersErr error
}

func (f *fakes) BlockedAmong(context.Context, int64, []int64) (map[int64]bool, error) {
	return nil, f.blocksErr
}

func (f *fakes) ByIDs(_ context.Context, ids []int64) (map[int64]post.Person, error) {
	out := map[int64]post.Person{}
	for _, id := range ids {
		out[id] = post.Person{ID: id, Username: "lan", DisplayName: "Lan"}
	}
	return out, f.peopleErr
}

func (f *fakes) LatestLikers(context.Context, int64, []int64, int32) (map[int64]reaction.Likers, error) {
	return map[int64]reaction.Likers{10: {Latest: []int64{lan}, Count: 1}}, f.likersErr
}

type fixture struct {
	*fakes
	pool             *pgxpool.Pool
	sess             *session.Store
	sessions, limits *miniredis.Miniredis
	pubsub           *miniredis.Miniredis
	hub              *Hub
	handler          *Handler
	h                http.Handler
}

// newFixture gives minh a request (100) and a like (101), and lan nothing.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{fakes: &fakes{}, pool: dbtest.New(t), sessions: miniredis.RunT(t), limits: miniredis.RunT(t), pubsub: miniredis.RunT(t)}
	client := func(mr *miniredis.Miniredis) *redis.Client {
		c := redis.NewClient(&redis.Options{Addr: mr.Addr(), MaxRetries: -1})
		t.Cleanup(func() { _ = c.Close() })
		return c
	}
	f.sess = session.NewStore(client(f.sessions))
	dbtest.InsertUser(t, f.pool, minh, "minh@example.com")
	dbtest.InsertUser(t, f.pool, lan, "lan@example.com")
	if _, err := f.pool.Exec(context.Background(), `
		INSERT INTO posts (id, author_id, privacy, created_at, updated_at) VALUES (10, 1, 'public', now(), now());
		INSERT INTO notifications (id, recipient_id, type, actor_id, post_id, created_at, updated_at) VALUES
			(100, 1, 'friend_request', 2, NULL, '2026-12-26 08:00Z', '2026-12-26 08:00Z'),
			(101, 1, 'post_like', NULL, 10, '2026-12-26 09:00Z', '2026-12-26 09:00Z')`); err != nil {
		t.Fatal(err)
	}
	f.hub = NewHub(client(f.pubsub), slog.New(slog.DiscardHandler))
	t.Cleanup(f.hub.Close)
	svc := NewService(Deps{
		Store: NewStore(f.pool), Friends: f, Likes: f, People: f, Hub: f.hub,
		Limiter: ratelimit.New(client(f.limits)), Logger: slog.New(slog.DiscardHandler),
	})
	f.handler = NewHandler(svc, f.sess, webOrigin)
	r := chi.NewRouter()
	f.handler.Mount(r)
	f.h = r
	return f
}

func (f *fixture) cookie(t *testing.T, user int64) *http.Cookie {
	t.Helper()
	sid, err := f.sess.Create(context.Background(), session.Record{UserID: user, UserAgent: "t", IP: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	return &http.Cookie{Name: httpx.SessionCookieName, Value: sid}
}

// do sends "METHOD path". A nil cookie is signed out.
func (f *fixture) do(route, origin string, c *http.Cookie) *httptest.ResponseRecorder {
	method, path, _ := strings.Cut(route, " ")
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Origin", origin)
	if c != nil {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, req)
	return rec
}

const (
	list    = "GET /v1/notifications"
	count   = "GET /v1/notifications/unread-count"
	readOne = "POST /v1/notifications/100/read"
	readAll = "POST /v1/notifications/read-all"
	stream  = "GET /v1/notifications/stream"
)

func TestResponses(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	users := map[int64]*http.Cookie{minh: f.cookie(t, minh), lan: f.cookie(t, lan)}
	const lanCard = `{"id":"2","username":"lan","displayName":"Lan","avatarUrl":null}`
	steps := []struct {
		user  int64
		route string
		want  string
	}{
		{minh, list, `{"items":[` +
			`{"id":"101","type":"post_like","actor":` + lanCard + `,"actorCount":1,"postId":"10","commentId":null,"readAt":null,"updatedAt":"2026-12-26T09:00:00Z"},` +
			`{"id":"100","type":"friend_request","actor":` + lanCard + `,"actorCount":1,"postId":null,"commentId":null,"readAt":null,"updatedAt":"2026-12-26T08:00:00Z"}],"nextCursor":null}`},
		{lan, list, `{"items":[],"nextCursor":null}`},
		{lan, count, `{"unreadCount":0}`},
		{minh, count, `{"unreadCount":2}`},
		{lan, readAll, `{"unreadCount":0}`}, // only their own
		{minh, count, `{"unreadCount":2}`},
		{minh, readOne, `{"unreadCount":1}`},
		{minh, readOne, `{"unreadCount":1}`},
		{minh, readAll, `{"unreadCount":0}`},
		{minh, readAll, `{"unreadCount":0}`},
	}
	for i, s := range steps {
		rec := f.do(s.route, webOrigin, users[s.user])
		if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusOK || got != s.want {
			t.Errorf("step %d: %s = %d %s\nwant %s", i, s.route, rec.Code, got, s.want)
		}
	}
}

// Reading twice keeps the first time, and does not move the notification.
func TestMarkReadKeepsTimes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	c := f.cookie(t, minh)
	var first, second, updated string
	const sql = "SELECT read_at::text, updated_at AT TIME ZONE 'UTC' || '' FROM notifications WHERE id = 100"
	f.do(readOne, webOrigin, c)
	if err := f.pool.QueryRow(ctx, sql).Scan(&first, &updated); err != nil {
		t.Fatal(err)
	}
	f.do(readOne, webOrigin, c)
	if err := f.pool.QueryRow(ctx, sql).Scan(&second, &updated); err != nil {
		t.Fatal(err)
	}
	if first != second || updated != "2026-12-26 08:00:00" {
		t.Errorf("read at %s, then %s; updated at %s", first, second, updated)
	}
}

func TestErrors(t *testing.T) {
	t.Parallel()
	all := []string{list, count, readOne, readAll, stream}
	cases := []struct {
		name   string
		routes []string
		user   int64
		origin string
		setup  func(*fixture)
		status int
		code   string
	}{
		{"signed out", all, 0, webOrigin, nil, 401, "unauthenticated"},
		{"wrong origin", []string{readOne, readAll}, minh, "http://other.example", nil, 403, "origin_mismatch"},
		{"someone else's", []string{readOne}, lan, webOrigin, nil, 404, "not_found"},
		{"missing", []string{"POST /v1/notifications/999/read"}, minh, webOrigin, nil, 404, "not_found"},
		{"bad id", []string{"POST /v1/notifications/abc/read", "POST /v1/notifications/0/read", "POST /v1/notifications/99999999999999999999/read"},
			minh, webOrigin, nil, 400, "validation_error"},
		{"bad cursor", []string{list + "?cursor=nope"}, minh, webOrigin, nil, 400, "validation_error"},
		{"bad limit", []string{list + "?limit=0", list + "?limit=51", list + "?limit=x"}, minh, webOrigin, nil, 400, "validation_error"},
		{"sessions are down", all, minh, webOrigin, func(f *fixture) { f.sessions.Close() }, 500, "internal_error"},
		{"block lookup fails", []string{list}, minh, webOrigin, func(f *fixture) { f.blocksErr = errDown }, 500, "internal_error"},
		{"people lookup fails", []string{list}, minh, webOrigin, func(f *fixture) { f.peopleErr = errDown }, 500, "internal_error"},
		{"likers lookup fails", []string{list}, minh, webOrigin, func(f *fixture) { f.likersErr = errDown }, 500, "internal_error"},
		{"pub/sub is down", []string{stream}, minh, webOrigin, func(f *fixture) { f.pubsub.Close() }, 500, "internal_error"},
		{"shutting down", []string{stream}, minh, webOrigin, func(f *fixture) { f.hub.Close() }, 500, "internal_error"},
		{"database fails", all, minh, webOrigin, func(f *fixture) { f.pool.Close() }, 500, "internal_error"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			var c *http.Cookie
			if tc.user != 0 {
				c = f.cookie(t, tc.user)
			}
			if tc.setup != nil {
				tc.setup(f)
			}
			for _, route := range tc.routes {
				rec := f.do(route, tc.origin, c)
				var body struct{ Error struct{ Code string } }
				_ = json.Unmarshal(rec.Body.Bytes(), &body)
				if rec.Code != tc.status || body.Error.Code != tc.code {
					t.Errorf("%s = %d %s, want %d %s", route, rec.Code, rec.Body.String(), tc.status, tc.code)
				}
			}
		})
	}
}

func TestRateLimits(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c := f.cookie(t, minh)
	// Each pair of routes shares one limit.
	for _, tc := range []struct {
		routes [2]string
		limit  int
	}{{[2]string{list, count}, readLimit}, {[2]string{readOne, readAll}, writeLimit}, {[2]string{stream, stream}, streamLimit}} {
		for i := range tc.limit {
			if rec := f.do(tc.routes[i%2], webOrigin, c); rec.Code != http.StatusOK {
				t.Fatalf("%s, request %d = %d", tc.routes[i%2], i, rec.Code)
			}
		}
		for _, route := range tc.routes {
			if rec := f.do(route, webOrigin, c); rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
				t.Errorf("%s over the limit = %d, Retry-After %q", route, rec.Code, rec.Header().Get("Retry-After"))
			}
			if rec := f.do(strings.Replace(route, "/100/", "/999/", 1), webOrigin, f.cookie(t, lan)); rec.Code == http.StatusTooManyRequests {
				t.Errorf("%s limits another user", route)
			}
		}
	}
	// Without Redis the limit lets requests through.
	f.limits.Close()
	if rec := f.do(list, webOrigin, c); rec.Code != http.StatusOK {
		t.Errorf("limiter down = %d", rec.Code)
	}
}
