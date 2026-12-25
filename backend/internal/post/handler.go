package post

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

// Handler serves /v1/posts* and /v1/users/{username}/posts.
type Handler struct {
	svc       *Service
	sessions  *session.Store
	webOrigin string
}

// NewHandler returns a post HTTP handler.
func NewHandler(svc *Service, sessions *session.Store, webOrigin string) *Handler {
	return &Handler{svc: svc, sessions: sessions, webOrigin: webOrigin}
}

// Mount registers post routes on r.
func (h *Handler) Mount(r chi.Router) {
	r.Route("/v1/posts", func(r chi.Router) {
		r.Use(httpx.RequireOrigin(h.webOrigin))
		r.With(h.requireSession).Post("/", h.create)
		r.With(h.optionalSession).Get("/{id}", h.get)
		r.With(h.requireSession).Patch("/{id}", h.update)
		r.With(h.requireSession).Delete("/{id}", h.delete)
	})
	r.Route("/v1/post-media", func(r chi.Router) {
		r.Use(httpx.RequireOrigin(h.webOrigin), h.requireSession)
		r.Post("/", h.uploadMedia)
		r.Delete("/{id}", h.removeMedia)
	})
	r.With(h.optionalSession).Get("/v1/users/{username}/posts", h.listByUser)
}

type createBody struct {
	Body     string   `json:"body"`
	Privacy  string   `json:"privacy"`
	MediaIDs []string `json:"mediaIds"`
}

type patchBody struct {
	Body    *string `json:"body"`
	Privacy *string `json:"privacy"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var body createBody
	if err := httpx.DecodeJSON(w, r, &body); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "Request is invalid")
		return
	}
	in := CreateInput{Body: body.Body, Privacy: body.Privacy}
	if len(body.MediaIDs) > MaxPhotos {
		h.writeErr(w, r, ValidationError{Msg: "a post can have at most 10 photos"})
		return
	}
	for _, raw := range body.MediaIDs {
		id, err := parseSnowflake(raw)
		if err != nil {
			h.writeErr(w, r, ValidationError{Msg: "mediaIds must be photo ids"})
			return
		}
		in.MediaIDs = append(in.MediaIDs, id)
	}
	out, err := h.svc.Create(r.Context(), sessionUserID(r), in)
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, h.postJSON(out))
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := parseSnowflake(chi.URLParam(r, "id"))
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	out, err := h.svc.Get(r.Context(), sessionUserID(r), id, httpx.ClientIP(r))
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, h.postJSON(out))
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := parseSnowflake(chi.URLParam(r, "id"))
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	var body patchBody
	if err := httpx.DecodeJSON(w, r, &body); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", "Request is invalid")
		return
	}
	out, err := h.svc.Update(r.Context(), sessionUserID(r), id, PatchInput(body))
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, h.postJSON(out))
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseSnowflake(chi.URLParam(r, "id"))
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	if err := h.svc.Delete(r.Context(), sessionUserID(r), id); err != nil {
		h.writeErr(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) uploadMedia(w http.ResponseWriter, r *http.Request) {
	raw, err := readUploadFile(w, r, MaxPhotoBytes)
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	m, err := h.svc.UploadMedia(r.Context(), sessionUserID(r), raw)
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, h.photoJSON(m))
}

func (h *Handler) removeMedia(w http.ResponseWriter, r *http.Request) {
	id, err := parseSnowflake(chi.URLParam(r, "id"))
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	if err := h.svc.RemoveMedia(r.Context(), sessionUserID(r), id); err != nil {
		h.writeErr(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listByUser(w http.ResponseWriter, r *http.Request) {
	limit, err := parseLimit(r.URL.Query().Get("limit"))
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	page, err := h.svc.ListByAuthor(
		r.Context(),
		sessionUserID(r),
		chi.URLParam(r, "username"),
		r.URL.Query().Get("cursor"),
		limit,
		httpx.ClientIP(r),
	)
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	items := make([]postJSON, 0, len(page.Items))
	for _, p := range page.Items {
		items = append(items, h.postJSON(p))
	}
	httpx.WriteJSON(w, http.StatusOK, postListJSON{Items: items, NextCursor: strPtr(page.NextCursor)})
}

// requireSession answers 401 only when there is no valid session. A session
// store failure is a 500, so an outage is not mistaken for being signed out.
func (h *Handler) requireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, err := h.sessionUser(r)
		if err != nil {
			httpx.WriteInternalError(w, r, err)
			return
		}
		if userID == 0 {
			httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Authentication required")
			return
		}
		next.ServeHTTP(w, withUser(r, userID))
	})
}

// optionalSession treats a missing or expired session as signed out.
func (h *Handler) optionalSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, err := h.sessionUser(r)
		if err != nil {
			httpx.WriteInternalError(w, r, err)
			return
		}
		if userID == 0 {
			next.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, withUser(r, userID))
	})
}

func (h *Handler) sessionUser(r *http.Request) (int64, error) {
	c, err := r.Cookie(httpx.SessionCookieName)
	if err != nil || c.Value == "" {
		return 0, nil
	}
	rec, err := h.sessions.GetAndTouch(r.Context(), c.Value)
	if errors.Is(err, session.ErrNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return rec.UserID, nil
}

func withUser(r *http.Request, userID int64) *http.Request {
	httpx.SetLogUserID(r.Context(), userID)
	return r.WithContext(context.WithValue(r.Context(), ctxKey{}, userID))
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
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "Resource not found")
	case errors.Is(err, ErrUnauthenticated):
		httpx.WriteError(w, http.StatusUnauthorized, "unauthenticated", "Authentication required")
	case errors.Is(err, ErrUsernameRequired):
		httpx.WriteError(w, http.StatusConflict, "username_required", "Choose a username before posting")
	case errors.Is(err, ErrInvalidMedia):
		httpx.WriteError(w, http.StatusBadRequest, "invalid_media", "One or more photos can no longer be used. Remove them and try again")
	case errors.Is(err, ErrInvalidImage):
		httpx.WriteError(w, http.StatusBadRequest, "invalid_image", "Image must be JPEG, PNG, or WebP")
	case errors.Is(err, ErrMediaLimit):
		httpx.WriteError(w, http.StatusConflict, "media_limit", "Too many photos waiting to be posted. Post or remove some first")
	case errors.Is(err, ErrTooLarge):
		httpx.WriteError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "File is too large")
	case errors.Is(err, ErrMediaBusy):
		httpx.WriteError(w, http.StatusServiceUnavailable, "media_busy", "We are processing a lot of images right now. Try again in a moment")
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

type postJSON struct {
	ID        string      `json:"id"`
	Author    personJSON  `json:"author"`
	Body      string      `json:"body"`
	Privacy   string      `json:"privacy"`
	CreatedAt string      `json:"createdAt"`
	EditedAt  *string     `json:"editedAt"`
	Photos    []photoJSON `json:"photos"`
}

type photoSizeJSON struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type photoJSON struct {
	ID   string        `json:"id"`
	Feed photoSizeJSON `json:"feed"`
	Full photoSizeJSON `json:"full"`
}

type postListJSON struct {
	Items      []postJSON `json:"items"`
	NextCursor *string    `json:"nextCursor"`
}

func (h *Handler) postJSON(p Post) postJSON {
	out := postJSONFrom(p)
	out.Photos = make([]photoJSON, 0, len(p.Photos))
	for _, m := range p.Photos {
		out.Photos = append(out.Photos, h.photoJSON(m))
	}
	return out
}

func (h *Handler) photoJSON(m Media) photoJSON {
	return photoJSON{
		ID:   strconv.FormatInt(m.ID, 10),
		Feed: photoSizeJSON{URL: h.svc.PhotoURL(m.FeedKey), Width: m.FeedWidth, Height: m.FeedHeight},
		Full: photoSizeJSON{URL: h.svc.PhotoURL(m.FullKey), Width: m.FullWidth, Height: m.FullHeight},
	}
}

func postJSONFrom(p Post) postJSON {
	out := postJSON{
		ID: strconv.FormatInt(p.ID, 10),
		Author: personJSON{
			ID:          strconv.FormatInt(p.Author.ID, 10),
			Username:    p.Author.Username,
			DisplayName: p.Author.DisplayName,
			AvatarURL:   strPtr(p.Author.AvatarURL),
		},
		Body:      p.Body,
		Privacy:   APIPrivacy(p.Privacy),
		CreatedAt: p.CreatedAt.UTC().Format(time.RFC3339),
	}
	if !p.EditedAt.IsZero() {
		out.EditedAt = strPtr(p.EditedAt.UTC().Format(time.RFC3339))
	}
	return out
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
