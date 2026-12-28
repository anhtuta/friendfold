-- Fills a freshly migrated friendfold_test. Run it with seed.sh, not directly.
-- What the data looks like, and why: docs/features/11-local-dev-tooling.md.
--
-- Everything is built in temporary tables first. IDs are small numbers in date
-- order, because Snowflake time starts in 2026. The API's own IDs are far larger.
-- user1 to user100 are the "heavy" users, who have the most of everything.
\set ON_ERROR_STOP on
\set users 10000
\set heavy 100
\set posts 100000
-- The newest posts, which have the most likes and comments.
\set hot 3000

SET timezone = 'UTC';
-- Skips foreign key checks, which makes the load much faster. verify.sql checks
-- the references instead.
SET session_replication_role = replica;
SET synchronous_commit = off;
SET work_mem = '256MB';
SET maintenance_work_mem = '256MB';
-- Parallel work can run out of shared memory in Docker.
SET max_parallel_workers_per_gather = 0;
SET max_parallel_maintenance_workers = 0;
SET client_min_messages = warning;

-- The same random numbers on every run.
SELECT setseed(0.42) \g /dev/null
SELECT timestamptz '2010-01-01' AS t0, now() AS t1,
    extract(epoch FROM now() - timestamptz '2010-01-01') AS span \gset

-- A random whole number from 1 to n.
CREATE FUNCTION pg_temp.pick(n INT) RETURNS INT LANGUAGE sql VOLATILE
RETURN 1 + floor(random() * n)::int;

-- How many users had joined by t. Users join in ID order.
CREATE FUNCTION pg_temp.users_at(t TIMESTAMPTZ) RETURNS INT LANGUAGE sql STABLE
RETURN greatest(1, least(:users, floor(
    power(extract(epoch FROM t - :'t0'::timestamptz)::float8 / (:span - 86400), 1 / 0.7) * :users
)::int));

-- A moment soon after lo, but never in the future.
CREATE FUNCTION pg_temp.soon(lo TIMESTAMPTZ, mean INTERVAL) RETURNS TIMESTAMPTZ LANGUAGE plpgsql VOLATILE AS $$
DECLARE
    at TIMESTAMPTZ := lo - ln(1 - random()) * mean;
BEGIN
    IF at < now() THEN
        RETURN at;
    END IF;
    RETURN lo + random() * (now() - lo);
END $$;

BEGIN;

\echo Users
CREATE TEMP TABLE seed_users AS
SELECT n AS id,
    :'t0'::timestamptz + power((n - 1)::float8 / :users, 0.7) * (:span - 86400) * interval '1 second' AS joined
FROM generate_series(1, :users) AS n;
ALTER TABLE seed_users ADD PRIMARY KEY (id);

INSERT INTO users (id, email, email_verified_at, password_hash, display_name, date_of_birth, terms_accepted_at, created_at, updated_at)
SELECT id, 'user' || id || '@example.com', joined + interval '5 minutes',
    -- argon2id hash of password123.
    '$argon2id$v=19$m=19456,t=2,p=1$ZnJpZW5kZm9sZC1zZWVkIQ$qoleRMlkVMrInYuqt7HGJt7kWJJwW8v7j32QY/CtDa0',
    f.names[pg_temp.pick(cardinality(f.names))] || ' ' || l.names[pg_temp.pick(cardinality(l.names))],
    (joined - interval '18 years' - random() * interval '40 years')::date,
    joined, joined, joined
FROM seed_users,
    (SELECT ARRAY['Alice','An','Anna','Ben','Binh','Carlos','Chi','Chloe','Daniel','Diego','Dung','Elena','Emma','Ethan','Fatima','Grace','Ha','Hana','Hugo','Huy','Ivan','Jack','James','Julia','Kai','Khanh','Lan','Leo','Liam','Linh','Lucas','Maria','Maya','Mia','Minh','Nam','Nga','Noah','Nora','Olivia','Omar','Phuong','Priya','Quang','Rosa','Sam','Sofia','Thao','Tom','Trang','Tuan','Victor','Yuki','Zoe'] AS names) AS f,
    (SELECT ARRAY['Allen','Baker','Bui','Carter','Chen','Clark','Costa','Dang','Diaz','Do','Evans','Fischer','Garcia','Green','Hall','Ho','Hoang','Ito','Jones','Khan','Kim','King','Le','Lee','Lopez','Martin','Meyer','Mori','Ngo','Nguyen','Novak','Park','Patel','Pham','Phan','Reyes','Rossi','Sato','Silva','Singh','Smith','Tran','Vo','Vu','Walker','Wang','White','Wilson','Wong','Young'] AS names) AS l
ORDER BY id;

INSERT INTO profiles (user_id, username, username_changed_at, bio, created_at, updated_at)
SELECT id, 'user' || id, joined,
    CASE WHEN id <= :heavy OR random() < 0.6 THEN b.texts[pg_temp.pick(cardinality(b.texts))] ELSE '' END,
    joined, joined
FROM seed_users,
    (SELECT ARRAY['Coffee first, then everything else.','Runner, reader, weekend cook.','Taking photos of ordinary days.','Trying to keep my plants alive.','Teacher by day, gamer by night.','Always planning the next trip.','Two cats and too many books.','Learning guitar, slowly.','Software, bikes, and noodles.','Here for my friends and family.','Building small things that work.','Rainy days and old films.'] AS texts) AS b
ORDER BY id;

\echo Blocks and friendships
CREATE TEMP TABLE seed_blocks AS
SELECT DISTINCT ON (least(a, b), greatest(a, b)) a, b
FROM (
    SELECT h AS a, pg_temp.pick(:users) AS b FROM generate_series(1, :heavy) AS h, generate_series(1, 3)
    UNION ALL
    SELECT pg_temp.pick(:users), pg_temp.pick(:users) FROM generate_series(1, 200)
) AS c
WHERE a <> b;

INSERT INTO blocks (blocker_id, blocked_id, created_at)
SELECT s.a, s.b, u.joined + random() * (:'t1'::timestamptz - u.joined)
FROM seed_blocks AS s
JOIN seed_users AS u ON u.id = greatest(s.a, s.b);

-- Both directions, for lookups.
CREATE TEMP TABLE blocked AS
SELECT a, b FROM seed_blocks UNION ALL SELECT b, a FROM seed_blocks;
ALTER TABLE blocked ADD PRIMARY KEY (a, b);

-- One row per pair, a < b. Heavy users ask 500 to 2,000 random people, other
-- users up to 85, and half of all heavy pairs are friends.
CREATE TEMP TABLE seed_pairs AS
SELECT p.a, p.b, u.joined + random() * (:'t1'::timestamptz - u.joined) AS since
FROM (
    SELECT DISTINCT least(x, y) AS a, greatest(x, y) AS b
    FROM (
        SELECT u.id AS x, pg_temp.pick(:users) AS y
        FROM (
            SELECT id, CASE WHEN id <= :heavy THEN 500 + pg_temp.pick(1500) ELSE pg_temp.pick(85) END AS k
            FROM seed_users OFFSET 0
        ) AS u, generate_series(1, u.k)
        UNION ALL
        SELECT x, y FROM generate_series(1, :heavy) AS x, generate_series(1, :heavy) AS y
        WHERE x < y AND random() < 0.5
    ) AS c
    WHERE x <> y
) AS p
JOIN seed_users AS u ON u.id = p.b
WHERE NOT EXISTS (SELECT 1 FROM blocked WHERE blocked.a = p.a AND blocked.b = p.b);
ALTER TABLE seed_pairs ADD PRIMARY KEY (a, b);
ANALYZE seed_pairs;

INSERT INTO friendships (user_id, friend_id, created_at)
SELECT a, b, since FROM seed_pairs
UNION ALL
SELECT b, a, since FROM seed_pairs
ORDER BY 1, 2;

\echo Friend requests
CREATE TEMP TABLE seed_requests (from_id INT, to_id INT, status TEXT, created TIMESTAMPTZ, responded TIMESTAMPTZ);

INSERT INTO seed_requests
SELECT CASE WHEN p.side THEN p.a ELSE p.b END, CASE WHEN p.side THEN p.b ELSE p.a END, 'accepted',
    greatest(u.joined, p.since - random() * interval '3 days'), p.since
FROM (SELECT *, random() < 0.5 AS side FROM seed_pairs OFFSET 0) AS p
JOIN seed_users AS u ON u.id = p.b;

-- Requests between people who are not friends and not blocked, one per pair.
INSERT INTO seed_requests
SELECT from_id, to_id, status, created,
    CASE WHEN status <> 'pending' THEN pg_temp.soon(created, interval '2 days') END
FROM (
    SELECT c.from_id, c.to_id, c.status,
        CASE WHEN c.status = 'pending'
            THEN greatest(u.joined, :'t1'::timestamptz - random() * interval '90 days')
            ELSE u.joined + random() * (:'t1'::timestamptz - u.joined)
        END AS created,
        -- A sender may have at most 20 pending requests.
        row_number() OVER (PARTITION BY c.from_id, c.status) AS nth
    FROM (
        SELECT DISTINCT ON (least(from_id, to_id), greatest(from_id, to_id)) from_id, to_id, status
        FROM (
            SELECT pg_temp.pick(:users) AS from_id, h AS to_id, 'pending' AS status, 1 AS rank
            FROM generate_series(1, :heavy) AS h, generate_series(1, 30)
            UNION ALL
            SELECT h, pg_temp.pick(:users), 'pending', 1
            FROM generate_series(1, :heavy) AS h, generate_series(1, 15)
            UNION ALL
            SELECT pg_temp.pick(:users), pg_temp.pick(:users), 'pending', 1 FROM generate_series(1, 10000)
            UNION ALL
            SELECT pg_temp.pick(:users), pg_temp.pick(:users), CASE WHEN random() < 0.7 THEN 'declined' ELSE 'cancelled' END, 2
            FROM generate_series(1, 20000)
        ) AS r
        WHERE from_id <> to_id
        ORDER BY least(from_id, to_id), greatest(from_id, to_id), rank
    ) AS c
    JOIN seed_users AS u ON u.id = greatest(c.from_id, c.to_id)
    WHERE NOT EXISTS (SELECT 1 FROM blocked WHERE a = c.from_id AND b = c.to_id)
      AND NOT EXISTS (SELECT 1 FROM seed_pairs AS p WHERE p.a = least(c.from_id, c.to_id) AND p.b = greatest(c.from_id, c.to_id))
) AS q
WHERE nth <= 20 OR status <> 'pending';

INSERT INTO friend_requests (id, from_user_id, to_user_id, status, created_at, responded_at)
SELECT row_number() OVER (ORDER BY created), from_id, to_id, status, created, responded
FROM seed_requests;

\echo Posts
-- like_k and comment_k are how many likes and comments to aim for.
CREATE TEMP TABLE seed_posts AS
SELECT id, at, joined, hot,
    CASE WHEN r_author < (CASE WHEN hot THEN 0.6 ELSE 0.2 END)
        THEN pg_temp.pick(least(:heavy, joined))
        ELSE pg_temp.pick(joined)
    END AS author_id,
    CASE WHEN hot OR r_privacy < 0.6 THEN 'public' WHEN r_privacy < 0.95 THEN 'friends' ELSE 'only_me' END AS privacy,
    CASE WHEN hot
        THEN round(1000 * (1 - 0.5 * (:posts - id) / :hot) * (0.93 + 0.07 * random()))
        ELSE least(400, ceil(exp(2.8 + random_normal())))
    END::int AS like_k,
    CASE WHEN hot
        THEN round(1000 * (1 - 0.5 * (:posts - id) / :hot) * (0.93 + 0.07 * random()))
        ELSE least(400, ceil(exp(2.8 + random_normal())))
    END::int AS comment_k
FROM (
    SELECT *, pg_temp.users_at(at) AS joined
    FROM (
        SELECT i AS id, i > :posts - :hot AS hot, random() AS r_author, random() AS r_privacy,
            -- More posts per day as the years pass.
            :'t0'::timestamptz + power((i - random()) / :posts, 0.5) * :span * interval '1 second' AS at
        FROM generate_series(1, :posts) AS i OFFSET 0
    ) AS t OFFSET 0
) AS p;
ALTER TABLE seed_posts ADD PRIMARY KEY (id);
ANALYZE seed_posts;

INSERT INTO posts (id, author_id, body, privacy, created_at, updated_at, edited_at)
SELECT p.id, p.author_id,
    b.texts[pg_temp.pick(cardinality(b.texts))]
        || CASE WHEN random() < 0.6 THEN ' ' || b.texts[pg_temp.pick(cardinality(b.texts))] ELSE '' END
        || CASE WHEN random() < 0.3 THEN E'\n\n' || b.texts[pg_temp.pick(cardinality(b.texts))] ELSE '' END,
    p.privacy, p.at, coalesce(p.edited, p.at), p.edited
FROM (
    SELECT *, CASE WHEN random() < 0.03 THEN pg_temp.soon(at, interval '1 hour') END AS edited
    FROM seed_posts OFFSET 0
) AS p,
    (SELECT ARRAY[
        'Finally finished the book I started last winter.','Best bowl of pho I have had in months.','The sunset tonight was unreal.','Anyone else awake way too early?','Started running again. My legs have opinions.','New job starts on Monday, wish me luck!','The cat has claimed my chair. It is hers now.','Made bread from scratch and it actually rose.','Looking for film recommendations for the weekend.','Rain all day, so it is soup and a blanket.','Ten years since we all graduated. How?','Trying to learn one new recipe every week.','The train was late, but I got a seat.','Our little garden has its first tomatoes.','Does anyone have a good dentist to recommend?','Went back to my old neighbourhood today. So much has changed.','Happy birthday to the best sister in the world!','I will never get tired of this view.','Moved the furniture around and now the room feels new.','Long walk, no phone, clear head.','First concert in years. My ears are still ringing.','Someone please stop me from buying more plants.','Fixed the bike myself and only had two screws left over.','Grandma''s stories get better every time.','Coffee with old friends fixes most things.','Got lost and found a great little bakery.','Tried the new place on the corner. Worth the queue.','Tonight''s plan is absolutely nothing.','We did it! The marathon is done.','Small win today: inbox zero.','Weekend at the beach, sand everywhere.','What song is stuck in your head right now?','Took the long way home and I am glad I did.','The kids built a fort and I am not allowed in.','Learning to say no to things. It is going okay.','Counting down the days until the holidays.','Thank you all for the kind messages.','My phone says I walked 20,000 steps. My feet agree.','Dinner was a disaster, so we ordered pizza.','Feeling lucky to have the people I have.'
    ] AS texts) AS b
ORDER BY p.id;

-- Friends by position, to pick a random friend quickly.
CREATE TEMP TABLE friend_list AS
SELECT user_id, row_number() OVER (PARTITION BY user_id ORDER BY friend_id)::int AS pos, friend_id, created_at AS since
FROM friendships;
CREATE TEMP TABLE friend_count AS
SELECT user_id, count(*)::int AS n FROM friend_list GROUP BY user_id;
ANALYZE friend_list;
ANALYZE friend_count;

\echo Likes
-- who may like: for a public post, anyone who had joined; for a friends post, a
-- friend, from when they became friends; for an only_me post, the author.
CREATE TEMP TABLE seed_likes AS
SELECT post_id, user_id, pg_temp.soon(min(lo), interval '36 hours') AS at
FROM (
    SELECT p.id AS post_id, p.author_id, p.at AS lo,
        CASE WHEN random() < 0.1 THEN pg_temp.pick(least(:heavy, p.joined)) ELSE pg_temp.pick(p.joined) END AS user_id
    FROM seed_posts AS p, generate_series(1, p.like_k)
    WHERE p.privacy = 'public'
    UNION ALL
    SELECT c.post_id, c.author_id, greatest(c.at, f.since), f.friend_id
    FROM (
        SELECT p.id AS post_id, p.author_id, p.at, pg_temp.pick(n.n) AS pos
        FROM seed_posts AS p
        JOIN friend_count AS n ON n.user_id = p.author_id, generate_series(1, p.like_k)
        WHERE p.privacy = 'friends' OFFSET 0
    ) AS c
    JOIN friend_list AS f ON f.user_id = c.author_id AND f.pos = c.pos
) AS l
WHERE NOT EXISTS (SELECT 1 FROM blocked WHERE a = l.author_id AND b = l.user_id)
GROUP BY post_id, user_id;

-- Every post has at least one like.
INSERT INTO seed_likes
SELECT p.id, p.author_id, pg_temp.soon(p.at, interval '1 hour')
FROM seed_posts AS p
LEFT JOIN (SELECT DISTINCT post_id FROM seed_likes) AS l ON l.post_id = p.id
WHERE l.post_id IS NULL;

INSERT INTO reactions (post_id, user_id, type, created_at)
SELECT post_id, user_id, 'like', at FROM seed_likes ORDER BY post_id, user_id;

INSERT INTO reaction_counts (post_id, like_count)
SELECT post_id, count(*) FROM seed_likes GROUP BY post_id ORDER BY post_id;

\echo Comments
CREATE TEMP TABLE raw_comments AS
SELECT post_id, user_id, pg_temp.soon(lo, interval '48 hours') AS at, random() < 0.72 AS top
FROM (
    SELECT c.post_id, c.author_id, c.lo,
        CASE WHEN c.r < 0.08 THEN c.author_id
            WHEN c.r < 0.18 THEN pg_temp.pick(least(:heavy, c.joined))
            ELSE pg_temp.pick(c.joined)
        END AS user_id
    FROM (
        SELECT p.id AS post_id, p.author_id, p.at AS lo, p.joined, random() AS r
        FROM seed_posts AS p, generate_series(1, p.comment_k)
        WHERE p.privacy = 'public' OFFSET 0
    ) AS c
    UNION ALL
    SELECT c.post_id, c.author_id,
        CASE WHEN c.own THEN c.at ELSE greatest(c.at, f.since) END,
        CASE WHEN c.own THEN c.author_id ELSE f.friend_id END
    FROM (
        SELECT p.id AS post_id, p.author_id, p.at, pg_temp.pick(n.n) AS pos, random() < 0.08 AS own
        FROM seed_posts AS p
        JOIN friend_count AS n ON n.user_id = p.author_id, generate_series(1, p.comment_k)
        WHERE p.privacy = 'friends' OFFSET 0
    ) AS c
    JOIN friend_list AS f ON f.user_id = c.author_id AND f.pos = c.pos
) AS l
WHERE NOT EXISTS (SELECT 1 FROM blocked WHERE a = l.author_id AND b = l.user_id);

-- Every post has at least one comment.
INSERT INTO raw_comments
SELECT p.id, p.author_id, pg_temp.soon(p.at, interval '1 hour'), true
FROM seed_posts AS p
LEFT JOIN (SELECT DISTINCT post_id FROM raw_comments) AS c ON c.post_id = p.id
WHERE c.post_id IS NULL;

-- A reply answers the latest top-level comment before it.
CREATE TEMP TABLE seed_comments AS
SELECT id, post_id, user_id, at,
    CASE WHEN NOT top THEN max(id) FILTER (WHERE top) OVER (PARTITION BY post_id ORDER BY id) END AS parent_id
FROM (SELECT row_number() OVER (ORDER BY at, post_id) AS id, * FROM raw_comments) AS c;
DROP TABLE raw_comments;
ANALYZE seed_comments;

-- Nobody replies to someone they are in a block with.
UPDATE seed_comments AS r
SET parent_id = NULL
FROM seed_comments AS t, blocked AS b
WHERE r.parent_id = t.id AND b.a = r.user_id AND b.b = t.user_id;

INSERT INTO comments (id, post_id, author_id, parent_id, body, reply_count, created_at)
SELECT c.id, c.post_id, c.user_id, c.parent_id,
    b.texts[pg_temp.pick(cardinality(b.texts))], coalesce(r.n, 0), c.at
FROM seed_comments AS c
LEFT JOIN (
    SELECT parent_id, count(*) AS n FROM seed_comments WHERE parent_id IS NOT NULL GROUP BY parent_id
) AS r ON r.parent_id = c.id,
    (SELECT ARRAY[
        'Love this!','So true.','Haha, same here.','Congratulations!','This made my day.','Where was this?','Miss you, let''s catch up soon.','Wow.','I need to try that.','You always find the best places.','Sending hugs.','Can confirm, it was great.','Tell me more!','That is so good to hear.','I was just thinking about this.','Next time, invite me!','Beautiful.','Good luck!','Ha, classic.','I completely agree.','Not sure about that one, but okay.','How long did it take?','Thanks for sharing.','You deserve it.','Same thing happened to me last week.','Count me in.','This is the way.','What a day!','Say hi to everyone from me.','I have so many questions.','Well done, really.','Please post more of these.'
    ] AS texts) AS b
ORDER BY c.id;

INSERT INTO comment_counts (post_id, comment_count)
SELECT post_id, count(*) FROM seed_comments GROUP BY post_id ORDER BY post_id;

\echo Notifications
-- The same rules as internal/notification, for the last 60 days, and at most
-- 200 of each type per person. All pending requests have one.
INSERT INTO notifications (id, recipient_id, type, actor_id, post_id, comment_id, read_at, created_at, updated_at)
SELECT row_number() OVER (ORDER BY created, recipient_id), recipient_id, type, actor_id, post_id, comment_id,
    CASE WHEN updated < :'t1'::timestamptz - interval '3 days' AND random() < 0.9
        THEN pg_temp.soon(updated, interval '6 hours') END,
    created, updated
FROM (
    SELECT *, row_number() OVER (PARTITION BY recipient_id, type ORDER BY updated DESC) AS nth
    FROM (
        SELECT to_id AS recipient_id, 'friend_request' AS type, from_id AS actor_id,
            NULL::bigint AS post_id, NULL::bigint AS comment_id, created, created AS updated
        FROM seed_requests WHERE status = 'pending'
        UNION ALL
        SELECT from_id, 'friend_accept', to_id, NULL, NULL, responded, responded
        FROM seed_requests WHERE status = 'accepted' AND responded > :'t1'::timestamptz - interval '60 days'
        UNION ALL
        SELECT p.author_id, 'post_like', NULL, p.id, NULL, min(l.at), max(l.at)
        FROM seed_likes AS l
        JOIN seed_posts AS p ON p.id = l.post_id
        WHERE l.user_id <> p.author_id
        GROUP BY p.id
        HAVING max(l.at) > :'t1'::timestamptz - interval '60 days'
        UNION ALL
        SELECT p.author_id, 'post_comment', c.user_id, c.post_id, c.id, c.at, c.at
        FROM seed_comments AS c
        JOIN seed_posts AS p ON p.id = c.post_id
        LEFT JOIN seed_comments AS t ON t.id = c.parent_id
        WHERE c.at > :'t1'::timestamptz - interval '60 days'
          AND c.user_id <> p.author_id
          AND t.user_id IS DISTINCT FROM p.author_id
        UNION ALL
        SELECT t.user_id, 'comment_reply', c.user_id, c.post_id, c.id, c.at, c.at
        FROM seed_comments AS c
        JOIN seed_comments AS t ON t.id = c.parent_id
        WHERE c.at > :'t1'::timestamptz - interval '60 days'
          AND c.user_id <> t.user_id
    ) AS e
) AS n
WHERE nth <= 200;

COMMIT;
