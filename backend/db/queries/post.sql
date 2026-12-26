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

-- name: ListFeedPosts :many
-- Home feed. For each author, take their newest matching posts from
-- posts_feed_idx, keep the newest overall, and only then load those rows.
-- author_ids must hold only the viewer and the viewer's friends.
SELECT p.id, p.author_id, p.body, p.privacy, p.created_at, p.updated_at, p.edited_at, p.deleted_at
FROM (
    SELECT c.id
    FROM unnest(@author_ids::bigint[]) AS a (id)
    CROSS JOIN LATERAL (
        SELECT posts.id, posts.created_at
        FROM posts
        WHERE posts.author_id = a.id
          AND posts.deleted_at IS NULL
          AND (posts.privacy IN ('public', 'friends') OR posts.author_id = @viewer_id)
        ORDER BY posts.created_at DESC, posts.id DESC
        LIMIT @fetch_limit
    ) AS c
    ORDER BY c.created_at DESC, c.id DESC
    LIMIT @fetch_limit
) AS k
JOIN posts AS p ON p.id = k.id
ORDER BY p.created_at DESC, p.id DESC;

-- name: ListFeedPostsAfter :many
-- The page of ListFeedPosts after the post at (@created_at, @id).
SELECT p.id, p.author_id, p.body, p.privacy, p.created_at, p.updated_at, p.edited_at, p.deleted_at
FROM (
    SELECT c.id
    FROM unnest(@author_ids::bigint[]) AS a (id)
    CROSS JOIN LATERAL (
        SELECT posts.id, posts.created_at
        FROM posts
        WHERE posts.author_id = a.id
          AND posts.deleted_at IS NULL
          AND (posts.privacy IN ('public', 'friends') OR posts.author_id = @viewer_id)
          AND (posts.created_at, posts.id) < (@created_at::timestamptz, @id::bigint)
        ORDER BY posts.created_at DESC, posts.id DESC
        LIMIT @fetch_limit
    ) AS c
    ORDER BY c.created_at DESC, c.id DESC
    LIMIT @fetch_limit
) AS k
JOIN posts AS p ON p.id = k.id
ORDER BY p.created_at DESC, p.id DESC;

-- name: InsertPostMedia :one
-- An uploaded photo that is not attached to a post yet.
INSERT INTO post_media (
    id,
    author_id,
    feed_key,
    feed_width,
    feed_height,
    full_key,
    full_width,
    full_height,
    bytes,
    created_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING *;

-- name: CountRecentUnattachedMedia :one
SELECT count(*)
FROM post_media
WHERE author_id = @author_id
  AND post_id IS NULL
  AND created_at > @since;

-- name: DeleteUnattachedMedia :one
-- Removes a draft photo. A photo attached at the same moment is either
-- attached (no row deleted here) or deleted (the attach claims fewer rows).
DELETE FROM post_media
WHERE id = @id
  AND author_id = @author_id
  AND post_id IS NULL
RETURNING feed_key, full_key;

-- name: AttachMedia :execrows
-- Claims photos for a new post in the order of @media_ids. The caller runs
-- this in the post's transaction and rolls back unless every photo was
-- claimed. A concurrent claim of the same row waits for the other
-- transaction, then sees post_id set and skips it.
UPDATE post_media AS m
SET post_id = @post_id,
    sort_order = o.ord - 1
FROM unnest(@media_ids::bigint[]) WITH ORDINALITY AS o (id, ord)
WHERE m.id = o.id
  AND m.author_id = @author_id
  AND m.post_id IS NULL
  AND m.created_at > @since;

-- name: ListMediaForPosts :many
SELECT *
FROM post_media
WHERE post_id = ANY(@post_ids::bigint[])
ORDER BY post_id, sort_order;

-- name: DeletePostMediaRow :exec
-- After a deleted post's files are gone. Rows whose files could not be
-- deleted are kept so a cleanup job can retry.
DELETE FROM post_media
WHERE id = $1;
