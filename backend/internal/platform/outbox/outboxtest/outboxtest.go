// Package outboxtest helps modules test the events they save.
package outboxtest

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/anhtuta/friendfold/backend/internal/platform/outbox"
)

// ErrSave is what a Failing writer returns.
var ErrSave = errors.New("outboxtest: save failed")

type ids struct {
	n   atomic.Int64
	err error
}

func (i *ids) Next(context.Context) (int64, error) { return i.n.Add(1), i.err }

// NewWriter numbers its events from 1.
func NewWriter() *outbox.Writer { return outbox.NewWriter(&ids{}) }

// Failing cannot save events, so the change they describe must fail too.
func Failing() *outbox.Writer { return outbox.NewWriter(&ids{err: ErrSave}) }

// Saved lists the saved events as "type payload", oldest first.
func Saved(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	rows, err := pool.Query(context.Background(), "SELECT type || ' ' || payload FROM outbox_events ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	events, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return events
}
