# Feature 09: Safety basics

**Status:** Not started  
**Owner:** —  
**Plan version:** 2

> Nothing here is confirmed yet. All twelve [open questions](#open-questions) and the [details to confirm](#details-to-confirm) are **Proposed**. The rest of the plan describes the recommended options, and changes if the owner chooses others. Do not start phase 1 before that.

## Goal

People can report a post, a comment or a person. Staff can review reports, remove content, suspend accounts, and undo a mistake. Limits slow down spam and scripted abuse. This is the minimum needed to open Friendfold to the public, not a full trust-and-safety platform.

## What changed since version 1

Version 1 was written before posts, comments and notifications were built.

- **Rate limits mostly exist.** `internal/platform/ratelimit` is a shared Redis sliding window, and every module uses it. Two gaps are left ([Q1](#q1--which-rate-limits-change), [Q2](#q2--what-happens-to-signed-out-requests-when-redis-is-down)).
- **Comments exist**, so they can be reported too.
- **Photo links work for anyone who has them** ([ADR 0011](../decisions/0011-post-photo-access.md)). Hiding a post does not stop its photos from loading ([Q7](#q7--what-happens-to-the-photos-of-a-removed-post)).
- **Email addresses can be unverified.** Making whoever signs up with a configured address an admin is therefore unsafe ([Q10](#q10--how-does-someone-become-an-admin)).

## Scope

### In scope

- Reporting posts, comments and people, with a reason and optional details.
- A staff area at `/admin/reports` to review and resolve reports.
- Removing a post or comment, suspending an account, restoring a post, and lifting a suspension.
- An `admin` role and a record of every staff action.
- A public `/safety` page: what is not allowed, and how to report.
- The two rate limit gaps.

### Out of scope

- Automatic detection of harmful text or images.
- An appeals process inside the app ([Q9](#q9--can-a-suspended-person-appeal)).
- Removing only a profile photo, cover, name or bio. Staff can suspend the account.
- Temporary suspensions, warnings, strikes, and IP bans.
- Several staff roles, assigning reports to people, and staff search for users or posts.
- Telling reporters what happened to their report.
- Two-factor login for staff. See [Security and privacy](#security-and-privacy).

## User stories

- As a **user**, I want to report a post, comment or person, so that staff can look at it.
- As a **user who blocked someone**, I still want to be able to report them.
- As a **staff member**, I want to see what was reported, even if it was edited or deleted since.
- As a **staff member**, I want to undo a wrong decision.
- As an **author**, I want to know when staff removed my post.

## Functional requirements

| ID | Requirement |
| --- | --- |
| F-09-01 | A signed-in user can report a post, a comment or a person (Q3). |
| F-09-02 | Reasons: `spam`, `harassment`, `hate`, `nudity`, `violence`, `impersonation`, `other`. Details are optional plain text, up to 1,000 characters. |
| F-09-03 | You can report only what you can see. Anything else is a 404. The one exception is a person you blocked (Q4). |
| F-09-04 | You cannot report yourself or your own content (400). |
| F-09-05 | Reporting the same thing again while your report is open returns the existing report. |
| F-09-06 | A report keeps a copy of the text as it was when reported (Q5). |
| F-09-07 | The reported person is not told about the report or who made it. |
| F-09-08 | Admins can list open and resolved reports, and open one to see the content, the copy, and other reports about the same person. |
| F-09-09 | An admin resolves a report by dismissing it, removing the content, or suspending the person. This closes every open report about the same target (Q11). |
| F-09-10 | A removed post is a 404 for everyone except its author, who sees that it was removed (Q6). It is in nobody's feed. Its old photo links stop working (Q7). |
| F-09-11 | A removed comment looks like a deleted one (Q6). |
| F-09-12 | A suspended person cannot sign in, their sessions end, and others no longer see them or what they posted (Q8). |
| F-09-13 | Admins can restore a post and lift a suspension. |
| F-09-14 | Every staff action is recorded with who did it, when, and a note. |
| F-09-15 | Admin endpoints and pages are a 404 for everyone else, including signed-out visitors. |
| F-09-16 | The role is read from Postgres on every admin request, so removing it works at once. |
| F-09-17 | Admins cannot act on reports about themselves, or suspend another admin. |

## Data model

### `users` (module `auth`), new columns

| Column | Type | Notes |
| --- | --- | --- |
| `role` | `TEXT NOT NULL DEFAULT 'user'` | `CHECK` on `user` and `admin` |
| `suspended_at` | `timestamptz NULL` | |

### `posts` (module `post`), new column

| Column | Type | Notes |
| --- | --- | --- |
| `removed_at` | `timestamptz NULL` | Set by staff. Separate from `deleted_at`, which is the author's own choice |

Every query that skips deleted posts must also skip removed ones, except the author's own view and the staff view. The existing indexes stay: removed posts are rare, so filtering them out costs little.

Comments need no new column (Q6).

### `reports` (module `safety`)

| Column | Type | Notes |
| --- | --- | --- |
| `id` | `BIGINT PK` | Snowflake |
| `reporter_id` | `BIGINT NULL` | `REFERENCES users(id) ON DELETE SET NULL` |
| `target_type` | `TEXT NOT NULL` | `CHECK` on `post`, `comment`, `user` |
| `target_id` | `BIGINT NOT NULL` | No foreign key, because it points to one of three tables |
| `target_user_id` | `BIGINT NULL` | The author, or the reported person. `REFERENCES users(id) ON DELETE SET NULL` |
| `target_text` | `TEXT NOT NULL DEFAULT ''` | Copy of the post or comment; for a person, their name, username and bio |
| `reason` | `TEXT NOT NULL` | `CHECK` on the seven reasons |
| `details` | `TEXT NOT NULL DEFAULT ''` | `CHECK` on 1,000 characters |
| `status` | `TEXT NOT NULL` | `CHECK` on `open` and `resolved` |
| `resolution` | `TEXT NULL` | `dismissed`, `content_removed` or `user_suspended`. Set only when resolved |
| `resolved_at` | `timestamptz NULL` | |
| `created_at` | `timestamptz NOT NULL` | |

Indexes:

- PK `(id)`
- `reports_status_idx` on `(status, created_at DESC, id DESC)` for the queue
- `reports_open_key`, unique on `(reporter_id, target_type, target_id) WHERE status = 'open'`
- `reports_target_idx` on `(target_type, target_id) WHERE status = 'open'` for closing them together
- `reports_target_user_idx` on `(target_user_id, created_at DESC)` for other reports about a person

### `moderation_actions` (module `safety`)

Rows are only ever added (Q12).

| Column | Type | Notes |
| --- | --- | --- |
| `id` | `BIGINT PK` | Snowflake |
| `admin_id` | `BIGINT NOT NULL` | `REFERENCES users(id)` |
| `action` | `TEXT NOT NULL` | `dismiss`, `remove_post`, `restore_post`, `remove_comment`, `suspend_user`, `unsuspend_user` |
| `target_type`, `target_id` | `TEXT`, `BIGINT`, both `NOT NULL` | What it was done to |
| `report_id` | `BIGINT NULL` | `REFERENCES reports(id)`. The report it came from |
| `note` | `TEXT NOT NULL DEFAULT ''` | Staff only, up to 1,000 characters |
| `created_at` | `timestamptz NOT NULL` | |

Index: `moderation_actions_target_idx` on `(target_type, target_id, created_at DESC)`.

### Redis

| Key | Limit |
| --- | --- |
| `rate:safety:report:{userId}` | 10 per hour |
| `rate:safety:admin:{userId}` | 300 per 15 min, all admin endpoints together |
| `rate:friend:send:day:{userId}` | 50 per day, new (Q1). The current 50 per 15 min stays |

## API endpoints

The spec in `backend/api/openapi.yaml` lands before the backend.

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| `POST` | `/v1/reports` | user | Report something. 201, or 200 if your report is already open |
| `GET` | `/v1/admin/reports` | admin | One page. `status` is `open` (default) or `resolved`. `limit` defaults to 20, maximum 50 |
| `GET` | `/v1/admin/reports/{id}` | admin | The report, its target, and earlier staff actions on it |
| `POST` | `/v1/admin/reports/{id}/resolve` | admin | `{ "action": "dismiss", "note": "" }`. Also `remove_content` and `suspend_user` |
| `POST` | `/v1/admin/posts/{id}/restore` | admin | Undo a removal, with a note |
| `POST` | `/v1/admin/users/{id}/unsuspend` | admin | Lift a suspension, with a note |

Changes to existing responses:

- The signed-in user (`User`) gains `role`.
- `Post` gains `removedAt`, which only its author ever sees set.
- `POST /v1/auth/login` can return 403 `account_suspended`, only after the right password. A wrong password is still a 401, so nobody else can find out.

| Status | Code | When |
| --- | --- | --- |
| 400 | `validation_error` | Bad input, or reporting yourself |
| 401 | `unauthenticated` | `POST /v1/reports` without a session |
| 403 | `origin_mismatch` | A write from another origin |
| 404 | `not_found` | The target cannot be seen, or the caller is not an admin |
| 409 | `already_resolved` | Another admin resolved the report first |
| 429 | `rate_limited` | With `Retry-After` |

## How staff actions work

`internal/safety` owns both tables. It never touches other modules' tables, and calls them through interfaces wired in `cmd/api` ([ADR 0004](../decisions/0004-modular-monolith.md)).

| Needs | Provided by |
| --- | --- |
| "Can this user see it, who wrote it, and what does it say?" | `post` and `comment`, using their existing visibility checks |
| "Did this user block that person?" | `friend`, with the existing `Blocked` |
| Remove or restore a post, or remove a comment | `post` and `comment`, as new methods |
| Read the role; suspend and unsuspend | `auth`, as new methods |
| Load a target for staff, whatever its privacy, removal or suspension | `post`, `comment`, `auth` and `profile`, as new lookups used only by `safety` |

- **Order:** the action runs first, then the reports are closed and the action recorded in one transaction. If the second step fails, the report stays open. Every action is safe to repeat, so staff simply try again.
- **Removing a post:** the post is hidden first, and then its photos move (Q7). Likes, comments and new notifications stop by themselves, because they all ask `post` whether the post can be seen.
- **Removing a comment:** uses the code that deletes a comment today, so counts, placeholders and notifications stay correct.
- **Suspending:** `suspended_at` is saved first, and then all sessions are ended the way a password change does it. Every path that starts a session checks `suspended_at`, so a login at the same moment does not slip through. If Redis is down, the action fails and can be repeated.
- **Hiding a suspended person:** the lookups in `cmd/api/people.go` and `cmd/api/accounts.go` leave out suspended accounts as they do deleted ones. Feeds, profiles, comments, friend lists and notifications already skip people who are missing there. Nothing is deleted, so lifting the suspension brings it all back.
- **Counts:** like, comment and friend counts still include suspended people.

## Frontend pages / components

Both themes, text in `frontend/lib/copy.ts`, named exports. The design canvas has no artboards for these screens yet. Each UI phase adds them.

| Route or component | Responsibility |
| --- | --- |
| `ReportDialog` | Reason, optional details, and a confirmation with a link to `/safety` |
| `PostMenu` | Gains "Report" on other people's posts and comments. Today it shows only on your own |
| Profile page and `/settings/blocks` | "Report" for a person |
| `/safety` | Public. Linked from the report dialog |
| `/admin/reports` | Open and resolved reports, with "Load more" |
| `/admin/reports/[id]` | The target now, the copy, history, and actions with a note. Suspending asks for confirmation |
| Removed post | Its author sees the text and "Removed by Friendfold staff". They can delete it, but not edit it |
| Log in | A clear message for a suspended account, with the contact address (Q9) |

- **Admin pages** show the normal "not found" page to everyone else. The account menu links to them only for admins.
- **Signed-out visitors** do not see "Report".
- **Accessibility:** the dialog traps focus, closes with Escape and returns focus to the menu button. Errors are announced.

## Non-functional and scaling considerations

- **Targets:** reporting 200 ms p95; admin pages 300 ms.
- **Volume:** reports are few compared with posts, and the queue has its own index. Assigning reports and grouping them into cases can come later.
- **Cost to others:** one more condition in post queries and one in account lookups. The feed query must keep its current plan. Check it with `EXPLAIN` on the `make seed` data.
- **No delay:** visibility is read from Postgres. The five-minute profile cache already checks the account on every request, so a suspended profile disappears at once.

## Security and privacy

- **Reports are sensitive:** they say who reported whom. Only admins can read them, and the API never tells a user that they were reported.
- **Staff can see private content that was reported**, including friends-only posts. The Privacy Policy must say so (TD-08 in [tech debt](../tech-debt.md)).
- **Admin accounts** are protected only by a password for now. Use a strong, unique one and keep the number of admins small. Add two-factor login before the team grows.
- **Logs** may contain admin, report and target IDs, and the action. Never details, notes, copied text or photo keys.
- **Reports are plain text** and are shown with React's normal escaping.
- **False reports:** a report never hides anything by itself, so a group cannot take a post down by reporting it many times.

## Dependencies on other features

- Requires: [02](02-accounts.md) phases 1–3, [03](03-profiles.md), [04](04-friends.md), [05](05-posts.md), [07](07-likes-and-comments.md) and [08](08-notifications.md). All of 08 must be merged first.
- BUG-18 changes `PostMenu`, so fix it before phase 4.
- Affects: account deletion in [02](02-accounts.md) phase 5, which must decide what happens to reports by and about the deleted person. A suspended person must not be able to sign up again by deleting their account.

## Implementation phases

Each phase is **one PR**, merged in this order.

### Phase 1 — Close the rate limit gaps (backend)

**Status:** Not started  

Work:

- Add the daily friend request limit (Q1). Refuse signed-out account requests when the limiter fails (Q2).

Acceptance:

- [ ] The 51st friend request in a day returns 429 with `Retry-After`.
- [ ] With Redis down, sign-up creates no account, and a password reset sends no email.
- [ ] Reads still work when only the limiter fails.

### Phase 2 — API contract

**Status:** Not started  

Work:

- Add all the endpoints and response changes above. Regenerate the frontend types.

Acceptance:

- [ ] The spec passes lint, the generated types are up to date, and the frontend type check passes.

### Phase 3 — Creating reports (backend)

**Status:** Not started  

Work:

- Add the `reports` migration, `internal/safety`, and `POST /v1/reports`.

Acceptance:

- [ ] The migration runs up and down against Postgres in CI.
- [ ] Posts, comments and people can be reported, and the copy is saved.
- [ ] A target the viewer cannot see is a 404, except a person they blocked.
- [ ] Reporting yourself or your own content is a 400.
- [ ] Two identical reports at the same moment create one row.

### Phase 4 — Reporting (web)

**Status:** Not started  

Work:

- Add the dialog, the "Report" actions and `/safety`.

Acceptance:

- [ ] A post, a comment, a profile and a blocked person can be reported with the mouse and the keyboard.
- [ ] Failure and rate limited states are shown, and what was typed is kept.
- [ ] The owner has approved the text on `/safety`.

### Phase 5 — Admin role and queue (backend)

**Status:** Not started  

Work:

- Add the role, `moderation_actions`, the list and detail endpoints, and dismissing. Document how to make someone an admin.

Acceptance:

- [ ] Every admin endpoint is a 404 for a normal user and a signed-out visitor.
- [ ] Removing the role takes effect on the next request.
- [ ] Dismissing closes all open reports about the target and records one action.
- [ ] Two admins resolving the same report at once record one action.

### Phase 6 — Removing content (backend)

**Status:** Not started  

Work:

- Remove and restore posts, including their photos. Remove comments.
- Add the photo move to [ADR 0011](../decisions/0011-post-photo-access.md), which today says that links stop working only when a post is deleted.

Acceptance:

- [ ] A removed post is a 404 for others, is missing from feeds and profiles, and cannot be liked or commented on.
- [ ] Its author still sees it, marked as removed, and cannot edit it.
- [ ] The old photo URLs return 404 from storage. Restoring the post shows its photos again.
- [ ] If moving a photo fails, the post stays hidden and trying again finishes the job.
- [ ] Removing a comment keeps counts and replies correct.
- [ ] The feed query keeps its plan on the `make seed` data.

### Phase 7 — Suspending accounts (backend)

**Status:** Not started  

Work:

- Suspend and unsuspend, end sessions, refuse login, and hide the person.

Acceptance:

- [ ] Existing sessions stop working, and a login at the same moment does not survive.
- [ ] The right password returns `account_suspended`; a wrong one returns the usual 401.
- [ ] A password reset does not lift a suspension or create a session.
- [ ] The person's profile, posts and comments are hidden from everyone, and return after unsuspending.
- [ ] Admins cannot suspend themselves or another admin.

### Phase 8 — Staff area (web)

**Status:** Not started  

Work:

- Add `/admin/reports` and `/admin/reports/[id]`, with all actions and undo.

Acceptance:

- [ ] Non-admins get the normal "not found" page.
- [ ] Each action works from the page, and an already resolved report is explained.
- [ ] Content that was edited or deleted since the report still shows the copy.

### Phase 9 — What affected people see (web)

**Status:** Not started  

Work:

- Add the author's view of a removed post, and the suspended message at login.

Acceptance:

- [ ] The author sees that staff removed the post, and can delete it.
- [ ] A suspended person sees the message and the contact address.
- [ ] This feature's status is **Done**.

## Testing plan

- **Service:** visibility for each target type, blocks in both directions, duplicates, closing reports together, and repeating a half-finished action.
- **Store:** migrations, constraints and simultaneous requests against Postgres.
- **Handler:** 404 for non-admins on every admin route, the origin check, and limits.
- **Across modules:** a removed post and a suspended person checked in the feed, profile, permalink, comments, likes, friend lists and notifications.
- **Frontend:** dialog validation, focus, errors, the empty queue, and non-admin access.

## Needed from the owner

Not choices between options, but the feature cannot launch without them:

- **A contact address** for suspended people, needed in phase 9.
- **Approval of the `/safety` text.** An agent can draft it in phase 4.
- **Legal advice before launch** on content that may be illegal, especially sexual content involving minors. There may be duties to report or preserve it, and the photo handling in Q7 may have to change.

## Details to confirm

Smaller choices, confirmed together unless the owner objects:

- The seven reasons, and 1,000 characters for details and notes.
- 10 reports per person per hour.
- One admin role that can do everything.
- Suspensions last until staff lift them.
- People are not emailed when staff remove their content or suspend them.
- Reporting does not also block the person, and blocking does not report them.
- After a report is closed, the same person can report the same thing again.

## Open questions

### Q1 — Which rate limits change?

**Status:** Proposed

**Context:** Every limit in version 1 already exists in some form, but several allow more than it asked for. The largest gap is friend requests: 50 per 15 minutes instead of 50 per day, so one account can send about 4,800 a day, each creating a notification. Sign-up allows 5 per 15 minutes per IP instead of 5 per hour.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Add 50 friend requests per day; keep the rest (recommended)** | Closes the main spam gap; small change | Sign-up stays looser than version 1 |
| B. Change every limit to version 1's values | Stricter everywhere | 5 sign-ups per hour can block people sharing one IP, such as a school or mobile network |
| C. Change nothing | No work | Friend request spam stays easy |

**Recommendation:** Option A.

### Q2 — What happens to signed-out requests when Redis is down?

**Status:** Proposed

**Context:** When Redis fails, every limiter lets requests through. Signed-in actions and login fail anyway, because sessions are in Redis. Sign-up, email verification and password reset requests do not. Sign-up even creates the account and then fails to sign the person in, and reset emails can be sent without a limit.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Refuse sign-up, verification, and reset requests (recommended)** | No unlimited attempts or emails; no half-finished sign-ups | These pages show an error during an outage |
| B. Keep letting them through | Password reset requests keep working | Abuse is unlimited exactly when we are least able to notice |

**Recommendation:** Option A. Signed-out reads, such as public posts, keep working in both.

### Q3 — What can be reported?

**Status:** Proposed

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Posts, comments and people (recommended)** | Harassment often happens in comments, which staff could not otherwise remove | One more target type to build and test |
| B. Posts and people | Less work | Someone abused in a comment can only report the whole person |

**Recommendation:** Option A.

### Q4 — Can you report someone when there is a block between you?

**Status:** Proposed

**Context:** A block hides two people from each other. Many people block first and think about reporting later.

| Option | Pros | Cons |
| --- | --- | --- |
| A. No, only what you can see now | Simplest | Blocking first means you can no longer report |
| **B. Yes, a person you blocked, from your blocked list (recommended)** | Covers the common case; reveals nothing, because you already know you blocked them | You report the person, not the exact post |
| C. Also someone who blocked you | An abuser cannot avoid a report by blocking the victim | Has to reveal that the block exists, which the app hides today |

**Recommendation:** Option B. The gap that C describes remains: someone can post abuse and then block the victim. Other people can still report it.

### Q5 — What does a report keep as evidence?

**Status:** Proposed

**Context:** The author can edit or delete the content before staff look. Deleting a post also deletes its photo files.

| Option | Pros | Cons |
| --- | --- | --- |
| A. Only a link to the content | Stores the least personal data | Editing or deleting it destroys the evidence |
| **B. A copy of the text (recommended)** | Staff always see what was written | Deleted text lives on in the report; photos are lost if the author deletes the post first |
| C. A copy of the text and photos | Complete evidence | Every report copies files, including possibly illegal images; more storage and cleanup |

**Recommendation:** Option B. A person can still be suspended for text alone, and most deleted photos no longer need removing.

### Q6 — How is content removed?

**Status:** Proposed

| Option | Pros | Cons |
| --- | --- | --- |
| **A. Posts are hidden and can be restored; comments are deleted (recommended)** | A wrong decision on a post can be undone; the author knows what happened; comments reuse existing code | A comment cannot be restored; its author is not told |
| B. Both are hidden and can be restored | Every decision can be undone | Restoring a comment must repair reply counts, and handle a parent that is gone by then |
| C. Both are deleted, as if the author did it | Least work | Mistakes are permanent; authors think their post vanished |

**Recommendation:** Option A.

### Q7 — What happens to the photos of a removed post?

**Status:** Proposed

**Context:** Photo links work for anyone who has them ([ADR 0011](../decisions/0011-post-photo-access.md)). Hiding the post alone leaves its photos reachable, which matters most for exactly the photos staff remove.

| Option | Pros | Cons |
| --- | --- | --- |
| A. Leave the files alone | Nothing to build | A removed photo still opens from any link that was shared |
| B. Delete the files | Links stop working; simple | Cannot be undone; the evidence is gone |
| **C. Move them to new secret links (recommended)** | Old links stop working; staff can still look; the post can be restored | Copying files takes time and can fail halfway, so it must be safe to repeat |

**Recommendation:** Option C. In every option, copies stay in browsers, and in a CDN until it is purged. The production setup already has to include purging.

### Q8 — What do others see of a suspended person?

**Status:** Proposed

| Option | Pros | Cons |
| --- | --- | --- |
| A. Everything stays; they just cannot sign in | Least work | A spammer's posts stay up until staff remove each one |
| **B. Their profile, posts and comments are hidden (recommended)** | One action stops all the harm; the app already skips missing people this way; can be undone | Friends see them vanish; counts still include them |
| C. Staff choose each time | Most exact | Two kinds of suspension to build, explain and test |

**Recommendation:** Option B. Their photo links keep working for anyone who already has them. For harmful photos, staff remove the post first.

### Q9 — Can a suspended person appeal?

**Status:** Proposed

| Option | Pros | Cons |
| --- | --- | --- |
| **A. By email, to an address shown at login (recommended)** | Nothing to build beyond the message; staff can lift a suspension | Someone has to read that inbox |
| B. A form in the app | Appeals sit next to the reports | Needs access for people who cannot sign in, and a second queue |
| C. No appeal | No work | Mistakes are never found |

**Recommendation:** Option A.

### Q10 — How does someone become an admin?

**Status:** Proposed

**Context:** Version 1 used an environment variable with an email address outside production. Emails can be unverified, so someone else could sign up with that address first.

| Option | Pros | Cons |
| --- | --- | --- |
| **A. A documented SQL command, by user ID, everywhere (recommended)** | The app has no way to grant the role, so it cannot be attacked there; the same steps in every environment | Needs database access |
| B. An environment variable with an email address | Easy to set up locally | Unsafe if it ever reaches production; needs extra checks |
| C. An admin page for managing admins | No database access needed | A stolen admin account can create more admins |

**Recommendation:** Option A, with a `make` target for local use.

### Q11 — What happens to several reports about the same thing?

**Status:** Proposed

| Option | Pros | Cons |
| --- | --- | --- |
| A. Staff resolve each report | Simplest | 30 reports about one post are 30 decisions |
| **B. One list row per report, but resolving one closes all for that target (recommended)** | One decision per target; simple list | A popular target fills the list until it is handled |
| C. One list row per target, with its reports inside | Clearest queue | More complex paging and data |

**Recommendation:** Option B. Move to C if the queue becomes hard to use.

### Q12 — What do we keep, and for how long?

**Status:** Proposed

**Context:** Reports and staff actions are personal data. They are also how we notice repeat abuse and explain decisions.

| Option | Pros | Cons |
| --- | --- | --- |
| A. Actions only in logs; reports forever | One table fewer | Logs expire; the staff page cannot show history; "forever" is hard to justify |
| **B. A table of actions; delete reports 24 months after they are resolved, with the cleanup built later (recommended)** | Clear history; a definite limit to state in the Privacy Policy | The cleanup must exist before the first reports are 24 months old |
| C. As B, with the cleanup built now | Nothing left to remember | Builds a job that has nothing to do for two years |

**Recommendation:** Option B, adding a tech debt item for the cleanup. Confirm the 24 months with a lawyer.
