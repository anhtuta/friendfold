-- name: SaveEvent :exec
INSERT INTO outbox_events (id, type, payload, next_attempt_at, created_at)
VALUES (@id, @type, @payload, now(), now());

-- name: TryLockOutbox :one
-- One lock for all events, held until the transaction ends (ADR 0014).
SELECT pg_try_advisory_xact_lock(@key);

-- name: NextDueEvent :one
SELECT * FROM outbox_events
WHERE next_attempt_at <= now()
ORDER BY next_attempt_at, id
LIMIT 1;

-- name: DeleteEvent :exec
DELETE FROM outbox_events WHERE id = $1;

-- name: PostponeEvent :exec
-- Does nothing if another worker has handled or postponed the event since.
UPDATE outbox_events
SET attempts = attempts + 1,
    next_attempt_at = now() + @delay::interval
WHERE id = @id
  AND attempts = @attempts;

-- name: OldestEventAge :one
-- IDs are ordered by time, so the primary key finds the oldest event. Zero
-- when there is none.
SELECT COALESCE((
    SELECT EXTRACT(EPOCH FROM now() - created_at)
    FROM outbox_events
    ORDER BY id
    LIMIT 1
), 0)::float8 AS seconds;
