# ADR 0012: The feed reads from Postgres until traffic needs Redis timelines

- **Status:** Accepted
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

Adding them needs a new plan and the owner's confirmation. [Options for later](#options-for-later) lists the other choices. Any of them must keep these rules:

- Postgres remains the source of truth, and anything stored elsewhere can be rebuilt from it.
- Visibility is checked again on every read, even for IDs that came from a stored timeline or cache.
- `GET /v1/feed` does not change.

Special handling for very large audiences is dropped. Adding followers, or raising the friend cap well above 5,000, would reopen that question.

## Consequences

- Privacy changes, deletions, unfriending and blocks apply to the next request, because there are no copies to update.
- Creating a post costs the same however many friends the author has.
- Every feed page uses the primary database. Its cost grows with the viewer's number of friends.
- Someone has to watch the two conditions. The API already logs response time per route. Database CPU per query needs `pg_stat_statements`, which production must enable.
- Once we shard by user, a feed page would read from many shards. Timelines will probably be needed by then.
- This ADR replaces the "Home timelines" row in [ADR 0003](0003-postgres-redis.md) and the hybrid feed text in the overview.

## Options for later

Each option answers a different problem, so use the one that matches what the measurements show. The limits below are starting points, not test results. Each step needs the owner's confirmation, and a new system needs its own ADR.

| Option | Use it when | What it costs |
| --- | --- | --- |
| **Tune the query or use a larger database** | Always the first step when a condition above is met | Little; no new parts |
| **Read replica of Postgres** | The primary is busy with reads in general, but the feed query itself is still fast | A replica can lag, so a recent block or privacy change could be missed. Friendships, blocks and privacy must still be checked on the primary |
| **Short-lived cache of a feed page in Redis** | Many requests are the same person reloading the first page | Cached posts must be checked again before they are shown. New posts may appear a few seconds late |
| **Stored timelines in Redis** | A condition above still holds after tuning, or users are sharded so a page reads from many shards | A copy per friend for every post, background work, and repair after unfriending, blocking and deleting. Memory grows with active users |
| **Stored timelines plus reading on demand for large audiences** | We add followers, or raise the friend cap well above 5,000 | Two read paths to merge and test |
| **Stored timelines in a Postgres table** | We need stored timelines, but Redis memory costs too much or rebuilding lost timelines takes too long | One row per friend for every post, on the database we are trying to relieve |
| **Cassandra or ScyllaDB for timelines** | Stored timelines no longer fit in Redis at a reasonable cost, and sharded Postgres cannot take the writes. Expected only near the 100M-user goal | A new database to run and learn |
| **Search engine, such as OpenSearch** | We build post search or a ranked feed. Not a fix for a slow newest-first feed | A second copy of posts that must follow every privacy change and deletion |
| **Hosted feed service** | Running the feed ourselves costs more than the service | Ongoing fees, dependence on a supplier, and user data sent to a third party, which needs a privacy review |

The likely path is: tune, then stored timelines in Redis, then sharding. The other options are for the specific cases above.

## Alternatives considered

- **Stored timelines in Redis now.** Cheaper reads at high traffic. But it adds background copying, repairs and rebuilds before there is any traffic to justify them.
- **Stored timelines plus on-demand reads for large audiences.** The usual design for networks with followers. The friend cap removes the need for it here.
- **The other options in the table above.** Each adds a system or a copy of the data to solve a problem we do not have yet.
