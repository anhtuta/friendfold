# BUG-13: Someone can claim your email address and you cannot get it back

**Status:** Open  
**Severity:** Medium  
**Module:** auth  
**Reproduced:** No (found by code review)

## Problem

Someone signs up with an email address they do not own and never verifies it. The real owner then cannot sign up ("Email is already registered") and cannot reset the password, because no reset email is sent. Nothing tells them why.

It also affects honest users who forget their password before verifying.

## Cause

- `Register` rejects any email that already has an account, verified or not.
- `ForgotPassword` in [`auth/service.go`](../../backend/internal/auth/service.go) silently skips unverified accounts. This follows the accounts plan (F-02-07, F-02-08).

## How to reproduce

Not confirmed yet. Register an address without verifying it, then request a password reset for it.

## Proposed fix

Let the person who controls the inbox take over the account (decision below).

This should be settled before Google login (accounts phase 4), which links accounts by email.

## Decision

**Status:** Decided  
**Chosen:** Option A, send reset emails to unverified accounts and mark the email verified when the reset completes.

This changes F-02-07 and F-02-08 in the accounts plan.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Send reset emails to unverified accounts, and mark the email verified when the reset completes (chosen).** | Receiving the email proves ownership. The reset already signs out everyone else. Small change. | The owner takes over an account whose name, username and content someone else chose. |
| B. Delete unverified accounts after a set time. | Frees the address with no action from the owner. | The owner must wait; honest users could lose an account. |
| C. Let a new signup replace an unverified account. | A clean start for the owner. | Anyone could wipe an unverified user's account by signing up with their email. |

## Acceptance criteria

- [ ] A reset for an unverified account sends an email.
- [ ] Completing it verifies the email, sets the password and ends all earlier sessions.
- [ ] The response to a reset request is still the same for every address.
- [ ] F-02-07 and F-02-08 are updated.
