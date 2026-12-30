# Feature 08: Notifications

**Status:** Done  
**Owner:** —  
**Plan version:** 2

> The owner confirmed all eleven [decisions](#decisions), the [details](#confirmed-details), [ADR 0013](../decisions/0013-realtime-sse-redis-pubsub.md) and [ADR 0014](../decisions/0014-transactional-outbox.md) on 2026-12-26. Implement phases in order.

## Goal

People find out when someone sends them a friend request, accepts theirs, likes or comments on their post, or replies to their comment. A bell in the header shows how many notifications are unread, and updates within seconds while the app is on screen.

## Scope

### In scope

- Five types: `friend_request`, `friend_accept`, `post_like`, `post_comment`, `comment_reply`.
- An unread badge, a tray with the latest notifications, and a full page.
- Marking one or all as read.
- Live updates of the badge and tray while the tab is visible.
- One notification per post for likes, however many people like it (Q1).

### Out of scope

- Email and push notifications, and notification settings (see [Confirmed details](#confirmed-details)).
- Notifications about new posts. That is the feed ([06](06-news-feed.md)).
- Live updates of posts, likes and comments on the page itself.
- A separate WebSocket gateway. That is the later topology in the [overview](../00-project-overview.md).
- Notifying anyone that they were blocked or reported ([09](09-safety-basics.md)).

## User stories

- As a **user**, I want to know when someone wants to be friends or responds to me, without reloading.
- As a **user**, I want to open a notification and land on what it is about.
- As a **user**, I want to clear the badge without opening every notification.
- As a **user who blocked someone**, I do not want to see notifications about them.

## Functional requirements

| ID | Requirement |
| --- | --- |
| F-08-01 | Nobody is notified about their own action. |
| F-08-02 | A friend request notifies its recipient. Accepting it notifies the sender. |
| F-08-03 | A like notifies the post's author. All likes on one post share one notification. A new like marks it unread and moves it to the top (Q1). |
| F-08-04 | A comment notifies the post's author. |
| F-08-05 | A reply notifies the parent comment's author, and the post's author if that is someone else. If they are the same person, they get only `comment_reply` (Q6). |
| F-08-06 | The parent comment's author is not notified if they can no longer see the post (Q7). |
| F-08-07 | A notification is removed when its cause is gone: the request is no longer pending, no likes from others remain, or the comment or post is deleted (Q2). |
| F-08-08 | Blocking someone removes the notifications the two people have about each other. Unblocking does not bring them back. Lists also hide anyone in a block with the viewer, in either direction (Q8). |
| F-08-09 | An action and its event are saved together, so no notification is lost if the API stops (Q3). A failure while handling the event is logged and retried, and does not affect the action. |
| F-08-10 | Notifications are listed by latest activity, newest first, with an opaque cursor. |
| F-08-11 | A notification becomes read when it is opened, or through "Mark all as read". Opening the tray does not change anything (Q9). |
| F-08-12 | The unread count stops at 100, which the badge shows as "99+" (Q4). |
| F-08-13 | The stream tells the browser that something changed and gives the new unread count. It carries no names or text (Q5). |
| F-08-14 | A notification never contains post or comment text. If its post can no longer be seen, opening it shows the normal "not found" page. |
| F-08-15 | A failed block lookup is a 500. Notifications are never listed without the check. |

### What each notification says and opens

| Type | Text | Opens |
| --- | --- | --- |
| `friend_request` | `{name} sent you a friend request` | `/friends?tab=incoming` |
| `friend_accept` | `{name} accepted your friend request` | `/u/{username}` |
| `post_like` | `{name} liked your post`, `{name} and 1 other liked your post`, or `{name} and {n} others liked your post` | `/p/{postId}` |
| `post_comment` | `{name} commented on your post` | `/p/{postId}` |
| `comment_reply` | `{name} replied to your comment` | `/p/{postId}` |

`/friends` shows the tab in `?tab=`: `incoming` or `outgoing`. Without it, it shows Friends.

## Data model

### `notifications` (module `notification`)

| Column | Type | Notes |
| --- | --- | --- |
| `id` | `BIGINT PK` | Snowflake |
| `recipient_id` | `BIGINT NOT NULL` | Shard key. `REFERENCES users(id) ON DELETE CASCADE` until we shard |
| `type` | `TEXT NOT NULL` | `CHECK` on the five types |
| `actor_id` | `BIGINT NULL` | Who did it. NULL only for `post_like`, whose names are looked up when it is read. `REFERENCES users(id) ON DELETE CASCADE` |
| `post_id` | `BIGINT NULL` | Set for likes, comments and replies. `REFERENCES posts(id) ON DELETE CASCADE` |
| `comment_id` | `BIGINT NULL` | The new comment or reply. `REFERENCES comments(id) ON DELETE CASCADE` |
| `read_at` | `timestamptz NULL` | |
| `created_at` | `timestamptz NOT NULL` | |
| `updated_at` | `timestamptz NOT NULL` | Latest activity, used for ordering. Marking as read does not change it |

A `CHECK` ties the nullable columns to the type, and another rejects `actor_id = recipient_id`.

Indexes:

- PK `(id)`
- `notifications_recipient_idx` on `(recipient_id, updated_at DESC, id DESC)` for the list
- `notifications_unread_idx` on `(recipient_id) WHERE read_at IS NULL` for the badge
- `notifications_like_key`, unique on `(recipient_id, post_id) WHERE type = 'post_like'`
- `notifications_request_key`, unique on `(recipient_id, actor_id) WHERE type = 'friend_request'`
- `notifications_post_idx` on `(post_id) WHERE post_id IS NOT NULL`, and `notifications_comment_idx` on `(comment_id) WHERE comment_id IS NOT NULL`, for removal

### `outbox_events` (owned by `internal/platform`)

Events waiting to be handled ([ADR 0014](../decisions/0014-transactional-outbox.md), Q11). Handled events are deleted, so the table stays small.

| Column | Type | Notes |
| --- | --- | --- |
| `id` | `BIGINT PK` | Snowflake |
| `type` | `TEXT NOT NULL` | Such as `post.liked` |
| `payload` | `JSONB NOT NULL` | IDs only, as strings |
| `attempts` | `INT NOT NULL DEFAULT 0` | Failed attempts |
| `next_attempt_at` | `timestamptz NOT NULL` | When to try next |
| `created_at` | `timestamptz NOT NULL` | |

Index: `outbox_events_due_idx` on `(next_attempt_at, id)`.

### `reactions` (module `reaction`)

One new index, `(post_id, created_at DESC, user_id)`, finds the latest people who liked a post.

### Keeping notifications correct

- **Likes:** the unique index turns simultaneous first likes into one row.
- **Current state:** the worker handles one event at a time and checks the current state first: is the request still pending, the like still there, the comment still live, the pair still not blocked? An old or retried event therefore cannot bring back something that is gone.
- **Unlikes:** the row is removed only if no likes from others remain at that moment. A like saved just after that check has its own event, which creates the notification again.
- **No duplicates:** each event is handled and deleted in one transaction, so a crash cannot create a second notification.
- **Names on likes:** the count excludes the post's author. It includes people hidden by a block, as `likeCount` does. If none of the latest few people can be named, the text is "{n} people liked your post", or "Someone liked your post" for one.
- **Account deletion** ([02](02-accounts.md) phase 5) only marks the user as deleted, so the cascade does not run. That phase must also remove notifications about them. Until then, lists leave out people who no longer exist.

### Redis

| Key or channel | Use |
| --- | --- |
| `notif:stream:{userId}` | Pub/sub channel. Says that this user's notifications changed. Nothing is stored |
| `rate:notification:get:{userId}` | 300 per 15 min, list and count together |
| `rate:notification:write:{userId}` | 120 per 15 min, marking as read |
| `rate:notification:stream:{userId}` | 60 new streams per 15 min |

Rate limits allow the request if Redis is down, as in 05 to 07.

## API endpoints

All need a signed-in user, who can only reach their own notifications. The spec in `backend/api/openapi.yaml` lands before the backend.

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/v1/notifications` | One page. `limit` defaults to 20, maximum 50 |
| `GET` | `/v1/notifications/unread-count` | `{ "unreadCount": 3 }`, from 0 to 100 |
| `POST` | `/v1/notifications/{id}/read` | Mark one as read. Returns the unread count. Repeating it changes nothing |
| `POST` | `/v1/notifications/read-all` | Mark all as read. Returns the unread count |
| `GET` | `/v1/notifications/stream` | Live updates, `text/event-stream` |

**`Notification`:**

| Field | Notes |
| --- | --- |
| `id`, `type`, `updatedAt` | |
| `readAt` | null if unread |
| `actor` | Name, username and avatar. For likes, the latest person who can be shown, or null |
| `actorCount` | How many people a like notification covers. 1 for other types |
| `postId`, `commentId` | null when they do not apply |

Hidden notifications are left out after a page is read. A page can be short or empty while `nextCursor` is set, so clients rely on `nextCursor`.

**Stream:** sends `event: unread` with `{ "unreadCount": 3 }` on connecting and after every change, including marking as read in another tab. Changes within half a second of the last event share one event.

| Status | Code | When |
| --- | --- | --- |
| 400 | `validation_error` | Bad `id`, `cursor` or `limit` |
| 401 | `unauthenticated` | No valid session. A Redis failure is a 500, not a 401 |
| 403 | `origin_mismatch` | A write from another origin |
| 404 | `not_found` | The notification is missing, or belongs to someone else |
| 429 | `rate_limited` | With `Retry-After` |

## Module boundaries

`internal/notification` owns its table, service, handlers, stream and rate limits ([ADR 0004](../decisions/0004-modular-monolith.md)). Interfaces belong to the caller and are wired in `cmd/api`.

**Events other modules send.** Those marked *new* do not exist yet.

| Module | Events |
| --- | --- |
| `friend` | Request sent, request accepted; *new:* request no longer pending, user blocked |
| `reaction` | Post liked; *new:* post unliked |
| `comment` | Comment created; *new:* comment deleted |
| `post` | Post deleted |

**How events travel (Q3):** each module saves its event through `internal/platform/outbox` in the same transaction as the change. The worker then passes it to `notification`. This replaces the `Events` interfaces for the events above, so [04](04-friends.md) (F-04-16), [05](05-posts.md) (F-05-09) and [07](07-likes-and-comments.md) (F-07-13) change in the PRs that do it. The worker holds one database connection while the lookups below use another, so `PGX_MAX_CONNS` must be at least 2.

**What `notification` asks for:**

| Needs | Provided by |
| --- | --- |
| "Can this user see post X?" | `post`, with the existing `VisibleAuthor` |
| "Is this friend request still pending?" | `friend`, as a new lookup |
| "Does this user still like post X?" | `reaction`, as a new lookup |
| "Does anyone except the author like post X?" | `reaction`, as a new lookup |
| "Is this comment still live?" | `comment`, as a new lookup |
| Which of these users are in a block with user X | `friend`, with the existing `BlockedAmong` |
| The latest few people who liked each post, and how many, excluding the author | `reaction`, as a new batch lookup |
| Names, usernames and avatars | The existing batch lookup in `cmd/api` |

Modules only write events and never call `notification`, so there is no circular setup. `cmd/api` starts the worker after all modules exist, and stops it after the HTTP server on shutdown.

## Realtime

Reasons and alternatives are in [ADR 0013](../decisions/0013-realtime-sse-redis-pubsub.md).

- **Across replicas:** once a change to notifications is saved, it is published to Redis, and every API replica with a stream for that user passes it on. Each replica uses one Redis subscription connection, not one per user. If publishing fails, it is only logged: the change itself is already saved.
- **Timeouts:** the server ends every response after 60 seconds (`WriteTimeout` in `backend/cmd/api/server.go`). The stream replaces the read and write deadlines on its own connection with `http.ResponseController`, so other requests keep the limit. Each write gets a short deadline, so a stuck client is dropped.
- **Heartbeat:** a comment line every 15 seconds keeps proxies from closing the connection.
- **Sessions:** the session is checked every 60 seconds, without extending it. After a logout or password change the stream closes within a minute. Until then it can reveal only a count.
- **Shutdown:** open streams close as soon as shutdown starts, so they do not use up the 10 seconds given to other requests.
- **Missed messages:** Redis pub/sub does not store messages. Each connection starts with the current count, so nothing stays wrong after a reconnect.
- **Fallback:** if the stream fails, the browser asks for the count every 30 seconds and retries the stream with increasing delays, from about a second up to a minute.
- **Tabs:** only a visible tab holds a stream (Q10). Each tab has its own `EventSource`. It closes when the Page Visibility API reports the tab as hidden, and opens again when it is visible. There is no shared worker and no messaging between tabs.

## Frontend pages / components

Dark theme tokens, text in `frontend/lib/copy.ts`, named exports.

| Route, component or hook | Responsibility |
| --- | --- |
| `NotificationBell` | In `SiteHeader` for signed-in users with a username. Shows the badge and opens the tray |
| `NotificationTray` | The latest 20, "Mark all as read", and a link to `/notifications` |
| `NotificationItem` | Avatar, text, time and unread style. Opens the target and marks it as read |
| `/notifications` | The full list with "Load more". Signed-out visitors go to log in |
| `useNotifications` | From `NotificationsProvider`, which wraps the app. The count and list that the bell, tray and page share: stream, fallback polling, marking as read, and refetching when a tab becomes visible |

- **States:** loading, "No notifications yet.", an error with a retry button, and rate limited. The empty text appears only with no items and no `nextCursor`.
- **Live changes:** an open tray refetches its first page after every change, at most once every 5 seconds so that a popular post does not use up the rate limit. Items are matched by ID, so none is shown twice. On `/notifications`, older pages stay below the new first page, unless there may be a gap between them. Then the list starts again from the first page.
- **Marking as read** updates at once and goes back if the request fails. It never delays opening the target.
- **Header space:** the header is narrow and already has several links, so the bell must also work on a phone-sized screen.
- **Accessibility:** the bell's name includes the count. The tray closes with Escape and returns focus to the bell. Unread is not shown by color alone. Count changes are announced politely.

## Non-functional and scaling considerations

- **Targets:** a page of notifications 100 ms p95, the unread count 20 ms, and a live update within 2 seconds.
- **Cost to writers:** likes, comments and requests save one extra small row, within the 200 ms target for writes.
- **Worker:** it checks for events every second. One event at a time handles today's traffic, but not the overview's stress shape. [ADR 0014](../decisions/0014-transactional-outbox.md#scaling-later) says when and how to add more workers.
- **List cost:** the number of queries does not depend on the number of notifications.
- **Counting:** stops after 100 rows, so many unread notifications do not make it slower.
- **Popular posts:** likes on one post update the same notification, as they already do for its like count.
- **Growth:** at the overview's stress shape (10M daily users, 100 likes and 20 comments each), comments and replies alone could add about 200M rows a day. Retention and partitioning are needed long before that.
- **Connections:** streams follow the number of visible tabs, not registered users. A dedicated gateway can replace them later.

## Security and privacy

- Every query filters by the signed-in user. Someone else's notification is a 404.
- The user comes from the session, never from the URL.
- The stream uses the session cookie. CORS allows only the web origin, with credentials.
- Text from posts and comments is never copied here, so a privacy change or deletion leaves no copy behind.
- A post's author learns who recently liked it, which the app does not show anywhere else today. Other people do not.
- Logs may contain user, post and notification IDs, never names.

## Dependencies on other features

- Requires: [04](04-friends.md), [05](05-posts.md) and [07](07-likes-and-comments.md), all Done.
- Affects: account deletion in [02](02-accounts.md) phase 5, which must remove notifications about the deleted user.

## Implementation phases

Each phase is **one PR**, merged in this order. Notifications are usable after phase 6 and live after phase 9.

### Phase 1 — API contract

**Status:** Done  

Work:

- Add the list, count and read endpoints and `Notification`. Regenerate the frontend types.

Acceptance:

- [x] The spec passes lint, the generated types are up to date, and the frontend type check passes.
- [x] The descriptions explain short pages, `actorCount` and the limit of 100.

### Phase 2 — Outbox (backend)

**Status:** Done  

Work:

- Add the `outbox_events` migration, the function that saves events, and the worker. Nothing uses them yet.

Acceptance:

- [x] The migration runs up and down against Postgres in CI.
- [x] If the caller's transaction is rolled back, its event is not saved.
- [x] A crash before, during or after handling neither loses an event nor handles it twice.
- [x] A failing event is retried with increasing delays and does not hold up others.
- [x] Two API instances never handle events at the same time.
- [x] Shutdown waits for the current event, and the worker logs a warning when events wait over a minute.

### Phase 3 — Creating notifications (backend)

**Status:** Done  

Work:

- Add the migration and `internal/notification`. Save an event with each request, acceptance, like, comment and reply, and handle it.

Acceptance:

- [x] The migration runs up and down against Postgres in CI.
- [x] Each type reaches the right people. Your own actions notify nobody.
- [x] A reply to the post author's own comment creates one notification.
- [x] A parent comment's author who can no longer see the post is not notified.
- [x] 50 simultaneous likes on one post create one notification.
- [x] A like from another person marks an existing notification unread and moves it to the top.
- [x] Every action saves its event in the same transaction, and a repeated like saves none.
- [x] If the API stops right after an action, its notification appears after a restart.
- [x] An event whose cause is already gone creates nothing.
- [x] A failure in `notification` does not affect the like, comment or request.

### Phase 4 — Removing notifications (backend)

**Status:** Done  

Work:

- Add the new events and remove notifications whose cause is gone.

Acceptance:

- [x] Accepting, declining or cancelling a request removes its notification, also when a request in the other direction accepts it.
- [x] Removing the last like removes the notification. Removing one of several does not.
- [x] A like at the same moment as the last unlike keeps its notification, and a late "liked" event does not bring back a removed one.
- [x] Deleting a comment or post removes its notifications.
- [x] Blocking removes notifications in both directions.

### Phase 5 — Reading notifications (backend)

**Status:** Done  

Work:

- Add the list, count and read endpoints, the lookup and index in `reaction`, and rate limits.

Acceptance:

- [x] Someone else's notification is a 404.
- [x] People in a block with the viewer are hidden in either direction. A failed block lookup returns 500.
- [x] Paging does not skip or repeat notifications that share a timestamp.
- [x] The number of queries per page is the same for 1 and 50 notifications.

### Phase 6 — Bell and tray (UI)

**Status:** Done  

Starts after phases 1 to 4 of the [redesign](13-redesign-and-themes.md), which build the header it goes in. The bell, tray and notifications page are drawn on the design canvas and approved by the owner first.

Work:

- Add the bell, badge and tray, with the count checked every 30 seconds while the tab is visible. Give the `/friends` tabs a URL.

Acceptance:

- [x] Every type shows the right text and opens the right page.
- [x] Opening one, and "Mark all as read", update the badge at once. A failure puts it back.
- [x] Signed-out visitors, and users without a username, see no bell.
- [x] Loading, empty, error and "99+" states work, also by keyboard and on a phone-sized screen.
- [x] Before and after screenshots are in the PR, and the design canvas is updated.

### Phase 7 — Notifications page (UI)

**Status:** Done  

Work:

- Add `/notifications` with "Load more", and link to it from the tray.

Acceptance:

- [x] Paging shows no duplicates, also when a notification moves to the top in between.
- [x] Marking as read on the page and in the tray stay in step.
- [x] Screenshots are in the PR, and the design canvas is updated.

### Phase 8 — Stream (backend)

**Status:** Done  

Work:

- Add the stream to the spec, then the endpoint, publishing and Redis subscription.

Acceptance:

- [x] Without a session it is a 401.
- [x] A change handled by one API instance reaches a stream on another.
- [x] A stream stays open for more than 60 seconds, with heartbeats.
- [x] It closes within a minute of a logout or password change, and at once on shutdown.
- [x] If Redis pub/sub fails, likes, comments and requests still work.

### Phase 9 — Live updates (UI)

**Status:** Done  

Work:

- Connect the badge and tray to the stream, with polling as the fallback.

Acceptance:

- [x] With two users in two visible windows, a like by one updates the other's badge within 2 seconds.
- [x] A hidden tab holds no stream, and is up to date as soon as it is shown again.
- [x] When the stream fails, polling takes over, and stops when the stream is back.
- [x] Logging out closes the stream.

## Testing plan

- Outbox: rollback, crash and restart, retries, two instances, shutdown.
- Service: recipients for each type, no self-notification, removal, block filtering, failed lookups.
- Handler: signed out, wrong origin, other people's notifications, bad cursor and limit, rate limits, Redis failure.
- Postgres: simultaneous likes and unlikes, order, paging, the count limit, query count.
- Stream: two instances sharing one Redis, heartbeat, lifetime past 60 seconds, session end, shutdown.
- Frontend: text and link for each type, marking as read and undo on failure, stream failure and recovery, hidden tabs, keyboard use.
- Manual: two users in two browsers. Request, accept, like, comment, reply, delete and block.

## Decisions

The owner confirmed all eleven on 2026-12-26, choosing the recommended option each time except for Q3. Q11 follows from that choice.

### Q1 — How are likes on one post grouped?

**Status:** Decided — option A

**Context:** Version 1 created one row per like and hid the extras in the list. The badge could then still show 50 for one popular post. The choice shapes the table, so it cannot wait for a later phase.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. One row per post; names and count looked up when read (chosen)** | One tray item and one badge count per post; names stay right after an unlike or a block | Needs a lookup and index in `reaction`; the author learns who liked the post, which only the count shows today; liking again after an unlike marks it unread again |
| B. One row per like | Simplest to write | A popular post floods the tray and badge |
| C. One row per like, grouped when read | Exact history | Hard to page and count correctly; many rows |
| D. One row per post, plus a table of who is in each group | No lookup in `reaction` | Copies data that `reaction` already has, and must be kept in step with it |

### Q2 — What happens when the cause is undone?

**Status:** Decided — option A

**Context:** Someone likes your post and changes their mind, cancels a request, or deletes a comment.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Remove the notification (chosen)** | The tray never points at something that is gone; an answered request does not stay unread | Four new events; an item can vanish while you look at it |
| B. Keep it | Nothing more to build | Opens pages where there is nothing to see; reveals likes and requests people took back |
| C. Remove only unread ones | You keep what you already saw | Two rules to explain and test |

### Q3 — Can a notification be lost?

**Status:** Decided — option B

**Context:** The like or comment is saved first, by its own module. If the API stops before the notification is saved, it never appears. The recommendation was A. The owner chose B so that no notification is lost.

| Option | Pros | Cons |
| --- | --- | --- |
| A. Accept that rare loss, log failures, and ignore client disconnects | Simple; uses the event interfaces we have | A crash or database error at the wrong moment loses one notification, or leaves an outdated one |
| **B. Outbox: save the event with the like, and deliver it later (chosen)** | Nothing is lost | A new table, a background worker and retries; notifications arrive about a second later |
| C. Save the notification together with the like | Nothing is lost | A bug in notifications would make likes and comments fail |

### Q4 — Where does the unread count come from?

**Status:** Decided — option A

**Context:** Version 1, the [overview](../00-project-overview.md) and [ADR 0003](../decisions/0003-postgres-redis.md) put it in Redis. Both now follow option A.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Count in Postgres, stopping at 100 (chosen)** | Always matches the list; nothing to repair; small index | One short query per check; no exact number above 99 |
| B. Counter in Redis | Fastest | Drifts when an update is missed, and needs repair |
| C. Cache the Postgres count in Redis | Fast, and corrects itself when it expires | Every change must clear it, for a query that is already cheap |

### Q5 — How do live updates reach the browser?

**Status:** Decided — option A — [ADR 0013](../decisions/0013-realtime-sse-redis-pubsub.md)

| Option | Pros | Cons |
| --- | --- | --- |
| **A. SSE that sends only the new count (chosen)** | One-way is enough; uses the session cookie; built into browsers; a missed message does no harm; privacy checks stay in the list | An open tray makes one more request per change |
| B. SSE that sends the whole notification | An open tray updates without another request | Needs the name and block checks in a second place; missed messages leave gaps |
| C. WebSocket | Two-way, useful for chat | We have no chat; needs a library, its own origin check and its own reconnect logic |
| D. Polling only | Nothing new to run | Up to 30 seconds late, which misses the realtime requirement (FR-08) |

### Q6 — You reply to the post author's own comment. What do they get?

**Status:** Decided — option A

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Only "replied to your comment" (chosen)** | One action, one notification; the more specific text | None significant |
| B. Only "commented on your post" | One notification | Hides that it was a reply to them |
| C. Both | Matches both rules literally | Two notifications for one comment |

### Q7 — Is someone notified of a reply on a post they can no longer see?

**Status:** Decided — option A

**Context:** You comment on a friend's post, then stop being friends. Someone replies to your comment.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. No (chosen)** | Follows the post's privacy; no dead links | One more visibility check per reply |
| B. Yes | Simplest | Reveals activity on a hidden post, and opens "not found" |

Notifications created before they lost access, for example by unfriending, stay in the list and open "not found". Blocking is different: it removes them (Q8).

### Q8 — What happens to notifications when one person blocks another?

**Status:** Decided — option A

**Context:** [ADR 0010](../decisions/0010-symmetric-friendships-and-blocks.md) hides blocked people from each other.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Remove them, and also filter the list (chosen)** | The badge matches the list; the filter covers anything created at the same moment | Unblocking does not bring them back |
| B. Only filter the list | Unblocking brings them back, as with comments | The badge can count notifications you cannot see or open |
| C. Leave them | Nothing to build | You keep seeing someone you blocked |

### Q9 — When does a notification count as read?

**Status:** Decided — option A

| Option | Pros | Cons |
| --- | --- | --- |
| **A. When opened, or with "Mark all as read" (chosen)** | Nothing is cleared by accident; one simple state | The badge stays until you act |
| B. When the tray is opened | The badge clears easily | You lose track of what you have not looked at |
| C. Opening the tray clears the badge, but items stay unread until opened | Familiar from large networks | Two states, "seen" and "read", to store, sync and explain |

### Q10 — What about many open tabs?

**Status:** Decided — option A

**Context:** A shared worker, or one tab passing updates to the others, would be ways to build option B.

Without HTTP/2, browsers allow about six connections to one server. A stream uses one permanently, so six tabs could block every other API request. Local development runs without HTTP/2.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Only visible tabs hold a stream (chosen)** | Little code; fewer server connections; the badge is visible only in a visible tab anyway | A hidden tab updates only when shown again; more than five visible windows would still be a problem |
| B. All tabs share one stream | Hidden tabs stay up to date | Tabs must agree on which one connects and take over when it closes |
| C. Every tab holds a stream, and production requires HTTP/2 | No browser code for it | Breaks local development with many tabs; many more server connections |

### Q11 — Where does the outbox live?

**Status:** Decided — option A — [ADR 0014](../decisions/0014-transactional-outbox.md)

**Context:** Q3 needs events to be saved in the same transaction as the change. Four modules send them: `friend`, `reaction`, `comment` and `post`. ADR 0004 says a module does not touch another module's tables.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. One table owned by `internal/platform` (chosen)** | One table, one worker and one set of tests; any module may use `platform`; new events need no migration | Modules share a table, so a later split must separate it |
| B. One table in each module | Each module is ready to split | Four copies of the same table and queries, and a worker that reads all of them |

Option A gives the same guarantee with much less code, and handled events are deleted, so there is little to move in a later split. To handle more events, we add workers to the same table, not more tables.

## Confirmed details

- No email notifications.
- No "pause" or per-type settings. Everything is on.
- Notifications are kept until their cause is gone or the account is deleted. A later plan adds a retention period, such as 90 days.
- The tray shows the latest 20. The full page uses a "Load more" button, as comments do.
- The list shows no post or comment text.
- Unfriending someone does not remove the earlier "accepted your friend request".
- Opening a comment notification goes to the post, not to the exact comment.
- The bell needs a username, like the other profile links in the header.
- The rate limits in [Redis](#redis).

## Open questions

None.
