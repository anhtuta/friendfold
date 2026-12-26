package feed

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	httpx "github.com/anhtuta/friendfold/backend/internal/platform/http"
	"github.com/anhtuta/friendfold/backend/internal/platform/session"
	"github.com/anhtuta/friendfold/backend/internal/post"
)

type ctxKey struct{}

// Handler serves /v1/feed.
type Handler struct {
	svc       *Service
	sessions  *session.Store
	mediaBase string
}

// NewHandler returns a feed HTTP handler. mediaBase is the public address of
// stored photos.
func NewHandler(svc *Service, sessions *session.Store, mediaBase string) *Handler {
	return &Handler{svc: svc, sessions: sessions, mediaBase: mediaBase}
}

// Mount registers the feed route on r.
func (h *Handler) Mount(r chi.Router) {
	r.With(h.requireSession).Get("/v1/feed", h.list)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	limit, err := post.ParseLimit(r.URL.Query().Get("limit"))
	if err != nil {
		writeErr(w, r, err)
		return
	}
	viewerID, _ := r.Context().Value(ctxKey{}).(int64)
	page, err := h.svc.List(r.Context(), viewerID, r.URL.Query().Get("cursor"), limit)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, post.NewPageJSON(page, h.mediaBase))
}

// requireSession answers 401 only when there is no valid session. A session
// store failure is a 500, so an outage is not mistaken for being signed out.
func (h *Handler) requireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(httpx.SessionCookieName)
		if err != nil || c.Value == "" {
			writeUnauthenticated(w)
			return
		}
		rec, err := h.sessions.GetAndTouch(r.Context(), c.Value)
		if errors.Is(err, session.ErrNotFound) {
			writeUnauthenticated(w)
			return
		}
		if err != nil {
			httpx.WriteInternalError(w, r, err)
			return
		}
		httpx.SetLogUserID(r.Context(), rec.UserID)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, rec.UserID)))
	})
}

func writeUnauthenticated(w http.ResponseWriter) {
	httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Authentication required")
}

func writeErr(w http.ResponseWriter, r *http.Request, err error) {
	var ve post.ValidationError
	if errors.As(err, &ve) {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", ve.Msg)
		return
	}
	var rl RateLimitError
	if errors.As(err, &rl) {
		if rl.RetryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(int(rl.RetryAfter.Seconds())))
		}
		httpx.WriteError(w, http.StatusTooManyRequests, "rate_limited", "Too many attempts. Try again later")
		return
	}
	httpx.WriteInternalError(w, r, err)
}
