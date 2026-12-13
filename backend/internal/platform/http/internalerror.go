package httpx

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/go-chi/chi/v5/middleware"
)

// WriteInternalError logs err with the request's request_id and user_id, then
// writes the generic 500 envelope. The cause never reaches the client. It logs
// through the AccessLog logger, or slog.Default when AccessLog is not in the chain.
func WriteInternalError(w http.ResponseWriter, r *http.Request, err error) {
	level := slog.LevelError
	// The client hung up, so queries on its context failed. Not a server fault.
	if errors.Is(err, context.Canceled) && r.Context().Err() != nil {
		level = slog.LevelInfo
	}
	logRequestError(r, level, "internal error", slog.String("error", err.Error()))
	writeInternalBody(w)
}

// Recover turns a handler panic into a logged error and the generic 500
// envelope. Mount it inside AccessLog so the request still gets its access line.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			// net/http's own signal to abort the response; not ours to handle.
			if err, ok := v.(error); ok && errors.Is(err, http.ErrAbortHandler) {
				panic(v)
			}
			logRequestError(r, slog.LevelError, "panic",
				slog.String("error", fmt.Sprint(v)),
				slog.String("stack", string(debug.Stack())),
			)
			if ww.Status() == 0 {
				writeInternalBody(ww)
			}
		}()
		next.ServeHTTP(ww, r)
	})
}

func writeInternalBody(w http.ResponseWriter) {
	WriteError(w, http.StatusInternalServerError, "internal_error", "Internal error")
}

func logRequestError(r *http.Request, level slog.Level, msg string, attrs ...slog.Attr) {
	ctx := r.Context()
	logger := slog.Default()
	attrs = append(attrs,
		slog.String("request_id", RequestIDFrom(ctx)),
		slog.String("method", r.Method),
		slog.String("route", logRoute(r.URL.Path)),
	)
	if rl, ok := ctx.Value(requestLogKey{}).(*requestLog); ok && rl != nil {
		logger = rl.logger
		if rl.userID != 0 {
			attrs = append(attrs, slog.Int64("user_id", rl.userID))
		}
	}
	logger.LogAttrs(ctx, level, msg, attrs...)
}
