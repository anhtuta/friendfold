# Friendfold docs

Index of product, architecture, and build plans. Coding agents: start at [AGENTS.md](../AGENTS.md), then this folder.

A new feature starts with a **plan-only PR**. Stop after opening it and ask the owner to confirm every decision (options, pros/cons, and a recommendation in the plan; ADRs start as **Proposed**). Do not open implementation PRs until then. Implement from the feature plans; do not invent extra product surface. Agents never make product or design decisions on their own.

Root [README.md](../README.md) is a short public intro and is owned by a separate change — do not edit it from docs work.

## Start here

| Doc | What it is |
| --- | --- |
| [00-project-overview.md](00-project-overview.md) | Vision, MVP scope, functional and non-functional requirements, architecture, repo layout, roadmap |

## Feature plans

Build in number order, except that 13 comes before phases 6–9 of 08 ([why](features/13-redesign-and-themes.md#q1--when-do-we-build-this-relative-to-notifications)). Numbers 10–12 are under [Agent tooling](#agent-tooling). Template: [_TEMPLATE.md](features/_TEMPLATE.md). Plan PR first, then owner confirmation, then implementation. One phase per PR (stacked PRs state merge order); update **Status** when a phase ships.

| # | Feature | Doc | User-visible? |
| --- | --- | --- | --- |
| 01 | Project foundation | [features/01-project-foundation.md](features/01-project-foundation.md) | No |
| 02 | Accounts | [features/02-accounts.md](features/02-accounts.md) | Yes |
| 03 | Profiles | [features/03-profiles.md](features/03-profiles.md) | Yes |
| 04 | Friends | [features/04-friends.md](features/04-friends.md) | Yes |
| 05 | Posts | [features/05-posts.md](features/05-posts.md) | Yes |
| 06 | News feed | [features/06-news-feed.md](features/06-news-feed.md) | Yes |
| 07 | Likes and comments | [features/07-likes-and-comments.md](features/07-likes-and-comments.md) | Yes |
| 08 | Notifications | [features/08-notifications.md](features/08-notifications.md) | Yes |
| 09 | Safety basics | [features/09-safety-basics.md](features/09-safety-basics.md) | Yes (report); admin review is staff-only |
| 13 | Redesign, with dark and light themes | [features/13-redesign-and-themes.md](features/13-redesign-and-themes.md) | Yes |

## Bugs and tech debt

| Doc | What it is |
| --- | --- |
| [bugs/README.md](bugs/README.md) | Known defects (`BUG-NN`), one file each, with severity, decision and status. Template: [_TEMPLATE.md](bugs/_TEMPLATE.md) |
| [tech-debt.md](tech-debt.md) | Weak patterns and missing infrastructure (`TD-NN`) |

## Decisions

Architecture Decision Records. Write a new one when a choice is expensive to reverse. New ADRs start as **Proposed**; they become **Accepted** only after the owner confirms. Next number: **0016**.

| # | Decision | Status |
| --- | --- | --- |
| [0001](decisions/0001-go-backend.md) | Go backend (chi, pgx, sqlc, goose) | Accepted |
| [0002](decisions/0002-nextjs-frontend.md) | Next.js + React + TypeScript web app | Accepted |
| [0003](decisions/0003-postgres-redis.md) | PostgreSQL + Redis | Accepted |
| [0004](decisions/0004-modular-monolith.md) | Modular monolith, one module per feature | Accepted |
| [0005](decisions/0005-monorepo-layout.md) | Monorepo: `frontend/`, `backend/`, `docs/` | Accepted |
| [0006](decisions/0006-snowflake-ids.md) | 64-bit Snowflake IDs (`BIGINT` in DB, strings on the wire) | Accepted |
| [0007](decisions/0007-tailwind-css.md) | Tailwind CSS for the Next.js app | Accepted |
| [0008](decisions/0008-dark-theme.md) | Dark theme as the default look | Superseded by 0015 |
| [0009](decisions/0009-object-storage.md) | Object storage behind `ObjectStore` (fs / S3-compatible) | Accepted |
| [0010](decisions/0010-symmetric-friendships-and-blocks.md) | Dual-row friendships and one-way blocks (mutual hide) | Accepted |
| [0011](decisions/0011-post-photo-access.md) | Post photos use unguessable public URLs | Accepted |
| [0012](decisions/0012-feed-reads-from-postgres.md) | The feed reads from Postgres until traffic needs Redis timelines | Accepted |
| [0013](decisions/0013-realtime-sse-redis-pubsub.md) | Live updates use SSE and Redis pub/sub | Accepted |
| [0014](decisions/0014-transactional-outbox.md) | Events that must not be lost go through a Postgres outbox | Accepted |
| [0015](decisions/0015-dark-and-light-themes.md) | Dark and light themes, chosen per device | Accepted |

## Agent rules

| File | Role |
| --- | --- |
| [AGENTS.md](../AGENTS.md) | Canonical workflow for every agent (owner confirmation is mandatory) |
| [.cursor/rules/00-owner-confirmation.mdc](../.cursor/rules/00-owner-confirmation.mdc) | Always-applied: plan PR first, stop until the owner decides |
| [.cursor/rules/](../.cursor/rules/) | Same policies, scoped for Cursor |
| [`.cursor/skills/implement-task/SKILL.md`](../.cursor/skills/implement-task/SKILL.md) | Project skill: local IDE agent implements a named task or plan phase (`/implement-task`); stops for owner confirmation |

## Deployment

Runbooks for developers and operators. Not product feature plans.

| Doc | What it is |
| --- | --- |
| [deployment/deployment-local.md](deployment/deployment-local.md) | Local development: Compose, migrations, API, web, Mailpit, ports, env, troubleshooting (`make help`) |
| `deployment/deployment-prod.md` | Production deploy — **not written yet** |

## Agent tooling

Not part of the 01–09 product roadmap. These docs do not add user-facing surface.

| Doc | What it is |
| --- | --- |
| [features/10-implement-task-skill.md](features/10-implement-task-skill.md) | Plan for the repo-local Cursor IDE `/implement-task` skill |
| [features/11-local-dev-tooling.md](features/11-local-dev-tooling.md) | Plan for the local Makefile, remapped Compose host ports, `docs/deployment/`, and test data (`make seed`) |
| [features/12-frontend-pnpm.md](features/12-frontend-pnpm.md) | Switch the Next.js app from npm to pnpm (Corepack) |

In Cursor Agent chat, invoke **`/implement-task`** and name the task or phase. Example (usage only — do not run it just because you read this file):

```text
/implement-task Implement Accounts phase 4 according to docs/features/02-accounts.md
```

## Conventions used in these docs

- **Status** on a feature: `Not started` → `In progress (phase N)` → `Done`. A phase is `Not started` or `Done` (no PR links in plans).
- **Decisions** in a plan: `Proposed` until the owner confirms, then `Decided`. ADRs: `Proposed` until the owner accepts.
- **IDs** in JSON examples are decimal strings (`"1234567890123456789"`).
- **HTTP** paths are `/v1/...`. Auth is a session cookie unless noted.
- **Privacy** of a post: `public` | `friends` | `onlyMe`.
- Time is UTC, stored as `timestamptz`.
