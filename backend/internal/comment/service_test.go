package comment

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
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

// The Postgres store, blocks and permissions are tested together in cmd/api.

const (
	webOrigin        = "http://localhost:3000"
	minh       int64 = 1 // wrote post 10
	lan        int64 = 2
	noUsername int64 = 3
)

var errDown = errors.New("down")

type memRepo struct {
	comments map[int64]Comment
	err      error
}

func (m *memRepo) Get(_ context.Context, id int64) (Comment, error) {
	c, ok := m.comments[id]
	if !ok {
		return Comment{}, post.ErrNotFound
	}
	return c, m.err
}

func (m *memRepo) Insert(_ context.Context, c Comment) (Comment, error) {
	m.comments[c.ID] = c
	return c, m.err
}

func (m *memRepo) UpdateBody(_ context.Context, id, _ int64, body string, at time.Time) (Comment, error) {
	c := m.comments[id]
	c.Body, c.EditedAt = body, at
	m.comments[id] = c
	return c, m.err
}

func (m *memRepo) Delete(_ context.Context, c Comment, at time.Time) error {
	c.DeletedAt = at
	m.comments[c.ID] = c
	return m.err
}

func (m *memRepo) list(match func(Comment) bool) ([]Comment, error) {
	var out []Comment
	for _, c := range m.comments {
		if match(c) {
			out = append(out, c)
		}
	}
	return out, m.err
}

func (m *memRepo) ListTop(_ context.Context, postID int64, _ position, _ int32) ([]Comment, error) {
	return m.list(func(c Comment) bool { return c.PostID == postID && c.ParentID == 0 })
}

func (m *memRepo) ListReplies(_ context.Context, parentID int64, _ position, _ int32) ([]Comment, error) {
	return m.list(func(c Comment) bool { return c.ParentID == parentID })
}

func (m *memRepo) FirstReplies(context.Context, []int64, int32) ([]Comment, error) {
	return m.list(func(c Comment) bool { return c.ParentID != 0 })
}

// fakes knows one visible post, 10 by minh, and nobody is blocked.
type fakes struct {
	postsErr, blocksErr, peopleErr, eventsErr error
	events                                    []Created
	nextID                                    int64
}

func (f *fakes) VisibleAuthor(_ context.Context, _, postID int64) (int64, error) {
	if postID != 10 {
		return 0, post.ErrNotFound
	}
	return minh, f.postsErr
}

func (f *fakes) BlockedAmong(context.Context, int64, []int64) (map[int64]bool, error) {
	return nil, f.blocksErr
}

func (f *fakes) ByIDs(_ context.Context, ids []int64) (map[int64]post.Person, error) {
	names := map[int64]string{minh: "minh", lan: "lan", noUsername: ""}
	out := map[int64]post.Person{}
	for _, id := range ids {
		if name, ok := names[id]; ok {
			out[id] = post.Person{ID: id, Username: name, DisplayName: name}
		}
	}
	return out, f.peopleErr
}

func (f *fakes) CommentCreated(_ context.Context, c Created) error {
	f.events = append(f.events, c)
	return f.eventsErr
}

func (f *fakes) Next(context.Context) (int64, error) {
	f.nextID++
	return 100 + f.nextID, nil
}

type fixture struct {
	*fakes
	repo   *memRepo
	sess   *session.Store
	limits *miniredis.Miniredis
	h      http.Handler
}

// newFixture has comment 20 by minh, and lan's reply 21 to it.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	// Sessions and limits use separate servers, so each can fail alone.
	sessions, limits := miniredis.RunT(t), miniredis.RunT(t)
	client := func(mr *miniredis.Miniredis) *redis.Client {
		c := redis.NewClient(&redis.Options{Addr: mr.Addr(), MaxRetries: -1})
		t.Cleanup(func() { _ = c.Close() })
		return c
	}
	f := &fixture{fakes: &fakes{}, limits: limits, sess: session.NewStore(client(sessions)), repo: &memRepo{comments: map[int64]Comment{
		20: {ID: 20, PostID: 10, AuthorID: minh, Body: "first", ReplyCount: 1, CreatedAt: at},
		21: {ID: 21, PostID: 10, AuthorID: lan, ParentID: 20, Body: "reply", CreatedAt: at},
	}}}
	svc := NewService(f.repo, f, f, f, f, f, ratelimit.New(client(limits)), nil)
	svc.now = func() time.Time { return at.Add(time.Hour) }
	r := chi.NewRouter()
	NewHandler(svc, f.sess, webOrigin).Mount(r)
	f.h = r
	return f
}

func (f *fixture) do(t *testing.T, user int64, method, path, origin, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Origin", origin)
	req.Header.Set("Content-Type", "application/json")
	if user != 0 {
		sid, err := f.sess.Create(context.Background(), session.Record{UserID: user, UserAgent: "t", IP: "127.0.0.1"})
		if err != nil {
			t.Fatal(err)
		}
		req.AddCookie(&http.Cookie{Name: httpx.SessionCookieName, Value: sid})
	}
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, req)
	return rec
}

func TestWriteResponses(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.eventsErr = errDown // logged, never returned
	const lanCard = `{"id":"2","username":"lan","displayName":"lan","avatarUrl":null}`
	steps := []struct {
		method, path, body string
		status             int
		want               string
	}{
		{http.MethodPost, "/v1/posts/10/comments", `{"body":"  hi\r\nthere "}`, 201,
			`{"id":"101","postId":"10","parentId":null,"deleted":false,"author":` + lanCard + `,"body":"hi\nthere","createdAt":"2026-12-26T09:00:00Z","editedAt":null,"replies":{"items":[],"nextCursor":null}}`},
		{http.MethodPost, "/v1/posts/10/comments", `{"body":"yes","parentId":"20"}`, 201,
			`{"id":"102","postId":"10","parentId":"20","deleted":false,"author":` + lanCard + `,"body":"yes","createdAt":"2026-12-26T09:00:00Z","editedAt":null,"replies":null}`},
		{http.MethodPatch, "/v1/comments/21", `{"body":" reply "}`, 200, // the same text
			`{"id":"21","postId":"10","parentId":"20","deleted":false,"author":` + lanCard + `,"body":"reply","createdAt":"2026-12-26T08:00:00Z","editedAt":null,"replies":null}`},
		{http.MethodPatch, "/v1/comments/21", `{"body":"new"}`, 200,
			`{"id":"21","postId":"10","parentId":"20","deleted":false,"author":` + lanCard + `,"body":"new","createdAt":"2026-12-26T08:00:00Z","editedAt":"2026-12-26T09:00:00Z","replies":null}`},
		{http.MethodDelete, "/v1/comments/21", "", 204, ""},
		{http.MethodDelete, "/v1/comments/21", "", 404, ""},
	}
	for _, s := range steps {
		rec := f.do(t, lan, s.method, s.path, webOrigin, s.body)
		if got := strings.TrimSpace(rec.Body.String()); rec.Code != s.status || (s.want != "" && got != s.want) {
			t.Errorf("%s %s %s = %d %s\nwant %d %s", s.method, s.path, s.body, rec.Code, got, s.status, s.want)
		}
	}
	want := []Created{
		{CommentID: 101, PostID: 10, PostAuthorID: minh, AuthorID: lan},
		{CommentID: 102, PostID: 10, PostAuthorID: minh, AuthorID: lan, ParentID: 20, ParentAuthorID: minh},
	}
	if len(f.events) != 2 || f.events[0] != want[0] || f.events[1] != want[1] {
		t.Errorf("events = %+v, want %+v", f.events, want)
	}
}

func TestWriteErrors(t *testing.T) {
	t.Parallel()
	const (
		create = "POST /v1/posts/10/comments"
		edit   = "PATCH /v1/comments/21"
		remove = "DELETE /v1/comments/21"
		ok     = `{"body":"hi"}`
	)
	all := []string{create, edit, remove}
	cases := []struct {
		name   string
		routes []string
		body   string
		user   int64
		origin string
		setup  func(*fixture)
		status int
		code   string
	}{
		{"signed out", all, ok, 0, webOrigin, nil, 401, "unauthenticated"},
		{"wrong origin", all, ok, lan, "http://other.example", nil, 403, "origin_mismatch"},
		{"no username", []string{create}, ok, noUsername, webOrigin, nil, 409, "username_required"},
		{"hidden post", []string{"POST /v1/posts/11/comments"}, ok, lan, webOrigin, nil, 404, "not_found"},
		{"bad id", []string{"POST /v1/posts/x/comments", "PATCH /v1/comments/x", "DELETE /v1/comments/x"}, ok, lan, webOrigin, nil, 404, "not_found"},
		{"empty", []string{create, edit}, `{"body":" \n "}`, lan, webOrigin, nil, 400, "validation_error"},
		{"no body", []string{create, edit}, `{}`, lan, webOrigin, nil, 400, "validation_error"},
		{"control character", []string{create, edit}, `{"body":"a\u0000b"}`, lan, webOrigin, nil, 400, "validation_error"},
		{"too long", []string{create, edit}, `{"body":"` + strings.Repeat("é", MaxBodyRunes+1) + `"}`, lan, webOrigin, nil, 400, "validation_error"},
		{"unknown field", []string{create, edit}, `{"body":"hi","x":1}`, lan, webOrigin, nil, 400, "validation_error"},
		{"reply to a reply", []string{create}, `{"body":"hi","parentId":"21"}`, lan, webOrigin, nil, 400, "validation_error"},
		{"visibility check fails", all, ok, lan, webOrigin, func(f *fixture) { f.postsErr = errDown }, 500, "internal_error"},
		{"people lookup fails", all, ok, lan, webOrigin, func(f *fixture) { f.peopleErr = errDown }, 500, "internal_error"},
		{"block lookup fails", []string{edit, remove}, ok, lan, webOrigin, func(f *fixture) { f.blocksErr = errDown }, 500, "internal_error"},
		{"block lookup fails on a reply", []string{create}, `{"body":"hi","parentId":"20"}`, lan, webOrigin, func(f *fixture) { f.blocksErr = errDown }, 500, "internal_error"},
		{"database fails", all, ok, lan, webOrigin, func(f *fixture) { f.repo.err = errDown }, 500, "internal_error"},
	}
	for _, tc := range cases {
		for _, route := range tc.routes {
			t.Run(tc.name+"/"+route, func(t *testing.T) {
				t.Parallel()
				f := newFixture(t)
				if tc.setup != nil {
					tc.setup(f)
				}
				method, path, _ := strings.Cut(route, " ")
				body := tc.body
				if method == http.MethodDelete {
					body = ""
				}
				rec := f.do(t, tc.user, method, path, tc.origin, body)
				var got struct{ Error struct{ Code string } }
				_ = json.Unmarshal(rec.Body.Bytes(), &got)
				if rec.Code != tc.status || got.Error.Code != tc.code {
					t.Errorf("got %d %s, want %d %s", rec.Code, rec.Body.String(), tc.status, tc.code)
				}
				if len(f.events) != 0 {
					t.Errorf("a failed request sent %+v", f.events)
				}
			})
		}
	}
}

func TestLongestComment(t *testing.T) {
	t.Parallel()
	body := `{"body":"` + strings.Repeat("é", MaxBodyRunes) + `"}`
	if rec := newFixture(t).do(t, lan, http.MethodPost, "/v1/posts/10/comments", webOrigin, body); rec.Code != http.StatusCreated {
		t.Errorf("%d characters = %d %s", MaxBodyRunes, rec.Code, rec.Body.String())
	}
}

func TestWriteRateLimits(t *testing.T) {
	t.Parallel()
	const comments = "/v1/posts/10/comments"
	f := newFixture(t)
	want := func(what string, rec *httptest.ResponseRecorder, status int) {
		t.Helper()
		if rec.Code != status || (status == http.StatusTooManyRequests) != (rec.Header().Get("Retry-After") != "") {
			t.Fatalf("%s = %d %s, Retry-After %q, want %d", what, rec.Code, rec.Body.String(), rec.Header().Get("Retry-After"), status)
		}
	}
	// Invalid requests do not use up the limit; replies share it.
	want("invalid", f.do(t, lan, http.MethodPost, comments, webOrigin, `{"body":""}`), 400)
	want("reply to a reply", f.do(t, lan, http.MethodPost, comments, webOrigin, `{"body":"hi","parentId":"21"}`), 400)
	for i := range createLimit {
		body := `{"body":"hi"}`
		if i%2 == 1 {
			body = `{"body":"hi","parentId":"20"}`
		}
		want("create", f.do(t, lan, http.MethodPost, comments, webOrigin, body), 201)
	}
	want("over the create limit", f.do(t, lan, http.MethodPost, comments, webOrigin, `{"body":"hi"}`), 429)
	want("another user", f.do(t, minh, http.MethodPost, comments, webOrigin, `{"body":"hi"}`), 201)

	// Edits and deletes share a limit, separate from new comments.
	for i := range editLimit {
		if i%2 == 0 {
			want("edit", f.do(t, lan, http.MethodPatch, "/v1/comments/21", webOrigin, `{"body":"hi"}`), 200)
		} else {
			want("delete a missing comment", f.do(t, lan, http.MethodDelete, "/v1/comments/999", webOrigin, ""), 404)
		}
	}
	want("over the edit limit", f.do(t, lan, http.MethodPatch, "/v1/comments/21", webOrigin, `{"body":"hi"}`), 429)
	want("delete over the limit", f.do(t, lan, http.MethodDelete, "/v1/comments/21", webOrigin, ""), 429)

	// Without Redis the limits let requests through.
	f.limits.Close()
	want("limiter down", f.do(t, lan, http.MethodPost, comments, webOrigin, `{"body":"hi"}`), 201)
	want("limiter down", f.do(t, lan, http.MethodDelete, "/v1/comments/21", webOrigin, ""), 204)
}

func TestReadErrors(t *testing.T) {
	t.Parallel()
	const list, replies = "/v1/posts/10/comments", "/v1/comments/20/replies"
	cases := []struct {
		name   string
		paths  []string
		setup  func(*fixture)
		status int
		code   string
	}{
		{"works", []string{list, replies}, nil, 200, ""},
		{"hidden post", []string{"/v1/posts/11/comments"}, nil, 404, "not_found"},
		{"missing comment", []string{"/v1/comments/99/replies"}, nil, 404, "not_found"},
		{"replies to a reply", []string{"/v1/comments/21/replies"}, nil, 404, "not_found"},
		{"bad id", []string{"/v1/posts/x/comments", "/v1/comments/x/replies"}, nil, 404, "not_found"},
		{"bad cursor", []string{list + "?cursor=x", replies + "?cursor=x"}, nil, 400, "validation_error"},
		{"bad limit", []string{list + "?limit=0", list + "?limit=51", replies + "?limit=x"}, nil, 400, "validation_error"},
		{"visibility check fails", []string{list, replies}, func(f *fixture) { f.postsErr = errDown }, 500, "internal_error"},
		{"people lookup fails", []string{list, replies}, func(f *fixture) { f.peopleErr = errDown }, 500, "internal_error"},
		{"block lookup fails", []string{list, replies}, func(f *fixture) { f.blocksErr = errDown }, 500, "internal_error"},
		{"database fails", []string{list, replies}, func(f *fixture) { f.repo.err = errDown }, 500, "internal_error"},
	}
	for _, tc := range cases {
		for _, path := range tc.paths {
			for _, viewer := range []int64{0, lan} {
				t.Run(tc.name+path, func(t *testing.T) {
					t.Parallel()
					f := newFixture(t)
					if tc.setup != nil {
						tc.setup(f)
					}
					rec := f.do(t, viewer, http.MethodGet, path, "", "")
					var got struct{ Error struct{ Code string } }
					_ = json.Unmarshal(rec.Body.Bytes(), &got)
					if rec.Code != tc.status || got.Error.Code != tc.code {
						t.Errorf("viewer %d got %d %s, want %d %s", viewer, rec.Code, rec.Body.String(), tc.status, tc.code)
					}
				})
			}
		}
	}
}

func TestReadRateLimit(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	for _, viewer := range []int64{0, lan} { // per IP, then per user
		for i := range readLimit {
			path := "/v1/posts/10/comments"
			if i%2 == 1 {
				path = "/v1/comments/20/replies"
			}
			if rec := f.do(t, viewer, http.MethodGet, path, "", ""); rec.Code != http.StatusOK {
				t.Fatalf("viewer %d request %d = %d", viewer, i, rec.Code)
			}
		}
		rec := f.do(t, viewer, http.MethodGet, "/v1/posts/10/comments", "", "")
		if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
			t.Errorf("viewer %d over the limit = %d, Retry-After %q", viewer, rec.Code, rec.Header().Get("Retry-After"))
		}
	}
}
