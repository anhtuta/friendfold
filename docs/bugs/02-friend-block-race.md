# BUG-02: Two users can be friends and blocked at the same time

**Status:** Fixed  
**Severity:** High  
**Module:** friend  
**Reproduced:** Yes, by its regression tests

## Problem

If one user accepts a friend request at the moment the other blocks them, the friendship can be created even though the block exists. A cancel or decline that lands at the same moment as an accept can also leave the request marked `cancelled` or `declined` while the friendship exists.

Blocking is a safety feature, so it has to win.

## Cause

In [`friend/service.go`](../../backend/internal/friend/service.go) and [`friend.sql`](../../backend/db/queries/friend.sql):

- `acceptLocked` checks the request status and blocks **before** its transaction starts. Despite the name, it takes no lock.
- `UpdateFriendRequestStatus` filters on `id` only, so it overwrites a request that is no longer pending.
- `Block` deletes the friendship **before** cancelling pending requests. If an accept is still uncommitted, the delete finds nothing to remove.
- `Send` has a smaller version of the same gap: it can insert a pending request just after a block commits.

The in-memory repo used in tests has no real transactions, so the current tests cannot catch this.

## How to reproduce

Run `make test-db`. [`race_test.go`](../../backend/internal/friend/race_test.go) interleaves the requests against real Postgres.

## Proposed fix

- Add `AND status = 'pending'` to `UpdateFriendRequestStatus` (now named `RespondToPendingRequest`). If no row matches, re-read the request: return it if it is already `accepted` and the caller is accepting (accept stays idempotent), otherwise 404.
- In `Block`, cancel pending requests first, then delete the friendship rows. The cancel waits for an in-flight accept to commit, so the delete then sees its rows.

## Decision

**Status:** Decided  
**Chosen:** Option A, guarded update and reordered block.

How far should the fix go?

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Guarded update and reordered block (chosen).** | Small change. Friendship and block can no longer coexist through accept. | A request sent at the exact moment of a block can stay pending. It cannot be accepted while the block exists. |
| B. Option A plus a per-pair Postgres advisory lock around send, accept and block. | Closes every gap for the pair. | More code and an extra lock on each write. |

## Acceptance criteria

- [x] Accept racing block never leaves a friendship, in either commit order (Postgres test).
- [x] Accept racing cancel or decline leaves one consistent result.
- [x] Accepting an already accepted request still returns 200.
