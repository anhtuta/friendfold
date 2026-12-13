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

// Handler serves /v1/friend-requests*, /v1/friends*, and /v1/blocks*.
type Handler struct {
	svc       *Service
	sessions  *session.Store
	webOrigin string
}

// NewHandler returns a friend HTTP handler.
func NewHandler(svc *Service, sessions *session.Store, webOrigin string) *Handler {
	return &Handler{svc: svc, sessions: sessions, webOrigin: webOrigin}
}

// Mount registers friend-request and friendship routes on r.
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
	r.Route("/v1/friends", func(r chi.Router) {
		r.Use(httpx.RequireOrigin(h.webOrigin))
		r.Use(h.requireSession)
		r.Get("/", h.listMine)
		r.Delete("/{userId}", h.unfriend)
	})
	r.With(httpx.RequireOrigin(h.webOrigin), h.requireSession).Get("/v1/users/{username}/friends", h.listUserFriends)
	r.With(httpx.RequireOrigin(h.webOrigin), h.requireSession).Get("/v1/users/{username}/relationship", h.relationship)
	r.Route("/v1/blocks", func(r chi.Router) {
		r.Use(httpx.RequireOrigin(h.webOrigin))
		r.Use(h.requireSession)
		r.Get("/", h.listBlocks)
		r.Post("/", h.block)
		r.Delete("/{userId}", h.unblock)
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
		h.writeErr(w, r, err)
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
		h.writeErr(w, r, err)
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
		h.writeErr(w, r, err)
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
		h.writeErr(w, r, err)
		return
	}
	out, err := fn(r.Context(), sessionUserID(r), id)
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	writeRequest(w, http.StatusOK, out)
}

func (h *Handler) listMine(w http.ResponseWriter, r *http.Request) {
	h.writeFriendPage(w, r, func(ctx context.Context, limit int32) (FriendPage, error) {
		return h.svc.ListMine(ctx, sessionUserID(r), r.URL.Query().Get("cursor"), limit)
	})
}

func (h *Handler) listUserFriends(w http.ResponseWriter, r *http.Request) {
	h.writeFriendPage(w, r, func(ctx context.Context, limit int32) (FriendPage, error) {
		return h.svc.ListOfUser(ctx, sessionUserID(r), chi.URLParam(r, "username"), r.URL.Query().Get("cursor"), limit)
	})
}

func (h *Handler) writeFriendPage(w http.ResponseWriter, r *http.Request, load func(context.Context, int32) (FriendPage, error)) {
	limit, err := parseLimit(r.URL.Query().Get("limit"))
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	page, err := load(r.Context(), limit)
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	items := make([]friendItemJSON, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, friendItemJSONFrom(item))
	}
	httpx.WriteJSON(w, http.StatusOK, friendListJSON{
		Items:       items,
		NextCursor:  strPtr(page.NextCursor),
		FriendCount: page.FriendCount,
	})
}

func (h *Handler) unfriend(w http.ResponseWriter, r *http.Request) {
	peerID, err := parseSnowflake(chi.URLParam(r, "userId"))
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	if err := h.svc.Unfriend(r.Context(), sessionUserID(r), peerID); err != nil {
		h.writeErr(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listBlocks(w http.ResponseWriter, r *http.Request) {
	limit, err := parseLimit(r.URL.Query().Get("limit"))
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	page, err := h.svc.ListBlocks(r.Context(), sessionUserID(r), r.URL.Query().Get("cursor"), limit)
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	items := make([]blockItemJSON, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, blockItemJSONFrom(item))
	}
	httpx.WriteJSON(w, http.StatusOK, blockListJSON{
		Items:      items,
		NextCursor: strPtr(page.NextCursor),
	})
}

func (h *Handler) block(w http.ResponseWriter, r *http.Request) {
	var body createBody
	if err := httpx.DecodeJSON(w, r, &body); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "Request is invalid")
		return
	}
	item, err := h.svc.Block(r.Context(), sessionUserID(r), body.Username)
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, blockItemJSONFrom(item))
}

func (h *Handler) unblock(w http.ResponseWriter, r *http.Request) {
	peerID, err := parseSnowflake(chi.URLParam(r, "userId"))
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	if err := h.svc.Unblock(r.Context(), sessionUserID(r), peerID); err != nil {
		h.writeErr(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) relationship(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.Relationship(r.Context(), sessionUserID(r), chi.URLParam(r, "username"))
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	body := relationshipJSON{Status: out.Status, FriendCount: out.FriendCount}
	if out.HasRequest {
		id := strconv.FormatInt(out.RequestID, 10)
		body.RequestID = &id
	}
	httpx.WriteJSON(w, http.StatusOK, body)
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

func (h *Handler) writeErr(w http.ResponseWriter, r *http.Request, err error) {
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
		httpx.WriteInternalError(w, r, err)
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

type friendItemJSON struct {
	ID           string  `json:"id"`
	Username     string  `json:"username"`
	DisplayName  string  `json:"displayName"`
	AvatarURL    *string `json:"avatarUrl"`
	FriendsSince string  `json:"friendsSince"`
}

type friendListJSON struct {
	Items       []friendItemJSON `json:"items"`
	NextCursor  *string          `json:"nextCursor"`
	FriendCount int              `json:"friendCount"`
}

type relationshipJSON struct {
	Status      string  `json:"status"`
	FriendCount int     `json:"friendCount"`
	RequestID   *string `json:"requestId"`
}

type blockItemJSON struct {
	ID          string  `json:"id"`
	Username    string  `json:"username"`
	DisplayName string  `json:"displayName"`
	AvatarURL   *string `json:"avatarUrl"`
	BlockedAt   string  `json:"blockedAt"`
}

type blockListJSON struct {
	Items      []blockItemJSON `json:"items"`
	NextCursor *string         `json:"nextCursor"`
}

func blockItemJSONFrom(item BlockItem) blockItemJSON {
	p := personJSONFrom(item.Person)
	return blockItemJSON{
		ID:          p.ID,
		Username:    p.Username,
		DisplayName: p.DisplayName,
		AvatarURL:   p.AvatarURL,
		BlockedAt:   item.BlockedAt.UTC().Format(time.RFC3339),
	}
}

func friendItemJSONFrom(item FriendItem) friendItemJSON {
	p := personJSONFrom(item.Person)
	return friendItemJSON{
		ID:           p.ID,
		Username:     p.Username,
		DisplayName:  p.DisplayName,
		AvatarURL:    p.AvatarURL,
		FriendsSince: item.FriendsSince.UTC().Format(time.RFC3339),
	}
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
