# Feature 04: Friends

**Status:** In progress (plan)  
**Owner:** —  
**Plan version:** 2

> Plan-only until the stacked implementation PRs land. Do not start [05](05-posts.md) until the required phases below are merged. Profiles **must** stay block-aware via the existing `blocks` interface (`profile.NoopBlocks` today); this feature replaces the no-op in `cmd/api` and must not reimplement profile HTTP.

## Goal

People can send, accept, decline, and cancel friend requests; unfriend; block and unblock; and list friends (their own list, and a friend’s list on `/u/{username}`). The profile page shows the relationship and the matching action. The graph is the ACL for later `friends` / `onlyMe` posts and the source for the news feed.

## Scope

### In scope

- Friend requests: send, accept, decline, cancel (sender).
- Idempotent re-send of an already-pending request from the same sender.
- Auto-accept when the target already has a pending request toward the sender.
- Dual-row accepted friendships ([ADR 0010](../decisions/0010-symmetric-friendships-and-blocks.md)).
- Unfriend (either party); symmetric delete.
- Paginated friends list: **me** (`/friends`) and **on a user’s profile**.
- Incoming and outgoing pending lists (owner only).
- Relationship on `GET /v1/users/{username}/relationship` and the profile action button.
- Block / unblock. Block removes friendship and pending requests; mutual hide (404) on profiles and friend APIs.
- `Blocked` / `AreFriends` interfaces for profile (this feature) and post/feed (later).
- Friend cap **5 000**. Max **20** pending outgoing. Rate limits on send/block.
- In-process domain events (no-op listener until [08](08-notifications.md)).

### Out of scope

- Followers / following, pages, friend lists / circles, close-friends.
- “People you may know” / suggestions.
- Friends-of-friends as a post privacy (MVP is `public` / `friends` / `onlyMe` only).
- Header badge for incoming count (wait for 08).
- Redis `friends:{userId}` SET cache (Postgres is enough at cap 5 000; note for later).
- Google sign-in, account deletion, posts, feed, notifications.

## User stories

- As a **user**, I want to add someone from their profile, so that we become friends.
- As a **user**, I want to see incoming requests and accept or decline them, so that I control my graph.
- As a **user**, I want to cancel a request I sent by mistake.
- As a **user**, I want to unfriend or block someone, so that they leave my graph and cannot reach me.
- As a **user**, I want to see my friends in one place, and see a friend’s friends on their profile.
- As a **blocked user**, I want the other person’s profile to look missing (404), so that block state does not leak.

## Functional requirements

| ID | Requirement |
| --- | --- |
| F-04-01 | `POST /v1/friend-requests` with `{ "username" }` creates `pending` when the pair is not friends, neither has blocked the other, the target exists, and the sender is not the target. Unknown JSON fields are rejected. |
| F-04-02 | Cannot friend yourself → 400 `validation_error`. |
| F-04-03 | Same-sender duplicate pending → **200** with the existing request (idempotent). Do not insert a second pending row. |
| F-04-04 | If the target already has a **pending** request toward the sender, `POST` **accepts** that request (same as F-04-06). Response is that request with `status: accepted`. |
| F-04-05 | Target missing, deleted, or blocked either way → **404** `not_found` (same body; no existence leak). |
| F-04-06 | `POST /v1/friend-requests/{id}/accept` (recipient only): in one transaction, mark the request `accepted` (`responded_at` set), cancel the reverse pending if any, insert **both** `friendships` rows with the same `created_at`. Non-recipient or unknown id → 404. Already accepted by this recipient → 200 idempotent. |
| F-04-07 | Decline (recipient) sets `declined` + `responded_at`. No friendship rows. Cancel (sender) sets `cancelled` + `responded_at`. Wrong party → 404. Terminal states are not reversible except by a **new** pending send after decline/cancel. |
| F-04-08 | Unfriend `DELETE /v1/friends/{userId}` deletes **both** rows. Either party. Not friends → 404. |
| F-04-09 | Block `POST /v1/blocks` `{ "username" }`: insert block (idempotent 200), delete both friendship rows, mark pending requests both directions `cancelled`. Unblock `DELETE /v1/blocks/{userId}` deletes only the block row. Unblock does **not** restore friendship or requests. |
| F-04-10 | After block, each user gets **404** on the other’s profile, relationship, friends list, and request/unfriend/block-target APIs. The blocker still sees the target on **their** `/settings/blocks` list. |
| F-04-11 | Lists (friends, incoming, outgoing, blocked, profile friends) are **cursor**-paginated. Default `limit=20`, max `50`. Cursor is opaque; never `OFFSET`. Invalid cursor → 400 `validation_error`. |
| F-04-12 | `GET /v1/friends` is the caller’s friends. `GET /v1/users/{username}/friends` is that user’s friends: allowed for any **signed-in** viewer who can see the profile (not blocked). Anonymous → 401. Blocked/missing → 404. Incoming/outgoing/blocked boxes are **owner only**. |
| F-04-13 | `GET /v1/users/{username}/relationship` (auth required) returns `self` \| `none` \| `outgoing` \| `incoming` \| `friends` \| `blocked` (meaning **viewer blocked** the profile). Includes `friendCount` of the profile owner and `requestId` when status is `outgoing` or `incoming`. Blocked-by-them or missing → 404. |
| F-04-14 | Friend cap **5 000** per user (either side of an accept). Over cap → 409 `friend_limit`. Pending outgoing cap **20** → 409 `pending_limit`. |
| F-04-15 | Rate limits (Redis sliding window, 15 min, **fail-open** like auth/profile): send 50/user; accept/decline/cancel 60/user; unfriend 30/user; block/unblock 30/user; list GETs 120/user. |
| F-04-16 | After accept and after send, call an `Events` interface (no-op until 08). Do not fail the HTTP request if the listener errors; log `request_id` + `user_id`. |
| F-04-17 | Friendship and block writes never `SELECT` `users` or `profiles`. Hydrate list cards through a caller-owned `People` interface implemented by profile in `cmd/api`. Resolve send/block usernames the same way. |

## Data model

All IDs are Snowflake `BIGINT` ([ADR 0006](../decisions/0006-snowflake-ids.md)). Lasting graph choice: [ADR 0010](../decisions/0010-symmetric-friendships-and-blocks.md).

`users` / `profiles` stay owned by 02 / 03. This module stores only user IDs.

### `friend_requests`

| Column | Type | Notes |
| --- | --- | --- |
| `id` | `BIGINT PK` | Snowflake |
| `from_user_id` | `BIGINT NOT NULL` | Sender (shard-ish) |
| `to_user_id` | `BIGINT NOT NULL` | Recipient |
| `status` | `TEXT NOT NULL` | `pending` \| `accepted` \| `declined` \| `cancelled` (`CHECK`) |
| `created_at` | `timestamptz NOT NULL` | |
| `responded_at` | `timestamptz NULL` | Set when leaving `pending` |

Indexes:

- PK `(id)`
- unique `friend_requests_pending_pair` on `(from_user_id, to_user_id) WHERE status = 'pending'`
- `friend_requests_incoming_pending` on `(to_user_id, created_at DESC, id DESC) WHERE status = 'pending'`
- `friend_requests_outgoing_pending` on `(from_user_id, created_at DESC, id DESC) WHERE status = 'pending'`
- `CHECK (from_user_id <> to_user_id)`

Optional `REFERENCES users(id) ON DELETE CASCADE` until we shard; not a cross-module SELECT.

### `friendships`

| Column | Type | Notes |
| --- | --- | --- |
| `user_id` | `BIGINT NOT NULL` | Owner of this copy (shard key) |
| `friend_id` | `BIGINT NOT NULL` | The other person |
| `created_at` | `timestamptz NOT NULL` | Identical on both rows of the pair |

Indexes:

- PK `friendships_pkey` on `(user_id, friend_id)`
- `friendships_user_created_idx` on `(user_id, created_at DESC, friend_id DESC)`
- `CHECK (user_id <> friend_id)`

Always write both directions in one transaction. `AreFriends(a,b)` uses the PK `(a,b)` only.

### `blocks`

| Column | Type | Notes |
| --- | --- | --- |
| `blocker_id` | `BIGINT NOT NULL` | Actor |
| `blocked_id` | `BIGINT NOT NULL` | Target |
| `created_at` | `timestamptz NOT NULL` | |

Indexes:

- PK `blocks_pkey` on `(blocker_id, blocked_id)`
- `blocks_blocked_idx` on `(blocked_id)` (the reverse PK get is `(blocked_id, blocker_id)`; this index also supports “who blocked U” later)
- `CHECK (blocker_id <> blocked_id)`

### Redis

| Key | Value | TTL | Notes |
| --- | --- | --- | --- |
| `rate:friend:send:{userId}` | sliding window | 15 min | |
| `rate:friend:respond:{userId}` | sliding window | 15 min | accept/decline/cancel |
| `rate:friend:unfriend:{userId}` | sliding window | 15 min | |
| `rate:friend:block:{userId}` | sliding window | 15 min | block and unblock |
| `rate:friend:list:{userId}` | sliding window | 15 min | GET lists + relationship |

Do **not** add `friends:{userId}` SET in this feature. Count is `SELECT COUNT(*) FROM friendships WHERE user_id = $1` (≤ 5 000 PK prefix). Rate-limit Redis errors fail **open**.

## API endpoints

All paths under `/v1`. JSON `camelCase`. IDs are decimal strings. Mutating routes require `Origin` matching `WEB_ORIGIN` and `cookieAuth`. Precise schemas live in `backend/api/openapi.yaml` (contract first). Examples use obviously fake values (`minh`, `lan`, `193848201234567890`, `193848201234567891`) — never high-entropy tokens.

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| `POST` | `/v1/friend-requests` | user | Send (or auto-accept incoming) |
| `GET` | `/v1/friend-requests` | user | `box=incoming\|outgoing` pending lists |
| `POST` | `/v1/friend-requests/{id}/accept` | user (recipient) | Accept |
| `POST` | `/v1/friend-requests/{id}/decline` | user (recipient) | Decline |
| `POST` | `/v1/friend-requests/{id}/cancel` | user (sender) | Cancel |
| `GET` | `/v1/friends` | user | Friends of **me** |
| `DELETE` | `/v1/friends/{userId}` | user | Unfriend |
| `GET` | `/v1/users/{username}/friends` | user | Friends of that user |
| `GET` | `/v1/users/{username}/relationship` | user | Status + `friendCount` + `requestId` |
| `GET` | `/v1/blocks` | user | Users **I** blocked |
| `POST` | `/v1/blocks` | user | Body `{ username }` |
| `DELETE` | `/v1/blocks/{userId}` | user | Unblock |

Query on lists: `cursor` (optional opaque string, max 256 chars), `limit` (default 20, min 1, max 50). Incoming/outgoing also require `box`.

### Schemas (logical)

`FriendUser`: `id`, `username`, `displayName`, `avatarUrl` (nullable). Same public card as a profile chip; **no** email.

`FriendRequest`: `id`, `from` (`FriendUser`), `to` (`FriendUser`), `status`, `createdAt` (RFC 3339 UTC), `respondedAt` (nullable).

`FriendRequestList`: `items` (`FriendRequest[]`), `nextCursor` (nullable string).

`FriendList`: `items` (`FriendUser[]` plus each item’s `friendsSince` RFC 3339), `nextCursor` (nullable), `friendCount` (int, total friends of the listed user).

`Relationship`: `status` (`self` \| `none` \| `outgoing` \| `incoming` \| `friends` \| `blocked`), `friendCount` (int ≥ 0), `requestId` (Snowflake string or null).

`CreateFriendRequest`: `{ "username": Username }`, `additionalProperties: false`.

`CreateBlock`: `{ "username": Username }`, `additionalProperties: false`.

### Errors

| Status | Code | When |
| --- | --- | --- |
| 400 | `validation_error` | Bad JSON, unknown field, bad username, self-target, bad cursor, bad `box`, bad `limit` |
| 401 | `unauthenticated` | Missing/invalid session |
| 403 | `origin_mismatch` | Mutating call, Origin ≠ `WEB_ORIGIN` |
| 404 | `not_found` | Unknown user/request, wrong party, blocked pair, not friends on unfriend, not blocked on unblock |
| 409 | `already_friends` | Send when already friends (not used for idempotent pending) |
| 409 | `friend_limit` | Either side at 5 000 friends |
| 409 | `pending_limit` | Sender already has 20 pending outgoing |
| 429 | `rate_limited` | Redis window; `Retry-After` |

CORS already allows GET/POST/DELETE. No new methods.

## Frontend pages / components

Dark theme tokens only (`background`, `foreground`, `muted`, `subtle`, `accent`, `on-accent`, `surface`, `border`, `danger`) — [ADR 0008](../decisions/0008-dark-theme.md). Copy in `frontend/lib/copy.ts`. `"use client"` only for action buttons, tabs, and infinite-scroll lists. Named exports; filename matches the export.

| Route or component | Responsibility |
| --- | --- |
| `/u/[username]` | Existing shell **plus** relationship button and a friends section (count + list or empty). 404 unchanged (covers block). |
| `FriendButton` | State machine: Add friend / Requested (cancel) / Accept + Decline / Friends (unfriend confirm) / Blocked (unblock) / none on `self`. |
| `/friends` | Session required. Tabs: Friends, Incoming, Outgoing. Accept/decline/cancel/unfriend. Empty states. |
| `/u/[username]` friends | Signed-in list under the bio (link “N friends” to an in-page section). Strangers who are signed in still see the list (F-04-12). Anonymous: no list (sign-in copy). |
| `/settings/blocks` | Unblock list; empty state. Session required. |
| `SiteHeader` | Link to `/friends` when the viewer has a username. |
| `UsernameGate` | `/friends` and `/settings/blocks` stay gated (must claim a username). `/u/*` already allowed. |

`pnpm` in `frontend/` ([12](12-frontend-pnpm.md)). Tests: Vitest + Testing Library for the button state machine, incoming accept/decline, empty friends, blocked 404 still looks like not-found, blocks empty/unblock. UI PRs embed **real dark-theme screenshots** in the PR body; PNGs go in `docs/web/screenshots/` via **Git LFS**. Use raw GitHub URLs in the description (`https://github.com/anhtuta/friendfold/raw/<branch>/docs/web/screenshots/...`).

## Privacy, authz, and personal data

| Action | Anonymous | Other user | Owner | Blocked pair |
| --- | --- | --- | --- | --- |
| Profile GET (03) | public fields | public fields | public fields | **404** (both directions) |
| Relationship GET | 401 | status + count | `self` + count | **404** |
| `GET /v1/friends` | 401 | 401 | list | n/a |
| `GET /v1/users/{u}/friends` | 401 | list if profile visible | list | **404** |
| Incoming / outgoing / blocks | 401 | 401 | list | n/a |
| Send / accept / … | 401 | n/a | own actions | **404** |

- Hidden resources return **404**, not 403.
- Block list is only the blocker’s. The blocked user must not learn they were blocked (profile 404 is enough).
- Graph edges are personal data (Law 91/2025). No public dump of another user’s incoming requests.
- Do not log request tokens, session IDs, or emails. Log `request_id`, `user_id`, `action`, peer `user_id`.

## Non-functional and scaling considerations

- Accept / unfriend / block p95 **200 ms** including both-direction writes ([00](../00-project-overview.md)).
- Friends page p95 **100 ms**; cursor `(created_at DESC, friend_id DESC)` on the owner’s `user_id` prefix.
- `user_id` / `from_user_id` / `blocker_id` are the shard keys. Do not introduce a global sequence or a single undirected edge ([ADR 0010](../decisions/0010-symmetric-friendships-and-blocks.md)).
- Average degree is small; cap 5 000 bounds feed fan-out for 06. Do **not** use recursive CTEs for feed; 06 reads this table (or a later Redis SET) as a `friend_id` list.
- Hydration of `FriendUser` is `People.ByIDs` (one batched profile lookup per page, ≤ 50). Do not N+1.
- 100M users × ~200 friends × 2 rows is hundreds of GiB — fine next to media and feed. Indexes listed above must exist before this feature is marked shipped.

## Cross-module interfaces

Owned by the **caller**, implemented by the callee, wired in `cmd/api` ([ADR 0004](../decisions/0004-modular-monolith.md)).

**Profile already owns** (keep the method name; do not rename):

```
// internal/profile
type blocks interface {
    Blocked(ctx context.Context, viewerID, ownerID int64) (bool, error)
}
```

`profile.NoopBlocks` stays for tests. Production `cmd/api` mounts `friend.Service` (one-direction `Blocked`). Profile continues to call **both** directions in `denyIfBlocked`.

**Friend owns:**

```
// internal/friend
type People interface {
    ByUsername(ctx, username string) (Person, error) // ErrNotFound if missing
    ByIDs(ctx, ids []int64) (map[int64]Person, error)
}

type Person struct {
    ID          int64
    Username    string
    DisplayName string
    AvatarURL   string
}

type Events interface {
    FriendRequestSent(ctx, fromID, toID, requestID int64)
    FriendRequestAccepted(ctx, fromID, toID, requestID int64)
}
```

`cmd/api` implements `People` with the profile store + account display names + public URL join (same rules as `PublicProfile`). Missing ids are omitted from the map (deleted users drop out of lists).

**Exported for 05/06** (implemented now, unused until those features):

```
func (s *Service) AreFriends(ctx, a, b int64) (bool, error)
func (s *Service) Blocked(ctx, blockerID, blockedID int64) (bool, error)
```

Do not add a `FriendChecker` inside `profile` beyond `blocks`.

Preserve comments in `backend/cmd/api/main.go`. Mount friend next to profile. Replace `profile.NoopBlocks{}` with the friend adapter when the block phase lands (not earlier — requests phase must not change profile block behavior).

## Security extras

- CSRF: Origin check on every mutating `/v1/friend-requests*`, `/v1/friends*`, `/v1/blocks*`.
- Snowflake path params: reject non-digit / overflow → 404 (not 500).
- Pagination: cap `limit`; opaque cursor is `base64url(created_at RFC3339Nano + " " + id)` (or equivalent). Do not accept raw SQL.
- Send by username only (normalized lowercase, same rules as profile). Do not accept a body `userId` in MVP (avoids ID-oracle probes).
- Self-block is 400.

## Dependencies on other features

- Requires: [01](01-project-foundation.md) shipped; [02](02-accounts.md) phases 1–3 (session); [03](03-profiles.md) **all implementation phases merged** (username, public profile, `BlockChecker` no-op).
- Soft-enables: 05 (`AreFriends` / `Blocked` for post privacy), 06 (friend id list for feed), 08 (request/accept events).
- Tooling: [11](11-local-dev-tooling.md), [12](12-frontend-pnpm.md). No new Compose services.

## Implementation phases

Each phase is **one PR**, one concern. Stack on the previous branch; merge **in this order**. Do not mark a phase **Shipped** until it is merged to `main`. Open PRs use **In progress** and the PR link.

### Merge order (all of feature 04)

1. This plan + [ADR 0010](../decisions/0010-symmetric-friendships-and-blocks.md) + docs index
2. Phase 1 — OpenAPI
3. Phase 2 — Migration + sqlc
4. Phase 3 — Friend-request backend (send / accept / decline / cancel)
5. Phase 4 — Friends list, unfriend, relationship backend
6. Phase 5 — Blocks backend + wire profile `Blocked`
7. Phase 6 — Profile `FriendButton`
8. Phase 7 — `/friends` page (friends + incoming + outgoing)
9. Phase 8 — Profile friends list + `/settings/blocks`

### Phase 1 — OpenAPI contract

**Status:** In progress  
**PR:** https://github.com/anhtuta/friendfold/pull/54 (after https://github.com/anhtuta/friendfold/pull/53)

Work:

- Add tag `friend` and the endpoints/schemas/errors listed above to `backend/api/openapi.yaml`.
- Document Origin on mutating routes, cursor/limit, `box` enum, 404 vs 409 codes.
- Fake examples only (`minh`, `lan`, `example-user-id` not used — use the same Snowflake example strings as profiles).
- Regenerate `frontend/lib/api/schema.d.ts` (`pnpm openapi:types`).

Acceptance:

- [ ] Redocly lint passes.
- [ ] IDs are strings; `FriendUser` has no email.
- [ ] Examples are low-entropy fakes.
- [ ] `limit` maximum 50 documented.

### Phase 2 — Migration + sqlc

**Status:** In progress  
**PR:** https://github.com/anhtuta/friendfold/pull/56 (after https://github.com/anhtuta/friendfold/pull/54)

Work:

- Goose `00005_friends.sql`: `friend_requests`, `friendships`, `blocks` as specified. Do not edit 00002–00004.
- `backend/db/queries/friend.sql` → `internal/friend/sqlc`.
- sqlc.yaml fourth package. No handler/service yet.

Acceptance:

- [ ] `make sqlc-diff` clean after generate.
- [ ] Partial unique pending index exists.
- [ ] Friendships PK and list index exist.
- [ ] Down migration drops the three tables.

### Phase 3 — Friend-request backend

**Status:** In progress  
**PR:** https://github.com/anhtuta/friendfold/pull/57 (after https://github.com/anhtuta/friendfold/pull/56)

Work:

- `internal/friend` service + handlers: send, incoming/outgoing GET, accept, decline, cancel.
- Dual-row insert on accept; tests for double-accept, self-friend, duplicate pending 200, reverse-pending auto-accept, wrong-party 404.
- `People` + `Events` no-op in tests; `cmd/api` wires a profile adapter for `People` (needed to resolve username on send).
- Rate limits F-04-15 for send/respond. Pending cap and friend cap enforced.
- Preserve `main.go` comments; do **not** replace `NoopBlocks` yet.
- Table-driven service tests with a mem store; handler tests for authz and Origin.

Acceptance:

- [ ] Send → accept produces two `friendships` rows (asserted in tests).
- [ ] Duplicate pending 200 same id.
- [ ] Decline creates no friendship.
- [ ] Unauthenticated send is 401; Origin mismatch 403.
- [ ] Self-send 400.

### Phase 4 — Friends list, unfriend, relationship

**Status:** In progress  
**PR:** https://github.com/anhtuta/friendfold/pull/58 (after https://github.com/anhtuta/friendfold/pull/57)

Work:

- `GET /v1/friends`, `GET /v1/users/{username}/friends`, `DELETE /v1/friends/{userId}`, `GET /v1/users/{username}/relationship`.
- Cursor encode/decode + stable order when a new friend is added (tests).
- Hydrate `FriendUser` via `People.ByIDs`.
- `AreFriends` implemented (used by relationship + unfriend).

Acceptance:

- [ ] Unfriend is symmetric (both rows gone; both lists empty).
- [ ] Cursor pagination does not duplicate/skip when inserting a newer friend.
- [ ] Relationship `self` / `none` / `outgoing` / `incoming` / `friends`.
- [ ] Anonymous list/relationship 401.
- [ ] Stranger (signed in, not blocked) **can** list another user’s friends (F-04-12).

### Phase 5 — Blocks backend + profile wiring

**Status:** In progress  
**PR:** https://github.com/anhtuta/friendfold/pull/59 (after https://github.com/anhtuta/friendfold/pull/58)

Work:

- `POST/GET/DELETE /v1/blocks`.
- Block transaction: insert block, delete friendships, cancel pending.
- Wire `cmd/api` so profile uses friend `Blocked` instead of `NoopBlocks`.
- Tests: block removes graph; unblock does not restore; blocked profile GET 404; send-to-blocked 404; self-block 400; idempotent block 200.

Acceptance:

- [ ] Block removes friendship and pending requests.
- [ ] Blocked user gets 404 on blocker’s profile (existing profile handler).
- [ ] Blocker also gets 404 on blocked user’s profile (mutual hide).
- [ ] Unblock does not restore friendship.
- [ ] `/settings` APIs still 401 without a session.

### Phase 6 — Profile relationship button

**Status:** In progress  
**PR:** https://github.com/anhtuta/friendfold/pull/60 (after https://github.com/anhtuta/friendfold/pull/59)

Work:

- `FriendButton` on `/u/[username]` (client). Load relationship; actions call the APIs; refresh status.
- Own profile: no friend button (`self`).
- Anonymous: prompt to sign in instead of actions.
- Vitest for each status. Dark-theme screenshots: none, outgoing, incoming, friends, (blocked via 404 already exists — screenshot not-found is enough if block cannot be shown).

Acceptance:

- [ ] Add friend from a profile becomes Requested.
- [ ] Incoming shows Accept (and Decline).
- [ ] Friends shows Unfriend (confirm).
- [ ] Screenshots in the PR description (raw GitHub LFS URLs).

### Phase 7 — `/friends` page

**Status:** In progress  
**PR:** https://github.com/anhtuta/friendfold/pull/61 (after https://github.com/anhtuta/friendfold/pull/60)

Work:

- `/friends` with tabs Friends / Incoming / Outgoing.
- Header nav link. Empty states. Accept/decline/cancel/unfriend.
- Tests + screenshots: empty friends, incoming with a request, outgoing, friends populated.

Acceptance:

- [ ] Incoming accept moves the user to the Friends tab.
- [ ] Decline removes the request; no friends row.
- [ ] Screenshots in the PR description.

### Phase 8 — Profile friends list + `/settings/blocks`

**Status:** In progress  
**PR:** https://github.com/anhtuta/friendfold/pull/62 (after https://github.com/anhtuta/friendfold/pull/61)

Work:

- Friends section on `/u/[username]` (count + paginated cards linking to `/u/{username}`).
- `/settings/blocks` unblock list; entry point from the profile overflow or settings.
- Block action from the profile (secondary to Unfriend — confirm copy).
- Tests + screenshots: profile with friends, empty friends, blocks empty, blocks with a user.

Acceptance:

- [ ] Signed-in visitor sees the profile owner’s friends.
- [ ] Anonymous visitor does not see the list.
- [ ] Unblock removes the row; friendship stays gone.
- [ ] Screenshots in the PR description.

When **all eight implementation phases are merged**, set this feature **Status** to **Shipped** and tick the checklist below. Until then, phases on open PRs stay **In progress**.

## Testing plan

- Unit: dual-row invariant (two or none), self-friend, duplicate pending, reverse auto-accept, caps, cursor round-trip, block+request denied, unblock does not restore.
- Handler: authz on accept (only recipient), 404 vs 409, Origin, pagination limit cap, anonymous 401.
- Authz: blocked viewer 404 on profile (real `Blocked`, not only the profile fake), send 404, list 404.
- Frontend: button state machine, incoming accept/decline, empty lists, blocks unblock.
- Manual: `make up && make migrate && make api` + `make frontend`; two browsers / two users.

## Open questions

Resolved in this version (v2):

- **Friend cap:** **5 000**.
- **Duplicate pending:** **200 idempotent** (same request id).
- **Already friends on send:** **409 `already_friends`**.
- **Opposite pending:** **auto-accept**.
- **Friends list privacy:** signed-in viewers who can see the profile **can** list friends (own and `/u/{username}`). Incoming/outgoing/blocks remain owner-only. Anonymous gets 401 on list endpoints.
- **Public posts from someone you blocked:** **hidden** (mutual 404), same as profile. Diverges from Facebook; matches F-03-09 and ADR 0010.
- **Redis friend SET:** **not in MVP**.
- **Send identifier:** **username only**.
- **friendCount on PublicProfile:** **no** — it lives on `Relationship` and `FriendList` so profile cache stays graph-free.

Still open (do not block 04):

- **People you may know:** later plan.
- **Friend-of-friend privacy for posts:** out of MVP (05).
- **Incoming badge in the header:** 08.
