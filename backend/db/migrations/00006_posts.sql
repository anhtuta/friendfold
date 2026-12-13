-- +goose Up
-- Feature 05: posts. author_id is the shard key; every read that can
-- includes it. Photos (post_media) arrive in a later migration.

CREATE TABLE posts (
    id BIGINT PRIMARY KEY,
    author_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    body TEXT NOT NULL DEFAULT '',
    privacy TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    edited_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT posts_privacy_check CHECK (privacy IN ('public', 'friends', 'only_me')),
    -- char_length counts code points, the same unit the service validates.
    CONSTRAINT posts_body_len CHECK (char_length(body) <= 5000)
);

CREATE INDEX posts_author_created_idx
    ON posts (author_id, created_at DESC, id DESC)
    WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS posts;
