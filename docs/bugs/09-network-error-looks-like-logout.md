# BUG-09: A network error looks like being logged out

**Status:** Open  
**Severity:** Medium  
**Module:** web  
**Reproduced:** No (found by code review)

## Problem

- A brief network or server problem while the app loads makes a signed-in user appear logged out. Protected pages then redirect to `/login`.
- The opposite happens on logout: the page says you are signed out even if the server returned an error and the session is still active. On a shared computer that is a real risk.
- If only the profile request fails, the settings page shows "loading" forever.

## Cause

In [`AuthProvider.tsx`](../../frontend/components/AuthProvider.tsx):

- `refresh` and the initial load clear `user` on **any** error. Only a 401 means logged out, and `fetchCurrentUser` already returns `null` for that.
- `logout` does not check the response status.
- A failed profile request sets `profile` to `null`, which [`SettingsProfileForm.tsx`](../../frontend/components/SettingsProfileForm.tsx) treats as still loading.

## How to reproduce

Not confirmed yet. Stop the API and reload `/friends` while signed in.

## Proposed fix

- Clear the user only on a 401.
- If a later refresh fails, keep the user and profile already loaded.
- On logout, clear the user only when the server confirms it (204) or says there is no session (401). Otherwise show an error and let the user retry.

## Decision

**Status:** Decided  
**Chosen:** Option A, a "could not connect" message with a Retry button and no redirect.

What should the app show when the first load fails and we do not know whether the user is signed in?

| Option | Pros | Cons |
| --- | --- | --- |
| **A. A "could not connect" message with a Retry button (chosen).** No redirect. | Honest, and the user keeps their place. | A new state to handle in protected pages. |
| B. Retry automatically in the background, showing "loading". | Less UI. | Looks stuck during a real outage. |

## Acceptance criteria

- [ ] A 500 or network error on load does not redirect to `/login`.
- [ ] A 401 still does.
- [ ] A failed logout shows an error and keeps the user signed in on screen.
- [ ] A failed profile request shows an error on the settings page instead of endless loading.
- [ ] The PR includes before and after screenshots.
