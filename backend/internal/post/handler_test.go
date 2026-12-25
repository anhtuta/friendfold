package post

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"

	httpx "github.com/anhtuta/friendfold/backend/internal/platform/http"
	"github.com/anhtuta/friendfold/backend/internal/platform/imaging/imagingtest"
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

func (hf *handlerFixture) upload(t *testing.T, c *http.Cookie, field string, raw []byte) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile(field, "photo.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/post-media", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Origin", webOrigin)
	if c != nil {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	hf.h.ServeHTTP(rec, req)
	return rec
}

func errCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var out struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %s: %v", rec.Body.String(), err)
	}
	return out.Error.Code
}

func TestHandlerPhotoFlow(t *testing.T) {
	t.Parallel()
	hf := newHandlerFixture(t)
	minh := hf.cookie(t, author)

	rec := hf.upload(t, minh, "file", imagingtest.JPEG(t, 1600, 1200))
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload = %d %s", rec.Code, rec.Body.String())
	}
	var photo struct {
		ID   string `json:"id"`
		Feed struct {
			URL    string `json:"url"`
			Width  int    `json:"width"`
			Height int    `json:"height"`
		} `json:"feed"`
		Full struct {
			URL   string `json:"url"`
			Width int    `json:"width"`
		} `json:"full"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &photo); err != nil {
		t.Fatal(err)
	}
	feedRe := regexp.MustCompile(`^` + regexp.QuoteMeta(testMediaBase) + `/post/[0-9a-f]{32}/feed\.jpg$`)
	if photo.ID == "" || !feedRe.MatchString(photo.Feed.URL) || photo.Feed.Width != 1080 || photo.Feed.Height != 810 || photo.Full.Width != 1600 {
		t.Fatalf("photo = %+v", photo)
	}

	rec = hf.do(t, http.MethodPost, "/v1/posts", `{"body":"","privacy":"public","mediaIds":["`+photo.ID+`"]}`, minh)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d %s", rec.Code, rec.Body.String())
	}
	created := decodePost(t, rec)
	photos, _ := created["photos"].([]any)
	if len(photos) != 1 || photos[0].(map[string]any)["id"] != photo.ID {
		t.Fatalf("photos = %v", created["photos"])
	}

	// Text posts always carry an empty list, never null.
	rec = hf.do(t, http.MethodPost, "/v1/posts", `{"body":"hi"}`, minh)
	if !strings.Contains(rec.Body.String(), `"photos":[]`) {
		t.Errorf("text post body = %s", rec.Body.String())
	}

	// The photo is used now.
	rec = hf.do(t, http.MethodPost, "/v1/posts", `{"body":"again","mediaIds":["`+photo.ID+`"]}`, minh)
	if rec.Code != http.StatusBadRequest || errCode(t, rec) != "invalid_media" {
		t.Errorf("reuse = %d %s", rec.Code, rec.Body.String())
	}
	rec = hf.do(t, http.MethodDelete, "/v1/post-media/"+photo.ID, "", minh)
	if rec.Code != http.StatusNotFound {
		t.Errorf("remove attached = %d", rec.Code)
	}
}

func TestHandlerPhotoErrors(t *testing.T) {
	t.Parallel()
	hf := newHandlerFixture(t)
	minh := hf.cookie(t, author)
	lan := hf.cookie(t, friendID)

	tests := []struct {
		name   string
		rec    func() *httptest.ResponseRecorder
		status int
		code   string
	}{
		{"upload signed out", func() *httptest.ResponseRecorder {
			return hf.upload(t, nil, "file", imagingtest.JPEG(t, 4, 4))
		}, http.StatusUnauthorized, "unauthenticated"},
		{"upload wrong field", func() *httptest.ResponseRecorder {
			return hf.upload(t, minh, "photo", imagingtest.JPEG(t, 4, 4))
		}, http.StatusBadRequest, "validation_error"},
		{"upload not an image", func() *httptest.ResponseRecorder {
			return hf.upload(t, minh, "file", []byte("<svg></svg>"))
		}, http.StatusBadRequest, "invalid_image"},
		{"upload too large", func() *httptest.ResponseRecorder {
			return hf.upload(t, minh, "file", make([]byte, MaxPhotoBytes+1))
		}, http.StatusRequestEntityTooLarge, "payload_too_large"},
		{"bad media id", func() *httptest.ResponseRecorder {
			return hf.do(t, http.MethodPost, "/v1/posts", `{"body":"x","mediaIds":["abc"]}`, minh)
		}, http.StatusBadRequest, "validation_error"},
		{"11 media ids", func() *httptest.ResponseRecorder {
			return hf.do(t, http.MethodPost, "/v1/posts", `{"body":"x","mediaIds":["1","2","3","4","5","6","7","8","9","10","11"]}`, minh)
		}, http.StatusBadRequest, "validation_error"},
		{"unknown media", func() *httptest.ResponseRecorder {
			return hf.do(t, http.MethodPost, "/v1/posts", `{"body":"x","mediaIds":["424242"]}`, minh)
		}, http.StatusBadRequest, "invalid_media"},
		{"remove unknown", func() *httptest.ResponseRecorder {
			return hf.do(t, http.MethodDelete, "/v1/post-media/424242", "", minh)
		}, http.StatusNotFound, "not_found"},
	}
	for _, tc := range tests {
		rec := tc.rec()
		if rec.Code != tc.status || errCode(t, rec) != tc.code {
			t.Errorf("%s = %d %s, want %d %s", tc.name, rec.Code, rec.Body.String(), tc.status, tc.code)
		}
	}

	// Removing someone else's draft looks like a missing one.
	rec := hf.upload(t, minh, "file", imagingtest.JPEG(t, 4, 4))
	var photo struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &photo); err != nil {
		t.Fatal(err)
	}
	if rec := hf.do(t, http.MethodDelete, "/v1/post-media/"+photo.ID, "", lan); rec.Code != http.StatusNotFound {
		t.Errorf("remove other's = %d", rec.Code)
	}
	req := httptest.NewRequest(http.MethodDelete, "/v1/post-media/"+photo.ID, nil)
	req.Header.Set("Origin", "https://evil.example")
	req.AddCookie(minh)
	other := httptest.NewRecorder()
	hf.h.ServeHTTP(other, req)
	if other.Code != http.StatusForbidden {
		t.Errorf("cross-origin remove = %d", other.Code)
	}
	if rec := hf.do(t, http.MethodDelete, "/v1/post-media/"+photo.ID, "", minh); rec.Code != http.StatusNoContent {
		t.Errorf("remove own = %d %s", rec.Code, rec.Body.String())
	}

	// 20 waiting photos: the next upload is refused.
	for i := range MaxUnattached {
		hf.repo.media[int64(700+i)] = Media{ID: int64(700 + i), AuthorID: author, CreatedAt: svcNow}
	}
	if rec := hf.upload(t, minh, "file", imagingtest.JPEG(t, 4, 4)); rec.Code != http.StatusConflict || errCode(t, rec) != "media_limit" {
		t.Errorf("21st upload = %d %s", rec.Code, rec.Body.String())
	}
}
