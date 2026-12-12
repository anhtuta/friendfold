# BUG-11: An old-password login can survive a password change

**Status:** Open  
**Severity:** Medium  
**Module:** auth  
**Reproduced:** No (found by code review)

## Problem

Resetting or changing a password should sign out everyone else. If someone logs in with the old password at almost the same moment, their session can stay valid afterwards. The time window is small, but this is exactly the case a reset is meant to handle.

## Cause

`ResetPassword` and `ChangePassword` in [`auth/service.go`](../../backend/internal/auth/service.go) revoke sessions by increasing a generation number, **then** save the new password. A login between those steps passes with the old password and gets the new generation.

Revoking again after the save is not enough by itself. `Create` in [`session/session.go`](../../backend/internal/platform/session/session.go) reads the generation when the session is created, so a login that checked the old password earlier can still pick up the newest number.

## How to reproduce

Not confirmed yet. It needs a test that pauses a login between checking the password and creating the session.

## Proposed fix

- In `Login`, read the session generation **before** loading the user's password hash, and create the session with that number.
- In reset and change, keep the existing revoke before the save, and add a second one after it.

Together these close the gap: a login that read the generation before the second revoke is invalid, and one that read it afterwards sees the new password.

## Decision

**Status:** Decided  
**Chosen:** Option A, retry briefly, then log an error and return success.

The accounts plan records the current order as a decision ("security over UX"), so changing it needs confirmation. What if the second revoke fails, after the password is already saved?

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Retry briefly, then log an error and return success (chosen).** | The password really was changed, and the first revoke already ended existing sessions. | In that rare case the small gap remains. |
| B. Return a 500. | Never claims success when a revoke failed. | Confusing: the new password works and the reset link is already used. |

## Acceptance criteria

- [ ] A login that checked the old password before the save has no valid session afterwards, for both reset and change (test).
- [ ] A change still keeps the current device signed in.
- [ ] The order in [02-accounts.md](../features/02-accounts.md) is updated.
