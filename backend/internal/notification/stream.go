package notification

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	httpx "github.com/anhtuta/friendfold/backend/internal/platform/http"
	"github.com/anhtuta/friendfold/backend/internal/platform/session"
)

const (
	// heartbeatEvery keeps proxies from closing a quiet stream.
	heartbeatEvery = 15 * time.Second
	// sessionCheckEvery is how long a stream can outlive its session.
	sessionCheckEvery = time.Minute
	// streamWriteTimeout drops a client that stopped reading.
	streamWriteTimeout = 10 * time.Second
	// streamGap is the shortest time between two events, so that a popular post
	// does not cause a count for each like.
	streamGap = 500 * time.Millisecond
	// streamCheckTimeout bounds one lookup of the count or the session.
	streamCheckTimeout = 5 * time.Second
)

// openStream returns a subscription and the count to start with.
func (s *Service) openStream(ctx context.Context, userID int64) (*subscription, int, error) {
	if err := s.allow(ctx, "stream", userID, streamLimit); err != nil {
		return nil, 0, err
	}
	sub, err := s.hub.subscribe(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	count, err := s.store.unread(ctx, userID)
	if err != nil {
		sub.close()
		return nil, 0, err
	}
	return sub, count, nil
}

// stream sends the unread count now and after every change, until the client
// leaves, the session ends, a lookup fails or the server shuts down. The
// browser then connects again, and asks for the count itself meanwhile.
func (h *Handler) stream(w http.ResponseWriter, r *http.Request) {
	ctx, userID := r.Context(), httpx.SessionUserID(r)
	sub, count, err := h.svc.openStream(ctx, userID)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	defer sub.close()

	out := eventWriter{w: w, rc: http.NewResponseController(w)}
	// The server's read timeout would end the request. Writes set their own.
	_ = out.rc.SetReadDeadline(time.Time{})
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no") // nginx would hold events back

	if out.unread(count) != nil {
		return
	}
	heartbeat := time.NewTicker(h.heartbeatEvery)
	defer heartbeat.Stop()
	sessionCheck := time.NewTicker(h.sessionCheckEvery)
	defer sessionCheck.Stop()
	changed := sub.changed
	var gap <-chan time.Time
	for {
		var err error
		select {
		case <-ctx.Done():
			return
		case <-h.svc.hub.closed:
			return
		case <-changed:
			if count, err = h.streamCount(ctx, userID); err == nil {
				err = out.unread(count)
			}
			// A change during the gap waits in sub.changed.
			changed, gap = nil, time.After(streamGap)
		case <-gap:
			changed, gap = sub.changed, nil
		case <-heartbeat.C:
			err = out.write(": keep-alive\n\n")
		case <-sessionCheck.C:
			err = h.checkSession(r)
		}
		if err != nil {
			if ctx.Err() == nil && !errors.Is(err, session.ErrNotFound) {
				h.svc.logger.Warn("notification stream closed",
					slog.String("request_id", httpx.RequestIDFrom(ctx)),
					slog.Int64("user_id", userID),
					slog.String("error", err.Error()))
			}
			return
		}
	}
}

func (h *Handler) streamCount(ctx context.Context, userID int64) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, streamCheckTimeout)
	defer cancel()
	return h.svc.store.unread(ctx, userID)
}

// checkSession does not extend the session: an open tab is not activity.
func (h *Handler) checkSession(r *http.Request) error {
	c, err := r.Cookie(httpx.SessionCookieName)
	if err != nil {
		return session.ErrNotFound
	}
	ctx, cancel := context.WithTimeout(r.Context(), streamCheckTimeout)
	defer cancel()
	_, err = h.sessions.Get(ctx, c.Value)
	return err
}

// eventWriter writes server-sent events, each with its own deadline.
type eventWriter struct {
	w  http.ResponseWriter
	rc *http.ResponseController
}

func (e eventWriter) unread(count int) error {
	return e.write(fmt.Sprintf("event: unread\ndata: {\"unreadCount\":%d}\n\n", count))
}

func (e eventWriter) write(event string) error {
	// Replaces the server's write timeout, which would end the stream.
	if err := e.rc.SetWriteDeadline(time.Now().Add(streamWriteTimeout)); err != nil {
		return fmt.Errorf("stream deadline: %w", err)
	}
	if _, err := e.w.Write([]byte(event)); err != nil {
		return fmt.Errorf("stream write: %w", err)
	}
	if err := e.rc.Flush(); err != nil {
		return fmt.Errorf("stream flush: %w", err)
	}
	// Nothing is being written until the next event, so nothing can time out.
	return e.rc.SetWriteDeadline(time.Time{})
}
