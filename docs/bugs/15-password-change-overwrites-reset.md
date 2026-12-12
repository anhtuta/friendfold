# BUG-15: A password change can overwrite a reset that just finished

**Status:** Open  
**Severity:** Medium  
**Module:** auth  
**Reproduced:** No (found by code review)

## Problem

If a password change and a password reset for the same account overlap, the change can save last and replace the password the reset just set. The person who did the reset is then locked out again, although they saw a success message. The time window is small.

## Cause

`ChangePassword` in [`auth/service.go`](../../backend/internal/auth/service.go) checks the current password, spends time hashing the new one, and then saves it without checking that the stored password is still the one it checked. [BUG-11](11-session-survives-password-change.md) covers logins that overlap a reset, not changes.

## How to reproduce

Not confirmed yet. It needs a test that completes a reset between the check and the save.

## Proposed fix

- Save the new hash only if the stored hash is still the one that was checked, in a single `UPDATE`.
- If it is not, save nothing, create no session and return 401 `invalid_credentials`: the current password is no longer correct.

## Acceptance criteria

- [ ] A reset that completes during a change keeps its password, and the change fails (test).
- [ ] Adding a password to an account that has none still works.
- [ ] The order in [02-accounts.md](../features/02-accounts.md) is updated.
