package friend

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	httpx "github.com/anhtuta/friendfold/backend/internal/platform/http"
	"github.com/anhtuta/friendfold/backend/internal/platform/session"
)

func testFriendHandler(t *testing.T) (http.Handler, *session.Store, *memPeople) {
	t.Helper()
	svc, _, people, rdb := testFriendService(t)
	sess := session.NewStore(rdb)
	h := NewHandler(svc, sess, "http://localhost:3000")
	r := chi.NewRouter()
	r.Use(httpx.RequestID)
	h.Mount(r)
	return r, sess, people
}

func doFriendJSON(t *testing.T, h http.Handler, method, path, body string, cookies []*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Origin", "http://localhost:3000")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func sessionCookie(t *testing.T, sess *session.Store, userID int64) []*http.Cookie {
	t.Helper()
	sid, err := sess.Create(context.Background(), session.Record{UserID: userID, UserAgent: "t", IP: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	return []*http.Cookie{{Name: httpx.SessionCookieName, Value: sid}}
}

func TestHandlerSendRequiresSession(t *testing.T) {
	t.Parallel()
	h, _, _ := testFriendHandler(t)
	rec := doFriendJSON(t, h, http.MethodPost, "/v1/friend-requests", `{"username":"lan"}`, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestHandlerSendOrigin(t *testing.T) {
	t.Parallel()
	h, sess, people := testFriendHandler(t)
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	people.put(Person{ID: 2, Username: "lan", DisplayName: "Lan"})
	cookies := sessionCookie(t, sess, 1)
	req := httptest.NewRequest(http.MethodPost, "/v1/friend-requests", strings.NewReader(`{"username":"lan"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://evil.example")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestHandlerSendAcceptRoundTrip(t *testing.T) {
	t.Parallel()
	h, sess, people := testFriendHandler(t)
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	people.put(Person{ID: 2, Username: "lan", DisplayName: "Lan"})
	minh := sessionCookie(t, sess, 1)
	lan := sessionCookie(t, sess, 2)

	rec := doFriendJSON(t, h, http.MethodPost, "/v1/friend-requests", `{"username":"lan"}`, minh)
	if rec.Code != http.StatusCreated {
		t.Fatalf("send status = %d body=%s", rec.Code, rec.Body.String())
	}
	var created struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		From   struct {
			Username string `json:"username"`
		} `json:"from"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Status != StatusPending || created.From.Username != "minh" {
		t.Fatalf("%+v", created)
	}
	if strings.Contains(rec.Body.String(), "email") {
		t.Fatalf("leaked email: %s", rec.Body.String())
	}

	again := doFriendJSON(t, h, http.MethodPost, "/v1/friend-requests", `{"username":"lan"}`, minh)
	if again.Code != http.StatusOK {
		t.Fatalf("idempotent status = %d body=%s", again.Code, again.Body.String())
	}

	acc := doFriendJSON(t, h, http.MethodPost, "/v1/friend-requests/"+created.ID+"/accept", "", lan)
	if acc.Code != http.StatusOK {
		t.Fatalf("accept status = %d body=%s", acc.Code, acc.Body.String())
	}
	if !strings.Contains(acc.Body.String(), `"status":"accepted"`) {
		t.Fatalf("body=%s", acc.Body.String())
	}

	wrong := doFriendJSON(t, h, http.MethodPost, "/v1/friend-requests/"+created.ID+"/decline", "", minh)
	if wrong.Code != http.StatusNotFound {
		t.Fatalf("sender decline status = %d body=%s", wrong.Code, wrong.Body.String())
	}
}

func TestHandlerSelfSend(t *testing.T) {
	t.Parallel()
	h, sess, people := testFriendHandler(t)
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	rec := doFriendJSON(t, h, http.MethodPost, "/v1/friend-requests", `{"username":"minh"}`, sessionCookie(t, sess, 1))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestHandlerFriendsAndRelationship(t *testing.T) {
	t.Parallel()
	h, sess, people := testFriendHandler(t)
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	people.put(Person{ID: 2, Username: "lan", DisplayName: "Lan"})
	minh := sessionCookie(t, sess, 1)
	lan := sessionCookie(t, sess, 2)

	anon := doFriendJSON(t, h, http.MethodGet, "/v1/friends", "", nil)
	if anon.Code != http.StatusUnauthorized {
		t.Fatalf("anon friends %d", anon.Code)
	}
	anonRel := doFriendJSON(t, h, http.MethodGet, "/v1/users/lan/relationship", "", nil)
	if anonRel.Code != http.StatusUnauthorized {
		t.Fatalf("anon rel %d", anonRel.Code)
	}

	rec := doFriendJSON(t, h, http.MethodPost, "/v1/friend-requests", `{"username":"lan"}`, minh)
	if rec.Code != http.StatusCreated {
		t.Fatalf("send %d %s", rec.Code, rec.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if acc := doFriendJSON(t, h, http.MethodPost, "/v1/friend-requests/"+created.ID+"/accept", "", lan); acc.Code != http.StatusOK {
		t.Fatalf("accept %d %s", acc.Code, acc.Body.String())
	}

	rel := doFriendJSON(t, h, http.MethodGet, "/v1/users/lan/relationship", "", minh)
	if rel.Code != http.StatusOK || !strings.Contains(rel.Body.String(), `"status":"friends"`) {
		t.Fatalf("rel %d %s", rel.Code, rel.Body.String())
	}
	list := doFriendJSON(t, h, http.MethodGet, "/v1/friends", "", minh)
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), `"username":"lan"`) {
		t.Fatalf("list %d %s", list.Code, list.Body.String())
	}
	other := doFriendJSON(t, h, http.MethodGet, "/v1/users/minh/friends", "", lan)
	if other.Code != http.StatusOK || !strings.Contains(other.Body.String(), `"username":"lan"`) {
		t.Fatalf("other list %d %s", other.Code, other.Body.String())
	}
	un := doFriendJSON(t, h, http.MethodDelete, "/v1/friends/2", "", minh)
	if un.Code != http.StatusNoContent {
		t.Fatalf("unfriend %d %s", un.Code, un.Body.String())
	}
	empty := doFriendJSON(t, h, http.MethodGet, "/v1/friends", "", minh)
	if empty.Code != http.StatusOK || !strings.Contains(empty.Body.String(), `"friendCount":0`) {
		t.Fatalf("empty %d %s", empty.Code, empty.Body.String())
	}
}

func TestHandlerBlocks(t *testing.T) {
	t.Parallel()
	h, sess, people := testFriendHandler(t)
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	people.put(Person{ID: 2, Username: "lan", DisplayName: "Lan"})
	minh := sessionCookie(t, sess, 1)

	anon := doFriendJSON(t, h, http.MethodGet, "/v1/blocks", "", nil)
	if anon.Code != http.StatusUnauthorized {
		t.Fatalf("anon blocks %d", anon.Code)
	}

	self := doFriendJSON(t, h, http.MethodPost, "/v1/blocks", `{"username":"minh"}`, minh)
	if self.Code != http.StatusBadRequest {
		t.Fatalf("self-block %d %s", self.Code, self.Body.String())
	}

	rec := doFriendJSON(t, h, http.MethodPost, "/v1/blocks", `{"username":"lan"}`, minh)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"username":"lan"`) {
		t.Fatalf("block %d %s", rec.Code, rec.Body.String())
	}
	again := doFriendJSON(t, h, http.MethodPost, "/v1/blocks", `{"username":"lan"}`, minh)
	if again.Code != http.StatusOK {
		t.Fatalf("idempotent %d %s", again.Code, again.Body.String())
	}

	list := doFriendJSON(t, h, http.MethodGet, "/v1/blocks", "", minh)
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), `"username":"lan"`) {
		t.Fatalf("list %d %s", list.Code, list.Body.String())
	}

	rel := doFriendJSON(t, h, http.MethodGet, "/v1/users/lan/relationship", "", minh)
	if rel.Code != http.StatusOK || !strings.Contains(rel.Body.String(), `"status":"blocked"`) {
		t.Fatalf("rel %d %s", rel.Code, rel.Body.String())
	}

	lan := sessionCookie(t, sess, 2)
	hidden := doFriendJSON(t, h, http.MethodGet, "/v1/users/minh/relationship", "", lan)
	if hidden.Code != http.StatusNotFound {
		t.Fatalf("hidden rel %d %s", hidden.Code, hidden.Body.String())
	}

	un := doFriendJSON(t, h, http.MethodDelete, "/v1/blocks/2", "", minh)
	if un.Code != http.StatusNoContent {
		t.Fatalf("unblock %d %s", un.Code, un.Body.String())
	}
	missing := doFriendJSON(t, h, http.MethodDelete, "/v1/blocks/2", "", minh)
	if missing.Code != http.StatusNotFound {
		t.Fatalf("second unblock %d %s", missing.Code, missing.Body.String())
	}
}

func TestHandlerBlockOrigin(t *testing.T) {
	t.Parallel()
	h, sess, people := testFriendHandler(t)
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	people.put(Person{ID: 2, Username: "lan", DisplayName: "Lan"})
	cookies := sessionCookie(t, sess, 1)
	req := httptest.NewRequest(http.MethodPost, "/v1/blocks", strings.NewReader(`{"username":"lan"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://evil.example")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestHandlerUnknownField(t *testing.T) {
	t.Parallel()
	h, sess, people := testFriendHandler(t)
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	rec := doFriendJSON(t, h, http.MethodPost, "/v1/friend-requests", `{"username":"lan","extra":true}`, sessionCookie(t, sess, 1))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestHandlerSessionStoreDownIsNot401(t *testing.T) {
	t.Parallel()
	svc, _, _, rdb := testFriendService(t)
	sess := session.NewStore(rdb)
	cookies := sessionCookie(t, sess, 1)
	r := chi.NewRouter()
	NewHandler(svc, sess, "http://localhost:3000").Mount(r)
	if err := rdb.Close(); err != nil {
		t.Fatal(err)
	}
	rec := doFriendJSON(t, r, http.MethodGet, "/v1/friends", "", cookies)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
}
