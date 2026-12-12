# BUG-03: The cause of a 500 error is never logged

**Status:** Open  
**Severity:** High  
**Module:** platform, auth, profile, friend  
**Reproduced:** No (found by code review)

## Problem

When the API returns a 500, the log shows only the route and status. The actual error is thrown away, so production failures cannot be diagnosed.

## Cause

- The `default` branch of `writeErr` in [`auth/handler.go`](../../backend/internal/auth/handler.go), [`profile/handler.go`](../../backend/internal/profile/handler.go) and [`friend/handler.go`](../../backend/internal/friend/handler.go) writes `internal_error` without logging `err`.
- In [`http/router.go`](../../backend/internal/platform/http/router.go), the panic recoverer sits outside the access log, so a request that panics gets no access log line and no JSON error body.

## How to reproduce

Not confirmed yet. Stop Postgres and call `GET /v1/me/profile` with a valid session; the log has no database error.

## Proposed fix

- Add one helper in `internal/platform/http` that logs the error with `request_id` and `user_id`, then writes the 500. Use it in all three handlers.
- Log requests cancelled by the client at a lower level, so they do not look like failures.
- Recover panics inside the access log, log them in the same structured format, and return the standard error body.
- Never log request bodies, tokens, session IDs or email addresses.

## Acceptance criteria

- [ ] A failing service call produces one error log line with `request_id` and the cause.
- [ ] The response body is unchanged and does not leak the cause.
- [ ] A panic produces a structured log line, an access log line and the standard 500 body.
