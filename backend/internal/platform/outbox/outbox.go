// Package outbox stores events that must not be lost, and hands them to the
// module that handles them (ADR 0014).
//
// A module saves an event in the same transaction as the change it describes.
// The Worker then handles each event and deletes it in one transaction.
package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/anhtuta/friendfold/backend/internal/platform/outbox/sqlc"
)

// Event is one outbox_events row.
type Event struct {
	ID   int64
	Type string
	// Payload is JSON holding IDs only, as strings.
	Payload json.RawMessage
	// Attempts counts the failed attempts so far.
	Attempts int
	// CreatedAt is when the change happened, by the database's clock.
	CreatedAt time.Time

	afterCommit *[]func()
}

// AfterCommit makes the Worker call f once the event's transaction is saved. It
// is for telling others about the change: f is skipped if the attempt fails, and
// lost if the API stops first.
func (e Event) AfterCommit(f func()) {
	*e.afterCommit = append(*e.afterCommit, f)
}

type idGen interface {
	Next(ctx context.Context) (int64, error)
}

// Writer saves events.
type Writer struct {
	ids idGen
}

// NewWriter returns a Writer that takes event IDs from ids.
func NewWriter(ids idGen) *Writer {
	return &Writer{ids: ids}
}

// Save adds an event to tx, which must also hold the change the event
// describes. payload is encoded as JSON and must hold IDs only.
func (w *Writer) Save(ctx context.Context, tx pgx.Tx, eventType string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("outbox encode %s: %w", eventType, err)
	}
	id, err := w.ids.Next(ctx)
	if err != nil {
		return fmt.Errorf("outbox id: %w", err)
	}
	if err := sqlc.New(tx).SaveEvent(ctx, sqlc.SaveEventParams{ID: id, Type: eventType, Payload: body}); err != nil {
		return fmt.Errorf("outbox save %s: %w", eventType, err)
	}
	return nil
}
