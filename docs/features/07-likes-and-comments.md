# Feature 07: Likes and comments

**Status:** Not started  
**Owner:** —  
**Plan version:** 2

> Waiting for the owner. Confirm the six [decisions](#decisions) and the [details](#details-to-confirm) before any implementation. The rest of the plan is written as if every recommended option is chosen, and changes if the owner picks another.

## Goal

People can like a post, comment on it, and reply to a comment. Every post shows its like and comment counts, and nobody sees comments they should not see.

## Scope

### In scope

- Like and unlike a post, from any card or the post's page.
- Comments on a post, and replies one level deep.
- Editing and deleting your own comments. Post authors can delete any comment they can see on their posts.
- `likeCount`, `likedByMe` and `commentCount` on every `Post`: feed, profile and permalink.

### Out of scope

- Reactions other than Like, and likes on comments.
- A list of who liked a post.
- Replies to replies, mentions, photos in comments, edit history, and shares.
- Live updates. New likes and comments appear on the next load, like new posts in [06](06-news-feed.md).
- Notifications ([08](08-notifications.md)) and reporting comments ([09](09-safety-basics.md)).

## User stories

- As a **user**, I want to like a friend's post, so that they know I saw it.
- As a **user**, I want to comment and reply, so that we can talk about the post.
- As a **user**, I want to fix or delete my comment.
- As a **post author**, I want to remove a comment I do not want on my post.
- As a **user who blocked someone**, I do not want to see their comments, or have them see mine.

## Functional requirements

| ID | Requirement |
| --- | --- |
| F-07-01 | Liking a post twice, or unliking one that is not liked, succeeds and changes nothing. A user counts at most once per post. |
| F-07-02 | Every endpoint here first checks that the viewer can see the post, using the rules from [05](05-posts.md). If not, the answer is the same 404 as for a missing post. |
| F-07-03 | A comment is plain text, 1–2000 Unicode code points after trimming, with the same line break and control character rules as posts (F-05-01). |
| F-07-04 | A reply's parent must be a live top-level comment on the same post. Replying to a reply is 400. A parent that is missing, deleted, hidden from the viewer or on another post is 404. |
| F-07-05 | Only the author can edit a comment. `editedAt` is set only when the text changes. |
| F-07-06 | The comment's author and the post's author can delete a comment. Anyone else gets 404. |
| F-07-07 | A deleted top-level comment with live replies becomes a placeholder without its text or author. Any other deleted comment disappears (Q3). |
| F-07-08 | A comment is hidden if its author and the viewer have blocked each other in either direction, or its author and the post's author have. Hiding a top-level comment also hides its replies (Q2). |
| F-07-09 | A failed block lookup is a 500. Comments are never shown without the check. |
| F-07-10 | `likeCount` and `commentCount` are the same for every viewer. `commentCount` includes replies and excludes deleted comments. It includes hidden comments, so it can be higher than the number a viewer sees (Q2). |
| F-07-11 | Top-level comments are listed newest first and replies oldest first (Q6). Paging does not repeat or skip comments that share a timestamp. |
| F-07-12 | Hidden comments, and comments whose author no longer exists, are left out after a page is read. A page can therefore be short or empty while `nextCursor` is set, so clients rely on `nextCursor`. |
| F-07-13 | A new like, comment or reply calls an `Events` interface, which does nothing until [08](08-notifications.md). A repeated like does not call it. An event failure is logged and does not fail the request. |

## Data model

Two modules own these tables: `reaction` and `comment`. The `posts` table does not change (Q1). Comment IDs are Snowflake `BIGINT`.

### `reactions` (module `reaction`)

| Column | Type | Notes |
| --- | --- | --- |
| `post_id` | `BIGINT NOT NULL` | `REFERENCES posts(id) ON DELETE CASCADE` until we shard |
| `user_id` | `BIGINT NOT NULL` | `REFERENCES users(id) ON DELETE CASCADE` until we shard |
| `type` | `TEXT NOT NULL` | `CHECK (type = 'like')`. More types can be added later |
| `created_at` | `timestamptz NOT NULL` | |

PK `(post_id, user_id)`: one reaction per user per post.

### `reaction_counts` (module `reaction`)

| Column | Type | Notes |
| --- | --- | --- |
| `post_id` | `BIGINT PK` | `REFERENCES posts(id) ON DELETE CASCADE` |
| `like_count` | `INT NOT NULL` | `CHECK (like_count >= 0)` |

### `comments` (module `comment`)

| Column | Type | Notes |
| --- | --- | --- |
| `id` | `BIGINT PK` | |
| `post_id` | `BIGINT NOT NULL` | `REFERENCES posts(id) ON DELETE CASCADE` |
| `author_id` | `BIGINT NOT NULL` | `REFERENCES users(id) ON DELETE CASCADE` |
| `parent_id` | `BIGINT NULL` | NULL for a top-level comment. `REFERENCES comments(id) ON DELETE CASCADE` |
| `body` | `TEXT NOT NULL` | `CHECK (char_length(body) BETWEEN 1 AND 2000)` |
| `reply_count` | `INT NOT NULL DEFAULT 0` | Live replies. `CHECK (reply_count >= 0)`. Used to decide on the placeholder; not in the API |
| `created_at` | `timestamptz NOT NULL` | |
| `edited_at` | `timestamptz NULL` | Text changes only |
| `deleted_at` | `timestamptz NULL` | |

Indexes:

- PK `(id)`
- `comments_post_top_idx` on `(post_id, created_at DESC, id DESC) WHERE parent_id IS NULL AND (deleted_at IS NULL OR reply_count > 0)`. It includes the deleted comments that need a placeholder.
- `comments_replies_idx` on `(parent_id, created_at, id) WHERE parent_id IS NOT NULL AND deleted_at IS NULL`

### `comment_counts` (module `comment`)

| Column | Type | Notes |
| --- | --- | --- |
| `post_id` | `BIGINT PK` | `REFERENCES posts(id) ON DELETE CASCADE` |
| `comment_count` | `INT NOT NULL` | `CHECK (comment_count >= 0)` |

### Keeping counts correct

- A post without a counts row has a count of 0, so existing posts need no backfill.
- A count changes in the same transaction as the row it counts, and only if that row really changed. For a like, that means the insert added a row or the delete removed one.
- Creating or deleting a reply locks the parent comment first. A reply therefore cannot be added to a comment that is being deleted.
- Permanently deleting a user cascades to their likes and comments, and to replies under those comments, without updating counts. The permanent-deletion job ([02](02-accounts.md) phase 5) must recount the affected posts and parent comments, and add the indexes it needs. No code deletes users permanently today.

### Redis

Counts are not cached in Redis. These rate limits allow the request if Redis is down, as in 05 and 06.

| Key | Limit |
| --- | --- |
| `rate:reaction:like:{userId}` | 200 per hour, likes and unlikes together |
| `rate:comment:create:{userId}` | 30 per hour, comments and replies together |
| `rate:comment:edit:{userId}` | 60 per 15 min, edits and deletes together |
| `rate:comment:get:{userId}` or `rate:comment:get:ip:{ip}` | 120 per 15 min |

## Who can do what

This applies only when the viewer can see the post. Otherwise everything is 404.

| Viewer | See counts and comments | Like, comment, reply | Edit a comment | Delete a comment |
| --- | --- | --- | --- | --- |
| Signed out (public posts only) | yes (Q4) | 401 | 401 | 401 |
| Signed in | yes | yes | own | own |
| Post author | yes | yes | own | any they can see |

Comments hidden by a block are never shown, and acting on one is 404.

## API endpoints

The spec in `backend/api/openapi.yaml` lands before each backend phase.

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| `PUT` | `/v1/posts/{id}/like` | user | Like. Returns `likeCount` and `likedByMe` |
| `DELETE` | `/v1/posts/{id}/like` | user | Unlike. Same response |
| `GET` | `/v1/posts/{id}/comments` | optional | One page of top-level comments, each with its first 3 replies |
| `POST` | `/v1/posts/{id}/comments` | user | Comment, or reply with `parentId`. Returns 201 and the comment |
| `GET` | `/v1/comments/{id}/replies` | optional | More replies to one comment |
| `PATCH` | `/v1/comments/{id}` | comment author | Edit the text |
| `DELETE` | `/v1/comments/{id}` | comment author or post author | Delete. Returns 204 |

`limit` defaults to 20, maximum 50. Cursors are opaque.

**`Post`** gains `likeCount`, `likedByMe` (false when signed out) and `commentCount`.

**`Comment`:**

| Field | Notes |
| --- | --- |
| `id`, `postId`, `createdAt` | |
| `parentId` | null for a top-level comment |
| `deleted` | true for a placeholder |
| `author`, `body` | null for a placeholder |
| `editedAt` | null if never edited, and for a placeholder |
| `replies` | `items` and `nextCursor`, as in a replies page. null on a reply |

| Status | Code | When |
| --- | --- | --- |
| 400 | `validation_error` | Bad text, `cursor` or `limit`, unknown fields, or a reply to a reply |
| 401 | `unauthenticated` | No valid session on a write. A Redis failure is a 500, not a 401 |
| 404 | `not_found` | The post or comment is missing, deleted or hidden, or the viewer may not change it |
| 409 | `username_required` | Liking or commenting before choosing a username |
| 429 | `rate_limited` | With `Retry-After` |

## Module boundaries

`internal/reaction` and `internal/comment` each own their tables, service, handler and rate limits ([ADR 0004](../decisions/0004-modular-monolith.md)). Interfaces belong to the caller and are wired in `cmd/api`.

| Caller | Needs | Provided by |
| --- | --- | --- |
| `post` | Like counts and `likedByMe` for a list of post IDs | `reaction` |
| `post` | Comment counts for a list of post IDs | `comment` |
| `reaction`, `comment` | "Can this viewer see post X, and who wrote it?" | `post`, as a new method that does not use up the post read limit |
| `comment` | "Which of these users are in a block with user X, in either direction?" | `friend`, as a new batch lookup |
| `reaction`, `comment` | People's names, usernames and avatars | The existing batch lookup in `cmd/api/people.go` |

- `post` fills in the counts wherever it builds a `Post`, so `feed` does not change and every card shows the same numbers.
- `post` depends on `reaction` and `comment` for counts, and they depend on `post` for visibility. To avoid a circular setup, `post` gets its counts from their stores, which are created first.
- The text rules in `post/body.go` move to `internal/platform`, so posts and comments share one copy.

## Frontend pages / components

Dark theme tokens, text in `frontend/lib/copy.ts`, named exports.

| Route or component | Responsibility |
| --- | --- |
| `PostCard` | Gains a row below the photos with `LikeButton` and the comment count, which links to `/p/[id]` (Q5) |
| `LikeButton` | Changes at once, then uses the server's count. Goes back if the request fails |
| `/p/[id]` | The post, then `CommentComposer` and `CommentList` |
| `loadComments` | Loads the first page on the Next.js server with the visitor's cookie. Never cached |
| `CommentList` | Comments, "Load more", and the empty and error states |
| `CommentItem` | One comment or placeholder, with edit, delete, reply and "View more replies" |
| `CommentComposer` | Text box for a comment or a reply, with a character limit |

- **Signed out:** counts and comments are visible. The like button and composer are replaced by links to log in.
- **No comments:** "No comments yet." appears only when there are no items and no `nextCursor`. An empty page with a `nextCursor` shows "Load more".
- **Comments fail to load:** the post still shows, with an error and a retry button below it.
- **Sending fails:** the text stays in the box.
- **New comment:** appears at the top of the list, and a new reply at the end of its thread. The count goes up by one. Comments are matched by ID, so none is shown twice.
- **Accessibility:** `LikeButton` uses `aria-pressed` and its name includes the count. After a delete, focus moves to the next sensible element instead of being lost. Results and errors are announced.

## Non-functional and scaling considerations

- **Targets** from the [overview](../00-project-overview.md): writes 200 ms p95, a page of comments 100 ms, first feed page still 150 ms.
- **Feed cost:** each page of posts needs two more queries, one for likes and one for comment counts, whatever the number of posts. The feed goes from five queries to seven.
- **Comment page cost:** the number of queries does not depend on the number of comments. Replies, authors and blocks are each loaded in batches.
- **Popular posts:** likes on one post update the same count row, so they wait for each other. That is fine at our size. If it becomes slow, counts can be split across several rows or updated in batches without changing the API.
- **Sharding:** likes, comments and counts are all found by `post_id`, except single comments and replies, which are found by comment ID. A sharding plan has to handle those.

## Security and privacy

- A comment is visible to everyone who can see the post. On a `friends` post, that includes friends of the post's author whom the commenter does not know.
- If a post's privacy changes, the audience of its comments changes with it.
- Deleting a comment hides its text at once, but the row stays in the database, as for posts ([05](05-posts.md)). Permanent deletion belongs with account deletion.
- Comment text is escaped by React and never rendered as HTML.
- Logs may contain user, post and comment IDs, never comment text.
- All writes check the request's origin, like the existing endpoints.

## Dependencies on other features

- Requires: [04](04-friends.md), [05](05-posts.md) and [06](06-news-feed.md), all Done.
- Enables: like, comment and reply notifications in [08](08-notifications.md), and comment reports in [09](09-safety-basics.md).

## Implementation phases

Each phase is **one PR**, merged in this order. Likes are usable after phase 3, comments after phase 8.

### Phase 1 — Likes: API contract

**Status:** Not started  

Work:

- Add the like endpoints, and `likeCount` and `likedByMe` on `Post`. Regenerate the frontend types and update test data.

Acceptance:

- [ ] The spec passes lint, the generated types are up to date, and the frontend type check passes.

### Phase 2 — Likes: backend

**Status:** Not started  

Work:

- Add the `reactions` and `reaction_counts` migration, `internal/reaction`, the visibility method in `post`, and like data on every `Post`.

Acceptance:

- [ ] The migration runs up and down against Postgres in CI.
- [ ] Repeated and simultaneous likes by one user count once. Simultaneous likes by different users are all counted.
- [ ] Liking a post the viewer cannot see returns the same 404 as a missing post, including for a blocked pair.
- [ ] Feed, profile and permalink return the same counts, and the number of queries per page is the same for 1 and 50 posts.

### Phase 3 — Likes: UI

**Status:** Not started  

Work:

- Add `LikeButton` to `PostCard`.

Acceptance:

- [ ] Liking updates the button and count without a reload, and a failed request puts them back.
- [ ] Fast repeated clicks end in the state the server has.
- [ ] Signed-out visitors see the count and a link to log in.
- [ ] Before and after screenshots are in the PR, and the design canvas is updated.

### Phase 4 — Comments: API contract

**Status:** Not started  

Work:

- Add the comment and reply endpoints, `Comment`, and `commentCount` on `Post`. Regenerate the frontend types and update test data.

Acceptance:

- [ ] The spec passes lint, the generated types are up to date, and the frontend type check passes.
- [ ] The descriptions explain placeholders, short pages, and that `commentCount` can be higher than the visible number.

### Phase 5 — Shared text rules

**Status:** Not started  

Work:

- Move the text rules from `post/body.go` to `internal/platform`, with the length limit as a parameter.

Acceptance:

- [ ] Posts behave exactly as before, and the existing post tests pass unchanged.

### Phase 6 — Comments: writing (backend)

**Status:** Not started  

Work:

- Add the `comments` and `comment_counts` migration, `internal/comment` with create, reply, edit and delete, the block lookup in `friend`, and `commentCount` on every `Post`.

Acceptance:

- [ ] The migration runs up and down against Postgres in CI.
- [ ] Every write cell of the permission table is tested.
- [ ] A reply to a reply is 400. A reply to a deleted or hidden comment, or to one on another post, is 404.
- [ ] Counts stay correct when replies are created while their parent is deleted, and when one comment is deleted twice at once.

### Phase 7 — Comments: reading (backend)

**Status:** Not started  

Work:

- Add the comment and reply lists, placeholders and block filtering.

Acceptance:

- [ ] Comments are hidden for a block in either direction with the viewer or the post's author, and return after unblocking.
- [ ] A placeholder contains neither the text nor the author.
- [ ] A failed block lookup returns 500.
- [ ] Paging does not skip or repeat comments that share a timestamp.
- [ ] The number of queries per page is the same for 1 and 50 comments.

### Phase 8 — Comments: UI

**Status:** Not started  

Work:

- Show comments on `/p/[id]` with the composer, edit and delete. Show existing replies. Add the comment count to `PostCard`.

Acceptance:

- [ ] A new comment appears at the top and the count goes up without a reload.
- [ ] Editing, deleting, placeholders, and the empty, error, retry and "Load more" states work, also by keyboard.
- [ ] Post authors can delete other people's comments.
- [ ] Before and after screenshots are in the PR, and the design canvas is updated.

### Phase 9 — Replies: UI

**Status:** Not started  

Work:

- Add the reply composer and "View more replies".

Acceptance:

- [ ] A reply appears at the end of its thread without a reload.
- [ ] Loading more replies shows no duplicates, and there is no way to reply to a reply.
- [ ] Before and after screenshots are in the PR, and the design canvas is updated.

## Testing plan

- Service: text rules, parent rules, permissions, block filtering, failed lookups, events only for real changes.
- Handler: signed out, wrong origin, bad cursor and limit, rate limits, Redis failure, username required.
- Postgres: counts under simultaneous requests, order, paging, placeholders, query count.
- Frontend: like and undo on failure, composing, editing, deleting, replies, paging, empty and error states, signed out.
- Manual: three users in three browsers. Like, comment, reply, delete and block, reloading each time.

## Decisions

All six are **Proposed**. The owner decides.

### Q1 — Where are the counts stored?

**Status:** Proposed

**Context:** Version 1 put `like_count` and `comment_count` on `posts`. ADR 0004 says a module's tables are its own, so `reaction` and `comment` could not update them directly. The feed also chooses posts from an index alone, which works well only while most of the `posts` table is unchanged since the last vacuum. Every like would change it. We have not measured how much that would slow the feed.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. A small count table in each module (recommended)** | Follows ADR 0004; always matches the likes and comments; likes do not touch `posts` | Two more queries per page of posts; two more tables |
| B. Columns on `posts` | Counts come with the post, with no extra queries | Breaks ADR 0004 or needs a transaction across modules; every like changes the table the feed depends on |
| C. Count the rows on every read | No stored counts, so nothing can be wrong | Slower as a post gets more likes, on every card of every page |
| D. Count in Redis, saved to Postgres later | Fastest for very popular posts | Counts can be lost or wrong, and need repair jobs before we have the traffic |

**Recommendation:** Option A. [ADR 0003](../decisions/0003-postgres-redis.md) and the overview mention a Redis cache for counts. If you choose A, both will say that it comes later, if measurements show a need.

### Q2 — What happens to comments between people who blocked each other?

**Status:** Proposed

**Context:** You block Sam. Sam has commented on a mutual friend's post, and earlier on one of yours. [ADR 0010](../decisions/0010-symmetric-friendships-and-blocks.md) hides blocked people from each other, but says nothing about comments on other people's posts.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Hide them from both of you everywhere, and hide Sam's comments on your posts from everyone (recommended)** | Matches ADR 0010; Sam's old comments do not stay on your posts where you cannot see or delete them | Counts can be higher than what you see; replies under a hidden comment disappear too |
| B. Hide them only between the two of you | Simpler rule | Your friends still see Sam's comments on your posts, but you do not, so you cannot remove them |
| C. Show an "unavailable" placeholder | Counts match; other people's replies stay | Reveals that a block probably exists |
| D. Show everything | Simplest | Blocking does not stop someone from reaching you in comments |

**Recommendation:** Option A. Nothing is deleted, so unblocking brings the comments back. Exact counts for each viewer would need a block check across all comments of every post on a page.

### Q3 — What does a deleted comment look like?

**Status:** Proposed

| Option | Pros | Cons |
| --- | --- | --- |
| **A. A "Comment deleted" placeholder only if it has replies; otherwise it disappears (recommended)** | Keeps other people's replies; no clutter | Two cases to build and test |
| B. Always a placeholder (version 1) | One rule | Long threads fill with empty placeholders |
| C. Delete the replies too | Simplest list | One person can delete other people's words |

**Recommendation:** Option A.

### Q4 — Can signed-out visitors read comments on public posts?

**Status:** Proposed

**Context:** Signed-out visitors can already open public posts. Friend lists, however, require signing in.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Yes, like the post itself (recommended)** | One rule: whoever sees the post sees its comments; shared links show the conversation | Commenters' names and words are open to anyone, including people they blocked who sign out |
| B. No, they see only the counts and a link to log in | Protects commenters, who did not choose the post's privacy | A second visibility rule; shared links show less |

**Recommendation:** Option A, because it is the simplest rule to explain. Choose B if protecting commenters matters more to you than open links.

### Q5 — What do feed and profile cards show?

**Status:** Proposed

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Like button and counts; the comment count opens the post's page (recommended)** | Fast feed; one place for comments | Commenting takes one more click |
| B. Also the two newest comments | The feed feels livelier | More queries and block checks on every feed page |
| C. Comments open inside the card | No page change | The most UI work: long threads inside a scrolling feed |

**Recommendation:** Option A. B or C can be added later without changing the endpoints for single posts.

### Q6 — In what order are comments shown?

**Status:** Proposed

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Newest comments first, replies oldest first (recommended)** | Your comment appears right below the composer; new activity is visible without loading more; replies read as a conversation | Top-level comments read backwards |
| B. Everything oldest first | Reads from the beginning | On long threads, new comments are hidden behind "Load more" |

**Recommendation:** Option A.

## Details to confirm

Smaller choices. They apply unless the owner changes them.

- `commentCount` includes replies.
- Post authors can delete any comment they can see on their posts, but not edit it.
- Anyone who can see a post can comment on it. There is no "who can comment" setting.
- Liking and commenting need a username, like posting, but not a verified email. People can like their own posts.
- There is no `GET /v1/posts/{id}/likes`. Version 1 listed it without any UI.
- Someone who can no longer see a post cannot unlike it, or edit or delete their comments there, until they can see it again.
- If the counts cannot be loaded, the request fails with a 500, like a failed photo lookup.
- The first page of comments loads on the Next.js server with the post, as the feed does on Home.
- Further comments load with a "Load more" button, not automatically.
- The rate limits in [Redis](#redis). The comment limit is the one already listed in [09](09-safety-basics.md).

## Open questions

None beyond the decisions above.
