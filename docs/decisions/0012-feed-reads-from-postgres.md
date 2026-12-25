# ADR 0012: The feed reads from Postgres until traffic needs Redis timelines

- **Status:** Proposed
- **Date:** 2026-12-26
- **Tags:** feed, scaling, postgres, redis

## Context

The home feed ([06](../features/06-news-feed.md)) shows posts by the viewer and their friends, newest first. There are two common ways to build it:

- **On read:** find the newest posts by the viewer's friends each time Home is opened.
- **On write:** when someone posts, copy the post's ID into a stored timeline for each friend.

[ADR 0003](0003-postgres-redis.md) and the [overview](../00-project-overview.md) assumed stored timelines in Redis, with reading on demand for accounts with very large audiences. That was before friendships were capped at 5,000 ([04](../features/04-friends.md)). Friendfold has no followers, so no account's audience can exceed the cap.

In a local test with 2 million posts, choosing a page from a covering index took about 2 ms for 200 friends and 37 ms for 5,000 once the data was cached. The feed plan describes the test and its limits.

## Decision

Build the feed on read, from Postgres. Do not store timelines.

Consider Redis timelines when either condition holds for a week of normal traffic:

- The first feed page takes more than 150 ms at p95, and the query and index have already been checked.
- Feed queries use more than 30% of the primary database's CPU time.

Adding them needs a new plan and the owner's confirmation. It must keep these rules:

- Postgres remains the source of truth, and a missing timeline can be rebuilt from it.
- Visibility is checked again on every read, even for IDs that came from Redis.
- `GET /v1/feed` does not change.

Special handling for very large audiences is dropped. Adding followers, or raising the friend cap well above 5,000, would reopen that question.

## Consequences

- Privacy changes, deletions, unfriending and blocks apply to the next request, because there are no copies to update.
- Creating a post costs the same however many friends the author has.
- Every feed page uses the primary database. Its cost grows with the viewer's number of friends.
- Someone has to watch the two conditions. The API already logs response time per route. Database CPU per query needs `pg_stat_statements`, which production must enable.
- Once we shard by user, a feed page would read from many shards. Timelines will probably be needed by then.
- If accepted, this ADR replaces the "Home timelines" row in ADR 0003 and the hybrid feed text in the overview. Both are updated when the decision is recorded.

## Alternatives considered

- **Redis timelines now.** Cheaper reads at high traffic. But it adds background copying, repair after unfriending and blocking, and rebuilds after data loss, before there is any traffic to justify it.
- **Timelines plus on-demand reads for large audiences.** The usual design for networks with followers. The friend cap removes the need for it here.
- **A timeline table in Postgres.** Avoids Redis, but writes one row per friend for every post and needs the same repairs.
