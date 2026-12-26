package httpx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"github.com/anhtuta/friendfold/backend/internal/platform/session"
)

func TestSessionMiddleware(t *testing.T) {
	t.Parallel()
	const signedIn, expired, none = "signed in", "expired", "none"
	cases := []struct {
		name      string
		cookie    string
		redisDown bool
		required  int
		optional  int
		user      string
	}{
		{"valid session", signedIn, false, http.StatusOK, http.StatusOK, "7"},
		{"no cookie", none, false, http.StatusUnauthorized, http.StatusOK, "0"},
		{"expired session", expired, false, http.StatusUnauthorized, http.StatusOK, "0"},
		{"redis down", signedIn, true, http.StatusInternalServerError, http.StatusInternalServerError, ""},
		{"redis down, no cookie", none, true, http.StatusUnauthorized, http.StatusOK, "0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mr := miniredis.RunT(t)
			rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
			t.Cleanup(func() { _ = rdb.Close() })
			store := session.NewStore(rdb)
			sid, err := store.Create(context.Background(), session.Record{UserID: 7})
			if err != nil {
				t.Fatal(err)
			}
			if tc.redisDown {
				mr.Close()
			}
			whoami := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(strconv.FormatInt(SessionUserID(r), 10)))
			})
			check := func(name string, h http.Handler, want int) {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				switch tc.cookie {
				case signedIn:
					req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: sid})
				case expired:
					req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "gone"})
				}
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				if rec.Code != want {
					t.Errorf("%s status = %d, want %d", name, rec.Code, want)
				}
				if rec.Code == http.StatusOK && rec.Body.String() != tc.user {
					t.Errorf("%s user = %s, want %s", name, rec.Body.String(), tc.user)
				}
			}
			check("RequireSession", RequireSession(store)(whoami), tc.required)
			check("OptionalSession", OptionalSession(store)(whoami), tc.optional)
		})
	}
}
