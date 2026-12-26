-- name: AddLike :execrows
-- Adds the like and counts it in one statement. 0 rows: it was already there.
-- A concurrent like by the same user waits for the first, then adds nothing.
WITH added AS (
    INSERT INTO reactions (post_id, user_id, type, created_at)
    VALUES (@post_id, @user_id, 'like', @created_at)
    ON CONFLICT (post_id, user_id) DO NOTHING
    RETURNING post_id
)
INSERT INTO reaction_counts AS c (post_id, like_count)
SELECT added.post_id, 1 FROM added
ON CONFLICT (post_id) DO UPDATE SET like_count = c.like_count + 1;

-- name: RemoveLike :execrows
-- Removes the like and its count in one statement. 0 rows: there was none.
WITH removed AS (
    DELETE FROM reactions
    WHERE reactions.post_id = @post_id
      AND reactions.user_id = @user_id
    RETURNING reactions.post_id
)
UPDATE reaction_counts AS c
SET like_count = c.like_count - 1
FROM removed
WHERE c.post_id = removed.post_id;

-- name: HasLike :one
SELECT EXISTS (
    SELECT 1 FROM reactions
    WHERE post_id = @post_id AND user_id = @user_id
);

-- name: HasLikeByOthers :one
SELECT EXISTS (
    SELECT 1 FROM reactions
    WHERE post_id = @post_id AND user_id <> @author_id
);

-- name: LikesForPosts :many
-- Posts that never had a like have no row.
SELECT
    c.post_id,
    c.like_count,
    EXISTS (
        SELECT 1 FROM reactions AS r
        WHERE r.post_id = c.post_id
          AND r.user_id = @viewer_id
    ) AS liked_by_me
FROM reaction_counts AS c
WHERE c.post_id = ANY(@post_ids::bigint[]);

-- name: LatestLikers :many
-- For each post: the latest per_post people who like it, newest first, and how
-- many like it, both without author_id. Posts that never had a like have no row.
SELECT
    c.post_id,
    (c.like_count - (
        SELECT count(*) FROM reactions AS own
        WHERE own.post_id = c.post_id AND own.user_id = @author_id
    ))::int AS others,
    ARRAY(
        SELECT r.user_id FROM reactions AS r
        WHERE r.post_id = c.post_id AND r.user_id <> @author_id
        ORDER BY r.created_at DESC, r.user_id
        LIMIT @per_post
    )::bigint[] AS latest
FROM reaction_counts AS c
WHERE c.post_id = ANY(@post_ids::bigint[]);
