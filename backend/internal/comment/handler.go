package comment

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	httpx "github.com/anhtuta/friendfold/backend/internal/platform/http"
	"github.com/anhtuta/friendfold/backend/internal/platform/session"
	"github.com/anhtuta/friendfold/backend/internal/post"
)

// Handler serves /v1/posts/{id}/comments and /v1/comments.
type Handler struct {
	svc       *Service
	sessions  *session.Store
	webOrigin string
}

// NewHandler returns a comment HTTP handler.
func NewHandler(svc *Service, sessions *session.Store, webOrigin string) *Handler {
	return &Handler{svc: svc, sessions: sessions, webOrigin: webOrigin}
}

// Mount registers the comment routes on r. Some sit next to the post module's
// /v1/posts routes.
func (h *Handler) Mount(r chi.Router) {
	read := r.With(httpx.OptionalSession(h.sessions))
	read.Get("/v1/posts/{id}/comments", h.list(h.svc.List))
	read.Get("/v1/comments/{id}/replies", h.list(h.svc.ListReplies))
	write := r.With(httpx.RequireOrigin(h.webOrigin), httpx.RequireSession(h.sessions))
	write.Post("/v1/posts/{id}/comments", h.create)
	write.Patch("/v1/comments/{id}", h.update)
	write.Delete("/v1/comments/{id}", h.delete)
}

type createBody struct {
	Body     string  `json:"body"`
	ParentID *string `json:"parentId"`
}

type patchBody struct {
	Body string `json:"body"`
}

// list serves both lists: comments by post ID, and replies by comment ID.
func (h *Handler) list(page func(ctx context.Context, viewerID, id int64, cursor string, limit int32, ip string) (Page, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := post.ParseID(chi.URLParam(r, "id"))
		if err != nil {
			writeErr(w, r, err)
			return
		}
		limit, err := post.ParseLimit(r.URL.Query().Get("limit"))
		if err != nil {
			writeErr(w, r, err)
			return
		}
		out, err := page(r.Context(), httpx.SessionUserID(r), id, r.URL.Query().Get("cursor"), limit, httpx.ClientIP(r))
		if err != nil {
			writeErr(w, r, err)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, newPageJSON(out))
	}
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	postID, err := post.ParseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, r, err)
		return
	}
	var body createBody
	if err := httpx.DecodeJSON(w, r, &body); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "Request is invalid")
		return
	}
	var parentID int64
	if body.ParentID != nil {
		if parentID, err = post.ParseID(*body.ParentID); err != nil {
			writeErr(w, r, err)
			return
		}
	}
	c, err := h.svc.Create(r.Context(), httpx.SessionUserID(r), postID, parentID, body.Body)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, newCommentJSON(c))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := post.ParseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, r, err)
		return
	}
	var body patchBody
	if err := httpx.DecodeJSON(w, r, &body); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "Request is invalid")
		return
	}
	c, err := h.svc.Update(r.Context(), httpx.SessionUserID(r), id, body.Body)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newCommentJSON(c))
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := post.ParseID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, r, err)
		return
	}
	if err := h.svc.Delete(r.Context(), httpx.SessionUserID(r), id); err != nil {
		writeErr(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type personJSON struct {
	ID          string  `json:"id"`
	Username    string  `json:"username"`
	DisplayName string  `json:"displayName"`
	AvatarURL   *string `json:"avatarUrl"`
}

type commentJSON struct {
	ID        string      `json:"id"`
	PostID    string      `json:"postId"`
	ParentID  *string     `json:"parentId"`
	Deleted   bool        `json:"deleted"`
	Author    *personJSON `json:"author"`
	Body      *string     `json:"body"`
	CreatedAt string      `json:"createdAt"`
	EditedAt  *string     `json:"editedAt"`
	Replies   *pageJSON   `json:"replies"`
}

type pageJSON struct {
	Items      []commentJSON `json:"items"`
	NextCursor *string       `json:"nextCursor"`
}

func newPageJSON(page Page) pageJSON {
	items := make([]commentJSON, 0, len(page.Items))
	for _, c := range page.Items {
		items = append(items, newCommentJSON(c))
	}
	return pageJSON{Items: items, NextCursor: strPtr(page.NextCursor)}
}

// newCommentJSON leaves out the text and author of a deleted comment.
func newCommentJSON(c Comment) commentJSON {
	out := commentJSON{
		ID:        strconv.FormatInt(c.ID, 10),
		PostID:    strconv.FormatInt(c.PostID, 10),
		CreatedAt: c.CreatedAt.UTC().Format(time.RFC3339),
	}
	if c.ParentID != 0 {
		out.ParentID = strPtr(strconv.FormatInt(c.ParentID, 10))
	}
	if c.Replies != nil {
		replies := newPageJSON(*c.Replies)
		out.Replies = &replies
	}
	if !c.DeletedAt.IsZero() {
		out.Deleted = true
		return out
	}
	out.Author = &personJSON{
		ID:          strconv.FormatInt(c.Author.ID, 10),
		Username:    c.Author.Username,
		DisplayName: c.Author.DisplayName,
		AvatarURL:   strPtr(c.Author.AvatarURL),
	}
	out.Body = &c.Body
	if !c.EditedAt.IsZero() {
		out.EditedAt = strPtr(c.EditedAt.UTC().Format(time.RFC3339))
	}
	return out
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
	case errors.Is(err, ErrUnauthenticated):
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Authentication required")
	case errors.Is(err, ErrUsernameRequired):
		httpx.WriteError(w, http.StatusConflict, "username_required", "Choose a username first")
	default:
		httpx.WriteInternalError(w, r, err)
	}
}
