-- +goose Up
-- Feature 08: events waiting to be handled (ADR 0014). Handled events are
-- deleted. Times come from now(), so every API replica uses the same clock.

CREATE TABLE outbox_events (
    id BIGINT PRIMARY KEY,
    type TEXT NOT NULL,
    -- IDs only, as strings.
    payload JSONB NOT NULL,
    -- Failed attempts.
    attempts INT NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX outbox_events_due_idx ON outbox_events (next_attempt_at, id);

-- +goose Down
DROP TABLE IF EXISTS outbox_events;
