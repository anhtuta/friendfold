-- +goose Up
-- Feature 08: notifications. recipient_id is the shard key.

CREATE TABLE notifications (
    id BIGINT PRIMARY KEY,
    recipient_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    type TEXT NOT NULL,
    -- NULL for post_like, whose names are looked up when it is read.
    actor_id BIGINT REFERENCES users (id) ON DELETE CASCADE,
    post_id BIGINT REFERENCES posts (id) ON DELETE CASCADE,
    comment_id BIGINT REFERENCES comments (id) ON DELETE CASCADE,
    read_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    -- Latest activity. Marking as read does not change it.
    updated_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT notifications_type_check CHECK (
        type IN ('friend_request', 'friend_accept', 'post_like', 'post_comment', 'comment_reply')
    ),
    CONSTRAINT notifications_columns_check CHECK (
        CASE
            WHEN type IN ('friend_request', 'friend_accept')
                THEN actor_id IS NOT NULL AND post_id IS NULL AND comment_id IS NULL
            WHEN type = 'post_like'
                THEN actor_id IS NULL AND post_id IS NOT NULL AND comment_id IS NULL
            ELSE actor_id IS NOT NULL AND post_id IS NOT NULL AND comment_id IS NOT NULL
        END
    ),
    CONSTRAINT notifications_not_self CHECK (actor_id <> recipient_id)
);

-- The list, latest activity first.
CREATE INDEX notifications_recipient_idx
    ON notifications (recipient_id, updated_at DESC, id DESC);

-- The unread count.
CREATE INDEX notifications_unread_idx
    ON notifications (recipient_id)
    WHERE read_at IS NULL;

-- One notification for all likes on a post.
CREATE UNIQUE INDEX notifications_like_key
    ON notifications (recipient_id, post_id)
    WHERE type = 'post_like';

CREATE UNIQUE INDEX notifications_request_key
    ON notifications (recipient_id, actor_id)
    WHERE type = 'friend_request';

-- Removal when a post or comment is deleted.
CREATE INDEX notifications_post_idx
    ON notifications (post_id)
    WHERE post_id IS NOT NULL;

CREATE INDEX notifications_comment_idx
    ON notifications (comment_id)
    WHERE comment_id IS NOT NULL;

-- +goose Down
DROP TABLE IF EXISTS notifications;
