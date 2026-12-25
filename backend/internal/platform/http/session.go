package httpx

import (
	"context"
	"errors"
	"net/http"

	"github.com/anhtuta/friendfold/backend/internal/platform/session"
)

type sessionUserKey struct{}

// RequireSession answers 401 only when there is no valid session. A session
// store failure is a 500, so an outage is not mistaken for being signed out.
func RequireSession(sessions *session.Store) func(http.Handler) http.Handler {
	return withSession(sessions, func(w http.ResponseWriter, _ *http.Request, _ http.Handler) {
		WriteError(w, http.StatusUnauthorized, "unauthenticated", "Authentication required")
	})
}

// OptionalSession treats a missing or expired session as signed out. A session
// store failure is still a 500.
func OptionalSession(sessions *session.Store) func(http.Handler) http.Handler {
	return withSession(sessions, func(w http.ResponseWriter, r *http.Request, next http.Handler) {
		next.ServeHTTP(w, r)
	})
}

// SessionUserID is the user set by RequireSession or OptionalSession, or 0 when
// signed out.
func SessionUserID(r *http.Request) int64 {
	id, _ := r.Context().Value(sessionUserKey{}).(int64)
	return id
}

func withSession(sessions *session.Store, signedOut func(http.ResponseWriter, *http.Request, http.Handler)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(SessionCookieName)
			if err != nil || c.Value == "" {
				signedOut(w, r, next)
				return
			}
			rec, err := sessions.GetAndTouch(r.Context(), c.Value)
			if errors.Is(err, session.ErrNotFound) {
				signedOut(w, r, next)
				return
			}
			if err != nil {
				WriteInternalError(w, r, err)
				return
			}
			SetLogUserID(r.Context(), rec.UserID)
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionUserKey{}, rec.UserID)))
		})
	}
}
