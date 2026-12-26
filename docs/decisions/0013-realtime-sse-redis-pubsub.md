# ADR 0013: Live updates use SSE and Redis pub/sub

- **Status:** Accepted
- **Date:** 2026-12-26
- **Tags:** notifications, realtime, redis, http

## Context

Notifications ([08](../features/08-notifications.md)) must reach people while the app is open. Friendfold has no chat, so updates only travel from the server to the browser. The API may run as several replicas, and the one that handles a like is often not the one the post's author is connected to.

## Decision

- The browser opens a **server-sent events (SSE)** stream to the API, signed in with the session cookie.
- When a user's notifications change, the API publishes to that user's **Redis pub/sub** channel. Each replica subscribes for the users connected to it, over one shared Redis connection.
- The stream sends only the new unread count. The browser gets the notifications from the normal list endpoint.
- Postgres stays the source of truth. Every connection starts with the current count, and the browser polls when the stream is not available.

Use this for other live updates that go one way. Anything two-way, such as chat, needs a new decision.

## Consequences

- Several API replicas work from the start.
- A lost message does no harm, because the next message or reconnect carries the current count.
- An open list makes one more request per change.
- Names and block checks stay in one place, the list endpoint.
- Streams outlive the API's normal 60-second response limit, so they need their own deadlines, session checks and shutdown handling.
- Each visible tab holds one connection to the API. Without HTTP/2, a browser allows about six per server, so hidden tabs must not hold one.
- Redis pub/sub load grows with the number of changes. A Redis outage stops live updates, not notifications.

## When to revisit

- A feature needs messages from the browser to the server over the same connection.
- Open streams, rather than requests, decide how many API replicas we run. Then move them to the separate gateway in the [overview](../00-project-overview.md). It can use the same Redis channels.

## Alternatives considered

- **WebSocket.** Two-way, which we do not need. It adds a library, its own origin check and its own reconnect logic.
- **SSE with the full notification.** Saves a request, but repeats the privacy checks in a second place, and a missed message leaves a gap.
- **Polling only.** Nothing new to run, but up to 30 seconds late, and most requests find nothing new.
- **An in-memory hub without Redis.** Works only with a single API replica.
- **Redis Streams.** Stores messages for later delivery, which is unnecessary when each message replaces the last.
