# Feature 13: Redesign, with dark and light themes

**Status:** Done  
**Owner:** —  
**Plan version:** 1

> The owner confirmed the look and theme behavior ([D1–D4](#decided-before-this-plan)), all five [decisions](#decisions), the [details](#confirmed-details) and [ADR 0015](../decisions/0015-dark-and-light-themes.md) on 2026-12-27. Implement phases in order. The rest of [notifications](08-notifications.md) comes after phase 10 (Q1).

## Goal

Friendfold is easier to read and has a look of its own. Text, fields and buttons stand out clearly, people are recognizable by color, and the app follows each person's device in dark or light, with a choice in Settings.

The current look is hard to read in places: cards are only 1.1:1 against the page, field borders about 2:1, and the menu is a row of similar links.

## Design

The target is the [redesign canvas](https://claude.ai/artifact/4ivCSWcNpFKkeghsPUi2nK), which is private to the owner. It has 45 dark artboards and 23 light ones. Layout and text are the same in both themes, so light covers all components, the main screens and a few states.

An agent that cannot open the canvas must ask for screenshots of the affected artboards. It must not guess the design from this document.

## Scope

### In scope

- New colors, fonts, buttons, fields, cards, logo and illustrations on every existing page.
- A wider layout, and a new header with an account menu.
- A side column on Home, and one menu shared by all settings pages.
- A light theme, and an Appearance page to choose between device setting, light and dark.

### Out of scope

- API, database or backend changes. Every field the design needs already exists.
- Saving the theme on the account (D3).
- The notification bell and tray, which stay in [08](08-notifications.md) (see [Q1](#q1--when-do-we-build-this-relative-to-notifications)).
- New features, text changes other than those listed here, custom colors, and a high-contrast theme.
- Emails, which are plain text.

## User stories

- As a **user**, I want text and controls that are easy to see, so that I can use the app without strain.
- As a **user**, I want the app to match my device, and to override that when I prefer the other theme.
- As a **user**, I want to reach my profile and friends from Home.
- As a **keyboard or screen reader user**, I want the new menus and theme choice to work as well as the old links.

## Functional requirements

| ID | Requirement |
| --- | --- |
| F-13-01 | Every page uses the shared color tokens. No component contains its own color values, except the photo viewer, which is dark in both themes. |
| F-13-02 | With no saved choice, the app follows the device setting, and changes with it while open. |
| F-13-03 | Settings → Appearance offers "Use device setting" (the default), "Light" and "Dark". A choice applies at once, without a Save button. |
| F-13-04 | The choice is saved on the device only. It stays after signing out, and applies to signed-out pages. |
| F-13-05 | A page never shows the wrong theme first while it loads. |
| F-13-06 | If the browser cannot save the choice, the choice lasts until the page is reloaded, and nothing breaks. |
| F-13-07 | Someone without a photo has the same avatar color everywhere, for every viewer. |
| F-13-08 | Settings, Change password and Sign out are in a menu under the avatar. Home, Friends and Profile stay in the header. |
| F-13-09 | Edit profile, Blocked people, Change password and Appearance share one settings menu. |
| F-13-10 | Home shows your profile card and friends beside the feed when there is room ([Q4](#q4--what-happens-to-the-home-side-column-on-small-screens)). |
| F-13-11 | Everything that works today still works. No existing action, error message or state is lost. |

## Data model

None. The theme choice is stored in the browser ([Q2](#q2--how-is-the-choice-stored-and-applied)).

## API endpoints

No changes. The Home side column uses `GET /v1/friends`, which already returns `friendCount`.

## Look

### Colors

| Token | Dark | Light | Used for |
| --- | --- | --- | --- |
| `background` | `#0A0D1A` | `#E9EDFB` | Page |
| `surface` | `#1F2642` | `#FFFFFF` | Cards |
| `raised` | `#303A61` | `#C9D4F4` | Secondary buttons |
| `inset` | `#0A0D1A` | `#FFFFFF` | Header, fields, menus |
| `border` | `#46527F` | `#C2CBE8` | Dividers. Decoration only |
| `field` | `#8793C4` | `#5D699A` | Borders of fields and controls |
| `foreground` | `#FFFFFF` | `#0A0D1A` | Main text |
| `muted` | `#D9DFF2` | `#333C5C` | Body text |
| `subtle` | `#B7C0DE` | `#4C5678` | Times and hints |
| `accent` | `#FFD233` | `#FFD233` | Main buttons |
| `on-accent` | `#0A0D1A` | `#0A0D1A` | Text on `accent` |
| `edge` | `#FFD233` | `#0A0D1A` | Outline of main buttons and of the selected theme |
| `link`, `focus` | `#FFD233` | `#1F45C4` | Links and focus rings |
| `like` | `#FF8FBA` | `#A3124F` | Liked |
| `like-surface` | `#4B2348` | `#FFD3E4` | Behind `like` |
| `danger` | `#FFA296` | `#B3261E` | Errors and destructive buttons |
| `on-danger` | `#0A0D1A` | `#FFFFFF` | Text on `danger` |
| `success` | `#7BE39A` | `#12663A` | Success messages |

- **Existing tokens** keep their names and get new values.
- **`accent` is never text in the light theme.** Yellow on white is only 1.4:1. Today the same token colors links, focus rings and buttons, so phase 1 separates them.
- **Do not put `danger` text on `raised`.** It is 4.4:1 in light, just under the 4.5:1 minimum.
- **Avatars and empty covers** use seven two-tone pairs, the same in both themes, with `#0A0D1A` initials: blue `#7CC0FF`/`#4D9FF2`, coral `#FF9B85`/`#F2775E`, green `#7BE39A`/`#48C171`, violet `#C3ABFF`/`#A083F5`, orange `#FFBC66`/`#F29A33`, teal `#6BE0D6`/`#38C0B5`, pink `#FFA9CF`/`#F07FB4`.

### Type and layout

- **Headings:** Bricolage Grotesque. **Everything else:** Be Vietnam Pro. Both support Vietnamese. `next/font` serves them from our own site, so browsers do not contact Google.
- **Text size:** 14px or more.
- **Width:** content is up to 1072px with 24px side margins. Home and profiles have two columns, which stack on small screens. A single post and Friends use one 720px column.
- **Touch targets:** buttons are at least 44px tall. Reply and comment options are 36px.

## Frontend pages / components

| Route or component | Change |
| --- | --- |
| `app/globals.css`, `app/layout.tsx` | Tokens, fonts, theme on first paint |
| Shared button, link, field, note and card styles | Replace the copies in `lib/postStyles.ts`, `FriendsPage`, `BlocksPage` and others |
| `Avatar`, `CoverPhoto` | Two-tone colors from the person's ID |
| `SiteHeader` | Logo, main navigation with the current page marked |
| `AccountMenu` (new) | Settings, Change password, Sign out |
| `PaperDolls` (new) | The illustration on welcome, account, "not found" and connection error pages. Decorative |
| `HomeSide` (new) | Your profile card, and up to three friends with a link to all |
| `SettingsLayout` (new) | The shared settings menu |
| `/settings/appearance`, `ThemePicker` (new) | The theme choice |
| `app/not-found.tsx` (new) | For unknown addresses, in the "not found" layout. The page built into Next.js ignores the saved choice |
| All other existing pages and components | New look, same behavior |

New text goes in `frontend/lib/copy.ts`. The only existing text that changes is on the Welcome page (Home when signed out): its heading, "Friendfold" today, becomes "Into the fold of friends." The tagline below it, which says the same, is removed.

## Accessibility

- **Contrast:** text is at least 4.5:1, and control borders and focus rings at least 3:1, on every background they are used on. A test checks both themes from the CSS.
- **Account menu:** opens with keyboard and touch, closes with Escape and returns focus to its button. It is a list of links and a button, without arrow-key behavior.
- **Theme choice:** three real radio buttons, so arrow keys work.
- **Not by color alone:** the current page, a liked post and errors also differ in shape, icon or text.
- **Zoom:** pages work at 200% zoom and at 320px width without scrolling sideways.

## Non-functional and scaling considerations

- **Requests:** Home makes one more request, for the friends card. It must not delay the feed.
- **Static pages stay static.** The sign-in, sign-up and settings pages are rendered once and can be cached. Q2 must not change that.
- **Fonts:** load only the weights in use. Text is visible while they load.

## Security and privacy

- The saved value is `light` or `dark`. Any other value is ignored, and it is never sent to the server.
- The choice says nothing about who is signed in, so it is safe to keep after signing out.
- The Home side column shows only your own profile and friends.

## Dependencies on other features

- Requires: 02 to 07 as they are today.
- Affects: [08](08-notifications.md), whose remaining UI needs the new header ([Q1](#q1--when-do-we-build-this-relative-to-notifications)). [09](09-safety-basics.md) and the open phases of [02](02-accounts.md) build on the new look.

## Implementation phases

Each phase is **one PR**. They are merged in this order, before phases 6 to 9 of [08](08-notifications.md) (Q1). Every phase also meets these conditions:

- Existing tests pass. A test changes only where the design changes what people see or do.
- Affected pages match the canvas at desktop and 390px width.
- Before and after screenshots are in the PR, and the design canvas is up to date.

### Phase 1 — Colors and fonts

**Status:** Done  

Work:

1. Point the design canvas rules and the `update-design` skill to the redesign canvas ([Q5](#q5--which-canvas-do-we-keep-up-to-date)).
2. Add the tokens with their dark values, separate `link`, `focus` and `edge` from `accent`, and switch the fonts.

Acceptance:

- [x] The rules and the skill name only the redesign canvas as the one to update.
- [x] The contrast test covers each token on every background it is used on.
- [x] Vietnamese text shows in both fonts, without a fallback font.
- [x] The browser requests no fonts from other sites.

### Phase 2 — Shared controls

**Status:** Done  

Work:

- Create one set of button, link, field, note and card styles, and use it everywhere instead of the copies.

Acceptance:

- [x] No component defines its own version of these styles.
- [x] Hover, focus, disabled and error states match the Controls artboard.

### Phase 3 — Avatars and covers

**Status:** Done  

Work:

- Give avatars and empty covers a color from the person's ID.

Acceptance:

- [x] The same person has the same color in posts, comments, lists and on their profile.
- [x] Photos look as before. Deleted comments still show nobody.

### Phase 4 — Header and account menu

**Status:** Done  

Work:

- Add the logo, browser tab icon, main navigation, account menu and page width.

Acceptance:

- [ ] The menu works by keyboard, touch and screen reader, and closes after choosing a link.
- [x] Loading, not connected, signed out, no username yet, and failed sign-out all work.
- [x] It fits at 320px width, with room for the bell from [08](08-notifications.md).

### Phase 5 — Welcome, account, error and status pages

**Status:** Done  

Work:

- Restyle Welcome, sign-in, sign-up, password, email and username pages, and the "not found", rate limit, connection error and `/health` pages. Add `PaperDolls`.

Acceptance:

- [x] Every form keeps its labels, errors and autofill.
- [x] Screen readers skip the illustrations.

### Phase 6 — Posts and comments

**Status:** Done  

Work:

- Restyle the composer, posts, photos, likes, comments and the post page.

Acceptance:

- [x] Creating, editing and deleting posts and comments works, with every upload and error state.
- [x] Long names, long words and 10 photos do not break the layout at 390px.

### Phase 7 — Home, profiles and friends

**Status:** Done  

Work:

- Add the two-column layouts and the Home side column, and restyle Friends.

Acceptance:

- [x] The feed does not wait for the side column. If friends fail to load, the feed still works.
- [x] The Home side column is hidden when there is no room beside the feed (Q4).
- [x] Every relationship state on a profile works, including blocking.

### Phase 8 — Settings

**Status:** Done  

Work:

- Add the shared settings menu to Edit profile, Blocked people and Change password.

Acceptance:

- [x] Existing addresses still work, and the current page is marked in the menu.

### Phase 9 — Light theme

**Status:** Done  

Work:

- Add the light values and follow the device setting. Update the documents and rules that say Friendfold is always dark, including the [overview](../00-project-overview.md) and the screenshot rule.

Acceptance:

- [x] The contrast test passes for both themes.
- [x] Changing the device setting changes an open page.
- [x] Every page and state has been checked in light. The photo viewer stays dark.
- [x] Browser controls, such as scrollbars and date fields, match the theme.
- [x] No current rule, skill or overview says Friendfold is only dark. Finished feature plans stay as they are.

### Phase 10 — Appearance setting

**Status:** Done  

Work:

- Add `/settings/appearance` and saving the choice. Other open tabs follow through the browser's `storage` event.

Acceptance:

- [x] A choice applies at once, also in other open tabs, and stays after a reload and after signing out.
- [x] With a choice that differs from the device, no page shows the other theme first, including signed-out and static pages.
- [x] "Use device setting" removes the saved choice.
- [x] The app works when browser storage is blocked, or holds an unknown value.

## Testing plan

- **Unit:** contrast in both themes, avatar color from ID, and reading, saving and rejecting theme values.
- **Components:** account menu, settings menu, theme choice, and the side column when loading, empty or failed. Existing tests cover unchanged behavior.
- **In a browser, by hand:** first paint in each combination of device setting and choice, keyboard use, 320px width, 200% zoom, and the main flows in both themes in Chrome, Safari and Firefox.

## Decided before this plan

Confirmed by the owner on 2026-12-27.

| ID | Decision |
| --- | --- |
| D1 | Use the look on the redesign canvas |
| D2 | Follow the device setting, with a choice in Settings |
| D3 | Save the choice on each device, not on the account |
| D4 | Keep the Home side column, the account menu under the avatar, the shared settings menu, the new Welcome heading and the new fonts |

## Decisions

The owner confirmed all five on 2026-12-27, choosing the recommended option each time.

### Q1 — When do we build this, relative to notifications?

**Status:** Decided — option A

**Context:** The backend for listing notifications is done ([08](08-notifications.md), phases 1 to 5). Next are the bell and tray (phase 6), the page (7), the stream (8) and live updates (9). The redesign replaces the header that the bell goes in, and the canvas has no bell yet.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Redesign phases 1–4, then notifications 6–9, then redesign phases 5–10 (chosen)** | The bell is built once, in the new header; notifications wait for four phases instead of ten | Two features are open at once; the app has a mixed look for longer |
| B. The whole redesign first | One feature at a time; shortest mixed look | Notifications wait for ten phases |
| C. Finish notifications first | Notifications arrive soonest; follows the usual build order | The bell, tray and page are designed and built twice |

**Changed by the owner on 2026-12-27:** phase 5 is also built before the break. Later the same day the owner asked for all remaining phases without a break, so notifications come after phase 10.

**Reason:** The bell is built once, without waiting for the whole redesign. The bell, tray and page are drawn on the canvas for the owner's approval before phase 6 of 08 starts.

### Q2 — How is the choice stored and applied?

**Status:** Decided — option A — [ADR 0015](../decisions/0015-dark-and-light-themes.md)

**Context:** The choice stays on the device. Browsers can keep it in two places. The page must know it before anything is drawn, or it flashes in the wrong theme.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. `localStorage`, read by a very small script at the top of the page (chosen)** | Never sent to the server; pages can still be cached; other tabs can follow at once | An inline script, which a future content security policy must allow |
| B. A cookie, read by the server | No script; the server sends the right theme | Sent with every request; every page must be rendered per visitor, including sign-in and sign-up |

**Reason:** It keeps pages cacheable, which matters more as traffic grows. We have no content security policy today, and allowing one fixed script is routine.

### Q3 — How do we roll it out?

**Status:** Decided — option A

**Context:** Ten phases take a while, and `main` changes with each one. There is no production deployment yet.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Merge each phase to `main` (chosen)** | Small reviews; no extra code | `main` has a mix of old and new until the end |
| B. A switch that shows the new look only when it is on | `main` always looks finished | Two versions of every component to maintain and test, then clean up |
| C. One long-lived branch | `main` stays as it is | One very large merge, and conflicts with other work |

**Reason:** No real users see the mixed state. If Friendfold launches before phase 10, decide again.

### Q4 — What happens to the Home side column on small screens?

**Status:** Decided — option A

**Context:** On the canvas, the column moves below the feed on a phone. The feed keeps loading as you scroll, so people would rarely reach it.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Hide it when there is no room beside the feed (chosen)** | The feed starts at the top; Profile and Friends are in the header anyway | No friends preview on phones |
| B. Show it above the feed | Always visible | Pushes the composer and posts down on every visit |
| C. Leave it below the feed | Matches the canvas | Practically unreachable |

**Reason:** Nothing is lost, because the header links to both. Profiles are not affected: there the friends card is above the posts on small screens.

### Q5 — Which canvas do we keep up to date?

**Status:** Decided — option A

**Context:** Every UI PR must update the design canvas ([AGENTS.md](../../AGENTS.md), section f). The rules point to the original canvas, which shows today's app.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Switch the rules to the redesign canvas in phase 1, and keep the original unchanged (chosen)** | One canvas to maintain; the target and the result are in one place | Until the end, the canvas shows some screens before they are built |
| B. Update the original in each phase | It always matches the app | The same design is drawn twice |

**Reason:** The design is drawn only once. UI PRs then change the canvas only where the app ends up different from it.

## Confirmed details

Smaller choices, confirmed together on 2026-12-27:

- **Avatar color** comes from the person's ID, so it stays the same when they change their name or username. People cannot choose it. The canvas picked colors by hand, so some people will have a different color in the app.
- **Addresses:** nothing moves. Change password stays at `/change-password`, and "Settings" opens Edit profile. The only new address is `/settings/appearance`.
- **Appearance needs an account**, like the other settings pages. Signed-out visitors get the choice saved on the device, or the device setting.
- **Friends card on Home:** hidden for people with no friends, and when it cannot be loaded. There is no error message, because Friends is in the header.
- **Browser tab icon:** the F mark from the new logo. There is no icon today, and the canvas does not show one.
- **Screenshots in PRs:** from phase 9, UI PRs show every changed state in dark, and the main one in light too. Today's rule asks for dark only.
