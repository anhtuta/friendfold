-- +goose NO TRANSACTION
-- CONCURRENTLY keeps posts writable while the index builds, and cannot run in
-- a transaction. A failed build leaves an invalid index behind, so each
-- section drops a leftover first and is safe to run again.

-- +goose Up
-- Feature 06: serves the home feed and profile timelines. privacy is included
-- so a page can be chosen from the index alone.
DROP INDEX CONCURRENTLY IF EXISTS posts_feed_idx;
CREATE INDEX CONCURRENTLY posts_feed_idx
    ON posts (author_id, created_at DESC, id DESC) INCLUDE (privacy)
    WHERE deleted_at IS NULL;
DROP INDEX CONCURRENTLY IF EXISTS posts_author_created_idx;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS posts_author_created_idx;
CREATE INDEX CONCURRENTLY posts_author_created_idx
    ON posts (author_id, created_at DESC, id DESC)
    WHERE deleted_at IS NULL;
DROP INDEX CONCURRENTLY IF EXISTS posts_feed_idx;
