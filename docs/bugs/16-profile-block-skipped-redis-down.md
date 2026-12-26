# BUG-16: Blocked users can see a profile while Redis is down

**Status:** Fixed  
**Severity:** Medium  
**Module:** profile  
**Reproduced:** Yes, by its regression test

## Problem

A blocked user normally gets a 404 for the profile of someone who blocked them, or whom they blocked. While Redis is unavailable, they see the public profile instead. They could already see it by signing out, so the exposure is limited, but a failed check should not switch a safety rule off.

## Cause

`optionalUserID` in [`profile/handler.go`](../../backend/internal/profile/handler.go) treated every session error as "signed out". With no viewer, the profile service had nobody to check blocks for. Posts already handled this case: their optional session returns a 500 when the session store fails.

## How to reproduce

Request a profile as a blocked, signed-in user, then stop Redis and repeat the request. The status changes from 404 to 200.

## Proposed fix

- Use the shared `httpx.OptionalSession` for `GET /v1/users/{username}` and delete `optionalUserID`.

## Decision

**Status:** Decided  
**Chosen:** Option A, a 500 when a session cookie is sent and Redis is down.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Return a 500 when a session cookie is sent and Redis is down (recommended)** | Blocks always apply; same rule as posts; signed-out visitors are unaffected | Signed-in users cannot open profiles during an outage |
| B. Keep showing the profile | Profiles stay available during an outage | Blocks stop applying |

## Acceptance criteria

- [x] With Redis down, a request with a session cookie gets a 500 and one without a cookie still gets the profile.
- [x] A regression test fails before the fix and passes after it.
