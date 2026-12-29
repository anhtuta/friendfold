# BUG-17: Posts cannot be liked in a browser

**Status:** Fixed  
**Severity:** High  
**Module:** platform  
**Reproduced:** Yes, on 2026-12-27, in Chrome with the web app and API running locally

## Problem

Clicking Like shows "We could not save that. Try again." and nothing is saved. Removing a like works.

## Cause

Liking a post is a `PUT` request from the web app to the API, which is on another origin. The browser first asks the API which methods it accepts. The answer in `backend/internal/platform/http/cors.go` lists `GET, HEAD, POST, PATCH, DELETE, OPTIONS`, without `PUT`, so the browser never sends the request.

Tests did not find this. The API tests call the endpoint directly, and the web tests replace `fetch`.

## How to reproduce

1. Run the API and the web app, and sign in.
2. Click Like on any post you have not liked.

## Proposed fix

- Add `PUT` to `Access-Control-Allow-Methods`.
- Check in a test that every method used in `backend/api/openapi.yaml` is allowed, so that a new method cannot be forgotten.

## Acceptance criteria

- [x] A regression test fails before the fix and passes after it.
- [x] Liking a post works in a browser.
