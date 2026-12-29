package outbox

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/anhtuta/friendfold/backend/internal/platform/dbtest"
)

type testIDs struct{ n atomic.Int64 }

func (i *testIDs) Next(context.Context) (int64, error) { return i.n.Add(1), nil }

// newDB has a table for handlers to write to.
func newDB(t *testing.T) (*pgxpool.Pool, *Writer) {
	t.Helper()
	pool := dbtest.New(t)
	exec(t, pool, "CREATE TABLE handled (event_id BIGINT NOT NULL)")
	return pool, NewWriter(&testIDs{})
}

func exec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func save(t *testing.T, pool *pgxpool.Pool, w *Writer, eventType string) {
	t.Helper()
	err := pgx.BeginFunc(context.Background(), pool, func(tx pgx.Tx) error {
		return w.Save(context.Background(), tx, eventType, map[string]string{"postId": "10"})
	})
	if err != nil {
		t.Fatal(err)
	}
}

func column(t *testing.T, pool *pgxpool.Pool, sql string) []int64 {
	t.Helper()
	rows, err := pool.Query(context.Background(), sql)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

// want checks which events were handled, in order, and which still wait.
func want(t *testing.T, pool *pgxpool.Pool, step string, handled, waiting []int64) {
	t.Helper()
	if got := column(t, pool, "SELECT event_id FROM handled ORDER BY ctid"); !slices.Equal(got, handled) {
		t.Errorf("%s: handled = %v, want %v", step, got, handled)
	}
	if got := column(t, pool, "SELECT id FROM outbox_events ORDER BY id"); !slices.Equal(got, waiting) {
		t.Errorf("%s: waiting = %v, want %v", step, got, waiting)
	}
}

// record is a handler's normal work: one write in the event's transaction.
func record(ctx context.Context, tx pgx.Tx, e Event) error {
	_, err := tx.Exec(ctx, "INSERT INTO handled VALUES ($1)", e.ID)
	return err
}

func quiet() *slog.Logger { return slog.New(slog.DiscardHandler) }

func runDue(t *testing.T, pool *pgxpool.Pool, h Handler) {
	t.Helper()
	if err := NewWorker(pool, map[string]Handler{"a": h}, quiet()).RunDue(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestSaveFollowsTheTransaction(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool, w := newDB(t)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Save(ctx, tx, "a", nil); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	want(t, pool, "rolled back", nil, nil)

	save(t, pool, w, "a")
	var got Event
	runDue(t, pool, func(ctx context.Context, tx pgx.Tx, e Event) error {
		got = e
		return record(ctx, tx, e)
	})
	want(t, pool, "committed", []int64{2}, nil)
	if got.Type != "a" || string(got.Payload) != `{"postId": "10"}` || time.Since(got.CreatedAt).Abs() > time.Minute {
		t.Errorf("event = %+v", got)
	}
}

// Killing the worker's connection is what Postgres sees when the API crashes.
func TestCrash(t *testing.T) {
	t.Parallel()
	kill := func(ctx context.Context, pool *pgxpool.Pool, tx pgx.Tx) {
		if _, err := pool.Exec(ctx, "SELECT pg_terminate_backend($1)", int32(tx.Conn().PgConn().PID())); err != nil {
			t.Error(err)
		}
	}
	for name, crash := range map[string]func(*pgxpool.Pool) Handler{
		"before the handler's writes": func(pool *pgxpool.Pool) Handler {
			return func(ctx context.Context, tx pgx.Tx, e Event) error {
				kill(ctx, pool, tx)
				return record(ctx, tx, e)
			}
		},
		"after the handler's writes": func(pool *pgxpool.Pool) Handler {
			return func(ctx context.Context, tx pgx.Tx, e Event) error {
				err := record(ctx, tx, e)
				kill(ctx, pool, tx)
				return err
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pool, w := newDB(t)
			save(t, pool, w, "a")
			runDue(t, pool, crash(pool))
			want(t, pool, "after the crash", nil, []int64{1})
			exec(t, pool, "UPDATE outbox_events SET next_attempt_at = now()")
			runDue(t, pool, record)
			want(t, pool, "after a restart", []int64{1}, nil)
			// A crash after the commit: the next worker finds nothing.
			runDue(t, pool, record)
			want(t, pool, "after another restart", []int64{1}, nil)
		})
	}
}

func TestFailedEventsAreRetriedLater(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool, w := newDB(t)
	for _, eventType := range []string{"fails", "panics", "hangs", "unknown", "a"} {
		save(t, pool, w, eventType)
	}
	worker := NewWorker(pool, map[string]Handler{
		"a": record,
		"fails": func(ctx context.Context, tx pgx.Tx, e Event) error {
			_ = record(ctx, tx, e) // must be rolled back
			return errors.New("down")
		},
		"panics": func(context.Context, pgx.Tx, Event) error { panic("bug") },
		"hangs": func(ctx context.Context, tx pgx.Tx, _ Event) error {
			_, err := tx.Exec(ctx, "SELECT pg_sleep(60)")
			return err
		},
	}, quiet())
	worker.timeout = 300 * time.Millisecond
	if err := worker.RunDue(ctx); err != nil {
		t.Fatal(err)
	}
	want(t, pool, "first attempts", []int64{5}, []int64{1, 2, 3, 4})

	// Pretend time passed, and check how far each failure moves the next attempt.
	for failures := int64(2); failures <= 3; failures++ {
		exec(t, pool, "UPDATE outbox_events SET next_attempt_at = now()")
		if err := worker.RunDue(ctx); err != nil {
			t.Fatal(err)
		}
		var attempts int64
		var delay float64
		if err := pool.QueryRow(ctx, "SELECT attempts, EXTRACT(EPOCH FROM next_attempt_at - now())::float8 FROM outbox_events WHERE id = 4").
			Scan(&attempts, &delay); err != nil {
			t.Fatal(err)
		}
		most := retryDelay(int(failures)).Seconds()
		if attempts != failures || delay > most || delay < most-1.5 {
			t.Errorf("attempts = %d, next in %.1fs, want %d and about %.0fs", attempts, delay, failures, most)
		}
	}
}

func TestAfterCommit(t *testing.T) {
	t.Parallel()
	pool, w := newDB(t)
	save(t, pool, w, "a")
	var calls int
	fail := true
	h := func(ctx context.Context, tx pgx.Tx, e Event) error {
		e.AfterCommit(func() {
			calls++
			if _, err := tx.Exec(ctx, "SELECT 1"); !errors.Is(err, pgx.ErrTxClosed) {
				t.Errorf("called before the transaction ended: %v", err)
			}
		})
		if err := record(ctx, tx, e); err != nil {
			return err
		}
		if fail {
			return errors.New("failed")
		}
		return nil
	}
	runDue(t, pool, h)
	if calls != 0 {
		t.Errorf("called %d times after a failure", calls)
	}
	fail = false
	exec(t, pool, "UPDATE outbox_events SET next_attempt_at = now()")
	runDue(t, pool, h)
	if calls != 1 {
		t.Errorf("called %d times after a success, want 1", calls)
	}
	want(t, pool, "retried", []int64{1}, nil)
}

func TestRetryDelay(t *testing.T) {
	t.Parallel()
	for failures, want := range map[int]time.Duration{
		1: time.Second, 2: 2 * time.Second, 5: 16 * time.Second, 12: 2048 * time.Second, 13: time.Hour, 1000: time.Hour,
	} {
		if got := retryDelay(failures); got != want {
			t.Errorf("retryDelay(%d) = %v, want %v", failures, got, want)
		}
	}
}

func TestTwoWorkersNeverHandleAtTheSameTime(t *testing.T) {
	t.Parallel()
	pool, w := newDB(t)
	const events = 40
	all := make([]int64, 0, events)
	for i := range int64(events) {
		save(t, pool, w, "a")
		all = append(all, i+1)
	}
	var running atomic.Int32
	handler := func(ctx context.Context, tx pgx.Tx, e Event) error {
		if running.Add(1) != 1 {
			t.Error("two events were handled at the same time")
		}
		defer running.Add(-1)
		time.Sleep(time.Millisecond)
		return record(ctx, tx, e)
	}
	deadline := time.Now().Add(10 * time.Second)
	var wg sync.WaitGroup
	for range 2 {
		worker := NewWorker(pool, map[string]Handler{"a": handler}, quiet())
		wg.Go(func() {
			for len(column(t, pool, "SELECT id FROM outbox_events")) > 0 && time.Now().Before(deadline) {
				if err := worker.RunDue(context.Background()); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	want(t, pool, "both done", all, nil)
}

func TestShutdown(t *testing.T) {
	t.Parallel()
	started, finish := make(chan struct{}, 1), make(chan struct{})
	slow := func(ctx context.Context, tx pgx.Tx, e Event) error {
		started <- struct{}{}
		select {
		case <-finish:
			return record(ctx, tx, e)
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	pool, w := newDB(t)
	save(t, pool, w, "a")
	save(t, pool, w, "a")

	// Out of time: the current event is aborted and kept.
	worker := NewWorker(pool, map[string]Handler{"a": slow}, quiet())
	worker.Start(context.Background())
	<-started
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := worker.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Shutdown = %v, want deadline exceeded", err)
	}
	<-worker.done
	want(t, pool, "aborted", nil, []int64{1, 2})
	if got := column(t, pool, "SELECT attempts::bigint FROM outbox_events ORDER BY id"); !slices.Equal(got, []int64{0, 0}) {
		t.Errorf("attempts = %v; a shutdown is not a failure", got)
	}

	// In time: the current event finishes, and the next one is not started.
	worker = NewWorker(pool, map[string]Handler{"a": slow}, quiet())
	worker.Start(context.Background())
	<-started
	time.AfterFunc(50*time.Millisecond, func() { close(finish) })
	if err := worker.Shutdown(context.Background()); err != nil {
		t.Errorf("Shutdown = %v", err)
	}
	want(t, pool, "finished", []int64{1}, []int64{2})

	if err := NewWorker(pool, nil, quiet()).Shutdown(context.Background()); err != nil {
		t.Errorf("Shutdown of a worker that never started = %v", err)
	}
}

func TestWarnsAboutOldEvents(t *testing.T) {
	t.Parallel()
	pool, w := newDB(t)
	run := func() string {
		var log bytes.Buffer
		worker := NewWorker(pool, nil, slog.New(slog.NewTextHandler(&log, nil)))
		if err := worker.RunDue(context.Background()); err != nil {
			t.Fatal(err)
		}
		return log.String()
	}
	const warning = "outbox events are waiting"
	if got := run(); strings.Contains(got, warning) {
		t.Errorf("empty outbox: %s", got)
	}
	save(t, pool, w, "a")
	if got := run(); strings.Contains(got, warning) {
		t.Errorf("new event: %s", got)
	}
	exec(t, pool, "UPDATE outbox_events SET created_at = now() - interval '61 seconds'")
	if got := run(); !strings.Contains(got, "level=WARN") || !strings.Contains(got, warning) {
		t.Errorf("old event: %s", got)
	}
}
