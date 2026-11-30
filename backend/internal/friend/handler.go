package friend

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	httpx "github.com/anhtuta/friendfold/backend/internal/platform/http"
	"github.com/anhtuta/friendfold/backend/internal/platform/session"
)

type ctxKey struct{}

// Handler serves /v1/friend-requests*.
type Handler struct {
	svc       *Service
	sessions  *session.Store
	webOrigin string
}

// NewHandler returns a friend HTTP handler.
func NewHandler(svc *Service, sessions *session.Store, webOrigin string) *Handler {
	return &Handler{svc: svc, sessions: sessions, webOrigin: webOrigin}
}

// Mount registers friend-request routes on r.
func (h *Handler) Mount(r chi.Router) {
	r.Route("/v1/friend-requests", func(r chi.Router) {
		r.Use(httpx.RequireOrigin(h.webOrigin))
		r.Use(h.requireSession)
		r.Post("/", h.create)
		r.Get("/", h.listRequests)
		r.Post("/{id}/accept", h.accept)
		r.Post("/{id}/decline", h.decline)
		r.Post("/{id}/cancel", h.cancel)
	})
}

type createBody struct {
	Username string `json:"username"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var body createBody
	if err := httpx.DecodeJSON(w, r, &body); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "Request is invalid")
		return
	}
	out, err := h.svc.Send(r.Context(), sessionUserID(r), body.Username, httpx.ClientIP(r))
	if err != nil {
		h.writeErr(w, err)
		return
	}
	status := http.StatusOK
	if out.Created {
		status = http.StatusCreated
	}
	writeRequest(w, status, out.Request)
}

func (h *Handler) listRequests(w http.ResponseWriter, r *http.Request) {
	limit, err := parseLimit(r.URL.Query().Get("limit"))
	if err != nil {
		h.writeErr(w, err)
		return
	}
	page, err := h.svc.ListRequests(
		r.Context(),
		sessionUserID(r),
		r.URL.Query().Get("box"),
		r.URL.Query().Get("cursor"),
		limit,
	)
	if err != nil {
		h.writeErr(w, err)
		return
	}
	items := make([]requestJSON, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, requestJSONFrom(item))
	}
	httpx.WriteJSON(w, http.StatusOK, requestListJSON{
		Items:      items,
		NextCursor: strPtr(page.NextCursor),
	})
}

func (h *Handler) accept(w http.ResponseWriter, r *http.Request) {
	h.respond(w, r, h.svc.Accept)
}

func (h *Handler) decline(w http.ResponseWriter, r *http.Request) {
	h.respond(w, r, h.svc.Decline)
}

func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	h.respond(w, r, h.svc.Cancel)
}

func (h *Handler) respond(w http.ResponseWriter, r *http.Request, fn func(context.Context, int64, int64) (Request, error)) {
	id, err := parseSnowflake(chi.URLParam(r, "id"))
	if err != nil {
		h.writeErr(w, err)
		return
	}
	out, err := fn(r.Context(), sessionUserID(r), id)
	if err != nil {
		h.writeErr(w, err)
		return
	}
	writeRequest(w, http.StatusOK, out)
}

func (h *Handler) requireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(httpx.SessionCookieName)
		if err != nil || c.Value == "" {
			httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Authentication required")
			return
		}
		rec, err := h.sessions.GetAndTouch(r.Context(), c.Value)
		if err != nil {
			httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Authentication required")
			return
		}
		httpx.SetLogUserID(r.Context(), rec.UserID)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, rec.UserID)))
	})
}

func (h *Handler) writeErr(w http.ResponseWriter, err error) {
	var ve ValidationError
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
	switch {
	case errors.Is(err, ErrAlreadyFriends):
		httpx.WriteError(w, http.StatusConflict, "already_friends", "You are already friends")
	case errors.Is(err, ErrFriendLimit):
		httpx.WriteError(w, http.StatusConflict, "friend_limit", "Friend limit reached")
	case errors.Is(err, ErrPendingLimit):
		httpx.WriteError(w, http.StatusConflict, "pending_limit", "Too many pending friend requests")
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "Resource not found")
	case errors.Is(err, ErrUnauthenticated):
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Authentication required")
	default:
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "Internal error")
	}
}

type personJSON struct {
	ID          string  `json:"id"`
	Username    string  `json:"username"`
	DisplayName string  `json:"displayName"`
	AvatarURL   *string `json:"avatarUrl"`
}

type requestJSON struct {
	ID          string     `json:"id"`
	From        personJSON `json:"from"`
	To          personJSON `json:"to"`
	Status      string     `json:"status"`
	CreatedAt   string     `json:"createdAt"`
	RespondedAt *string    `json:"respondedAt"`
}

type requestListJSON struct {
	Items      []requestJSON `json:"items"`
	NextCursor *string       `json:"nextCursor"`
}

func writeRequest(w http.ResponseWriter, status int, r Request) {
	httpx.WriteJSON(w, status, requestJSONFrom(r))
}

func requestJSONFrom(r Request) requestJSON {
	body := requestJSON{
		ID:        strconv.FormatInt(r.ID, 10),
		From:      personJSONFrom(r.From),
		To:        personJSONFrom(r.To),
		Status:    r.Status,
		CreatedAt: r.CreatedAt.UTC().Format(time.RFC3339),
	}
	if r.HasResponded {
		ts := r.RespondedAt.UTC().Format(time.RFC3339)
		body.RespondedAt = &ts
	}
	return body
}

func personJSONFrom(p Person) personJSON {
	return personJSON{
		ID:          strconv.FormatInt(p.ID, 10),
		Username:    p.Username,
		DisplayName: p.DisplayName,
		AvatarURL:   strPtr(p.AvatarURL),
	}
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func sessionUserID(r *http.Request) int64 {
	id, _ := r.Context().Value(ctxKey{}).(int64)
	return id
}
