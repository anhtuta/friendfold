-- name: GetComment :one
-- Deleted comments too; the caller decides what they mean.
SELECT * FROM comments WHERE id = $1;

-- name: IsLiveComment :one
SELECT EXISTS (
    SELECT 1 FROM comments WHERE id = $1 AND deleted_at IS NULL
);

-- name: LockLiveTopComment :one
-- Holds the parent while a reply is added, so it cannot be deleted meanwhile.
SELECT id FROM comments
WHERE id = $1 AND parent_id IS NULL AND deleted_at IS NULL
FOR UPDATE;

-- name: LockComment :one
SELECT id FROM comments WHERE id = $1 FOR UPDATE;

-- name: InsertComment :one
INSERT INTO comments (id, post_id, author_id, parent_id, body, created_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: UpdateCommentBody :one
UPDATE comments
SET body = @body,
    edited_at = @edited_at
WHERE id = @id
  AND author_id = @author_id
  AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteComment :execrows
UPDATE comments
SET deleted_at = @deleted_at
WHERE id = @id
  AND deleted_at IS NULL;

-- name: AddToReplyCount :exec
UPDATE comments
SET reply_count = reply_count + @delta
WHERE id = @id;

-- name: CountNewComment :exec
INSERT INTO comment_counts AS c (post_id, comment_count)
VALUES ($1, 1)
ON CONFLICT (post_id) DO UPDATE SET comment_count = c.comment_count + 1;

-- name: UncountComment :exec
UPDATE comment_counts
SET comment_count = comment_count - 1
WHERE post_id = $1;

-- name: CommentCountsForPosts :many
-- Posts that never had a comment have no row.
SELECT post_id, comment_count
FROM comment_counts
WHERE post_id = ANY(@post_ids::bigint[]);

-- name: ListTopComments :many
SELECT * FROM comments
WHERE post_id = @post_id
  AND parent_id IS NULL
  AND (deleted_at IS NULL OR reply_count > 0)
ORDER BY created_at DESC, id DESC
LIMIT @fetch_limit;

-- name: ListTopCommentsAfter :many
SELECT * FROM comments
WHERE post_id = @post_id
  AND parent_id IS NULL
  AND (deleted_at IS NULL OR reply_count > 0)
  AND (created_at, id) < (@created_at::timestamptz, @id::bigint)
ORDER BY created_at DESC, id DESC
LIMIT @fetch_limit;

-- name: ListReplies :many
SELECT * FROM comments
WHERE parent_id = @parent_id::bigint
  AND deleted_at IS NULL
ORDER BY created_at, id
LIMIT @fetch_limit;

-- name: ListRepliesAfter :many
SELECT * FROM comments
WHERE parent_id = @parent_id::bigint
  AND deleted_at IS NULL
  AND (created_at, id) > (@created_at::timestamptz, @id::bigint)
ORDER BY created_at, id
LIMIT @fetch_limit;

-- name: FirstReplies :many
-- The first per_parent replies of each parent, however many it has.
SELECT r.*
FROM unnest(@parent_ids::bigint[]) AS p(id)
CROSS JOIN LATERAL (
    SELECT c.* FROM comments AS c
    WHERE c.parent_id = p.id
      AND c.deleted_at IS NULL
    ORDER BY c.created_at, c.id
    LIMIT @per_parent
) AS r
ORDER BY r.parent_id, r.created_at, r.id;
