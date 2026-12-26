package reaction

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

// Handler serves /v1/posts/{id}/like.
type Handler struct {
	svc       *Service
	sessions  *session.Store
	webOrigin string
}

// NewHandler returns a reaction HTTP handler.
func NewHandler(svc *Service, sessions *session.Store, webOrigin string) *Handler {
	return &Handler{svc: svc, sessions: sessions, webOrigin: webOrigin}
}

// Mount registers the like routes on r. They sit next to the post module's
// /v1/posts routes.
func (h *Handler) Mount(r chi.Router) {
	r = r.With(httpx.RequireOrigin(h.webOrigin), httpx.RequireSession(h.sessions))
	r.Put("/v1/posts/{id}/like", h.set(h.svc.Like))
	r.Delete("/v1/posts/{id}/like", h.set(h.svc.Unlike))
}

type likesJSON struct {
	LikeCount int  `json:"likeCount"`
	LikedByMe bool `json:"likedByMe"`
}

func (h *Handler) set(change func(ctx context.Context, userID, postID int64) (post.Likes, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := post.ParseID(chi.URLParam(r, "id"))
		if err != nil {
			writeErr(w, r, err)
			return
		}
		likes, err := change(r.Context(), httpx.SessionUserID(r), id)
		if err != nil {
			writeErr(w, r, err)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, likesJSON{LikeCount: likes.Count, LikedByMe: likes.ByMe})
	}
}

func writeErr(w http.ResponseWriter, r *http.Request, err error) {
	var rl RateLimitError
	switch {
	case errors.As(err, &rl):
		if rl.RetryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(int(rl.RetryAfter.Seconds())))
		}
		httpx.WriteError(w, http.StatusTooManyRequests, "rate_limited", "Too many attempts. Try again later")
	case errors.Is(err, post.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "Resource not found")
	case errors.Is(err, ErrUnauthenticated):
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Authentication required")
	case errors.Is(err, ErrUsernameRequired):
		httpx.WriteError(w, http.StatusConflict, "username_required", "Choose a username first")
	default:
		httpx.WriteInternalError(w, r, err)
	}
}
