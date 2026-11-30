-- +goose Up
-- Feature 04: friend requests, dual-row friendships, and one-way blocks.
-- Graph reads always go through user_id / from_user_id / blocker_id (shard keys).

CREATE TABLE friend_requests (
    id BIGINT PRIMARY KEY,
    from_user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    to_user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    responded_at TIMESTAMPTZ,
    CONSTRAINT friend_requests_status_check CHECK (
        status IN ('pending', 'accepted', 'declined', 'cancelled')
    ),
    CONSTRAINT friend_requests_not_self CHECK (from_user_id <> to_user_id)
);

CREATE UNIQUE INDEX friend_requests_pending_pair
    ON friend_requests (from_user_id, to_user_id)
    WHERE status = 'pending';

CREATE INDEX friend_requests_incoming_pending
    ON friend_requests (to_user_id, created_at DESC, id DESC)
    WHERE status = 'pending';

CREATE INDEX friend_requests_outgoing_pending
    ON friend_requests (from_user_id, created_at DESC, id DESC)
    WHERE status = 'pending';

CREATE TABLE friendships (
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    friend_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, friend_id),
    CONSTRAINT friendships_not_self CHECK (user_id <> friend_id)
);

CREATE INDEX friendships_user_created_idx
    ON friendships (user_id, created_at DESC, friend_id DESC);

CREATE TABLE blocks (
    blocker_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    blocked_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (blocker_id, blocked_id),
    CONSTRAINT blocks_not_self CHECK (blocker_id <> blocked_id)
);

CREATE INDEX blocks_blocked_idx ON blocks (blocked_id);

-- +goose Down
DROP TABLE IF EXISTS blocks;
DROP TABLE IF EXISTS friendships;
DROP TABLE IF EXISTS friend_requests;
