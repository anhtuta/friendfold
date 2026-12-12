# BUG-01: Profile pages share one rate limit

**Status:** Open  
**Severity:** High  
**Module:** platform, profile, web  
**Reproduced:** No (found by code review)

## Problem

All visitors to `/u/{username}` share a single allowance of 120 profile views per 15 minutes. Once it is used up, every visitor gets an error page until the window moves on.

Login, signup and the other per-IP limits have the same weakness as soon as the API runs behind a load balancer or proxy.

## Cause

- [`app/u/[username]/page.tsx`](../../frontend/app/u/[username]/page.tsx) loads the profile on the Next.js server, so the API sees the Next.js server's IP for every visitor.
- `GetPublic` in [`profile/service.go`](../../backend/internal/profile/service.go) limits by IP (F-03-16).
- `ClientIP` in [`clientip.go`](../../backend/internal/platform/http/clientip.go) uses only `RemoteAddr`. That was deliberate: forwarded headers can be spoofed until a trusted proxy is configured.
- The page throws on any response other than 200, 400 or 404, so a 429 becomes an error page.

## How to reproduce

Not confirmed yet. Request a profile page through Next.js more than 120 times in 15 minutes, then open it from a different client.

## Proposed fix

- Resolve the visitor's IP from forwarded headers only when the direct peer is a trusted proxy.
- Have the Next.js server pass the visitor's IP along on its API calls.
- Show a "try again later" message on 429 instead of the error page.
- While in this file, use `API_BASE_URL` for the server-side call, as `/health` already does, instead of the browser's `NEXT_PUBLIC_API_BASE_URL`.

## Decision

**Status:** Decided  
**Chosen:** Option A, trusted proxy list.

How should the API learn the visitor's real IP?

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Trusted proxy list (chosen).** New env var with proxy address ranges; forwarded headers are ignored from anyone else. | Fixes every per-IP limit, not only profiles. Safe by default when unset. | New config to keep correct in each environment. |
| B. Fetch the profile from the browser. | No proxy config for this page. | Loses server rendering; login and signup limits still break behind a load balancer. |
| C. Remove the per-IP limit on profiles. | Smallest change. | Profiles become easy to scrape; other limits still break. |

## Acceptance criteria

- [ ] Two visitors behind the Next.js server have separate allowances.
- [ ] A forwarded header from an untrusted address is ignored (test).
- [ ] With no proxies configured, behaviour is the same as today.
- [ ] A 429 on the profile page shows a readable message.
- [ ] [02-accounts.md](../features/02-accounts.md) and [03-profiles.md](../features/03-profiles.md) describe the new client IP rule.
