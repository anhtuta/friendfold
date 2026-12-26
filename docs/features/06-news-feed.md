# Feature 06: News feed

**Status:** Done  
**Owner:** —  
**Plan version:** 2

> The owner confirmed all six decisions below, the [details](#confirmed-details) and [ADR 0012](../decisions/0012-feed-reads-from-postgres.md) on 2026-12-26. Implement phases in order.

## Goal

A signed-in user opens Home and sees their friends' posts and their own, newest first, and can keep scrolling. They only see posts they are allowed to see.

## Scope

### In scope

- `GET /v1/feed` with cursor pagination.
- Home for signed-in users: composer, feed, loading more, empty and error states.
- An index on `posts` that keeps the feed query fast.

### Out of scope

- Ranking, suggestions, ads, and posts from people who are not friends (Q3).
- Redis timelines (Q1).
- Live updates and "new posts" notices (Q6), and tracking which posts were seen.
- Like and comment counts. [07](07-likes-and-comments.md) adds them to `Post`, so feed cards get them too.

## User stories

- As a **user**, I want to open Friendfold and see what my friends posted, newest first.
- As a **user**, I want to keep scrolling without choosing page numbers.
- As a **new user**, I want Home to tell me what to do when it is empty.

## Functional requirements

| ID | Requirement |
| --- | --- |
| F-06-01 | `GET /v1/feed` returns posts by the viewer's friends with privacy `public` or `friends`, and all of the viewer's own posts, including `onlyMe`. |
| F-06-02 | Order is `created_at` descending, then `id` descending. Editing a post does not move it. |
| F-06-03 | `limit` defaults to 20, maximum 50. `cursor` is opaque and uses the same format as profile timelines. Scrolling does not repeat or skip posts that share a timestamp. |
| F-06-04 | Deleting a post, changing its privacy, unfriending and blocking all apply to the next request. |
| F-06-05 | A new friend's older posts appear in the feed at their original dates. |
| F-06-06 | A failed friendship lookup is a 500. The feed never falls back to showing more posts. |
| F-06-07 | Posts whose author no longer exists are left out. A page can then hold fewer than `limit` posts, so clients rely on `nextCursor`, not the page length. |
| F-06-08 | A post created from Home appears at the top at once. This replaces the "View post" link from [05](05-posts.md) (F-05-08). |
| F-06-09 | Signed-out visitors to `/` see the current welcome page and no feed. |

## Data model

No new tables or Redis timelines. One index changes, in the `post` module.

`posts_feed_idx` replaces `posts_author_created_idx`:

```sql
CREATE INDEX posts_feed_idx
    ON posts (author_id, created_at DESC, id DESC) INCLUDE (privacy)
    WHERE deleted_at IS NULL;
```

It has the same columns and order, so profile timelines can use it too. With `privacy` included, Postgres can choose the posts for a page from the index alone.

### Feed query

For each author, take their newest `limit + 1` matching posts from the index. Keep the newest `limit + 1` overall, and only then load those rows.

```sql
SELECT p.*
FROM (
    SELECT c.id
    FROM unnest(@author_ids::bigint[]) AS a (id)
    CROSS JOIN LATERAL (
        SELECT id, created_at
        FROM posts
        WHERE author_id = a.id
          AND deleted_at IS NULL
          AND (privacy IN ('public', 'friends') OR author_id = @viewer_id)
          AND (created_at, id) < (@created_at, @id) -- left out on the first page
        ORDER BY created_at DESC, id DESC
        LIMIT @fetch_limit
    ) AS c
    ORDER BY c.created_at DESC, c.id DESC
    LIMIT @fetch_limit
) AS k
JOIN posts AS p ON p.id = k.id
ORDER BY p.created_at DESC, p.id DESC;
```

### Measured speed

| Friends | Version 1 style of query | This query with the new index |
| --- | --- | --- |
| 200 | 88–118 ms | 2 ms |
| 1,000 | 2.7–3.5 s | 8 ms |
| 5,000 (the friend cap) | 11–12 s | 37 ms |

These are repeat runs of the first page. The first run at 5,000 friends, before the data was cached, took 234 ms. Older pages took about the same time as the first page. "Version 1 style" selects every friend's posts and sorts them.

The test used Postgres 16 in Docker on a laptop, with 2 million posts by 20,000 authors. It measures the main query only, not loading photos and authors or sending the response. The numbers show which design is faster; they do not predict production. The next table repeats it on the finished endpoint.

`GET /v1/feed` with 20 posts per page, including the session, rate limit, friend, photo and author lookups. Same laptop setup and data size, no photos. Two runs, one after the other:

| Run | Friends | First request | First page, p50 / p95 | Older pages, p50 / p95 |
| --- | --- | --- | --- | --- |
| 1 (after a database restart) | 200 | 38 ms | 4.6 / 6.5 ms | 8.7 / 22.0 ms |
| 1 | 5,000 | 133 ms | 41.1 / 55.2 ms | 43.4 / 49.3 ms |
| 2 (data cached) | 200 | 8 ms | 4.0 / 4.9 ms | 4.4 / 5.8 ms |
| 2 | 5,000 | 47 ms | 40.6 / 47.7 ms | 42.7 / 53.4 ms |

The users, posts and friendships are generated. Each row is one client sending one request at a time: 1 first request, 60 repeats of the first page, then 40 older pages. The p95 values are therefore rough, and nothing here measures concurrent load. In run 1 the 5,000-friend requests came after the 200-friend ones, so some data was already cached. A later repeat on the same laptop gave similar p50 values but higher p95 at 5,000 friends: 61–83 ms for the first page and 69–215 ms for older pages. To repeat the test, run [`backend/db/bench/feed.sh`](../../backend/db/bench/feed.sh).

These need a vacuumed table. Straight after a bulk load, before any vacuum, Postgres had to check the table for every index entry: with 5,000 friends the first request took 5.2 s and a few later ones about 3 s. Autovacuum normally prevents this, so keep it on for `posts` and run `VACUUM` after any bulk import.

### Redis

| Key | Limit |
| --- | --- |
| `rate:feed:get:{userId}` | 120 per 15 min. Allows the request if Redis is down, like other reads |

## Who can see a post in the feed

| Post by | `public` | `friends` | `onlyMe` |
| --- | --- | --- | --- |
| The viewer | yes | yes | yes |
| A friend | yes | yes | no |
| Anyone else, including blocked users | no | no | no |

These are the rules from [05](05-posts.md), limited to friends and the viewer. Blocking someone already ends the friendship. The friend list query also excludes blocked pairs in either direction, so a leftover friendship row could not show a hidden post.

## API endpoints

The spec in `backend/api/openapi.yaml` lands first.

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| `GET` | `/v1/feed` | user | One page of the feed |

The response is the existing `PostList`: `items` and `nextCursor`, which is null on the last page.

| Status | Code | When |
| --- | --- | --- |
| 400 | `validation_error` | Bad `cursor` or `limit` |
| 401 | `unauthenticated` | No valid session. A Redis failure is a 500, not a 401 |
| 429 | `rate_limited` | With `Retry-After` |

## Module boundaries

`internal/feed` owns the endpoint, the rate limit and the choice of authors. It reads no tables. It defines two interfaces, wired in `cmd/api` ([ADR 0004](../decisions/0004-modular-monolith.md)):

```go
type Friends interface {
    // At most 5,000 IDs, without blocked pairs.
    FriendIDs(ctx context.Context, userID int64) ([]int64, error)
}

type Posts interface {
    // Posts by authorIDs that viewerID may see, with authors and photos.
    // The caller passes only the viewer and the viewer's friends.
    ListForFeed(ctx context.Context, viewerID int64, authorIDs []int64, cursor string, limit int32) (post.Page, error)
}
```

- `friend.Service` and `post.Service` implement them. `feed` may use the `post` module's exported types, but not its store.
- `post` exports the function that turns a post into JSON, so a feed card and a permalink cannot drift apart.
- The `Events` interface from 05 stays a no-op. Redis timelines would use it later.

## Frontend pages / components

Dark theme tokens, text in `frontend/lib/copy.ts`, named exports.

| Route or component | Responsibility |
| --- | --- |
| `/` signed in | `PostComposer`, then `FeedList` |
| `/` signed out | The current welcome page |
| `loadFeed` | Loads the first page on the Next.js server with the visitor's cookie. Never cached. Also returns the viewer's ID, so a page restored by the Back button never shows one person's feed to another |
| `HomeFeed` | The signed-in page: holds posts just written and passes them to `FeedList` |
| `FeedList` | Shows `PostItem`s and loads more. Handles the empty, error and end-of-feed states |

- **Empty:** "No posts yet. Add friends to see their posts here.", with a link to `/friends`.
- **First page fails:** the composer still works, and the feed area shows an error with a retry button.
- **Loading more fails:** the loaded posts stay, with a retry button below them. It does not retry by itself.
- **Accessibility:** loading more never moves keyboard focus, and "Loading" and "You're all caught up" are announced to screen readers.
- Posts are matched by ID, so one that was just created is not shown twice.

## Non-functional and scaling considerations

- **Target:** first page 150 ms p95, from the [overview](../00-project-overview.md).
- **Queries per page:** five, whatever the number of friends: friend IDs, posts, photos, and two for authors. [TD-02](../tech-debt.md) must be merged first, because without it a page takes two queries per author.
- **Cost grows with the number of friends.** The 5,000-friend cap ([04](04-friends.md)) limits the worst case.
- **Primary database:** the feed uses it, like every other read today. A replica can lag, which would break F-06-04.
- **At 100M users** this query will not be enough. [ADR 0012](../decisions/0012-feed-reads-from-postgres.md#options-for-later) lists the options for scaling and when to use each. The API stays the same.

## Security and privacy

- The feed is only for the signed-in user. There is no public feed and no way to request someone else's.
- Posts left out of the feed are not mentioned in the response.
- Logs may contain user ID, request ID and post counts, never post text or photo URLs.
- Photo links behave as described in [ADR 0011](../decisions/0011-post-photo-access.md).

## Dependencies on other features

- Requires: [04](04-friends.md) and [05](05-posts.md), both Done, and [TD-02](../tech-debt.md).
- Enables: like and comment counts on feed cards in [07](07-likes-and-comments.md).

## Implementation phases

Each phase is **one PR**, merged in this order.

### Phase 1 — API contract

**Status:** Done  

Work:

- Add `GET /v1/feed` to `openapi.yaml` and regenerate the frontend types.

Acceptance:

- [x] The spec passes lint and the generated types are up to date.
- [x] The description says whose posts are included, and that a page can be shorter than `limit`.

### Phase 2 — Feed index

**Status:** Done  

Work:

- Add a migration that creates `posts_feed_idx` and drops `posts_author_created_idx`. Create the index without blocking new posts.

Acceptance:

- [x] The migration runs up and down against Postgres in CI.
- [x] Profile timelines use the new index.

### Phase 3 — Feed backend

**Status:** Done  

Work:

- Add `internal/feed`, `FriendIDs` in `friend` and `ListForFeed` in `post`.

Acceptance:

- [x] Every cell of the visibility table is tested against Postgres.
- [x] A stranger's public post does not appear.
- [x] Delete, privacy change, unfriend and block apply to the next request.
- [x] Paging does not skip or repeat posts that share a timestamp.
- [x] A failed friendship lookup returns 500, and a missing session returns 401.
- [x] The number of queries per page is the same for 1 and 50 authors.
- [x] The PR reports the endpoint's response time with 200 and 5,000 friends.

### Phase 4 — Home UI

**Status:** Done  

Work:

- Add `loadFeed` and `FeedList`, show the feed on Home, and remove the "View post" link.

Acceptance:

- [x] A new post appears at the top without a reload.
- [x] Scrolling loads the next page without duplicates, and it also works by keyboard.
- [x] Empty, error, retry and end-of-feed states work.
- [x] Signed-out visitors see the welcome page.
- [x] Before and after screenshots are in the PR.

## Testing plan

- Service: choice of authors, limits, cursors, failed lookups.
- Handler: signed out, bad cursor and limit, rate limit, Redis failure.
- Postgres: visibility table, order, paging, blocked pairs, query count.
- Frontend: first page, loading more, retry, empty, end of feed, new post at the top.
- Manual: two friends in two browsers. Post, change privacy, delete, unfriend and block, reloading Home each time.

## Decisions

The owner confirmed all six on 2026-12-26, choosing the recommended option each time.

### Q1 — Where does the feed come from?

**Status:** Decided — option A

**Context:** Version 1 planned three steps: a database query, then a Redis timeline for every user, then special handling for people with 5,000 or more friends. Friendships are capped at 5,000, so the third step would have almost nobody to serve.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Postgres only, with written conditions for adding Redis (chosen)** | Fast enough at the friend cap in our test; privacy changes and blocks apply at once; least code | Every page load uses the primary database; Redis timelines remain later work |
| B. Postgres, then Redis timelines in this feature | Less database work per page at high traffic | Each post is copied to every friend's timeline; needs background work, repair after unfriending and rebuilds after data loss, before we have the traffic |
| C. All three steps from version 1 | Ready for accounts with huge audiences | The most code, for accounts the friend cap does not allow |

[ADR 0012](../decisions/0012-feed-reads-from-postgres.md) records this, the conditions for changing it, and [when each alternative would make sense](../decisions/0012-feed-reads-from-postgres.md#options-for-later).

### Q2 — How does the feed get posts from other modules?

**Status:** Decided — option A

**Context:** Version 1 joined `posts` and `friendships` in one query. ADR 0004 does not allow a module to read another module's tables.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. A `feed` module that asks `friend` for IDs, then `post` for posts (chosen)** | Follows ADR 0004; Redis can be added later inside `feed` | One extra query; sends up to 5,000 IDs to Postgres |
| B. One query across both tables | One query fewer | Breaks ADR 0004 and makes splitting modules harder |
| C. Put the endpoint in `post` | One module fewer | `post` takes on feed rules, and the planned `internal/feed` is dropped |

### Q3 — Whose posts appear?

**Status:** Decided — option A

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Friends and yourself (chosen)** | Matches the product goal; you can see that your post worked | Empty for people without friends |
| B. Friends only | Only other people's posts | Your new post does not appear on Home |
| C. Also public posts from other people | Never empty | Shows strangers' content before reporting tools exist ([09](09-safety-basics.md)) |

### Q4 — How do people load more posts?

**Status:** Decided — option A

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Automatically near the end, with a "Load more" button as a fallback (chosen)** | Continuous scrolling, as the overview asks; the button serves keyboard users and retries | Slightly more to build and test |
| B. "Load more" button only | Same as profiles; simplest | A click every 20 posts |

Profiles keep their button.

### Q5 — Where is the first page loaded?

**Status:** Decided — option A

| Option | Pros | Cons |
| --- | --- | --- |
| **A. On the Next.js server (chosen)** | Posts are in the first response; follows [ADR 0002](../decisions/0002-nextjs-frontend.md); same approach as `/p/[id]` | `/` can no longer be a static page |
| B. In the browser | `/` stays static; same approach as profile timelines | Posts appear later, after the page has loaded and checked the session |

### Q6 — What happens when friends post while Home is open?

**Status:** Decided — option A

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Nothing until the page is reloaded (chosen)** | Simple; no background requests | An open page becomes outdated |
| B. Check every minute and show a "New posts" button | Feels current | Extra requests from every open tab, plus a new endpoint or parameter |

Option B can be added later without changing the feed itself.

## Confirmed details

- Your own `onlyMe` posts appear in your feed, with the private icon.
- The feed allows 120 requests per 15 minutes, separately from the limit for opening posts.
- A new friend's older posts appear at their original dates, not at the top.
- `posts_feed_idx` replaces the current index. It was about 23% larger in the test (95 MB instead of 77 MB).

## Open questions

None.
