# BUG-10: A stranger can keep someone locked out of login

**Status:** Open  
**Severity:** Medium  
**Module:** auth, platform  
**Reproduced:** No (found by code review)

## Problem

Login attempts are limited per email address as well as per IP. Attempts by anyone count towards the owner's limit, so a stranger can block the owner from logging in and keep the block going.

## Cause

- `Login` in [`auth/service.go`](../../backend/internal/auth/service.go) allows 10 attempts per email every 15 minutes, whatever IP they come from.
- The script in [`ratelimit/window.go`](../../backend/internal/platform/ratelimit/window.go) records an attempt even when it is rejected, so retrying extends the block. This also means the `Retry-After` time sent to clients can be too short.

## How to reproduce

Not confirmed yet. Exceed the per-email limit from one IP, then log in with the correct password from another.

## Proposed fix

- Record only allowed attempts in the shared limiter. This makes `Retry-After` accurate for every feature that uses it.
- Change how login is limited per email (decision below).

Do BUG-01 first: both options rely on seeing the visitor's real IP.

## Decision

**Status:** Decided  
**Chosen:** Option A, 10 per email and IP together, plus 100 per email alone.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Limit by email and IP together (10), plus a much higher limit per email alone (100) (chosen).** | A single stranger no longer locks the owner out. Distributed guessing is still capped. | An attacker with many IPs can still reach the higher limit. |
| B. Keep the limits and only stop counting rejected attempts. | Smallest change. | A stranger can still use up the allowance every window. |
| C. Add a CAPTCHA after repeated failures. | Strongest protection. | Third-party service, privacy review and accessibility work. |

## Acceptance criteria

- [ ] Failed attempts from one IP do not block the owner on another IP.
- [ ] Repeated guessing against one email is still limited across IPs.
- [ ] Rejected attempts do not extend the block, and `Retry-After` is accurate.
- [ ] The limits in [02-accounts.md](../features/02-accounts.md) are updated.
