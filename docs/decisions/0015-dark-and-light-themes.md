# ADR 0015: Dark and light themes, chosen per device

- **Status:** Accepted. Supersedes [0008](0008-dark-theme.md)
- **Date:** 2026-12-27
- **Tags:** frontend, css, accessibility, web

## Context

[ADR 0008](0008-dark-theme.md) made Friendfold dark for everyone, without a light theme or a setting. It asked for a new ADR if that became a product setting.

The owner wants the app to follow the device setting, with a choice in Settings that is saved on each device. A page must know that choice before it is drawn, or it flashes in the wrong theme. The plan is [feature 13](../features/13-redesign-and-themes.md). Until its phase 9, the app has only the dark theme.

## Decision

- Friendfold has two themes, dark and light, with the same layout and text. Only color tokens differ.
- Without a saved choice, CSS follows `prefers-color-scheme`. This also works without JavaScript.
- A choice of light or dark is saved in `localStorage`. "Use device setting" removes it. It is never sent to the server.
- A small inline script at the top of the page reads the choice and marks the `<html>` element before anything is drawn. If storage is blocked or the value is unknown, the page follows the device.
- Components use tokens and never check which theme is active. The photo viewer is dark in both.
- `accent` is for button backgrounds. Links and focus rings have their own tokens, because the yellow accent cannot be read on white.
- A test reads the tokens from the CSS and checks WCAG 2.2 AA contrast in both themes.

## Consequences

- Pages do not depend on the visitor's theme, so they can still be rendered once and cached.
- Every UI change must work in two themes.
- The choice does not follow people to another device or browser.
- Clearing browser data resets it to the device setting.
- A future content security policy must allow the inline script, for example by its hash. The script must therefore stay the same for every visitor.

## Alternatives considered

- **A cookie read by the server.** Needs no script, but every page would have to be rendered per visitor, including pages that are static today.
- **Saving it on the account.** Follows people everywhere, but needs a database and API change, and does not cover signed-out pages. Rejected by the owner.
- **Following the device, without a choice.** Simplest, but people cannot override it. Rejected by the owner.
- **Applying the choice after the page loads.** No inline script, but the page flashes in the wrong theme.
