-- +goose Up
-- Feature 05: post photos. A row is created at upload, before the post
-- exists, and is attached (post_id + sort_order) when the post is created.
-- Keys follow ADR 0011: post/{token}/feed.jpg and post/{token}/full.jpg.

CREATE TABLE post_media (
    id BIGINT PRIMARY KEY,
    author_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    post_id BIGINT REFERENCES posts (id) ON DELETE CASCADE,
    sort_order INT,
    feed_key TEXT NOT NULL,
    feed_width INT NOT NULL,
    feed_height INT NOT NULL,
    full_key TEXT NOT NULL,
    full_width INT NOT NULL,
    full_height INT NOT NULL,
    bytes INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT post_media_attached_check CHECK ((post_id IS NULL) = (sort_order IS NULL)),
    CONSTRAINT post_media_sort_order_check CHECK (sort_order BETWEEN 0 AND 9),
    CONSTRAINT post_media_sizes_check CHECK (
        feed_width > 0 AND feed_height > 0
        AND full_width > 0 AND full_height > 0
        AND bytes > 0
    ),
    CONSTRAINT post_media_feed_key_key UNIQUE (feed_key),
    CONSTRAINT post_media_full_key_key UNIQUE (full_key)
);

-- One photo per slot; also serves "photos of these posts, in order".
CREATE UNIQUE INDEX post_media_post_order_key
    ON post_media (post_id, sort_order)
    WHERE post_id IS NOT NULL;

-- The 20-recent-unattached limit and a later cleanup job.
CREATE INDEX post_media_unattached_idx
    ON post_media (author_id, created_at)
    WHERE post_id IS NULL;

-- +goose Down
DROP TABLE IF EXISTS post_media;
