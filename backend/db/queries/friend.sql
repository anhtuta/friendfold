-- name: InsertFriendRequest :one
-- No row: the pair already has a pending request in this direction.
INSERT INTO friend_requests (
    id,
    from_user_id,
    to_user_id,
    status,
    created_at,
    responded_at
) VALUES (
    $1, $2, $3, $4, $5, $6
)
ON CONFLICT (from_user_id, to_user_id) WHERE status = 'pending' DO NOTHING
RETURNING id, from_user_id, to_user_id, status, created_at, responded_at;

-- name: GetFriendRequestByID :one
SELECT id, from_user_id, to_user_id, status, created_at, responded_at
FROM friend_requests
WHERE id = $1;

-- name: GetPendingByPair :one
SELECT id, from_user_id, to_user_id, status, created_at, responded_at
FROM friend_requests
WHERE from_user_id = $1
  AND to_user_id = $2
  AND status = 'pending';

-- name: RespondToPendingRequest :one
UPDATE friend_requests
SET status = $2, responded_at = $3
WHERE id = $1
  AND status = 'pending'
RETURNING id, from_user_id, to_user_id, status, created_at, responded_at;

-- name: CancelPendingBetween :many
UPDATE friend_requests
SET status = 'cancelled', responded_at = $3
WHERE status = 'pending'
  AND (
    (from_user_id = $1 AND to_user_id = $2)
    OR (from_user_id = $2 AND to_user_id = $1)
  )
RETURNING id, from_user_id, to_user_id, status, created_at, responded_at;

-- name: CountPendingOutgoing :one
SELECT COUNT(*)::bigint
FROM friend_requests
WHERE from_user_id = $1
  AND status = 'pending';

-- name: ListIncomingPending :many
SELECT id, from_user_id, to_user_id, status, created_at, responded_at
FROM friend_requests
WHERE to_user_id = $1
  AND status = 'pending'
ORDER BY created_at DESC, id DESC
LIMIT $2;

-- name: ListIncomingPendingAfter :many
SELECT id, from_user_id, to_user_id, status, created_at, responded_at
FROM friend_requests
WHERE to_user_id = @to_user_id
  AND status = 'pending'
  AND (
    created_at < @created_at
    OR (created_at = @created_at AND id < @id)
  )
ORDER BY created_at DESC, id DESC
LIMIT @fetch_limit;

-- name: ListOutgoingPending :many
SELECT id, from_user_id, to_user_id, status, created_at, responded_at
FROM friend_requests
WHERE from_user_id = $1
  AND status = 'pending'
ORDER BY created_at DESC, id DESC
LIMIT $2;

-- name: ListOutgoingPendingAfter :many
SELECT id, from_user_id, to_user_id, status, created_at, responded_at
FROM friend_requests
WHERE from_user_id = @from_user_id
  AND status = 'pending'
  AND (
    created_at < @created_at
    OR (created_at = @created_at AND id < @id)
  )
ORDER BY created_at DESC, id DESC
LIMIT @fetch_limit;

-- name: InsertFriendship :one
INSERT INTO friendships (user_id, friend_id, created_at)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, friend_id) DO NOTHING
RETURNING user_id, friend_id, created_at;

-- name: GetFriendship :one
SELECT user_id, friend_id, created_at
FROM friendships
WHERE user_id = $1
  AND friend_id = $2;

-- name: DeleteFriendshipPair :exec
DELETE FROM friendships
WHERE (user_id = $1 AND friend_id = $2)
   OR (user_id = $2 AND friend_id = $1);

-- name: CountFriends :one
SELECT COUNT(*)::bigint
FROM friendships
WHERE user_id = $1;

-- name: ListFriends :many
SELECT user_id, friend_id, created_at
FROM friendships
WHERE user_id = $1
ORDER BY created_at DESC, friend_id DESC
LIMIT $2;

-- name: ListFriendsAfter :many
SELECT user_id, friend_id, created_at
FROM friendships
WHERE user_id = @user_id
  AND (
    created_at < @created_at
    OR (created_at = @created_at AND friend_id < @friend_id)
  )
ORDER BY created_at DESC, friend_id DESC
LIMIT @fetch_limit;

-- name: InsertBlock :one
INSERT INTO blocks (blocker_id, blocked_id, created_at)
VALUES ($1, $2, $3)
ON CONFLICT (blocker_id, blocked_id) DO NOTHING
RETURNING blocker_id, blocked_id, created_at;

-- name: GetBlock :one
SELECT blocker_id, blocked_id, created_at
FROM blocks
WHERE blocker_id = $1
  AND blocked_id = $2;

-- name: DeleteBlock :one
DELETE FROM blocks
WHERE blocker_id = $1
  AND blocked_id = $2
RETURNING blocker_id, blocked_id, created_at;

-- name: ListBlocks :many
SELECT blocker_id, blocked_id, created_at
FROM blocks
WHERE blocker_id = $1
ORDER BY created_at DESC, blocked_id DESC
LIMIT $2;

-- name: ListBlocksAfter :many
SELECT blocker_id, blocked_id, created_at
FROM blocks
WHERE blocker_id = @blocker_id
  AND (
    created_at < @created_at
    OR (created_at = @created_at AND blocked_id < @blocked_id)
  )
ORDER BY created_at DESC, blocked_id DESC
LIMIT @fetch_limit;

-- name: ListFriendIDs :many
-- Everyone user_id is friends with, newest first, without anyone who has
-- blocked them or whom they have blocked.
SELECT f.friend_id
FROM friendships AS f
WHERE f.user_id = @user_id
  AND NOT EXISTS (
    SELECT 1 FROM blocks AS b
    WHERE b.blocker_id = f.user_id AND b.blocked_id = f.friend_id
  )
  AND NOT EXISTS (
    SELECT 1 FROM blocks AS b
    WHERE b.blocker_id = f.friend_id AND b.blocked_id = f.user_id
  )
ORDER BY f.created_at DESC, f.friend_id DESC
LIMIT @fetch_limit;

-- name: ListBlockedAmong :many
-- Which of other_ids are in a block with user_id, in either direction.
SELECT b.blocked_id AS user_id
FROM blocks AS b
WHERE b.blocker_id = @user_id
  AND b.blocked_id = ANY(@other_ids::bigint[])
UNION
SELECT b.blocker_id
FROM blocks AS b
WHERE b.blocked_id = @user_id
  AND b.blocker_id = ANY(@other_ids::bigint[]);
