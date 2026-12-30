package outbox

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/anhtuta/friendfold/backend/internal/platform/outbox/sqlc"
)

const (
	// lockKey is the advisory lock all workers share. Any fixed number works, as
	// long as nothing else in the database uses it.
	lockKey int64 = 0x6f7574626f78 // "outbox"

	pollEvery = time.Second
	// handleTimeout bounds one event, so a stuck handler cannot hold up others
	// or a shutdown.
	handleTimeout = 5 * time.Second
	maxRetryDelay = time.Hour
	// warnAge is how long an event may wait before the worker warns about it, and
	// how often it checks.
	warnAge = time.Minute
)

// Handler handles one event. Its writes go through tx, which also deletes the
// event, so they are saved exactly once. A failed event is tried again later,
// possibly after newer ones, so a Handler checks the current state instead of
// trusting the event.
type Handler func(ctx context.Context, tx pgx.Tx, e Event) error

// DB is what a Worker needs from a *pgxpool.Pool.
type DB interface {
	sqlc.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Worker handles saved events, one at a time across all API replicas.
type Worker struct {
	db       DB
	handlers map[string]Handler
	logger   *slog.Logger
	timeout  time.Duration

	ageChecked time.Time

	start, stop sync.Once
	stopping    chan struct{}
	done        chan struct{}
	cancel      context.CancelFunc
}

// NewWorker returns a worker that is not running yet. handlers is keyed by
// event type. logger may be nil.
func NewWorker(db DB, handlers map[string]Handler, logger *slog.Logger) *Worker {
	if logger == nil {
		logger = slog.Default()
	}
	return &Worker{
		db: db, handlers: handlers, logger: logger, timeout: handleTimeout,
		stopping: make(chan struct{}), done: make(chan struct{}), cancel: func() {},
	}
}

// Start checks for events every second until Shutdown. Cancelling ctx aborts
// the current event, which is then handled again after a restart.
func (w *Worker) Start(ctx context.Context) {
	w.start.Do(func() {
		ctx, w.cancel = context.WithCancel(ctx)
		go w.run(ctx)
	})
}

// Shutdown stops taking events and waits for the current one. If ctx ends
// first, the current event is aborted.
func (w *Worker) Shutdown(ctx context.Context) error {
	w.stop.Do(func() { close(w.stopping) })
	w.start.Do(func() { close(w.done) }) // never started
	defer w.cancel()
	select {
	case <-w.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (w *Worker) run(ctx context.Context) {
	defer close(w.done)
	ticker := time.NewTicker(pollEvery)
	defer ticker.Stop()
	for {
		if err := w.RunDue(ctx); err != nil && ctx.Err() == nil {
			w.logger.Error("outbox worker", slog.String("error", err.Error()))
		}
		select {
		case <-w.stopping:
			return
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// RunDue handles every event that is due, then returns. It returns at once when
// another worker holds the lock. An error means the outbox itself failed; a
// failed event is logged and postponed instead. Start calls it every second.
func (w *Worker) RunDue(ctx context.Context) error {
	for {
		select {
		case <-w.stopping:
			return nil
		default:
		}
		if err := w.warnIfOld(ctx); err != nil {
			return err
		}
		more, err := w.next(ctx)
		if err != nil || !more {
			return err
		}
	}
}

// next handles one event. false means there is nothing to do now.
func (w *Worker) next(ctx context.Context) (bool, error) {
	// The timeout covers the lock too, so a stuck database cannot hold it.
	attemptCtx, cancel := context.WithTimeout(ctx, w.timeout)
	defer cancel()
	tx, err := w.db.Begin(attemptCtx)
	if err != nil {
		return false, fmt.Errorf("outbox begin: %w", err)
	}
	defer func() { _ = tx.Rollback(attemptCtx) }()
	q := sqlc.New(tx)
	locked, err := q.TryLockOutbox(attemptCtx, lockKey)
	if err != nil {
		return false, fmt.Errorf("outbox lock: %w", err)
	}
	if !locked {
		return false, nil
	}
	row, err := q.NextDueEvent(attemptCtx)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("outbox next event: %w", err)
	}
	var afterCommit []func()
	err = w.handle(attemptCtx, tx, Event{
		ID: row.ID, Type: row.Type, Payload: row.Payload, Attempts: int(row.Attempts), CreatedAt: row.CreatedAt.Time.UTC(),
		afterCommit: &afterCommit,
	})
	if err == nil {
		err = q.DeleteEvent(attemptCtx, row.ID)
	}
	if err == nil {
		err = tx.Commit(attemptCtx)
	}
	if err == nil {
		for _, f := range afterCommit {
			f()
		}
		return true, nil
	}
	if ctx.Err() != nil { // aborted by a shutdown; not the event's fault
		return false, ctx.Err()
	}
	// Undo the handler's writes and release the connection before postponing.
	_ = tx.Rollback(attemptCtx)
	return true, w.postpone(ctx, row, err)
}

// handle runs the event's handler, and turns a panic into an error.
func (w *Worker) handle(ctx context.Context, tx pgx.Tx, e Event) (err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("panic: %v\n%s", v, debug.Stack())
		}
	}()
	h, ok := w.handlers[e.Type]
	if !ok {
		// Another API version may know this type, so it is kept and retried.
		return errors.New("no handler for this event type")
	}
	return h(ctx, tx, e)
}

// postpone logs a failed event and makes it due again later.
func (w *Worker) postpone(ctx context.Context, row sqlc.OutboxEvent, cause error) error {
	delay := retryDelay(int(row.Attempts) + 1)
	w.logger.Error("outbox event failed",
		slog.Int64("event_id", row.ID),
		slog.String("type", row.Type),
		slog.Int("attempts", int(row.Attempts)+1),
		slog.Duration("retry_in", delay),
		slog.String("error", cause.Error()),
	)
	ctx, cancel := context.WithTimeout(ctx, w.timeout)
	defer cancel()
	if err := sqlc.New(w.db).PostponeEvent(ctx, sqlc.PostponeEventParams{
		ID:       row.ID,
		Attempts: row.Attempts,
		Delay:    pgtype.Interval{Microseconds: delay.Microseconds(), Valid: true},
	}); err != nil {
		return fmt.Errorf("outbox postpone: %w", err)
	}
	return nil
}

// retryDelay is 1s after the first failure and doubles up to an hour.
func retryDelay(failures int) time.Duration {
	delay := time.Second
	for range failures - 1 {
		if delay *= 2; delay >= maxRetryDelay {
			return maxRetryDelay
		}
	}
	return delay
}

// warnIfOld logs a warning when the oldest event has waited over warnAge. It
// checks at most once per warnAge.
func (w *Worker) warnIfOld(ctx context.Context) error {
	if time.Since(w.ageChecked) < warnAge {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, w.timeout)
	defer cancel()
	seconds, err := sqlc.New(w.db).OldestEventAge(ctx)
	if err != nil {
		return fmt.Errorf("outbox oldest event: %w", err)
	}
	w.ageChecked = time.Now()
	if age := time.Duration(seconds * float64(time.Second)); age > warnAge {
		w.logger.Warn("outbox events are waiting", slog.Duration("oldest", age.Round(time.Second)))
	}
	return nil
}
