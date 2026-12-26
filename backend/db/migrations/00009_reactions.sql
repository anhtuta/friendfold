-- +goose Up
-- Feature 07: likes. Counts live here, not on posts, so a like never writes to
-- the post module's table (ADR 0004). A post without a counts row has 0 likes.

CREATE TABLE reactions (
    post_id BIGINT NOT NULL REFERENCES posts (id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    type TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    -- One reaction per user per post.
    PRIMARY KEY (post_id, user_id),
    CONSTRAINT reactions_type_check CHECK (type = 'like')
);

CREATE TABLE reaction_counts (
    post_id BIGINT PRIMARY KEY REFERENCES posts (id) ON DELETE CASCADE,
    like_count INT NOT NULL,
    CONSTRAINT reaction_counts_like_check CHECK (like_count >= 0)
);

-- +goose Down
DROP TABLE IF EXISTS reaction_counts;
DROP TABLE IF EXISTS reactions;
