package post

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	httpx "github.com/anhtuta/friendfold/backend/internal/platform/http"
	"github.com/anhtuta/friendfold/backend/internal/platform/session"
)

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
		r.With(httpx.RequireSession(h.sessions)).Post("/", h.create)
		r.With(httpx.OptionalSession(h.sessions)).Get("/{id}", h.get)
		r.With(httpx.RequireSession(h.sessions)).Patch("/{id}", h.update)
		r.With(httpx.RequireSession(h.sessions)).Delete("/{id}", h.delete)
	})
	r.Route("/v1/post-media", func(r chi.Router) {
		r.Use(httpx.RequireOrigin(h.webOrigin), httpx.RequireSession(h.sessions))
		r.Post("/", h.uploadMedia)
		r.Delete("/{id}", h.removeMedia)
	})
	r.With(httpx.OptionalSession(h.sessions)).Get("/v1/users/{username}/posts", h.listByUser)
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
	out, err := h.svc.Create(r.Context(), httpx.SessionUserID(r), in)
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, newPostJSON(out, h.svc.publicBase))
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := parseSnowflake(chi.URLParam(r, "id"))
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	out, err := h.svc.Get(r.Context(), httpx.SessionUserID(r), id, httpx.ClientIP(r))
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newPostJSON(out, h.svc.publicBase))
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
	out, err := h.svc.Update(r.Context(), httpx.SessionUserID(r), id, PatchInput(body))
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newPostJSON(out, h.svc.publicBase))
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseSnowflake(chi.URLParam(r, "id"))
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	if err := h.svc.Delete(r.Context(), httpx.SessionUserID(r), id); err != nil {
		h.writeErr(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) uploadMedia(w http.ResponseWriter, r *http.Request) {
	raw, err := httpx.ReadUpload(w, r, MaxPhotoBytes)
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	m, err := h.svc.UploadMedia(r.Context(), httpx.SessionUserID(r), raw)
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, newPhotoJSON(m, h.svc.publicBase))
}

func (h *Handler) removeMedia(w http.ResponseWriter, r *http.Request) {
	id, err := parseSnowflake(chi.URLParam(r, "id"))
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	if err := h.svc.RemoveMedia(r.Context(), httpx.SessionUserID(r), id); err != nil {
		h.writeErr(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listByUser(w http.ResponseWriter, r *http.Request) {
	limit, err := ParseLimit(r.URL.Query().Get("limit"))
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	page, err := h.svc.ListByAuthor(
		r.Context(),
		httpx.SessionUserID(r),
		chi.URLParam(r, "username"),
		r.URL.Query().Get("cursor"),
		limit,
		httpx.ClientIP(r),
	)
	if err != nil {
		h.writeErr(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, NewPageJSON(page, h.svc.publicBase))
}

func (h *Handler) writeErr(w http.ResponseWriter, r *http.Request, err error) {
	var ve ValidationError
	if errors.As(err, &ve) {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", ve.Msg)
		return
	}
	var ue httpx.UploadError
	if errors.As(err, &ue) {
		httpx.WriteError(w, http.StatusBadRequest, "validation_error", ue.Msg)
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
	case errors.Is(err, ErrTooLarge), errors.Is(err, httpx.ErrUploadTooLarge):
		httpx.WriteError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "File is too large")
	case errors.Is(err, ErrMediaBusy):
		httpx.WriteError(w, http.StatusServiceUnavailable, "media_busy", "We are processing a lot of images right now. Try again in a moment")
	default:
		httpx.WriteInternalError(w, r, err)
	}
}
