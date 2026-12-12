# BUG-12: A logged-out session can come back

**Status:** Open  
**Severity:** Low  
**Module:** platform  
**Reproduced:** No (found by code review)

## Problem

If a user logs out while another request from the same session is in progress, the session can be restored on the server. The browser cookie is cleared, but a copy of it would work again for up to 30 days.

## Cause

`GetAndTouch` in [`session/session.go`](../../backend/internal/platform/session/session.go) reads the session and writes it back to extend its life, at most once an hour. If the logout deletes it between those two steps, the write creates it again.

## How to reproduce

Not confirmed yet. It needs a test that deletes the session between the read and the write.

## Proposed fix

- When extending a session, write only if the key still exists (Redis `SET` with `XX`).
- If it no longer exists, return `ErrNotFound`.
- Creating a new session keeps using a normal write.

## Acceptance criteria

- [ ] Deleting a session during `GetAndTouch` leaves it deleted, and the request is treated as signed out.
- [ ] Normal hourly extension still works.
