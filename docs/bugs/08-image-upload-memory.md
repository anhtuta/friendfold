# BUG-08: Simultaneous image uploads can exhaust memory

**Status:** Open  
**Severity:** Medium  
**Module:** profile  
**Reproduced:** No (found by code review)

## Problem

A few large uploads at the same time can use enough memory for the API process to be killed, which drops everyone's requests.

## Cause

`UploadImage` in [`profile/media.go`](../../backend/internal/profile/media.go) decodes images in the request with no limit on how many run at once. Images may be up to 40 million pixels. A typical 8-bit PNG with transparency at that size needs about 160 MB once decoded, and a 16-bit one about 320 MB. The per-user rate limit does not help when the uploads come from different users.

Password hashing has the same kind of cost and is already capped, in [`auth/password.go`](../../backend/internal/auth/password.go).

## How to reproduce

Not confirmed yet. Upload several maximum-size PNGs in parallel and watch process memory.

## Proposed fix

- Cap the number of images processed at once, using the same approach as the password hasher.
- Stop waiting when the client disconnects.
- Moving this to a separate worker ([ADR 0001](../decisions/0001-go-backend.md)) remains the long-term plan.

## Decision

**Status:** Decided  
**Chosen:** Option A, wait briefly, then return 503 (2 slots, 10-second wait to start).

What should happen when all slots are busy?

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Wait briefly, then return 503 (chosen).** Start with 2 slots and a 10-second wait. | Short bursts succeed; memory stays bounded. | A new error response to document in OpenAPI and show in the UI. |
| B. Wait until the client gives up. | No new error. | Waiting requests still hold their uploaded bytes in memory. |
| C. Lower the 40-megapixel cap. | Very small change. | Rejects real photos, and does not limit how many run at once. |

## Acceptance criteria

- [ ] No more than the configured number of images are decoded at once (test).
- [ ] A cancelled request releases its place.
- [ ] OpenAPI and the profiles plan describe the busy response.
