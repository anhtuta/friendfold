# Friendfold agent rules

This file is the source of truth for every coding agent working in this repository. Cursor project rules in `.cursor/rules/` and Claude Code rules in `.claude/rules/` restate the same policies with scoping (`CLAUDE.md` imports this file). If a rule here and a `.mdc` or `.claude/rules/*.md` file ever disagree, treat this file as canonical and fix the rule file.

Friendfold is a general-audience social network ("Into the fold of friends."). It is a real product for real users, not a demo. Design for correctness and safety first, then for a path to ~100M users. Do not invent extra product surface (groups, stories, marketplace, messaging, a mobile app) unless a plan doc in `docs/` says to.

**Docs only until a feature plan says otherwise.** Do not add application code, configs, Dockerfiles, `go.mod`, `package.json`, or scaffolding unless you are implementing a numbered phase of a feature plan.

Do not modify root `README.md` unless the task explicitly says to; other work may already be changing it.

## Owner confirmation (mandatory)

Never implement without the owner's confirmation. Agents do **not** make product or design decisions on their own. If there is any open question, or anything difficult with more than one viable solution, **stop and ask the owner first**. Include a recommendation; the owner decides which option to use.

1. A new feature starts with **only** the plan PR (`docs/features/NN-*.md`, plus an ADR draft if the choice needs one). Do not open implementation PRs in the same step.
2. The plan lists every open question and design choice with options, the pros and cons of each, and a marked recommendation. Decisions start as **Proposed**, not **Decided**.
3. After opening the plan PR, **stop** and ask the owner to decide. Do not open implementation PRs until the owner has confirmed every decision. Then record the chosen options in the plan and any ADR.
4. After all of the owner's decisions, continue with other PRs to implement the plan (one concern per PR; stacked PRs state merge order). Do not merge. Do not force-push.

During implementation, any new open question or choice with multiple viable solutions also **stops work**: present the options plus a suggestion, wait for the owner's decision, record it, then continue.

## (a) Plan first

1. Every feature lives in `docs/features/NN-name.md`, written from `docs/features/_TEMPLATE.md`.
2. Do not write implementation code for a feature until that plan exists, the owner has confirmed every decision in it, and the phase you are building is specified.
3. Implement phases **in the order listed in the plan**. Do not skip ahead, combine phases, or start the next feature while the current one's required phases are open.
4. **Each pull request does exactly one concern.** Prefer several small, independently reviewable PRs over one large PR. If a phase contains more than one distinct concern (for example Docker Compose services vs. migration tooling vs. config and a ready check), split it into stacked PRs and state the merge order in each description. Tests for the behavior a PR adds ship in that PR.
5. When you finish implementing a phase, set its status to **Done** in the plan in the same PR, even while the PR is still open (and update the doc's overall **Status** if the feature is fully done). Phase status is only **Not started** or **Done**. Never put PR links or numbers in plan docs.
6. If you discover the plan is wrong, update the plan in the same PR as the code, or in a docs-only PR before coding further. Record cross-cutting choices as ADRs in `docs/decisions/`. New questions that appear mid-implementation still require owner confirmation before you pick a path.

**Bugs and tech debt.** Known defects live in `docs/bugs/NN-name.md` (template: `docs/bugs/_TEMPLATE.md`, index: `docs/bugs/README.md`) and are referred to as `BUG-NN`. Weak patterns that are not defects are rows in `docs/tech-debt.md` (`TD-NN`). Fix one per PR, with a regression test for a bug, and update its status in the same PR. Bug status is `Open`, `Fixed`, or `Won't fix` (owner only); tech debt status is `Open` or `Done`. Do not start a fix while its decision is **Proposed** or it still needs an owner decision. If you find an unrelated bug while working, document it instead of fixing it in the same PR. Never put PR links in these docs. The repo is public: no working attack steps, secrets, or user data.

New work starts by reading:

- [docs/00-project-overview.md](docs/00-project-overview.md)
- The relevant feature plan under [docs/features/](docs/features/)
- Accepted ADRs in [docs/decisions/](docs/decisions/)

**Cursor IDE (local Agent):** to implement a named task or the next plan phase without restating these rules, invoke **`/implement-task`** in Agent chat. The skill **stops for owner confirmation** on a new-feature plan and on any open question. Project skill: [`.cursor/skills/implement-task/SKILL.md`](.cursor/skills/implement-task/SKILL.md). Example (usage only — do not run it just because you read this file): `/implement-task Implement Accounts phase 4 according to docs/features/02-accounts.md`. Plan: [docs/features/10-implement-task-skill.md](docs/features/10-implement-task-skill.md).

**Claude Code:** the same skill lives at [`.claude/skills/implement-task/SKILL.md`](.claude/skills/implement-task/SKILL.md); invoke it with **`/implement-task`**. It carries the same owner-confirmation stops. Keep it and the Cursor copy in sync when either changes.

## (b) Repo structure

Monorepo. Do not create `frontend/` or `backend/` until feature 01 (project foundation) is being implemented.

```
frontend/                     # Next.js + React + TypeScript (web only)
backend/
  cmd/api/                    # HTTP process entrypoint
  internal/<feature>/         # one module per product feature
  internal/platform/          # shared kernel: config, DB, Redis, HTTP, IDs, log
  api/openapi.yaml            # API contract (source of truth)
  db/migrations/              # goose SQL migrations
  db/queries/                 # sqlc query files
docs/                         # plans, ADRs, overview — already present
```

Backend feature modules (create when that feature is implemented):

| Module | Feature plan |
| --- | --- |
| `internal/platform` | 01 foundation |
| `internal/auth` | 02 accounts |
| `internal/profile` | 03 profiles |
| `internal/friend` | 04 friends |
| `internal/post` | 05 posts |
| `internal/feed` | 06 news feed |
| `internal/reaction` | 07 likes |
| `internal/comment` | 07 comments |
| `internal/notification` | 08 notifications |
| `internal/safety` | 09 safety |

A module owns its HTTP handlers, service layer, sqlc queries, and tests. It may import `internal/platform` and call other modules through small Go interfaces, not by reaching into another module's database tables. When a module is later split into its own service, those interfaces become gRPC.

Do not add a mobile app. Do not introduce new top-level packages (`services/`, `apps/`, `packages/`) without an ADR.

## (c) Architecture Decision Records

Record lasting technical choices in `docs/decisions/NNNN-title.md`.

Write an ADR when a lasting choice is needed (language, datastore, ID scheme, module boundary, feed strategy, auth mechanism, or anything expensive to reverse). Do not write ADRs for local refactors. New ADRs start as **Proposed**. Do not mark an ADR **Accepted** until the owner has confirmed the decision. Agents may recommend an option; they do not accept ADRs on their own.

Accepted ADRs already in the repo:

- [0001](docs/decisions/0001-go-backend.md) — Go backend
- [0002](docs/decisions/0002-nextjs-frontend.md) — Next.js frontend
- [0003](docs/decisions/0003-postgres-redis.md) — Postgres + Redis
- [0004](docs/decisions/0004-modular-monolith.md) — modular monolith
- [0005](docs/decisions/0005-monorepo-layout.md) — monorepo layout
- [0006](docs/decisions/0006-snowflake-ids.md) — 64-bit Snowflake IDs
- [0007](docs/decisions/0007-tailwind-css.md) — Tailwind CSS
- [0008](docs/decisions/0008-dark-theme.md) — dark theme as the default look (superseded by 0015)
- [0009](docs/decisions/0009-object-storage.md) — object storage behind an interface (fs / S3-compatible)
- [0010](docs/decisions/0010-symmetric-friendships-and-blocks.md) — dual-row friendships and one-way blocks
- [0011](docs/decisions/0011-post-photo-access.md) — post photos use unguessable public URLs
- [0012](docs/decisions/0012-feed-reads-from-postgres.md) — feed reads from Postgres until traffic needs Redis timelines
- [0013](docs/decisions/0013-realtime-sse-redis-pubsub.md) — SSE and Redis pub/sub for live updates
- [0014](docs/decisions/0014-transactional-outbox.md) — Postgres outbox for events that must not be lost
- [0015](docs/decisions/0015-dark-and-light-themes.md) — dark and light themes, chosen per device

Next number is `0016`. Status is `Proposed`, `Accepted`, `Superseded by NNNN`, or `Deprecated`.

## (d) API contract first

`backend/api/openapi.yaml` is the single source of truth for HTTP APIs.

1. Update the OpenAPI spec (paths, schemas, error responses, auth) **before** implementing an endpoint.
2. Generate server stubs / client types from the spec. Do not hand-maintain a parallel type layer that can drift.
3. JSON field names are `camelCase`. 64-bit IDs are **strings** in JSON (JavaScript cannot safely hold Snowflake IDs as numbers).
4. Version all HTTP APIs under `/v1`. Breaking changes get `/v2`; do not silently break `/v1`.
5. Document error bodies uniformly: `{ "error": { "code": "...", "message": "...", "details": {} } }`.

## (e) Schema changes are migrations

- Every table, column, index, constraint, or enum change is a goose migration in `backend/db/migrations/`.
- Never edit a migration that has been merged to `main`. Add a new one.
- Migrations are forwards-compatible: expand (add nullable column / new table) → deploy code → backfill → constrain. Do not drop or rename in the same PR that deploys readers of the old shape.
- sqlc queries go in `backend/db/queries/`. Handlers do not embed SQL.
- Indexes listed in the feature plan's data model must exist before that feature is marked shipped.

## (f) Quality

- Tests ship in the same PR as the change: Go table-driven unit tests around the service layer, HTTP handler tests with a test database or tightly scoped fakes, and frontend tests for user-visible behavior.
- **UI screenshots in the PR description.** Every pull request that changes user-visible UI (pages, layout, styling, or components) must embed screenshots of the affected pages and states in the PR description so they render on GitHub (Markdown images or HTML `<img>` tags). When changing existing UI, include **before and after**. Cover the important states you touched (happy path plus error/empty when those are visible). Docs-only, API-only, and non-visual changes are exempt.
- **Design canvas.** Every pull request that changes user-visible UI must also update the [design canvas](https://claude.ai/artifact/4ivCSWcNpFKkeghsPUi2nK) (private to the owner) while the PR is open, and list the updated artboards in the PR description. If the canvas already shows the change, leave it as it is and say so in the PR. Claude Code uses the [`update-design`](.claude/skills/update-design/SKILL.md) skill. An agent that cannot reach the canvas writes **Design not updated** in the PR description with the screens affected; this does not block the PR, and the canvas is updated later. The same exemptions apply.
- Lint and typecheck must be green locally; CI on GitHub Actions is the gate.
- PRs are small and focused — **one concern**, independently reviewable. A phase may be multiple PRs; do not combine unrelated concerns. If a PR is hard to review, split it.
- Do not merge with skipped tests, `as any`, or `//nolint` without a one-line justification.

## (g) Security

- No secrets in git. Configuration comes from environment variables. `.env.example` lists names only.
- Validate and bound every input (length, encoding, content type, UUID/Snowflake shape, pagination limits).
- Authorization on **every** endpoint: unauthenticated vs authenticated vs resource owner vs friend vs admin. Check block lists before returning another user's content.
- Passwords are hashed with **argon2id** (never bcrypt, never SHA). Compare in constant time.
- Sessions live in Redis; session cookies are `HttpOnly`, `Secure`, `SameSite=Lax`.
- Default-deny on privacy: if a post is `friends` or `only_me`, strangers get 404, not 403 (do not leak existence).
- Uploads: allowlisted MIME types, size caps, scan/transcode server-side, store outside the web root.

## (h) Commits and style

**Commit messages:** `type(scope) id: summary`, for example `feat(web) f-13: add the account menu` or `fix(platform) td-02: load friends in one query`. This is Conventional Commits with an ID added.

The ID says what the commit is for: `f-NN` for a feature plan, `bug-NN` for a bug, or `td-NN` for tech debt, in lowercase and with the number from its doc. Leave it out only when none applies, such as a change to these rules: `docs: summary`. PR titles use the same format.

Types: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`. Scopes match modules (`auth`, `profile`, `friend`, `post`, `feed`, `reaction`, `comment`, `notification`, `safety`, `platform`) or `docs`, `web`.

**Git LFS:** Binary files (images, video, fonts, and other non-text assets) must be stored with Git LFS. Track them in `.gitattributes`; do not commit raw binaries as regular git blobs.

**Go:** `gofmt` (and `goimports`). `context.Context` is the first argument. Wrap errors with `%w`. No package-level `init()` that connects to the network. Handlers decode/encode only; business rules live in the module's service. Log with structured fields (`request_id`, `user_id`, `error`), never with `fmt.Println`.

**TypeScript:** `strict` true, no `any`, no unused locals. App Router; Server Components by default; `"use client"` only when needed. Named exports. One component per file, filename matches the export.

## (i) Keep docs current

If you change behavior, endpoints, schema, or a decision, update the matching feature plan, OpenAPI spec, and ADR in the same PR. Do not leave "TODO: update docs" as follow-up. Stale docs are a defect.

## Local development (once foundation exists)

See [docs/deployment/deployment-local.md](docs/deployment/deployment-local.md). `make help` lists targets.

Docker Compose runs Postgres (host **5435**), Redis (host **6377**), Mailpit, and RustFS (S3 API **9200**, console **9201**). The Go API and Next.js app run on the host (or in Compose once that is wired). The web app uses **pnpm** (`frontend/package.json` `packageManager`; do not run npm/yarn in `frontend/`). Never point a development workflow at a production database.

**Testing a change in the running app.** Use the owner's local stack: web on http://localhost:3010, API on http://localhost:8080.

1. Check both ports first. If the stack is not running, start it yourself and stop it when you finish. To take "before" screenshots of the base branch while your change is running, start a temporary copy from a separate git worktree on other ports, and stop it when you finish. Never switch branches in the owner's checkout for this.
2. The API does not reload when code changes. To test a backend change, stop only the process listening on 8080, run `make api` from the checkout that has your change, leave it running, and tell the owner. Keep its settings, including the database it uses. The web app reloads by itself, so do not restart it.
3. Log in with the accounts from `make seed`: `user1@example.com` to `user10000@example.com`, password `password123`. They exist only in `friendfold_test`; see [Test data](docs/deployment/deployment-local.md#test-data). If they do not work, the stack is on another database: ask the owner before switching it or running `make seed`, which deletes and rebuilds `friendfold_test`.
4. Undo test changes where you can, such as removing a like you added.
