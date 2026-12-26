-- +goose Up
-- Feature 07: comments, and replies one level deep. The service makes sure a
-- parent is a top-level comment on the same post. Counts live here, not on
-- posts (ADR 0004). A post without a counts row has 0 comments.

CREATE TABLE comments (
    id BIGINT PRIMARY KEY,
    post_id BIGINT NOT NULL REFERENCES posts (id) ON DELETE CASCADE,
    author_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    parent_id BIGINT REFERENCES comments (id) ON DELETE CASCADE,
    body TEXT NOT NULL,
    -- Live replies. A deleted comment is kept as a placeholder while it has any.
    reply_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL,
    edited_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    -- char_length counts code points, the same unit the service validates.
    CONSTRAINT comments_body_len CHECK (char_length(body) BETWEEN 1 AND 2000),
    CONSTRAINT comments_reply_count_check CHECK (reply_count >= 0)
);

-- Top-level comments of a post, newest first, with placeholders.
CREATE INDEX comments_post_top_idx
    ON comments (post_id, created_at DESC, id DESC)
    WHERE parent_id IS NULL AND (deleted_at IS NULL OR reply_count > 0);

-- Replies to a comment, oldest first.
CREATE INDEX comments_replies_idx
    ON comments (parent_id, created_at, id)
    WHERE parent_id IS NOT NULL AND deleted_at IS NULL;

CREATE TABLE comment_counts (
    post_id BIGINT PRIMARY KEY REFERENCES posts (id) ON DELETE CASCADE,
    comment_count INT NOT NULL,
    CONSTRAINT comment_counts_check CHECK (comment_count >= 0)
);

-- +goose Down
DROP TABLE IF EXISTS comment_counts;
DROP TABLE IF EXISTS comments;
