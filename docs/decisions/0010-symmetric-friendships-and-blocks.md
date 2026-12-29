# ADR 0010: Dual-row friendships and one-way blocks

- **Status:** Accepted
- **Date:** 2026-11-30
- **Tags:** graph, friends, blocks, postgres, sharding

## Context

Feature 04 owns the social graph: pending friend requests, accepted friendships, and blocks. Every later product surface that is friends-only (posts, feed, comments, notifications) will ask two questions on the hot path: **are these two people friends?** and **is either blocking the other?**

At ~100M users the average degree stays small (hundreds; we cap friends at 5 000). The expensive mistake is a schema that cannot answer “list my friends, newest first” or “are A and B friends?” with a single primary-key or prefix lookup after we shard by user ID ([00-project-overview.md](../00-project-overview.md), [ADR 0004](0004-modular-monolith.md), [ADR 0006](0006-snowflake-ids.md)).

Two designs show up in social graphs:

1. **One undirected row** per edge, with `LEAST(a,b), GREATEST(a,b)` uniqueness. Listing “friends of U” needs an index on each column or an `OR` (`user_a = U OR user_b = U`). After sharding by user ID, half the edges live on the other shard.
2. **Two directed rows** per accepted friendship, `(U, V)` and `(V, U)`, written in one transaction. Every read is `WHERE user_id = $viewer`. The pair is the shard key.

Blocks are not symmetric in product (A blocking B is A’s action) but they **hide the pair from each other** (profile GET already 404s either direction; see [03-profiles.md](../features/03-profiles.md) F-03-09). The store must answer “did A block B?” as a point lookup without scanning A’s whole block list.

## Decision

### Friendships are two rows

Accepted friendship is stored as **two** rows in `friendships`:

| Column | Role |
| --- | --- |
| `user_id` | Owner of this copy (shard key) |
| `friend_id` | The other person |
| `created_at` | Same timestamp on both rows |

Primary key `(user_id, friend_id)`. A covering list index `(user_id, created_at DESC, friend_id DESC)` supports cursor pagination. A `CHECK (user_id <> friend_id)` rejects self-edges.

Writes (accept, unfriend, block-cleanup) insert or delete **both** rows in **one transaction**. Readers never try to “complete” a half-edge; a crash mid-transaction rolls back. After a future module split, the same use case becomes an outbox + consumer — keep dual-row writes rare and inside `internal/friend` ([ADR 0004](0004-modular-monolith.md)).

`AreFriends(ctx, a, b)` is `SELECT 1 FROM friendships WHERE user_id = a AND friend_id = b`. No `OR`, no `LEAST`/`GREATEST`.

### Blocks are one-way rows, mutual hide

`blocks` stores `(blocker_id, blocked_id, created_at)` with PK `(blocker_id, blocked_id)` and `CHECK (blocker_id <> blocked_id)`. An index on `(blocked_id)` answers “did they block me?” without a sequential scan.

`Blocked(ctx, a, b)` is a PK get of `(a, b)` — one direction. Callers that need mutual hide (profile GET, later posts) check **both** directions. Either hit → treat as hidden (**404**, never 403).

Block is idempotent (`ON CONFLICT DO NOTHING`). It also, in the same transaction: deletes both friendship rows if present, and marks every `pending` request between the pair `cancelled`. Unblock deletes only the block row; it does **not** restore friendship or pending requests.

A blocker and a blocked user cannot send new requests either way. Send/accept map that case to **404** `not_found` (same body as an unknown user) so block state does not leak.

### Pending requests are a separate table

`friend_requests` is not the friendship. Status is `pending | accepted | declined | cancelled`. A **partial unique** index on `(from_user_id, to_user_id) WHERE status = 'pending'` makes duplicate sends idempotent. History rows (accepted/declined/cancelled) remain; a later send inserts a new pending row.

Requests are **not** sharded copies. They are keyed from both ends with partial indexes `(to_user_id, created_at DESC) WHERE pending` and `(from_user_id, created_at DESC) WHERE pending`. Volume is bounded by the pending-outgoing cap (20) and daily send limit. After shard, pending requests for a user live on that user’s shard (write `from_user_id` locally; incoming box is a second lookup or a mailbox table — not MVP).

### What we are not deciding

- Redis `friends:{userId}` SET as a cache. Postgres at cap 5 000 is enough for MVP list/count/`AreFriends`. A SET can be added later without a schema change.
- Follow graphs, pages, or high-out-degree fan-out. Friendfold is **friends**, not follows. How the feed scales is in [ADR 0012](0012-feed-reads-from-postgres.md).
- Recreating friendship on unblock.

## Consequences

- List-my-friends and `AreFriends` stay single-shard, primary-key or prefix scans after we split by `user_id`.
- Disk: two rows per friendship. Each row is ~50 B in total: 24 B of data (IDs + timestamptz) plus Postgres row overhead. 100M users × 200 friends = 20 billion rows (both directions counted) × ~50 B ≈ 1 TB, or roughly 2–3 TB with the two indexes. Acceptable for the graph once it is sharded by `user_id`; feed is still the larger problem.
- Accept/unfriend p95 must include two index writes; still inside the 200 ms write budget in [00](../00-project-overview.md).
- A bug that writes only one direction is a **correctness** defect; tests must assert both rows or neither.
- Profile, post, and feed modules must not `SELECT` these tables. They call small interfaces (`Blocked`, `AreFriends`) owned by the caller, implemented by `friend`, wired in `cmd/api`.
- Mutual hide is **stricter than Facebook** (where the blocker can still open the blocked user’s public profile). That matches F-03-09 and “hiding users from each other.” Public posts in 05 must use the same both-direction check.

## Alternatives considered

- **Single undirected edge.** Half as many rows, but every list and every shard query becomes an `OR` or a second index. Rejected for the 100M-user shard story.
- **Adjacency in Redis only.** Fast `SISMEMBER`; lossy on Redis flush; sessions already require Redis, but the graph is durable product data. Postgres is source of truth.
- **Graph database (Neo4j, etc.).** Rejected, including at 100M users. See [Why not a graph database](#why-not-a-graph-database).
- **Bidirectional block rows.** Would make “blocked either way” one lookup at the cost of writing two rows and blurring “who took the action.” The block **list** is one-way (only the blocker sees `/settings/blocks`); dual hide is a read-time pair of PK gets.
- **Block hides only the blocked user’s view (Facebook-like).** Rejected: profile GET already 404s either direction; leaking a public profile to someone you blocked fights the safety goal.

### Why not a graph database

Graph databases are best at deep or variable-length traversals. Our queries are one hop, and Postgres already answers them from an index:

| Query | Hops | In Postgres |
| --- | --- | --- |
| List my friends | 1 | Range scan on `friendships_user_created_idx` |
| Are A and B friends? | 1 | Primary key lookup |
| Friend IDs for the feed | 1 | Primary key prefix, at most 5 000 rows |
| Mutual friends (not planned) | 2 | Intersect two lists of at most 5 000 rows |

- **Size does not change this.** 100M users × ~200 friends is about 20 billion rows, already counting both directions. The rows split by `user_id`, and listing one user's friends still reads one shard. A graph database has to be sharded too, and multi-hop queries then cross shards.
- **We would lose transactions.** Accepting a request writes `friend_requests`, `friendships`, and the outbox event ([ADR 0014](0014-transactional-outbox.md)) in one transaction. Friendships in another database would turn that into a sync problem.
- **More to operate.** It would be a second primary database to back up, monitor, secure, and scale.

Scale in this order instead: current indexes, then read replicas and the Redis friend SET, then sharding by `user_id`.

**When to revisit:** a feature that needs friends of friends, such as "People you may know". Try precomputing results in a background job first. If Postgres cannot keep up, a graph database may be added as a secondary copy, fed by events and rebuildable. Postgres stays the source of truth.
