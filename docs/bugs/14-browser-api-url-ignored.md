# BUG-14: The browser ignores NEXT_PUBLIC_API_BASE_URL

**Status:** Fixed  
**Severity:** High  
**Module:** web  
**Reproduced:** Yes, with a production build

## Problem

The web app always calls the API at `http://localhost:8080` from the browser, whatever `NEXT_PUBLIC_API_BASE_URL` says. Local development works because that is the default. Anywhere else, sign-in and every other browser call fails.

## Cause

Next.js puts a `NEXT_PUBLIC_` value into browser code only where the source says `process.env.NEXT_PUBLIC_…` literally. `publicApiBaseUrl` in [`publicApiBaseUrl.ts`](../../frontend/lib/publicApiBaseUrl.ts) read it through a parameter (`env = process.env`), so in the browser the value was always missing and the default was used. The unit tests passed because they run in Node.js.

## How to reproduce

Build the app with `NEXT_PUBLIC_API_BASE_URL` set to another address, then search `.next/static` for that address. It is not there; only the default is.

## Proposed fix

- Read `process.env.NEXT_PUBLIC_API_BASE_URL` literally and pass that value to the validation code.
- Check a real build in CI, because a unit test cannot catch this.

## Acceptance criteria

- [x] A production build with the variable set calls that address from the browser.
- [x] CI fails if the configured address is missing from the built browser code.
- [x] The default and the validation errors are unchanged.
