# BUG-06: A failed profile save still changes some fields

**Status:** Open  
**Severity:** Medium  
**Module:** profile  
**Reproduced:** No (found by code review)

## Problem

A user edits their name, bio and username together. If the username is taken, they see an error, but the new name and bio have already been saved. Their public profile can also show the old values for up to 5 minutes.

## Cause

`PatchMe` in [`profile/service.go`](../../backend/internal/profile/service.go) validates and writes one field at a time: name, then bio, then username. A later failure returns early, which also skips the cache invalidation at the end.

The name lives in `users` (auth module) and the rest in `profiles`, so a single transaction would cross a module boundary.

## How to reproduce

Not confirmed yet. Send a `PATCH /v1/me/profile` with a new name and a username that is already taken, then read the profile.

## Proposed fix

- Validate every field, including the username cooldown, before writing anything.
- Write the username first, because it is the only write expected to fail for a valid request. Then write bio and name.
- Invalidate the cache whenever at least one write succeeded, even if a later one failed.

A database outage between writes could still save part of the change. That is acceptable, because the user can retry.

## Acceptance criteria

- [ ] A taken, reserved, invalid or cooling-down username leaves name and bio unchanged.
- [ ] An invalid bio leaves the name unchanged.
- [ ] The cache is cleared after a partial write.
