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

-- name: RemoveFriendRequest :many
DELETE FROM notifications
WHERE type = 'friend_request' AND recipient_id = @recipient_id AND actor_id = @actor_id
RETURNING recipient_id;

-- name: RemovePostLike :many
DELETE FROM notifications
WHERE type = 'post_like' AND recipient_id = @recipient_id AND post_id = @post_id
RETURNING recipient_id;

-- name: RemoveByPost :many
DELETE FROM notifications WHERE post_id = @post_id
RETURNING recipient_id;

-- name: RemoveByComment :many
DELETE FROM notifications WHERE comment_id = @comment_id
RETURNING recipient_id;

-- name: RemoveBetween :many
-- What two people have about each other, up to a time. Like notifications name
-- nobody, so they stay.
DELETE FROM notifications
WHERE updated_at <= @until
  AND (
    (recipient_id = @user_a::bigint AND actor_id = @user_b::bigint)
    OR (recipient_id = @user_b::bigint AND actor_id = @user_a::bigint)
  )
RETURNING recipient_id;

-- name: ListNotifications :many
SELECT * FROM notifications
WHERE recipient_id = @recipient_id
ORDER BY updated_at DESC, id DESC
LIMIT @fetch_limit;

-- name: ListNotificationsAfter :many
SELECT * FROM notifications
WHERE recipient_id = @recipient_id
  AND (updated_at, id) < (@updated_at::timestamptz, @id::bigint)
ORDER BY updated_at DESC, id DESC
LIMIT @fetch_limit;

-- name: CountUnread :one
-- Stops counting at max_count.
SELECT count(*) FROM (
    SELECT 1 FROM notifications
    WHERE recipient_id = @recipient_id AND read_at IS NULL
    LIMIT @max_count
) AS unread;

-- name: MarkRead :execrows
-- Keeps the time it was first read. 0 rows: it is missing or someone else's.
UPDATE notifications
SET read_at = COALESCE(read_at, now())
WHERE id = @id AND recipient_id = @recipient_id;

-- name: MarkAllRead :exec
UPDATE notifications
SET read_at = now()
WHERE recipient_id = @recipient_id AND read_at IS NULL;
