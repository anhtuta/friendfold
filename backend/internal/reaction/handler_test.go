package reaction

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"

	httpx "github.com/anhtuta/friendfold/backend/internal/platform/http"
	"github.com/anhtuta/friendfold/backend/internal/platform/ratelimit"
	"github.com/anhtuta/friendfold/backend/internal/platform/session"
	"github.com/anhtuta/friendfold/backend/internal/post"
)

const (
	webOrigin        = "http://localhost:3000"
	minh       int64 = 1 // wrote post 10
	lan        int64 = 2
	noUsername int64 = 3
)

type memRepo struct {
	mu    sync.Mutex
	likes map[[2]int64]bool
	err   error
}

func (m *memRepo) Like(_ context.Context, postID, userID int64, _ time.Time) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := [2]int64{postID, userID}
	added := !m.likes[key]
	m.likes[key] = true
	return added, m.err
}

func (m *memRepo) Unlike(_ context.Context, postID, userID int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := [2]int64{postID, userID}
	had := m.likes[key]
	delete(m.likes, key)
	return had, m.err
}

func (m *memRepo) LikesForPosts(_ context.Context, viewerID int64, ids []int64) (map[int64]post.Likes, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[int64]post.Likes{}
	for key := range m.likes {
		for _, id := range ids {
			if key[0] == id {
				l := out[id]
				l.Count++
				l.ByMe = l.ByMe || key[1] == viewerID
				out[id] = l
			}
		}
	}
	return out, m.err
}

// memPosts knows one visible post: 10, by minh.
type memPosts struct{ err error }

func (p *memPosts) VisibleAuthor(_ context.Context, _, postID int64) (int64, error) {
	if p.err != nil {
		return 0, p.err
	}
	if postID != 10 {
		return 0, post.ErrNotFound
	}
	return minh, nil
}

type memPeople struct{}

func (memPeople) ByIDs(_ context.Context, ids []int64) (map[int64]post.Person, error) {
	names := map[int64]string{minh: "minh", lan: "lan", noUsername: ""}
	out := map[int64]post.Person{}
	for _, id := range ids {
		if name, ok := names[id]; ok {
			out[id] = post.Person{ID: id, Username: name}
		}
	}
	return out, nil
}

type memEvents struct {
	got []Like
	err error
}

func (e *memEvents) PostLiked(_ context.Context, l Like) error {
	e.got = append(e.got, l)
	return e.err
}

type fixture struct {
	repo   *memRepo
	posts  *memPosts
	events *memEvents
	sess   *session.Store
	mr     *miniredis.Miniredis
	h      http.Handler
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	// Sessions and limits use separate servers, so each can fail alone.
	sessions, limits := miniredis.RunT(t), miniredis.RunT(t)
	client := func(mr *miniredis.Miniredis) *redis.Client {
		c := redis.NewClient(&redis.Options{Addr: mr.Addr(), MaxRetries: -1})
		t.Cleanup(func() { _ = c.Close() })
		return c
	}
	f := &fixture{repo: &memRepo{likes: map[[2]int64]bool{}}, posts: &memPosts{}, events: &memEvents{}, mr: limits}
	f.sess = session.NewStore(client(sessions))
	r := chi.NewRouter()
	NewHandler(NewService(f.repo, f.posts, memPeople{}, f.events, ratelimit.New(client(limits)), nil), f.sess, webOrigin).Mount(r)
	f.h = r
	return f
}

func (f *fixture) cookie(t *testing.T, userID int64) *http.Cookie {
	t.Helper()
	sid, err := f.sess.Create(context.Background(), session.Record{UserID: userID, UserAgent: "t", IP: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	return &http.Cookie{Name: httpx.SessionCookieName, Value: sid}
}

func (f *fixture) do(method, path, origin string, c *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Origin", origin)
	if c != nil {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, req)
	return rec
}

func TestLikeAndUnlike(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.events.err = errors.New("events down") // logged, never returned
	users := map[int64]*http.Cookie{minh: f.cookie(t, minh), lan: f.cookie(t, lan)}
	steps := []struct {
		user   int64
		method string
		want   likesJSON
	}{
		{lan, http.MethodDelete, likesJSON{0, false}},
		{lan, http.MethodPut, likesJSON{1, true}},
		{lan, http.MethodPut, likesJSON{1, true}},
		{minh, http.MethodPut, likesJSON{2, true}}, // your own post
		{lan, http.MethodDelete, likesJSON{1, false}},
		{lan, http.MethodDelete, likesJSON{1, false}},
	}
	for i, step := range steps {
		rec := f.do(step.method, "/v1/posts/10/like", webOrigin, users[step.user])
		var got likesJSON
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK || got != step.want {
			t.Fatalf("step %d: %d %s, want %+v", i, rec.Code, rec.Body.String(), step.want)
		}
	}
	// Only new likes are events.
	want := []Like{{PostID: 10, PostAuthorID: minh, UserID: lan}, {PostID: 10, PostAuthorID: minh, UserID: minh}}
	if len(f.events.got) != 2 || f.events.got[0] != want[0] || f.events.got[1] != want[1] {
		t.Errorf("events = %+v, want %+v", f.events.got, want)
	}
}

func TestLikeErrors(t *testing.T) {
	t.Parallel()
	down := errors.New("down")
	cases := []struct {
		name   string
		path   string
		origin string
		user   int64
		setup  func(*fixture)
		status int
		code   string
	}{
		{"signed out", "/v1/posts/10/like", webOrigin, 0, nil, http.StatusUnauthorized, "unauthenticated"},
		{"wrong origin", "/v1/posts/10/like", "http://other.example", lan, nil, http.StatusForbidden, "origin_mismatch"},
		{"missing or hidden post", "/v1/posts/11/like", webOrigin, lan, nil, http.StatusNotFound, "not_found"},
		{"bad id", "/v1/posts/abc/like", webOrigin, lan, nil, http.StatusNotFound, "not_found"},
		{"no username", "/v1/posts/10/like", webOrigin, noUsername, nil, http.StatusConflict, "username_required"},
		{"visibility check fails", "/v1/posts/10/like", webOrigin, lan, func(f *fixture) { f.posts.err = down }, http.StatusInternalServerError, "internal_error"},
		{"database fails", "/v1/posts/10/like", webOrigin, lan, func(f *fixture) { f.repo.err = down }, http.StatusInternalServerError, "internal_error"},
	}
	for _, tc := range cases {
		for _, method := range []string{http.MethodPut, http.MethodDelete} {
			t.Run(tc.name+"/"+method, func(t *testing.T) {
				t.Parallel()
				f := newFixture(t)
				if tc.setup != nil {
					tc.setup(f)
				}
				var c *http.Cookie
				if tc.user != 0 {
					c = f.cookie(t, tc.user)
				}
				rec := f.do(method, tc.path, tc.origin, c)
				var body struct{ Error struct{ Code string } }
				_ = json.Unmarshal(rec.Body.Bytes(), &body)
				if rec.Code != tc.status || body.Error.Code != tc.code {
					t.Errorf("got %d %s, want %d %s", rec.Code, rec.Body.String(), tc.status, tc.code)
				}
			})
		}
	}
}

func TestLikeRateLimit(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c := f.cookie(t, lan)
	for i := range likeLimit {
		method := http.MethodPut
		if i%2 == 1 {
			method = http.MethodDelete
		}
		if rec := f.do(method, "/v1/posts/10/like", webOrigin, c); rec.Code != http.StatusOK {
			t.Fatalf("request %d = %d", i, rec.Code)
		}
	}
	rec := f.do(http.MethodPut, "/v1/posts/10/like", webOrigin, c)
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("over the limit = %d, Retry-After %q", rec.Code, rec.Header().Get("Retry-After"))
	}
	if rec := f.do(http.MethodPut, "/v1/posts/10/like", webOrigin, f.cookie(t, minh)); rec.Code != http.StatusOK {
		t.Errorf("another user = %d", rec.Code)
	}
	// Without Redis the limit lets requests through.
	f.mr.Close()
	if rec := f.do(http.MethodPut, "/v1/posts/10/like", webOrigin, c); rec.Code != http.StatusOK {
		t.Errorf("limiter down = %d", rec.Code)
	}
}
