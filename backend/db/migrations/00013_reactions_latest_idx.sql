-- +goose NO TRANSACTION
-- CONCURRENTLY keeps likes writable while the index builds, and cannot run in a
-- transaction. A failed build leaves an invalid index behind, so the Up section
-- drops a leftover first and is safe to run again.

-- +goose Up
-- Feature 08: finds the latest people who liked a post.
DROP INDEX CONCURRENTLY IF EXISTS reactions_post_latest_idx;
CREATE INDEX CONCURRENTLY reactions_post_latest_idx
    ON reactions (post_id, created_at DESC, user_id);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS reactions_post_latest_idx;
