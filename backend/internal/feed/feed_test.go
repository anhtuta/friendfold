package feed

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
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

const viewer int64 = 1

type fakeFriends struct {
	ids []int64
	err error
}

func (f *fakeFriends) FriendIDs(context.Context, int64) ([]int64, error) { return f.ids, f.err }

// fakePosts records its last call.
type fakePosts struct {
	calls     int
	viewerID  int64
	authorIDs []int64
	cursor    string
	limit     int32
	page      post.Page
	err       error
}

func (f *fakePosts) ListForFeed(_ context.Context, viewerID int64, authorIDs []int64, cursor string, limit int32) (post.Page, error) {
	f.calls++
	f.viewerID, f.authorIDs, f.cursor, f.limit = viewerID, authorIDs, cursor, limit
	return f.page, f.err
}

type fixture struct {
	h       http.Handler
	friends *fakeFriends
	posts   *fakePosts
	sess    *session.Store
	mr      *miniredis.Miniredis
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr(), MaxRetries: -1})
	t.Cleanup(func() { _ = rdb.Close() })
	f := &fixture{friends: &fakeFriends{ids: []int64{2, 3}}, posts: &fakePosts{}, sess: session.NewStore(rdb), mr: mr}
	r := chi.NewRouter()
	NewHandler(NewService(f.friends, f.posts, ratelimit.New(rdb), nil), f.sess, "http://media.test").Mount(r)
	f.h = r
	return f
}

func (f *fixture) cookie(t *testing.T) *http.Cookie {
	t.Helper()
	sid, err := f.sess.Create(context.Background(), session.Record{UserID: viewer, UserAgent: "t", IP: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	return &http.Cookie{Name: httpx.SessionCookieName, Value: sid}
}

func (f *fixture) get(path string, c *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if c != nil {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, req)
	return rec
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return body.Error.Code
}

func TestFeedPage(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.posts.page = post.Page{
		Items: []post.Post{{
			ID: 193848201234567893, AuthorID: 2, Body: "hi", Privacy: post.PrivacyFriends,
			Author:    post.Person{ID: 2, Username: "lan", DisplayName: "Lan"},
			CreatedAt: time.Date(2026, 12, 13, 8, 0, 0, 0, time.UTC),
			Photos:    []post.Media{{ID: 30, FeedKey: "post/a/feed.jpg", FullKey: "post/a/full.jpg"}},
		}},
		NextCursor: "example-next",
	}
	rec := f.get("/v1/feed?limit=5&cursor=example-cursor", f.cookie(t))
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
	if f.posts.viewerID != viewer || !slices.Equal(f.posts.authorIDs, []int64{1, 2, 3}) {
		t.Errorf("asked for authors %v as %d, want the viewer and friends", f.posts.authorIDs, f.posts.viewerID)
	}
	if f.posts.cursor != "example-cursor" || f.posts.limit != 5 {
		t.Errorf("cursor %q, limit %d", f.posts.cursor, f.posts.limit)
	}
	var body struct {
		Items []struct {
			ID     string
			Photos []struct{ Feed struct{ URL string } }
		}
		NextCursor *string
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Items) != 1 || body.Items[0].ID != "193848201234567893" ||
		body.Items[0].Photos[0].Feed.URL != "http://media.test/post/a/feed.jpg" ||
		body.NextCursor == nil || *body.NextCursor != "example-next" {
		t.Errorf("body = %s", rec.Body.String())
	}
}

func TestFeedEmpty(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.friends.ids = nil
	rec := f.get("/v1/feed", f.cookie(t))
	if rec.Code != http.StatusOK || rec.Body.String() != `{"items":[],"nextCursor":null}`+"\n" {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
	if !slices.Equal(f.posts.authorIDs, []int64{viewer}) || f.posts.limit != post.DefaultLimit {
		t.Errorf("authors %v, limit %d", f.posts.authorIDs, f.posts.limit)
	}
}

func TestFeedErrors(t *testing.T) {
	t.Parallel()
	boom := errors.New("boom")
	cases := []struct {
		name      string
		path      string
		signedOut bool
		setup     func(*fixture)
		status    int
		code      string
		postCalls int
	}{
		{name: "signed out", path: "/v1/feed", signedOut: true, status: 401, code: "unauthenticated"},
		{name: "limit zero", path: "/v1/feed?limit=0", status: 400, code: "validation_error"},
		{name: "limit too big", path: "/v1/feed?limit=51", status: 400, code: "validation_error"},
		{name: "limit not a number", path: "/v1/feed?limit=x", status: 400, code: "validation_error"},
		{name: "bad cursor", path: "/v1/feed?cursor=x", setup: func(f *fixture) {
			f.posts.err = post.ValidationError{Msg: "cursor is invalid"}
		}, status: 400, code: "validation_error", postCalls: 1},
		// Never falls back to showing posts.
		{name: "friend lookup fails", path: "/v1/feed", setup: func(f *fixture) { f.friends.err = boom }, status: 500, code: "internal_error"},
		{name: "post lookup fails", path: "/v1/feed", setup: func(f *fixture) { f.posts.err = boom }, status: 500, code: "internal_error", postCalls: 1},
		{name: "session store down", path: "/v1/feed", setup: func(f *fixture) { f.mr.SetError("down") }, status: 500, code: "internal_error"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			var c *http.Cookie
			if !tc.signedOut {
				c = f.cookie(t)
			}
			if tc.setup != nil {
				tc.setup(f)
			}
			rec := f.get(tc.path, c)
			if rec.Code != tc.status || errorCode(t, rec) != tc.code {
				t.Errorf("got %d %s, want %d %s", rec.Code, rec.Body.String(), tc.status, tc.code)
			}
			if f.posts.calls != tc.postCalls {
				t.Errorf("post lookups = %d, want %d", f.posts.calls, tc.postCalls)
			}
		})
	}
}

func TestFeedExpiredSession(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c := f.cookie(t)
	if err := f.sess.Delete(context.Background(), c.Value); err != nil {
		t.Fatal(err)
	}
	if rec := f.get("/v1/feed", c); rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestFeedRateLimit(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c := f.cookie(t)
	for i := range readLimit {
		if rec := f.get("/v1/feed", c); rec.Code != http.StatusOK {
			t.Fatalf("request %d = %d", i+1, rec.Code)
		}
	}
	rec := f.get("/v1/feed", c)
	if rec.Code != http.StatusTooManyRequests || errorCode(t, rec) != "rate_limited" || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("got %d %s, Retry-After %q", rec.Code, rec.Body.String(), rec.Header().Get("Retry-After"))
	}
}

// failingLimiter is a rate limiter whose Redis is down.
type failingLimiter struct{}

func (failingLimiter) Allow(context.Context, string, int, time.Duration) (ratelimit.Result, error) {
	return ratelimit.Result{}, errors.New("redis down")
}

func TestRateLimitFailsOpen(t *testing.T) {
	t.Parallel()
	posts := &fakePosts{}
	svc := NewService(&fakeFriends{}, posts, failingLimiter{}, nil)
	if _, err := svc.List(context.Background(), viewer, "", 20); err != nil || posts.calls != 1 {
		t.Fatalf("err = %v after %d post lookups", err, posts.calls)
	}
}
