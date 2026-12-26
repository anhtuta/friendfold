# ADR 0014: Events that must not be lost go through a Postgres outbox

- **Status:** Accepted
- **Date:** 2026-12-26
- **Tags:** events, postgres, modules, reliability

## Context

A like, comment or friend request must lead to a notification ([08](../features/08-notifications.md)). Each belongs to a different module. If the API saves the like and then stops before it saves the notification, the notification is lost.

[ADR 0004](0004-modular-monolith.md) keeps modules out of each other's tables, and expects outbox events once modules are split.

## Decision

- A module saves an **event in the same transaction** as the change it describes. Either both are saved or neither is.
- All events, whatever their type, go into one table, `outbox_events`, owned by `internal/platform`. Modules write to it through a small platform function, never with their own SQL.
- A **worker** in the API process picks up events every second and passes each one to the module that handles it.
- One event is handled at a time across all replicas. The worker handles it, and deletes it, in one transaction that first takes a Postgres advisory lock. All workers share this one lock; it is not one lock per event. A crash therefore neither loses an event nor handles it twice.
- A failed event stays in the table and is tried again with increasing delays, up to one hour. It is never dropped. Every failure is logged.
- A retried event can run after newer ones, so handlers **check the current state** instead of trusting the event. For example, a like that has been removed since then creates nothing.
- Events hold a type and IDs, never names or text.

Use the outbox only for events that must not be lost.

## Consequences

- If the event cannot be saved, the like or comment fails too. Both use the same database, so this should rarely happen on its own.
- Notifications appear about a second after the action, not at the same moment.
- An error in a handler delays notifications but does not affect likes, comments or requests.
- Someone has to watch the age of the oldest event. The worker logs a warning when it is over one minute.
- One event at a time is enough for now, but limits throughput. [Scaling later](#scaling-later) describes how to run several workers on the same table.
- When a module moves to its own service, it takes its own outbox with it. Handling and deleting in one transaction no longer works then, so handlers will need to recognise repeated events.

## Scaling later

Do not build this now. It needs its own plan and the owner's confirmation.

**When:** either condition holds for a week of normal traffic, and slow handlers and queries have already been fixed:

- Events regularly wait more than 10 seconds.
- The worker is busy more than half of the time.

As a rough guide, if one event takes 5 ms, one worker handles about 200 per second. We have not measured this. The [overview](../00-project-overview.md)'s stress shape averages about 14,000 likes and comments per second.

**How:** keep the one table and add workers. Each event belongs to the person whose notifications it changes, and people are divided into a fixed number of groups, such as 256, by a hash of their user ID.

| Part | Now | Later |
| --- | --- | --- |
| Table | `outbox_events` | The same, with a new `group_no` column |
| Index | `(next_attempt_at, id)` | `(group_no, next_attempt_at, id)` |
| Lock | One for all events | One for each group |
| At the same time | One event in total | One event per group |
| Workers | One active across all replicas | Several in every replica, each taking any group that has events and is not locked |

Workers are not tied to a group. If a replica stops, its locks are released and the others take over. Adding workers or replicas needs no migration.

**Why by recipient and not by event type:**

- "Liked" and "unliked", or a friend request and a block, must not be handled at the same time for the same person. Grouping by recipient guarantees that, even for different types.
- Likes would be most of the traffic, so a worker for likes would stay overloaded while the others wait.

**Events that affect several people** become one event per person:

- **A block:** one event for each of the two people.
- **A new or deleted reply:** one for the post's author and one for the parent comment's author.
- **A deleted post:** its replies may have notified many people. The first event finds them and saves one event for each, in the same transaction that deletes the first.

**Steps**, each safe while old and new API versions run together:

1. Add `group_no` as a nullable column, and its index.
2. Deploy code that fills it in and saves one event per person. The single worker keeps handling everything.
3. Wait until no events without a group are left. Handled events are deleted, so this is quick.
4. Turn on the group workers. Each takes today's lock in shared mode as well as its group's lock. The old worker takes today's lock exclusively, so the two kinds never run at the same time.
5. Make the column required, and remove the old worker and index.

**Limits:**

- One person's events are still handled one at a time. A very popular post does not get faster, but it delays only the people in its author's group.
- Each worker uses database connections, so the number of workers must fit the pool.
- Rows are added and deleted constantly, so the table needs frequent autovacuum.
- When one Postgres primary is not enough, shard the outbox by user together with the other tables, or publish its events to Kafka. Either needs a new ADR.

One table per module makes sense only when that module moves to its own service and database.

## Alternatives considered

- **One outbox table per module.** Closest to a later split, but four tables, and four sets of queries and workers, that do the same thing.
- **Save the event after the change.** What the event interfaces do today. Loses events when the API stops in between.
- **Redis Streams or Kafka.** The change and the message are saved in different systems, so one can still succeed without the other. An outbox would be needed anyway.
- **One transaction for the change and the notification.** Nothing is lost, but a bug in notifications would make likes and comments fail.
