-- Checks what seed.sql loaded. Each row of the list is a rule from
-- docs/features/11-local-dev-tooling.md and whether it holds. Fails if any does not.
\set ON_ERROR_STOP on
\pset footer off
SET timezone = 'UTC';
SET work_mem = '256MB';
SET max_parallel_workers_per_gather = 0;
SET jit = off;
-- Every check reads whole tables. NOT EXISTS alone makes Postgres expect an early
-- match and pick nested loops, which take hours when there is none.
SET enable_nestloop = off;
SET client_min_messages = warning;

CREATE TEMP TABLE likes_now AS SELECT post_id, count(*) AS n FROM reactions GROUP BY post_id;
CREATE TEMP TABLE comments_now AS SELECT post_id, count(*) AS n FROM comments GROUP BY post_id;
CREATE TEMP TABLE friends_now AS SELECT user_id, count(*) AS n FROM friendships GROUP BY user_id;

CREATE TEMP TABLE checks AS
SELECT * FROM (VALUES
    ('10,000 users, each with a profile',
        (SELECT count(*) = 10000 AND count(p.user_id) = 10000 FROM users AS u LEFT JOIN profiles AS p ON p.user_id = u.id)),
    ('100,000 posts, each by a user who had joined',
        (SELECT count(*) = 100000 AND bool_and(p.created_at >= u.created_at) IS TRUE FROM posts AS p LEFT JOIN users AS u ON u.id = p.author_id)),
    ('every post has 1 to 1,000 likes, and the totals are right',
        (SELECT count(*) = 100000 AND bool_and(l.n BETWEEN 1 AND 1000 AND l.n = c.like_count) IS TRUE
         FROM posts AS p LEFT JOIN likes_now AS l ON l.post_id = p.id LEFT JOIN reaction_counts AS c ON c.post_id = p.id
         HAVING count(l.n) = 100000 AND count(c.like_count) = 100000)),
    ('every post has 1 to 1,000 comments, and the totals are right',
        (SELECT count(*) = 100000 AND bool_and(l.n BETWEEN 1 AND 1000 AND l.n = c.comment_count) IS TRUE
         FROM posts AS p LEFT JOIN comments_now AS l ON l.post_id = p.id LEFT JOIN comment_counts AS c ON c.post_id = p.id
         HAVING count(l.n) = 100000 AND count(c.comment_count) = 100000)),
    ('reply totals are right',
        NOT EXISTS (SELECT 1 FROM comments AS c
            LEFT JOIN (SELECT parent_id, count(*) AS n FROM comments WHERE parent_id IS NOT NULL GROUP BY parent_id) AS r ON r.parent_id = c.id
            WHERE c.reply_count <> coalesce(r.n, 0))),
    ('replies follow a top-level comment on the same post',
        NOT EXISTS (SELECT 1 FROM comments AS r LEFT JOIN comments AS t ON t.id = r.parent_id
            WHERE r.parent_id IS NOT NULL
              AND (t.id IS NULL OR t.parent_id IS NOT NULL OR t.post_id <> r.post_id OR t.created_at > r.created_at))),
    ('likes come from people who had joined and can see the post',
        NOT EXISTS (SELECT 1 FROM reactions AS r
            LEFT JOIN posts AS p ON p.id = r.post_id
            LEFT JOIN users AS u ON u.id = r.user_id
            LEFT JOIN friendships AS f ON f.user_id = p.author_id AND f.friend_id = r.user_id
            WHERE p.id IS NULL OR u.id IS NULL OR r.created_at < p.created_at OR r.created_at < u.created_at
              OR (p.author_id <> r.user_id AND (p.privacy = 'only_me'
                OR (p.privacy = 'friends' AND (f.user_id IS NULL OR r.created_at < f.created_at)))))),
    ('comments come from people who had joined and can see the post',
        NOT EXISTS (SELECT 1 FROM comments AS r
            LEFT JOIN posts AS p ON p.id = r.post_id
            LEFT JOIN users AS u ON u.id = r.author_id
            LEFT JOIN friendships AS f ON f.user_id = p.author_id AND f.friend_id = r.author_id
            WHERE p.id IS NULL OR u.id IS NULL OR r.created_at < p.created_at OR r.created_at < u.created_at
              OR (p.author_id <> r.author_id AND (p.privacy = 'only_me'
                OR (p.privacy = 'friends' AND (f.user_id IS NULL OR r.created_at < f.created_at)))))),
    ('friendships go both ways, and nobody has over 5,000',
        NOT EXISTS (SELECT 1 FROM friendships AS f LEFT JOIN friendships AS g ON g.user_id = f.friend_id AND g.friend_id = f.user_id
            WHERE g.created_at IS DISTINCT FROM f.created_at)
        AND (SELECT max(n) <= 5000 FROM friends_now)),
    ('friendships start after both people joined, and references exist',
        NOT EXISTS (SELECT 1 FROM friendships AS f LEFT JOIN users AS u ON u.id = f.user_id
            WHERE u.id IS NULL OR f.created_at < u.created_at)),
    ('one accepted request per friendship',
        (SELECT count(*) FROM friend_requests WHERE status = 'accepted') = (SELECT count(*) / 2 FROM friendships)
        AND NOT EXISTS (SELECT 1 FROM friend_requests AS r LEFT JOIN friendships AS f ON f.user_id = r.from_user_id AND f.friend_id = r.to_user_id
            WHERE (r.status = 'accepted') <> (f.user_id IS NOT NULL))),
    ('at most 20 pending requests per sender',
        (SELECT max(n) <= 20 FROM (SELECT count(*) AS n FROM friend_requests WHERE status = 'pending' GROUP BY from_user_id) AS s)),
    ('blocked people are not friends and do not interact',
        (SELECT count(*) > 100 FROM blocks)
        AND NOT EXISTS (SELECT 1 FROM blocks AS b JOIN friendships AS f ON f.user_id = b.blocker_id AND f.friend_id = b.blocked_id)
        AND NOT EXISTS (
            SELECT 1 FROM (SELECT blocker_id AS a, blocked_id AS b FROM blocks UNION ALL SELECT blocked_id, blocker_id FROM blocks) AS x
            JOIN posts AS p ON p.author_id = x.a
            WHERE EXISTS (SELECT 1 FROM reactions AS r WHERE r.post_id = p.id AND r.user_id = x.b)
        )
        AND NOT EXISTS (
            SELECT 1 FROM (SELECT blocker_id AS a, blocked_id AS b FROM blocks UNION ALL SELECT blocked_id, blocker_id FROM blocks) AS x
            JOIN comments AS c ON c.author_id = x.b
            JOIN posts AS p ON p.id = c.post_id AND p.author_id = x.a
        )),
    ('the newest 3,000 posts are public and have the most likes and comments',
        (SELECT bool_and(privacy = 'public') AND min(l.like_count) > 400 AND min(c.comment_count) > 400
         FROM (SELECT * FROM posts ORDER BY created_at DESC LIMIT 3000) AS p
         JOIN reaction_counts AS l ON l.post_id = p.id JOIN comment_counts AS c ON c.post_id = p.id)
        AND (SELECT max(l.like_count) <= 400 AND max(c.comment_count) <= 400
         FROM (SELECT * FROM posts ORDER BY created_at DESC OFFSET 3000) AS p
         JOIN reaction_counts AS l ON l.post_id = p.id JOIN comment_counts AS c ON c.post_id = p.id)),
    ('user1 to user100 have the most friends',
        (SELECT min(n) FILTER (WHERE user_id <= 100) >= 500 AND min(n) FILTER (WHERE user_id <= 100) > max(n) FILTER (WHERE user_id > 100) FROM friends_now)),
    ('user1 to user100 have the most posts',
        (SELECT min(n) FILTER (WHERE author_id <= 100) > max(n) FILTER (WHERE author_id > 100)
         FROM (SELECT author_id, count(*) AS n FROM posts GROUP BY author_id) AS a)),
    ('user1 to user100 have notifications of every type, some unread',
        (SELECT count(*) = 100 AND min(types) = 5 AND min(unread) > 0
         FROM (SELECT recipient_id, count(DISTINCT type) AS types, count(*) FILTER (WHERE read_at IS NULL) AS unread
               FROM notifications WHERE recipient_id <= 100 GROUP BY recipient_id) AS n)),
    ('notifications point to real rows',
        NOT EXISTS (SELECT 1 FROM notifications AS n
            LEFT JOIN users AS r ON r.id = n.recipient_id LEFT JOIN users AS a ON a.id = n.actor_id
            LEFT JOIN posts AS p ON p.id = n.post_id LEFT JOIN comments AS c ON c.id = n.comment_id
            WHERE r.id IS NULL
              OR (n.actor_id IS NOT NULL AND a.id IS NULL)
              OR (n.post_id IS NOT NULL AND p.id IS NULL)
              OR (n.comment_id IS NOT NULL AND (c.id IS NULL OR c.author_id <> n.actor_id OR c.post_id <> n.post_id)))),
    ('dates are from 2010 to now',
        (SELECT min(created_at) >= '2010-01-01' AND max(created_at) <= now() FROM users)
        AND (SELECT max(greatest(created_at, updated_at)) <= now() FROM posts)
        AND (SELECT max(created_at) <= now() FROM reactions)
        AND (SELECT max(created_at) <= now() FROM comments)
        AND (SELECT max(greatest(created_at, responded_at)) <= now() FROM friend_requests)
        AND (SELECT max(created_at) <= now() FROM blocks)
        AND (SELECT max(greatest(updated_at, read_at)) <= now() FROM notifications))
) AS c (rule, ok);

SELECT CASE WHEN ok THEN 'ok' ELSE 'FAILED' END AS result, rule FROM checks;

SELECT relname AS "table", to_char(n_live_tup, 'FM999,999,999') AS "rows (about)", pg_size_pretty(pg_total_relation_size(relid)) AS size
FROM pg_stat_user_tables
WHERE schemaname = 'public' AND n_live_tup > 0
ORDER BY pg_total_relation_size(relid) DESC;
SELECT pg_size_pretty(pg_database_size(current_database())) AS "database size";

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM checks WHERE ok IS NOT TRUE) THEN
        RAISE EXCEPTION 'the seeded data breaks % rule(s), see FAILED above', (SELECT count(*) FROM checks WHERE ok IS NOT TRUE);
    END IF;
END $$;
