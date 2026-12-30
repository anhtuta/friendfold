package notification

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	httpx "github.com/anhtuta/friendfold/backend/internal/platform/http"
	"github.com/anhtuta/friendfold/backend/internal/platform/session"
	"github.com/anhtuta/friendfold/backend/internal/post"
)

// Handler serves /v1/notifications. The user always comes from the session.
type Handler struct {
	svc       *Service
	sessions  *session.Store
	webOrigin string

	heartbeatEvery, sessionCheckEvery time.Duration
}

// NewHandler returns a notification HTTP handler.
func NewHandler(svc *Service, sessions *session.Store, webOrigin string) *Handler {
	return &Handler{
		svc: svc, sessions: sessions, webOrigin: webOrigin,
		heartbeatEvery: heartbeatEvery, sessionCheckEvery: sessionCheckEvery,
	}
}

// Mount registers the notification routes on r.
func (h *Handler) Mount(r chi.Router) {
	r = r.With(httpx.RequireOrigin(h.webOrigin), httpx.RequireSession(h.sessions))
	r.Get("/v1/notifications", h.list)
	r.Get("/v1/notifications/unread-count", h.unreadCount)
	r.Get("/v1/notifications/stream", h.stream)
	r.Post("/v1/notifications/{id}/read", h.markRead)
	r.Post("/v1/notifications/read-all", h.markAllRead)
}

type personJSON struct {
	ID          string  `json:"id"`
	Username    string  `json:"username"`
	DisplayName string  `json:"displayName"`
	AvatarURL   *string `json:"avatarUrl"`
}

type notificationJSON struct {
	ID         string      `json:"id"`
	Type       string      `json:"type"`
	Actor      *personJSON `json:"actor"`
	ActorCount int         `json:"actorCount"`
	PostID     *string     `json:"postId"`
	CommentID  *string     `json:"commentId"`
	ReadAt     *string     `json:"readAt"`
	UpdatedAt  string      `json:"updatedAt"`
}

type pageJSON struct {
	Items      []notificationJSON `json:"items"`
	NextCursor *string            `json:"nextCursor"`
}

type unreadJSON struct {
	UnreadCount int `json:"unreadCount"`
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	limit, err := post.ParseLimit(r.URL.Query().Get("limit"))
	if err != nil {
		writeErr(w, r, err)
		return
	}
	page, err := h.svc.List(r.Context(), httpx.SessionUserID(r), r.URL.Query().Get("cursor"), limit)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	items := make([]notificationJSON, 0, len(page.Items))
	for _, n := range page.Items {
		items = append(items, newNotificationJSON(n))
	}
	httpx.WriteJSON(w, http.StatusOK, pageJSON{Items: items, NextCursor: strPtr(page.NextCursor)})
}

func (h *Handler) unreadCount(w http.ResponseWriter, r *http.Request) {
	n, err := h.svc.UnreadCount(r.Context(), httpx.SessionUserID(r))
	writeUnread(w, r, n, err)
}

func (h *Handler) markRead(w http.ResponseWriter, r *http.Request) {
	id, err := post.ParseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, r, post.ValidationError{Msg: "id is invalid"})
		return
	}
	n, err := h.svc.MarkRead(r.Context(), httpx.SessionUserID(r), id)
	writeUnread(w, r, n, err)
}

func (h *Handler) markAllRead(w http.ResponseWriter, r *http.Request) {
	n, err := h.svc.MarkAllRead(r.Context(), httpx.SessionUserID(r))
	writeUnread(w, r, n, err)
}

func writeUnread(w http.ResponseWriter, r *http.Request, n int, err error) {
	if err != nil {
		writeErr(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, unreadJSON{UnreadCount: n})
}

func newNotificationJSON(n Notification) notificationJSON {
	out := notificationJSON{
		ID:         strconv.FormatInt(n.ID, 10),
		Type:       n.Type,
		ActorCount: n.ActorCount,
		PostID:     idPtr(n.PostID),
		CommentID:  idPtr(n.CommentID),
		UpdatedAt:  n.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if n.Actor != nil {
		out.Actor = &personJSON{
			ID:          strconv.FormatInt(n.Actor.ID, 10),
			Username:    n.Actor.Username,
			DisplayName: n.Actor.DisplayName,
			AvatarURL:   strPtr(n.Actor.AvatarURL),
		}
	}
	if !n.ReadAt.IsZero() {
		out.ReadAt = strPtr(n.ReadAt.UTC().Format(time.RFC3339))
	}
	return out
}

func idPtr(id int64) *string {
	if id == 0 {
		return nil
	}
	return strPtr(strconv.FormatInt(id, 10))
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func writeErr(w http.ResponseWriter, r *http.Request, err error) {
	var ve post.ValidationError
	var rl RateLimitError
	switch {
	case errors.As(err, &ve):
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", ve.Msg)
	case errors.As(err, &rl):
		if rl.RetryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(int(rl.RetryAfter.Seconds())))
		}
		httpx.WriteError(w, http.StatusTooManyRequests, "rate_limited", "Too many attempts. Try again later")
	case errors.Is(err, post.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "Resource not found")
	default:
		httpx.WriteInternalError(w, r, err)
	}
}
