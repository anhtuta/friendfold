package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anhtuta/friendfold/backend/internal/platform/config"
)

// serveLogged runs handler behind the real router chain and returns the
// response with every JSON log line.
func serveLogged(t *testing.T, ctx context.Context, handler http.HandlerFunc) (*httptest.ResponseRecorder, []map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	r := NewRouter(config.Config{}, slog.New(slog.NewJSONHandler(&buf, nil)), ReadyDeps{})
	r.Get("/boom", handler)
	req := httptest.NewRequest(http.MethodGet, "/boom", nil).WithContext(ctx)
	req.Header.Set("X-Request-Id", "req-1")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	var lines []map[string]any
	for _, raw := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		var line map[string]any
		if err := json.Unmarshal([]byte(raw), &line); err != nil {
			t.Fatalf("log line %q: %v", raw, err)
		}
		lines = append(lines, line)
	}
	return rec, lines
}

func assertInternalBody(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	want := `{"error":{"code":"internal_error","message":"Internal error"}}`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Fatalf("body = %s", got)
	}
}

func TestWriteInternalErrorLogsCause(t *testing.T) {
	t.Parallel()
	rec, lines := serveLogged(t, context.Background(), func(w http.ResponseWriter, r *http.Request) {
		SetLogUserID(r.Context(), 42)
		WriteInternalError(w, r, errors.New("postgres is down"))
	})
	assertInternalBody(t, rec)
	if len(lines) != 2 {
		t.Fatalf("log lines = %v, want error + access", lines)
	}
	got := lines[0]
	if got["level"] != "ERROR" || got["error"] != "postgres is down" ||
		got["request_id"] != "req-1" || got["user_id"] != float64(42) {
		t.Fatalf("error line = %v", got)
	}
}

func TestWriteInternalErrorClientGoneIsNotAnError(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	_, lines := serveLogged(t, ctx, func(w http.ResponseWriter, r *http.Request) {
		cancel()
		WriteInternalError(w, r, fmt.Errorf("query: %w", context.Canceled))
	})
	if lines[0]["level"] != "INFO" {
		t.Fatalf("line = %v, want INFO", lines[0])
	}
}

func TestRecoverLogsPanicAndWritesEnvelope(t *testing.T) {
	t.Parallel()
	rec, lines := serveLogged(t, context.Background(), func(http.ResponseWriter, *http.Request) {
		panic("nil map")
	})
	assertInternalBody(t, rec)
	if len(lines) != 2 {
		t.Fatalf("log lines = %v, want panic + access", lines)
	}
	if lines[0]["msg"] != "panic" || lines[0]["error"] != "nil map" ||
		lines[0]["request_id"] != "req-1" || lines[0]["stack"] == "" {
		t.Fatalf("panic line = %v", lines[0])
	}
	if lines[1]["msg"] != "request" || lines[1]["status"] != float64(500) {
		t.Fatalf("access line = %v", lines[1])
	}
}

func TestRecoverKeepsStartedResponse(t *testing.T) {
	t.Parallel()
	rec, _ := serveLogged(t, context.Background(), func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("partial"))
		panic("late")
	})
	if rec.Code != http.StatusOK || rec.Body.String() != "partial" {
		t.Fatalf("status = %d body = %q", rec.Code, rec.Body.String())
	}
}
