package post

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"

	httpx "github.com/anhtuta/friendfold/backend/internal/platform/http"
	"github.com/anhtuta/friendfold/backend/internal/platform/session"
)

const webOrigin = "http://localhost:3000"

type handlerFixture struct {
	*fixture
	h    http.Handler
	sess *session.Store
}

func newHandlerFixture(t *testing.T) *handlerFixture {
	t.Helper()
	f := newFixture(t)
	rdb := redis.NewClient(&redis.Options{Addr: f.mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	sess := session.NewStore(rdb)
	r := chi.NewRouter()
	r.Use(httpx.RequestID)
	NewHandler(f.svc, sess, webOrigin).Mount(r)
	return &handlerFixture{fixture: f, h: r, sess: sess}
}

func (hf *handlerFixture) cookie(t *testing.T, userID int64) *http.Cookie {
	t.Helper()
	sid, err := hf.sess.Create(context.Background(), session.Record{UserID: userID, UserAgent: "t", IP: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	return &http.Cookie{Name: httpx.SessionCookieName, Value: sid}
}

func (hf *handlerFixture) do(t *testing.T, method, path, body string, c *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Origin", webOrigin)
	if c != nil {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	hf.h.ServeHTTP(rec, req)
	return rec
}

func decodePost(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %s: %v", rec.Body.String(), err)
	}
	return out
}

func TestHandlerCreateAndGet(t *testing.T) {
	t.Parallel()
	hf := newHandlerFixture(t)
	minh := hf.cookie(t, author)
	rec := hf.do(t, http.MethodPost, "/v1/posts", `{"body":"hi","privacy":"onlyMe"}`, minh)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d %s", rec.Code, rec.Body.String())
	}
	created := decodePost(t, rec)
	id, _ := created["id"].(string)
	if created["privacy"] != "onlyMe" || created["editedAt"] != nil || id == "" {
		t.Fatalf("created = %v", created)
	}
	if a, _ := created["author"].(map[string]any); a["username"] != "minh" || a["id"] != "1" {
		t.Fatalf("author = %v", created["author"])
	}
	if rec := hf.do(t, http.MethodGet, "/v1/posts/"+id, "", minh); rec.Code != http.StatusOK {
		t.Fatalf("author get = %d", rec.Code)
	}
}

func TestHandlerHiddenAndMissingLookTheSame(t *testing.T) {
	t.Parallel()
	hf := newHandlerFixture(t)
	p := hf.create(t, "secret", "onlyMe")
	friend := hf.cookie(t, friendID)
	hidden := hf.do(t, http.MethodGet, "/v1/posts/"+itoa(p.ID), "", friend)
	missing := hf.do(t, http.MethodGet, "/v1/posts/999999", "", friend)
	malformed := hf.do(t, http.MethodGet, "/v1/posts/abc", "", friend)
	for _, rec := range []*httptest.ResponseRecorder{hidden, missing, malformed} {
		if rec.Code != http.StatusNotFound || rec.Body.String() != hidden.Body.String() {
			t.Fatalf("got %d %s, want the same 404 as hidden %s", rec.Code, rec.Body.String(), hidden.Body.String())
		}
	}
	// Edit and delete by someone else look the same too.
	for _, method := range []string{http.MethodPatch, http.MethodDelete} {
		body := ""
		if method == http.MethodPatch {
			body = `{"body":"x"}`
		}
		rec := hf.do(t, method, "/v1/posts/"+itoa(p.ID), body, friend)
		if rec.Code != http.StatusNotFound || rec.Body.String() != hidden.Body.String() {
			t.Fatalf("%s by friend = %d %s", method, rec.Code, rec.Body.String())
		}
	}
}

func TestHandlerWritesNeedSessionAndOrigin(t *testing.T) {
	t.Parallel()
	hf := newHandlerFixture(t)
	p := hf.create(t, "hi", "public")
	path := "/v1/posts/" + itoa(p.ID)
	for _, tc := range []struct{ method, path, body string }{
		{http.MethodPost, "/v1/posts", `{"body":"hi"}`},
		{http.MethodPatch, path, `{"body":"x"}`},
		{http.MethodDelete, path, ""},
	} {
		if rec := hf.do(t, tc.method, tc.path, tc.body, nil); rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s without session = %d", tc.method, rec.Code)
		}
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.Header.Set("Origin", "http://evil.example")
		req.AddCookie(hf.cookie(t, author))
		rec := httptest.NewRecorder()
		hf.h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s from another origin = %d", tc.method, rec.Code)
		}
	}
}

func TestHandlerValidation(t *testing.T) {
	t.Parallel()
	hf := newHandlerFixture(t)
	minh := hf.cookie(t, author)
	p := hf.create(t, "hi", "public")
	for _, tc := range []struct{ method, path, body string }{
		{http.MethodPost, "/v1/posts", `{"body":"hi","mood":"happy"}`},
		{http.MethodPost, "/v1/posts", `{"body":""}`},
		{http.MethodPost, "/v1/posts", `{"body":"hi","privacy":"only_me"}`},
		{http.MethodPost, "/v1/posts", `not json`},
		{http.MethodPatch, "/v1/posts/" + itoa(p.ID), `{}`},
		{http.MethodPatch, "/v1/posts/" + itoa(p.ID), `{"title":"x"}`},
		{http.MethodGet, "/v1/users/minh/posts?limit=51", ""},
		{http.MethodGet, "/v1/users/minh/posts?cursor=nope", ""},
	} {
		rec := hf.do(t, tc.method, tc.path, tc.body, minh)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "validation_error") {
			t.Fatalf("%s %s %s = %d %s", tc.method, tc.path, tc.body, rec.Code, rec.Body.String())
		}
	}
}

func TestHandlerUsernameRequired(t *testing.T) {
	t.Parallel()
	hf := newHandlerFixture(t)
	hf.people.put(Person{ID: 9, DisplayName: "New"})
	rec := hf.do(t, http.MethodPost, "/v1/posts", `{"body":"hi"}`, hf.cookie(t, 9))
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "username_required") {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}

func TestHandlerEditDeleteAndTimeline(t *testing.T) {
	t.Parallel()
	hf := newHandlerFixture(t)
	minh := hf.cookie(t, author)
	p := hf.create(t, "hi", "public")
	path := "/v1/posts/" + itoa(p.ID)

	rec := hf.do(t, http.MethodPatch, path, `{"body":"hi!","privacy":"friends"}`, minh)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch = %d %s", rec.Code, rec.Body.String())
	}
	if out := decodePost(t, rec); out["body"] != "hi!" || out["privacy"] != "friends" || out["editedAt"] == nil {
		t.Fatalf("patched = %v", out)
	}

	// Signed out, the now friends-only post is gone from the timeline.
	rec = hf.do(t, http.MethodGet, "/v1/users/minh/posts", "", nil)
	var page struct {
		Items      []map[string]any `json:"items"`
		NextCursor *string          `json:"nextCursor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil || rec.Code != http.StatusOK || len(page.Items) != 0 || page.NextCursor != nil {
		t.Fatalf("signed-out timeline = %d %s", rec.Code, rec.Body.String())
	}
	rec = hf.do(t, http.MethodGet, "/v1/users/minh/posts", "", hf.cookie(t, friendID))
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil || len(page.Items) != 1 {
		t.Fatalf("friend timeline = %s", rec.Body.String())
	}

	if rec := hf.do(t, http.MethodDelete, path, "", minh); rec.Code != http.StatusNoContent {
		t.Fatalf("delete = %d", rec.Code)
	}
	if rec := hf.do(t, http.MethodGet, path, "", minh); rec.Code != http.StatusNotFound {
		t.Fatalf("get after delete = %d", rec.Code)
	}
	if rec := hf.do(t, http.MethodGet, "/v1/users/minh/posts", "", hf.cookie(t, blocker)); rec.Code != http.StatusNotFound {
		t.Fatalf("blocked timeline = %d", rec.Code)
	}
}

func TestHandlerSessionStoreDownIsNot401(t *testing.T) {
	t.Parallel()
	hf := newHandlerFixture(t)
	c := hf.cookie(t, author)
	hf.mr.Close()
	for _, tc := range []struct{ method, path, body string }{
		{http.MethodPost, "/v1/posts", `{"body":"hi"}`},
		{http.MethodGet, "/v1/users/minh/posts", ""},
	} {
		if rec := hf.do(t, tc.method, tc.path, tc.body, c); rec.Code != http.StatusInternalServerError {
			t.Fatalf("%s %s with Redis down = %d, want 500", tc.method, tc.path, rec.Code)
		}
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
