# ADR 0014: Events that must not be lost go through a Postgres outbox

- **Status:** Proposed
- **Date:** 2026-12-26
- **Tags:** events, postgres, modules, reliability

> The owner decided on 2026-12-26 to use an outbox for notifications. Where its table lives is still open: Q11 in the [notifications plan](../features/08-notifications.md#q11--where-does-the-outbox-live). This ADR describes the recommended option.

## Context

A like, comment or friend request must lead to a notification ([08](../features/08-notifications.md)). Each belongs to a different module. If the API saves the like and then stops before it saves the notification, the notification is lost.

[ADR 0004](0004-modular-monolith.md) keeps modules out of each other's tables, and expects outbox events once modules are split.

## Decision

- A module saves an **event in the same transaction** as the change it describes. Either both are saved or neither is.
- All events go into one table, `outbox_events`, owned by `internal/platform`. Modules write to it through a small platform function, never with their own SQL.
- A **worker** in the API process picks up events every second and passes each one to the module that handles it.
- One event is handled at a time across all replicas. The worker handles it, and deletes it, in one transaction that first takes a Postgres advisory lock. A crash therefore neither loses an event nor handles it twice.
- A failed event stays in the table and is tried again with increasing delays, up to one hour. It is never dropped. Every failure is logged.
- A retried event can run after newer ones, so handlers **check the current state** instead of trusting the event. For example, a like that has been removed since then creates nothing.
- Events hold a type and IDs, never names or text.

Use the outbox only for events that must not be lost.

## Consequences

- If the event cannot be saved, the like or comment fails too. Both use the same database, so this should rarely happen on its own.
- Notifications appear about a second after the action, not at the same moment.
- An error in a handler delays notifications but does not affect likes, comments or requests.
- Someone has to watch the age of the oldest event. The worker logs a warning when it is over one minute.
- One event at a time is enough for now, but limits throughput. Later, events can be split by recipient so that several workers run at once.
- When a module moves to its own service, it takes its own outbox with it. Handling and deleting in one transaction no longer works then, so handlers will need to recognise repeated events.

## Alternatives considered

- **One outbox table per module.** Closest to a later split, but four tables, and four sets of queries and workers, that do the same thing.
- **Save the event after the change.** What the event interfaces do today. Loses events when the API stops in between.
- **Redis Streams or Kafka.** The change and the message are saved in different systems, so one can still succeed without the other. An outbox would be needed anyway.
- **One transaction for the change and the notification.** Nothing is lost, but a bug in notifications would make likes and comments fail.
