-- name: InsertPost :one
INSERT INTO posts (
    id,
    author_id,
    body,
    privacy,
    created_at,
    updated_at
) VALUES (
    $1, $2, $3, $4, $5, $5
)
RETURNING id, author_id, body, privacy, created_at, updated_at, edited_at, deleted_at;

-- name: GetLivePost :one
SELECT id, author_id, body, privacy, created_at, updated_at, edited_at, deleted_at
FROM posts
WHERE id = $1
  AND deleted_at IS NULL;

-- name: UpdatePost :one
-- edited_at is passed by the service: it changes only when the body does.
UPDATE posts
SET body = @body,
    privacy = @privacy,
    updated_at = @updated_at,
    edited_at = @edited_at
WHERE id = @id
  AND author_id = @author_id
  AND deleted_at IS NULL
RETURNING id, author_id, body, privacy, created_at, updated_at, edited_at, deleted_at;

-- name: SoftDeletePost :one
UPDATE posts
SET deleted_at = @deleted_at,
    updated_at = @deleted_at
WHERE id = @id
  AND author_id = @author_id
  AND deleted_at IS NULL
RETURNING id, author_id, body, privacy, created_at, updated_at, edited_at, deleted_at;

-- name: ListAuthorPosts :many
SELECT id, author_id, body, privacy, created_at, updated_at, edited_at, deleted_at
FROM posts
WHERE author_id = @author_id
  AND deleted_at IS NULL
  AND privacy = ANY(@privacies::text[])
ORDER BY created_at DESC, id DESC
LIMIT @fetch_limit;

-- name: ListAuthorPostsAfter :many
SELECT id, author_id, body, privacy, created_at, updated_at, edited_at, deleted_at
FROM posts
WHERE author_id = @author_id
  AND deleted_at IS NULL
  AND privacy = ANY(@privacies::text[])
  AND (
    created_at < @created_at
    OR (created_at = @created_at AND id < @id)
  )
ORDER BY created_at DESC, id DESC
LIMIT @fetch_limit;
