package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	httpx "github.com/anhtuta/friendfold/backend/internal/platform/http"
)

const testOrigin = "http://localhost:3000"

func testHandler(t *testing.T) (http.Handler, *recordingMail) {
	t.Helper()
	svc, _, rec := testService(t)
	h := NewHandler(svc, false, testOrigin)
	r := chi.NewRouter()
	r.Use(httpx.RequestID)
	h.Mount(r)
	return r, rec
}

func doJSON(t *testing.T, h http.Handler, method, path, body string, cookies []*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", testOrigin)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func sessionCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == httpx.SessionCookieName {
			return c
		}
	}
	t.Fatal("missing session cookie")
	return nil
}

func TestRegisterLoginMeLogoutRoundTrip(t *testing.T) {
	t.Parallel()
	h, _ := testHandler(t)
	registerBody := `{
		"email":"minh@example.com",
		"password":"correct-horse-battery",
		"displayName":"Minh",
		"dateOfBirth":"1998-04-12",
		"termsAccepted":true
	}`
	reg := doJSON(t, h, http.MethodPost, "/v1/auth/register", registerBody, nil)
	if reg.Code != http.StatusCreated {
		t.Fatalf("register status = %d body=%s", reg.Code, reg.Body.String())
	}
	cookie := sessionCookie(t, reg)
	if !cookie.HttpOnly {
		t.Fatal("cookie not HttpOnly")
	}
	if strings.Contains(reg.Body.String(), "password") {
		t.Fatalf("response leaked password: %s", reg.Body.String())
	}
	var created userBody
	if err := json.Unmarshal(reg.Body.Bytes(), &created); err != nil {
		t.Fatalf("json: %v", err)
	}
	if created.Email != "minh@example.com" || created.EmailVerified || created.ID == "" {
		t.Fatalf("user = %+v", created)
	}

	me := doJSON(t, h, http.MethodGet, "/v1/auth/me", "", []*http.Cookie{cookie})
	if me.Code != http.StatusOK {
		t.Fatalf("me status = %d body=%s", me.Code, me.Body.String())
	}

	logout := doJSON(t, h, http.MethodPost, "/v1/auth/logout", "", []*http.Cookie{cookie})
	if logout.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d", logout.Code)
	}
	me2 := doJSON(t, h, http.MethodGet, "/v1/auth/me", "", []*http.Cookie{cookie})
	if me2.Code != http.StatusUnauthorized {
		t.Fatalf("me after logout = %d body=%s", me2.Code, me2.Body.String())
	}

	login := doJSON(t, h, http.MethodPost, "/v1/auth/login",
		`{"email":"minh@example.com","password":"correct-horse-battery"}`, nil)
	if login.Code != http.StatusOK {
		t.Fatalf("login status = %d body=%s", login.Code, login.Body.String())
	}
}

func TestLoginUnknownAndBadPasswordSame401(t *testing.T) {
	t.Parallel()
	h, _ := testHandler(t)
	doJSON(t, h, http.MethodPost, "/v1/auth/register", `{
		"email":"minh@example.com",
		"password":"correct-horse-battery",
		"displayName":"Minh",
		"dateOfBirth":"1998-04-12",
		"termsAccepted":true
	}`, nil)

	unknown := doJSON(t, h, http.MethodPost, "/v1/auth/login",
		`{"email":"nobody@example.com","password":"correct-horse-battery"}`, nil)
	bad := doJSON(t, h, http.MethodPost, "/v1/auth/login",
		`{"email":"minh@example.com","password":"definitely-wrong-1"}`, nil)
	if unknown.Code != http.StatusUnauthorized || bad.Code != http.StatusUnauthorized {
		t.Fatalf("status unknown=%d bad=%d", unknown.Code, bad.Code)
	}
	if unknown.Body.String() != bad.Body.String() {
		t.Fatalf("bodies differ:\n%s\n%s", unknown.Body.String(), bad.Body.String())
	}
	if !strings.Contains(unknown.Body.String(), `"invalid_credentials"`) {
		t.Fatalf("body = %s", unknown.Body.String())
	}
}

func TestRegisterValidation(t *testing.T) {
	t.Parallel()
	h, _ := testHandler(t)
	under := doJSON(t, h, http.MethodPost, "/v1/auth/register", `{
		"email":"kid@example.com",
		"password":"correct-horse-battery",
		"displayName":"Kid",
		"dateOfBirth":"2015-01-01",
		"termsAccepted":true
	}`, nil)
	if under.Code != http.StatusBadRequest || !strings.Contains(under.Body.String(), "underage") {
		t.Fatalf("underage: %d %s", under.Code, under.Body.String())
	}

	terms := doJSON(t, h, http.MethodPost, "/v1/auth/register", `{
		"email":"minh@example.com",
		"password":"correct-horse-battery",
		"displayName":"Minh",
		"dateOfBirth":"1998-04-12",
		"termsAccepted":false
	}`, nil)
	if terms.Code != http.StatusBadRequest || !strings.Contains(terms.Body.String(), "terms_required") {
		t.Fatalf("terms: %d %s", terms.Code, terms.Body.String())
	}

	unknown := doJSON(t, h, http.MethodPost, "/v1/auth/register", `{
		"email":"minh@example.com",
		"password":"correct-horse-battery",
		"displayName":"Minh",
		"dateOfBirth":"1998-04-12",
		"termsAccepted":true,
		"extra":true
	}`, nil)
	if unknown.Code != http.StatusBadRequest || !strings.Contains(unknown.Body.String(), "validation_error") {
		t.Fatalf("unknown field: %d %s", unknown.Code, unknown.Body.String())
	}
}

func TestRegisterDuplicateEmail(t *testing.T) {
	t.Parallel()
	h, _ := testHandler(t)
	body := `{
		"email":"minh@example.com",
		"password":"correct-horse-battery",
		"displayName":"Minh",
		"dateOfBirth":"1998-04-12",
		"termsAccepted":true
	}`
	if rec := doJSON(t, h, http.MethodPost, "/v1/auth/register", body, nil); rec.Code != http.StatusCreated {
		t.Fatalf("first register: %d %s", rec.Code, rec.Body.String())
	}
	dup := doJSON(t, h, http.MethodPost, "/v1/auth/register", body, nil)
	if dup.Code != http.StatusConflict || !strings.Contains(dup.Body.String(), "email_taken") {
		t.Fatalf("dup: %d %s", dup.Code, dup.Body.String())
	}
}

func TestOriginRejectedOnRegister(t *testing.T) {
	t.Parallel()
	h, _ := testHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/register", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "origin_mismatch") {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestMeUnauthorizedWithoutCookie(t *testing.T) {
	t.Parallel()
	h, _ := testHandler(t)
	rec := doJSON(t, h, http.MethodGet, "/v1/auth/me", "", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestCookieNotSecureWhenConfiguredOff(t *testing.T) {
	t.Parallel()
	h, _ := testHandler(t)
	reg := doJSON(t, h, http.MethodPost, "/v1/auth/register", `{
		"email":"minh@example.com",
		"password":"correct-horse-battery",
		"displayName":"Minh",
		"dateOfBirth":"1998-04-12",
		"termsAccepted":true
	}`, nil)
	c := sessionCookie(t, reg)
	if c.Secure {
		t.Fatal("Secure should be off when cookieSecure=false")
	}
}

func TestVerifyEmailRoundTripAndSecondUse(t *testing.T) {
	t.Parallel()
	h, mailer := testHandler(t)
	reg := doJSON(t, h, http.MethodPost, "/v1/auth/register", `{
		"email":"minh@example.com",
		"password":"correct-horse-battery",
		"displayName":"Minh",
		"dateOfBirth":"1998-04-12",
		"termsAccepted":true
	}`, nil)
	if reg.Code != http.StatusCreated {
		t.Fatalf("register: %d %s", reg.Code, reg.Body.String())
	}
	cookie := sessionCookie(t, reg)
	raw := tokenFromMail(t, mailer.last())
	body := `{"token":"` + raw + `"}`
	first := doJSON(t, h, http.MethodPost, "/v1/auth/verify-email", body, nil)
	if first.Code != http.StatusNoContent {
		t.Fatalf("verify: %d %s", first.Code, first.Body.String())
	}
	me := doJSON(t, h, http.MethodGet, "/v1/auth/me", "", []*http.Cookie{cookie})
	var u userBody
	if err := json.Unmarshal(me.Body.Bytes(), &u); err != nil {
		t.Fatalf("json: %v", err)
	}
	if !u.EmailVerified {
		t.Fatalf("me = %+v", u)
	}
	second := doJSON(t, h, http.MethodPost, "/v1/auth/verify-email", body, nil)
	if second.Code != http.StatusBadRequest || !strings.Contains(second.Body.String(), "invalid_token") {
		t.Fatalf("second: %d %s", second.Code, second.Body.String())
	}
}

func TestResendVerificationInvalidatesPrevious(t *testing.T) {
	t.Parallel()
	h, mailer := testHandler(t)
	reg := doJSON(t, h, http.MethodPost, "/v1/auth/register", `{
		"email":"minh@example.com",
		"password":"correct-horse-battery",
		"displayName":"Minh",
		"dateOfBirth":"1998-04-12",
		"termsAccepted":true
	}`, nil)
	cookie := sessionCookie(t, reg)
	first := tokenFromMail(t, mailer.last())
	resend := doJSON(t, h, http.MethodPost, "/v1/auth/resend-verification", "", []*http.Cookie{cookie})
	if resend.Code != http.StatusNoContent {
		t.Fatalf("resend: %d %s", resend.Code, resend.Body.String())
	}
	old := doJSON(t, h, http.MethodPost, "/v1/auth/verify-email", `{"token":"`+first+`"}`, nil)
	if old.Code != http.StatusBadRequest || !strings.Contains(old.Body.String(), "invalid_token") {
		t.Fatalf("old token: %d %s", old.Code, old.Body.String())
	}
	fresh := tokenFromMail(t, mailer.last())
	ok := doJSON(t, h, http.MethodPost, "/v1/auth/verify-email", `{"token":"`+fresh+`"}`, nil)
	if ok.Code != http.StatusNoContent {
		t.Fatalf("new token: %d %s", ok.Code, ok.Body.String())
	}
}

func TestResendRequiresSession(t *testing.T) {
	t.Parallel()
	h, _ := testHandler(t)
	rec := doJSON(t, h, http.MethodPost, "/v1/auth/resend-verification", "", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestVerifyEmailOriginRejected(t *testing.T) {
	t.Parallel()
	h, _ := testHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/verify-email", strings.NewReader(`{"token":"x"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "origin_mismatch") {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestResendOriginRejected(t *testing.T) {
	t.Parallel()
	h, _ := testHandler(t)
	reg := doJSON(t, h, http.MethodPost, "/v1/auth/register", `{
		"email":"minh@example.com",
		"password":"correct-horse-battery",
		"displayName":"Minh",
		"dateOfBirth":"1998-04-12",
		"termsAccepted":true
	}`, nil)
	cookie := sessionCookie(t, reg)
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/resend-verification", nil)
	req.Header.Set("Origin", "https://evil.example")
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "origin_mismatch") {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestForgotResetChangeRoundTrip(t *testing.T) {
	t.Parallel()
	h, mailer := testHandler(t)
	reg := doJSON(t, h, http.MethodPost, "/v1/auth/register", `{
		"email":"minh@example.com",
		"password":"correct-horse-battery",
		"displayName":"Minh",
		"dateOfBirth":"1998-04-12",
		"termsAccepted":true
	}`, nil)
	cookie := sessionCookie(t, reg)
	verifyToken := tokenFromMail(t, mailer.last())
	unknown := doJSON(t, h, http.MethodPost, "/v1/auth/password/forgot", `{"email":"nobody@example.com"}`, nil)
	if unknown.Code != http.StatusAccepted || unknown.Body.Len() != 0 {
		t.Fatalf("unknown forgot: %d %q", unknown.Code, unknown.Body.String())
	}
	unverified := doJSON(t, h, http.MethodPost, "/v1/auth/password/forgot", `{"email":"minh@example.com"}`, nil)
	if unverified.Code != http.StatusAccepted || unverified.Body.Len() != 0 {
		t.Fatalf("unverified forgot: %d %s", unverified.Code, unverified.Body.String())
	}
	verify := doJSON(t, h, http.MethodPost, "/v1/auth/verify-email", `{"token":"`+verifyToken+`"}`, nil)
	if verify.Code != http.StatusNoContent {
		t.Fatalf("verify: %d %s", verify.Code, verify.Body.String())
	}
	n := mailer.len()
	forgot := doJSON(t, h, http.MethodPost, "/v1/auth/password/forgot", `{"email":"minh@example.com"}`, nil)
	if forgot.Code != http.StatusAccepted {
		t.Fatalf("forgot: %d %s", forgot.Code, forgot.Body.String())
	}
	if mailer.len() != n+1 {
		t.Fatalf("reset mail count = %d", mailer.len())
	}
	raw := tokenFromMail(t, mailer.last())
	reset := doJSON(t, h, http.MethodPost, "/v1/auth/password/reset", `{"token":"`+raw+`","newPassword":"new-horse-battery-1"}`, nil)
	if reset.Code != http.StatusNoContent {
		t.Fatalf("reset: %d %s", reset.Code, reset.Body.String())
	}
	if len(reset.Result().Cookies()) != 0 {
		t.Fatal("reset must not set a session cookie")
	}
	me := doJSON(t, h, http.MethodGet, "/v1/auth/me", "", []*http.Cookie{cookie})
	if me.Code != http.StatusUnauthorized {
		t.Fatalf("me after reset: %d %s", me.Code, me.Body.String())
	}
	login := doJSON(t, h, http.MethodPost, "/v1/auth/login", `{"email":"minh@example.com","password":"new-horse-battery-1"}`, nil)
	if login.Code != http.StatusOK {
		t.Fatalf("login: %d %s", login.Code, login.Body.String())
	}
	fresh := sessionCookie(t, login)
	change := doJSON(t, h, http.MethodPost, "/v1/auth/password/change", `{"currentPassword":"new-horse-battery-1","newPassword":"third-horse-battery"}`, []*http.Cookie{fresh})
	if change.Code != http.StatusNoContent {
		t.Fatalf("change: %d %s", change.Code, change.Body.String())
	}
	newer := sessionCookie(t, change)
	still := doJSON(t, h, http.MethodGet, "/v1/auth/me", "", []*http.Cookie{fresh})
	if still.Code != http.StatusUnauthorized {
		t.Fatalf("old cookie after change: %d", still.Code)
	}
	ok := doJSON(t, h, http.MethodGet, "/v1/auth/me", "", []*http.Cookie{newer})
	if ok.Code != http.StatusOK {
		t.Fatalf("new cookie: %d %s", ok.Code, ok.Body.String())
	}
}

func TestResetWrongPurposeAndEmptyToken(t *testing.T) {
	t.Parallel()
	h, mailer := testHandler(t)
	doJSON(t, h, http.MethodPost, "/v1/auth/register", `{
		"email":"minh@example.com",
		"password":"correct-horse-battery",
		"displayName":"Minh",
		"dateOfBirth":"1998-04-12",
		"termsAccepted":true
	}`, nil)
	verifyTok := tokenFromMail(t, mailer.last())
	bad := doJSON(t, h, http.MethodPost, "/v1/auth/password/reset", `{"token":"`+verifyTok+`","newPassword":"new-horse-battery-1"}`, nil)
	if bad.Code != http.StatusBadRequest || !strings.Contains(bad.Body.String(), "invalid_token") || !strings.Contains(bad.Body.String(), "reset link") {
		t.Fatalf("wrong purpose: %d %s", bad.Code, bad.Body.String())
	}
	empty := doJSON(t, h, http.MethodPost, "/v1/auth/password/reset", `{"token":"","newPassword":"new-horse-battery-1"}`, nil)
	if empty.Code != http.StatusBadRequest || !strings.Contains(empty.Body.String(), "validation_error") {
		t.Fatalf("empty: %d %s", empty.Code, empty.Body.String())
	}
}

func TestForgotResetChangeOriginRejected(t *testing.T) {
	t.Parallel()
	h, _ := testHandler(t)
	for _, path := range []string{"/v1/auth/password/forgot", "/v1/auth/password/reset", "/v1/auth/password/change"} {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "https://evil.example")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "origin_mismatch") {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestChangeRequiresSession(t *testing.T) {
	t.Parallel()
	h, _ := testHandler(t)
	rec := doJSON(t, h, http.MethodPost, "/v1/auth/password/change", `{"currentPassword":"x","newPassword":"new-horse-battery-1"}`, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestHandlerVerifyEmailEmptyToken(t *testing.T) {
	t.Parallel()
	h, _ := testHandler(t)
	rec := doJSON(t, h, http.MethodPost, "/v1/auth/verify-email", `{"token":""}`, nil)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "validation_error") {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}
