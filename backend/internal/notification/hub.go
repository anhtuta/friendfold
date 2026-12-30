package notification

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	redisx "github.com/anhtuta/friendfold/backend/internal/platform/redis"
)

const (
	channelPrefix = "notif:stream:"
	// redisWait bounds publishing, and waiting for Redis to confirm a
	// subscription.
	redisWait = 2 * time.Second
)

var errHubClosed = errors.New("notification: hub is closed")

// Hub tells streams that a user's notifications changed, on every API replica
// (ADR 0013). It uses one Redis connection to listen, however many streams are
// open. Messages carry nothing: whoever gets one looks up the current count.
type Hub struct {
	rdb    redisx.PubSub
	logger *slog.Logger
	closed chan struct{}

	mu     sync.Mutex
	pubsub *redis.PubSub // nil until the first stream
	users  map[int64]*audience
}

// audience is the open streams of one user on this replica.
type audience struct {
	streams map[*subscription]struct{}
	// ready is closed when Redis confirms the subscription.
	ready     chan struct{}
	confirmed bool
}

// subscription is one open stream.
type subscription struct {
	// changed gets a value after a change. Several changes can share one.
	changed chan struct{}
	close   func()
}

// NewHub returns a Hub. It connects when the first stream opens. logger may be
// nil.
func NewHub(rdb redisx.PubSub, logger *slog.Logger) *Hub {
	if logger == nil {
		logger = slog.Default()
	}
	return &Hub{rdb: rdb, logger: logger, closed: make(chan struct{}), users: map[int64]*audience{}}
}

// Publish says that these users' notifications changed. Call it after the
// change is saved. A failure is only logged, because browsers also ask for the
// count themselves. A nil Hub does nothing.
func (h *Hub) Publish(ctx context.Context, userIDs ...int64) {
	if h == nil || len(userIDs) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, redisWait)
	defer cancel()
	seen := map[int64]bool{}
	_, err := h.rdb.Pipelined(ctx, func(p redis.Pipeliner) error {
		for _, id := range userIDs {
			if !seen[id] {
				seen[id] = true
				p.Publish(ctx, channel(id), "")
			}
		}
		return nil
	})
	if err != nil {
		h.logger.Warn("notification publish", slog.String("error", err.Error()))
	}
}

// subscribe returns once Redis has confirmed, so a change after that is not
// missed. The caller must close the subscription.
func (h *Hub) subscribe(ctx context.Context, userID int64) (*subscription, error) {
	if h == nil {
		return nil, errHubClosed
	}
	sub := &subscription{changed: make(chan struct{}, 1)}
	// Redis commands about a user affect all their streams, so the end of this
	// request must not cancel them.
	shared := context.WithoutCancel(ctx)
	sub.close = sync.OnceFunc(func() { h.remove(shared, userID, sub) })
	ready, err := h.add(shared, userID, sub)
	if err != nil {
		sub.close()
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, redisWait)
	defer cancel()
	select {
	case <-ready:
		return sub, nil
	case <-h.closed:
		err = errHubClosed
	case <-ctx.Done():
		err = fmt.Errorf("notification subscribe: %w", ctx.Err())
	}
	sub.close()
	return nil, err
}

func (h *Hub) add(ctx context.Context, userID int64, sub *subscription) (ready <-chan struct{}, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	select {
	case <-h.closed:
		return nil, errHubClosed
	default:
	}
	if h.pubsub == nil {
		h.pubsub = h.rdb.Subscribe(ctx)
		go h.listen(h.pubsub.ChannelWithSubscriptions())
	}
	a, ok := h.users[userID]
	if !ok {
		a = &audience{streams: map[*subscription]struct{}{}, ready: make(chan struct{})}
		h.users[userID] = a
	}
	a.streams[sub] = struct{}{}
	if !ok {
		if err := h.pubsub.Subscribe(ctx, channel(userID)); err != nil {
			return nil, fmt.Errorf("notification subscribe: %w", err)
		}
	}
	return a.ready, nil
}

func (h *Hub) remove(ctx context.Context, userID int64, sub *subscription) {
	h.mu.Lock()
	defer h.mu.Unlock()
	a, ok := h.users[userID]
	if !ok {
		return
	}
	delete(a.streams, sub)
	if len(a.streams) > 0 {
		return
	}
	delete(h.users, userID)
	// Fails when the connection is down or closed. The channel is forgotten
	// either way, so a new connection does not subscribe to it again.
	_ = h.pubsub.Unsubscribe(ctx, channel(userID))
}

// listen runs until the Redis subscription is closed. The client connects
// again by itself.
func (h *Hub) listen(messages <-chan any) {
	for m := range messages {
		switch m := m.(type) {
		case *redis.Subscription:
			if m.Kind == "subscribe" {
				h.notify(m.Channel, true)
			}
		case *redis.Message:
			h.notify(m.Channel, false)
		}
	}
}

func (h *Hub) notify(channelName string, subscribed bool) {
	id, err := strconv.ParseInt(strings.TrimPrefix(channelName, channelPrefix), 10, 64)
	if err != nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	a, ok := h.users[id]
	if !ok {
		return
	}
	if subscribed && !a.confirmed {
		a.confirmed = true
		close(a.ready)
		return
	}
	// Also after a reconnect, because messages may have been missed.
	for sub := range a.streams {
		select {
		case sub.changed <- struct{}{}:
		default:
		}
	}
}

// Close ends every stream. New ones are refused.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	select {
	case <-h.closed:
		return
	default:
	}
	close(h.closed)
	if h.pubsub != nil {
		_ = h.pubsub.Close()
	}
}

func channel(userID int64) string { return channelPrefix + strconv.FormatInt(userID, 10) }
