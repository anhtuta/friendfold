# Bugs

Known defects, one file each. Template: [_TEMPLATE.md](_TEMPLATE.md). Missing infrastructure and weak patterns that are not defects go in [tech-debt.md](../tech-debt.md).

BUG-01 to BUG-13 came from a code review in December 2026. Each file says whether the bug has been reproduced.

| ID | Bug | Severity | Module | Decision | Status |
| --- | --- | --- | --- | --- | --- |
| [BUG-01](01-profile-rate-limit-shared-ip.md) | Profile pages share one rate limit | High | platform, profile, web | Decided | Fixed |
| [BUG-02](02-friend-block-race.md) | Two users can be friends and blocked at the same time | High | friend | Decided | Fixed |
| [BUG-03](03-500-errors-not-logged.md) | The cause of a 500 error is never logged | High | platform, auth, profile, friend | — | Fixed |
| [BUG-04](04-smtp-starttls-downgrade.md) | Email can be sent unencrypted when STARTTLS is required | High | platform | — | Fixed |
| [BUG-05](05-shutdown-cancels-mail.md) | Shutdown cancels emails that are being sent | Medium | platform | — | Fixed |
| [BUG-06](06-profile-patch-partial-save.md) | A failed profile save still changes some fields | Medium | profile | — | Fixed |
| [BUG-07](07-image-orientation-and-transparency.md) | Uploaded photos can appear sideways or with a black background | Medium | profile | Decided | Fixed |
| [BUG-08](08-image-upload-memory.md) | Simultaneous image uploads can exhaust memory | Medium | profile | Decided | Fixed |
| [BUG-09](09-network-error-looks-like-logout.md) | A network error looks like being logged out | Medium | web | Decided | Fixed |
| [BUG-10](10-login-lockout-by-stranger.md) | A stranger can keep someone locked out of login | Medium | auth, platform | Decided | Fixed |
| [BUG-11](11-session-survives-password-change.md) | An old-password login can survive a password change | Medium | auth | Decided | Fixed |
| [BUG-12](12-logged-out-session-returns.md) | A logged-out session can come back | Low | platform | — | Fixed |
| [BUG-13](13-unverified-email-squatting.md) | Someone can claim your email address and you cannot get it back | Medium | auth | Decided | Fixed |
| [BUG-14](14-browser-api-url-ignored.md) | The browser ignores NEXT_PUBLIC_API_BASE_URL | High | web | — | Fixed |
| [BUG-15](15-password-change-overwrites-reset.md) | A password change can overwrite a reset that just finished | Medium | auth | — | Fixed |
| [BUG-16](16-profile-block-skipped-redis-down.md) | Blocked users can see a profile while Redis is down | Medium | profile | Decided | Fixed |
| [BUG-17](17-like-blocked-by-cors.md) | Posts cannot be liked in a browser | High | platform | — | Fixed |
| [BUG-18](18-post-menu-stays-open.md) | The post menu stays open when you click elsewhere | Medium | web | — | Open |

## Rules

- **Refer to a bug as `BUG-NN`**, so it is not confused with feature `NN`. Numbers are never reused, and fixed bugs stay in the list.
- **Status** is `Open`, `Fixed` or `Won't fix`. Only the owner chooses `Won't fix`. Change it in the file and in this table, in the same PR as the fix.
- **Decision** is `Proposed` until the owner confirms an option, then `Decided`. Do not start a fix while its decision is `Proposed`. `—` means there is only one reasonable fix.
- **One bug per PR**, with a regression test that fails before the fix. If the bug turns out not to be real, say so in the file and ask the owner to close it.
- **No PR links or numbers** in these files.
- This repository is public. Describe the cause and the fix, but do not include working attack steps, secrets or user data.

**Severity:** High means a safety or security risk, an outage, or no way to diagnose one. Medium means users are affected in some situations. Low means rare with limited impact.
