-- name: InsertNotification :exec
INSERT INTO notifications (id, recipient_id, type, actor_id, post_id, comment_id, created_at, updated_at)
VALUES (@id, @recipient_id, @type, @actor_id, @post_id, @comment_id, @at, @at);

-- name: UpsertFriendRequest :exec
-- A row left by an earlier request between the two is reused.
INSERT INTO notifications (id, recipient_id, type, actor_id, created_at, updated_at)
VALUES (@id, @recipient_id, 'friend_request', @actor_id, @at, @at)
ON CONFLICT (recipient_id, actor_id) WHERE type = 'friend_request'
DO UPDATE SET read_at = NULL,
              updated_at = GREATEST(notifications.updated_at, EXCLUDED.updated_at);

-- name: UpsertPostLike :exec
-- All likes on one post share a row. A new like marks it unread and moves it up.
INSERT INTO notifications (id, recipient_id, type, post_id, created_at, updated_at)
VALUES (@id, @recipient_id, 'post_like', @post_id, @at, @at)
ON CONFLICT (recipient_id, post_id) WHERE type = 'post_like'
DO UPDATE SET read_at = NULL,
              updated_at = GREATEST(notifications.updated_at, EXCLUDED.updated_at);
