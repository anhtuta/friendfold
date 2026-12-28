# Feature 11: Local dev Makefile and deployment docs

**Status:** Done  
**Owner:** —  
**Plan version:** 2

> Developer tooling, not an MVP product feature. Independent of 02–09 and of [10](10-implement-task-skill.md). Does not add user-facing surface.

## Goal

A developer can start the local stack from documented `make` targets, on host ports that do not collide with a typical local Postgres or Redis, and follow one local deployment guide.

## Scope

### In scope

- `docs/deployment/deployment-local.md` (full local runbook).
- Extract the **Local run** section from [01](01-project-foundation.md); leave a short link.
- Index `docs/deployment/` in [docs/README.md](../README.md). Production runbook is later (`deployment-prod.md` is not in this feature).
- Compose **host** ports: Postgres `5435→5432`, Redis `6377→6379`. Container ports stay `5432` / `6379`.
- Update every default and reference that used the old host ports.
- Root `Makefile` with `.PHONY` targets that wrap commands the repo already supports (Compose, goose v3.24.3, sqlc v1.29.0, Go API, Next.js, tests, lint). macOS and Linux.
- `make` reads the root `.env`, so a developer can switch databases there (phase 2).
- `make seed`: a second local database, `friendfold_test`, filled with a large generated data set (phase 3).

### Out of scope

- E2E tests themselves. `friendfold_test` is meant to serve them later; they need their own plan.

- Production deploy, Kubernetes, Terraform, Cloudflare.
- Creating `docs/deployment/deployment-prod.md`.
- Running the API or Next.js inside Compose.
- Changing Mailpit host ports (`1025` / `8025`), API `:8080`, or Next.js `3000`.
- Root `README.md` (owned separately; it has no port map today).

## User stories

- As a **developer**, I want `make help` and a single local guide, so I do not copy stale commands out of a shipped feature plan.
- As a **developer**, I want Compose Postgres/Redis on non-default host ports, so they do not fight with databases already on my machine.
- As a **developer**, I want a database with realistic volume, so I can build and try features against full feeds, long comment lists, and large friend lists.
- As a **developer**, I want to switch databases by editing `.env`, so my own development data stays separate.

## Functional requirements

| ID | Requirement |
| --- | --- |
| F-11-01 | `docs/deployment/deployment-local.md` covers prereqs, Compose services, migrations, backend, frontend, Mailpit, ports, env defaults, troubleshooting. Commands use `make` targets. |
| F-11-02 | Feature 01 **Local run** is a short link to that doc. |
| F-11-03 | `docs/README.md` lists `docs/deployment/` and notes that `deployment-prod.md` comes later. |
| F-11-04 | Compose publishes Postgres host `5435` and Redis host `6377`. Container ports remain `5432` and `6379`. |
| F-11-05 | Config defaults, `.env.example` comments, docs, tests, and goose/sqlc command examples that pointed at host `5432`/`6379` use `5435`/`6377`. CI is unchanged unless it used those host ports. |
| F-11-06 | Root `Makefile`: `help` is the default target; `up`/`down`/`logs`; `migrate` (goose v3.24.3, DSN on `5435`); `api`/`backend`; `frontend`; `dev`; `test`; `lint`; `sqlc`; `.PHONY`; works with GNU make on macOS and Linux. |
| F-11-07 | `make api` and `make migrate` use the values in the root `.env`. Empty values keep today's defaults. A variable set in the shell or on the command line wins over `.env`. A missing `.env` is not an error. |
| F-11-08 | `make seed` drops and recreates **only** `friendfold_test` in Compose Postgres, applies every migration, and loads the data set below. It never reads the database name from `.env` and never changes `friendfold`. |
| F-11-09 | Every seeded user has a verified email, a username, and the password `password123`, so a developer can log in as anyone. |
| F-11-10 | The newest posts have the most likes and comments, so they are at the top of the feed after login. |
| F-11-11 | `user1` to `user100` have the most data: friends, posts, likes, comments, notifications, and pending requests. |

## Data model

No schema change. `make seed` fills existing tables:

| Table | Rows (about) | Rules |
| --- | --- | --- |
| `users`, `profiles` | 10,000 each | `user1@example.com` to `user10000@example.com`, usernames `user1` to `user10000` |
| `friendships` | 1,000,000 (two per pair) | Random pairs; about 100 friends on average, and 500 or more for `user1` to `user100`. None above the 5,000 cap |
| `friend_requests` | 500,000 accepted, plus some pending, declined, and cancelled | One accepted request per friendship. No pending request between friends |
| `blocks` | A few hundred | Never between friends |
| `posts` | 100,000 | Mostly `public` and `friends`, a few `only_me`. The newest 3,000 are `public`, because a `friends` post cannot get more likes than its author has friends |
| `reactions`, `comments` | About 4,400,000 likes and 4,700,000 comments | Each post has 1 to 1,000 likes and 1 to 1,000 comments: the newest 3,000 posts have about 450 to 1,000 of each, falling with age, and older posts mostly have a few dozen or fewer. Some comments are replies |
| `reaction_counts`, `comment_counts`, `comments.reply_count` | One per post or comment | Always equal to the real rows |
| `notifications` | Recent activity only | Some unread |
| `auth_tokens`, `outbox_events` | 0 | The API would process seeded outbox events |
| `media_objects`, `post_media` | 0 | See Q2 |

- **Who interacts:** only people who can see a post like it or comment on it, and never across a block. An `only_me` post has just its author's own like and comments.
- **Dates:** from January 2010 to the time of the run, never in the future. Nothing happens before its cause: a user joins before making friends or posting, and a post exists before its likes and comments.
- **IDs:** Snowflake time starts in 2026 ([ADR 0006](../decisions/0006-snowflake-ids.md)), so it cannot hold earlier dates. Seeded rows use small sequential IDs in date order, which are far below any ID the API creates.
- **Size:** 1.8 GB with indexes, measured. A run took under 3 minutes on the owner's Mac. An even spread of 1 to 1,000 would be about 100 million rows and 15 to 20 GB.

## API endpoints

N/A.

## Frontend pages / components

N/A.

## Non-functional and scaling considerations

Host port remap is local-only. Production bind addresses stay in env, not in Compose. Makefile does not replace CI.

## Security and privacy

- Makefile DSN uses the **local-only** Compose password already in `docker-compose.yml`.
- `.env.example` stays names-plus-comments; no production secrets.
- `password123` is public in this repo and meets the API's password rules. The seed stores its argon2id hash. The seed connects through the Compose Postgres container only, so it cannot write these accounts to another server.
- All seeded names, emails, and text are generated. No real user data.

## Dependencies on other features

- Requires: [01](01-project-foundation.md) (Compose, goose, sqlc, API, Next.js, CI pins).
- Enables: faster local work on 02–09. Does not block them.

## Implementation phases

### Phase 1 — Guide, host ports, Makefile

**Status:** Done  

Work:

- Add `docs/deployment/deployment-local.md` and index it.
- Move feature 01 local-run commands; update F-01-07 to the new host ports.
- Remap Compose host ports; update `internal/platform/config` defaults and other references.
- Add root `Makefile`.

Acceptance:

- [x] `make help` lists targets; dry-run of non-interactive targets matches the guide.
- [x] `go test ./...` (backend) and frontend checks that match CI still pass.
- [x] Relative markdown links in the new/changed docs resolve.
- [x] CI does not start using host `5432`/`6379` (it did not before).

### Phase 2 — `make` reads `.env`

**Status:** Done  

Work:

- Load the root `.env` for `make api` and `make migrate` (Q1).
- Document switching databases in `deployment-local.md` and `.env.example`. Set `REDIS_URL` to another Redis database at the same time, so sessions and cached data do not mix:

  ```
  DATABASE_URL=postgres://friendfold:friendfold@127.0.0.1:5435/friendfold_test?sslmode=disable
  REDIS_URL=redis://127.0.0.1:6377/1
  ```

Acceptance:

- [x] With those two lines the API uses `friendfold_test`. With them empty, or without `.env`, it uses `friendfold`.
- [x] `make api DATABASE_URL=…` wins over `.env`.
- [x] `make test` and `make test-db` still pass and do not touch either database.

### Phase 3 — `make seed`

**Status:** Done  

Work:

- Add the seed under `backend/db/seed/` and the `make seed` target.
- Check the result after loading, and exit with an error if a check fails.
- Document it in `deployment-local.md`, with the measured time and size.

Acceptance:

- [x] `make seed` finishes on a clean machine after `make up`, and works again when run twice.
- [x] The row counts and rules in the data model hold, including totals equal to real rows.
- [x] Logging in as `user1@example.com` with `password123` shows a feed whose first page has posts with hundreds of likes and comments.
- [x] `friendfold` is unchanged.

## Testing plan

- Makefile: `make help`; `make -n` on `up`, `down`, `migrate`, `test`, `lint`, `sqlc`.
- Go: existing config default tests; URL fixtures that used host `5432`/`6379`.
- Frontend: existing unit tests (API origin is still `:8080`).
- Docs: relative links exist on disk.
- Phase 2: `backend/scripts/load_env_test.go` runs the `.env` loader in CI.
- Phase 3: `make seed` ends with `backend/db/seed/verify.sql`, which fails if a rule in the data model does not hold. CI does not run it.
- No UI screenshots (no user-visible UI).

## Open questions

- **`make sqlc` generate vs diff:** Default **generate** (local query workflow). `sqlc-diff` matches the CI `sqlc diff` job.
- **`make lint-backend` binary vs `go run`:** Default **`go run` golangci-lint@v2.16.0** so a clean machine matches CI without a global install.

The questions below are for phases 2 and 3.

**Decided by the owner:** the database is named `friendfold_test`; every user has the same simple password that meets the API's rules (`password123`); likes and comments are skewed (1 to 1,000 per post, about 50 on average) with the most on the newest posts; the database is switched in `.env`; friendships are random; `user1` to `user100` have the most data.

### Q1 — How does `.env` take effect?

**Status:** Decided — option A

**Context:** Nothing loads the root `.env` today. The API reads only its process environment.

| Option | Pros | Cons |
| --- | --- | --- |
| A — the Makefile loads it | No new dependency; production code is unchanged | Running `go run ./cmd/api` without make still ignores `.env` |
| B — the API loads it at startup | Works without make | Adds file loading to production code; `make migrate` needs its own solution |

**Recommendation:** Option A, because `make api` is the documented way to run the API.

### Q2 — Do seeded posts and profiles have photos?

**Status:** Decided — option A

**Context:** File keys are unique in the database, so every photo needs its own files in RustFS.

| Option | Pros | Cons |
| --- | --- | --- |
| A — no photos | Fast and small; needs only Postgres | Photo layouts need manual uploads |
| B — photos on a few hundred recent posts | A more realistic feed | More code, and the seed must also fill and clean RustFS |

**Recommendation:** Option A now. B can be added later without changing the rest.

### Q3 — SQL or Go?

**Status:** Decided — option A

| Option | Pros | Cons |
| --- | --- | --- |
| A — SQL run by a shell script | Fast for millions of rows; same approach as `backend/db/bench/feed.sh` | Rules such as "only friends" are harder to read in SQL |
| B — a Go program | Easier to test and extend | More code; slower unless it uses bulk copy |

**Recommendation:** Option A.

### Q4 — How is the data reset after E2E tests change it?

**Status:** Decided — option A

| Option | Pros | Cons |
| --- | --- | --- |
| A — run `make seed` again | Nothing extra to build | Takes a full load each time |
| B — keep an untouched copy and restore from it | Probably faster resets | Doubles the disk use, on a data set of about 2 GB |

**Recommendation:** Option A until E2E tests exist and the reset time is a real problem.
