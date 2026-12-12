package profile

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	httpx "github.com/anhtuta/friendfold/backend/internal/platform/http"
)

func TestWriteErrLogsUnknownError(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	h := &Handler{}
	srv := httpx.AccessLog(slog.New(slog.NewJSONHandler(&logs, nil)))(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.writeErr(w, r, errors.New("store exploded"))
	}))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "store exploded") {
		t.Fatalf("cause leaked to client: %s", rec.Body.String())
	}
	if !strings.Contains(logs.String(), "store exploded") {
		t.Fatalf("cause not logged: %s", logs.String())
	}
}
