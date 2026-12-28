# Local development

How to run Friendfold on a laptop. Production deploy is later (`docs/deployment/deployment-prod.md` is not written yet).

Compose runs **Postgres, Redis, Mailpit, and RustFS**. The Go API and Next.js app run **on the host**. Never point this workflow at a production database. `make api` stores media in **RustFS** (`MEDIA_DRIVER=s3`), the same driver production uses. `make api MEDIA_DRIVER=fs` uses a **local directory** instead.

From the repo root, `make help` lists targets. This page uses those targets.

## Prerequisites

| Tool | Version used here | Notes |
| --- | --- | --- |
| Git | any recent | |
| Docker Engine + Compose v2 | `docker compose` (plugin) | Postgres 16, Redis 7, Mailpit, RustFS images |
| Go | **1.27.x** (`backend/go.mod` and CI) | Go 1.21 or newer downloads the version `go.mod` names (`GOTOOLCHAIN=auto`) |
| Node.js **22** + pnpm **12.18.0** | CI Node 22; Corepack pin in `frontend/package.json` | `frontend/pnpm-lock.yaml`. `corepack enable` then `corepack prepare pnpm@12.18.0 --activate`. Do not use npm/yarn in `frontend/`. |
| GNU make | macOS 3.81 or Linux 4.x | `make help` is the default target |

Optional: copy `.env.example` to `.env` only when you need to override defaults. `make api`, `make dev`, and `make migrate` read it (see [Switching databases](#switching-databases)). The Compose Postgres password is **local-only**.

## Quick start

```bash
make up
make migrate
make dev
```

`make dev` starts Compose (if needed), applies migrations, then runs the API and Next.js together. Use two terminals instead if you want separate logs:

```bash
make up
make migrate
make api        # terminal 1 — http://localhost:8080
make frontend   # terminal 2 — http://localhost:3010
```

| Check | Expected |
| --- | --- |
| http://localhost:8080/v1/health | `{"status":"ok"}` |
| http://localhost:8080/v1/ready | `{"status":"ok"}` when Compose is up |
| http://localhost:3010 | Friendfold / Into the fold of friends. |
| http://localhost:3010/health | `OK` when the API ready check succeeds |
| http://localhost:8025 | Mailpit UI |
| http://localhost:9201 | RustFS console (local user `friendfold`) |

Stop Compose with `make down` (volumes stay). Ctrl-C stops `make api` / `make frontend` / `make dev`.

## Ports

| Service | Host | Container | Why |
| --- | --- | --- | --- |
| Postgres | **5435** | 5432 | Host 5432 is often a local Postgres |
| Redis | **6377** | 6379 | Host 6379 is often a local Redis |
| Mailpit SMTP | 1025 | 1025 | API default `SMTP_HOST` / `SMTP_PORT` |
| Mailpit UI | 8025 | 8025 | Browser: http://localhost:8025 |
| RustFS S3 API | **9200** | 9000 | `MEDIA_S3_ENDPOINT` when `MEDIA_DRIVER=s3` |
| RustFS console | **9201** | 9001 | Browser: http://localhost:9201 |
| Go API | 8080 | — (host process) | `API_ADDR` default `:8080` |
| Next.js | 3010 | — (host process) | `PORT` default `3010` |

Container-internal ports are unchanged. Host processes must use **5435**, **6377** and **9200**, not 5432/6379/9000.

If an old `.env` still has `127.0.0.1:5432`, `:6379` or `:9000`, the API will miss Compose. Delete those lines or update them to 5435/6377/9200. Likewise, an old `WEB_ORIGIN` with port 3000 must become 3010.

## Docker Compose

`docker-compose.yml` at the repo root. Project name: `friendfold`.

| Service | Image | Role |
| --- | --- | --- |
| `postgres` | `postgres:16` | System of record. User `friendfold`, password `friendfold`, db `friendfold`. Volume `postgres_data`. Healthcheck `pg_isready`. |
| `redis` | `redis:7` | Sessions, cache, rate limits (ready check is `PING`). Healthcheck `redis-cli ping`. |
| `mailpit` | `axllent/mailpit` | Dev SMTP catcher. No auth. Not for production. |
| `rustfs` | `rustfs/rustfs:1.0.3` | S3-compatible object storage. Access/secret `friendfold`/`friendfold` (local-only). Volume `rustfs_data`. Runs as uid `10001`. `make api` stores media here. The API creates the bucket on `MEDIA_DRIVER=s3` start. |

```bash
make up      # docker compose up -d
make logs    # docker compose logs -f
make down    # docker compose down  (keeps postgres_data)
```

## Migrations (goose)

Pin: **goose v3.24.3** (`go run github.com/pressly/goose/v3/cmd/goose@v3.24.3`). Files in `backend/db/migrations/`. Version table: `goose_db_version`.

```bash
make migrate        # goose up against 127.0.0.1:5435
make migrate-down   # goose down (local/dev only)
```

Default DSN (override with `DATABASE_URL`):

```text
postgres://friendfold:friendfold@127.0.0.1:5435/friendfold?sslmode=disable
```

Never edit a migration that already landed on `main`; add a new file.

## Backend (Go API)

Module `github.com/anhtuta/friendfold/backend`. Process: `backend/cmd/api`. Health: `GET /v1/health` (no DB). Ready: `GET /v1/ready` (write Postgres + Redis ping).

```bash
make api            # APP_ENV=development MEDIA_DRIVER=s3 CGO_ENABLED=0 go run ./cmd/api  (alias: make backend)
make test-backend   # CGO_ENABLED=0 go test ./...
make test-db        # same, plus store tests on Compose Postgres (needs make up)
make lint-backend   # golangci-lint v2.16.0
make sqlc           # sqlc v1.29.0 generate
make sqlc-diff      # sqlc diff (same check as CI)
```

Store tests need a real Postgres server, named by `TEST_DATABASE_URL`. Each test creates its own database, applies every migration, and drops it afterwards, so your development data is untouched. Without the variable these tests **skip** locally and **fail** in CI.

`DATABASE_URL`, `DATABASE_READ_URL`, and `REDIS_URL` default to the Compose host ports so `make api` works without a filled `.env`. If you start the API without make, set `APP_ENV=development` yourself. `DATABASE_READ_URL` falls back to `DATABASE_URL`.

### Test data

```bash
make seed   # needs make up; takes about 3 minutes and 2 GB of disk
```

This drops and recreates the `friendfold_test` database, loads generated data, and checks it. It never touches `friendfold`. Run it again to reset the data, for example after tests changed it. To use the database, see [Switching databases](#switching-databases).

- 10,000 users, 100,000 posts, and about 4.4 million likes and 4.7 million comments, dated from 2010 to the moment you ran it.
- Log in as `user1@example.com` to `user10000@example.com`. Every password is `password123`.
- `user1` to `user100` have the most friends, posts, and notifications.
- The newest 3,000 posts have hundreds of likes and comments each. They are at the top of the feed.
- There are no photos.

The rules behind the data are in [feature 11](../features/11-local-dev-tooling.md#data-model).

### Switching databases

`make api`, `make dev`, `make migrate`, and `make migrate-down` read the root `.env`. To use another local database, set both lines and restart the API:

```bash
DATABASE_URL=postgres://friendfold:friendfold@127.0.0.1:5435/friendfold_test?sslmode=disable
REDIS_URL=redis://127.0.0.1:6377/1
```

The second line uses another Redis database, so sessions and cached data do not mix. Leave both empty to go back to `friendfold`.

- Empty values keep the defaults below.
- A variable set in the shell or on the command line wins: `make api DATABASE_URL=…`.
- `make migrate` changes whatever database `.env` names. Never put a production URL there.
- `make test-db` ignores `.env`. `go run ./cmd/api` without make does too.

## Frontend (Next.js)

App Router in `frontend/`. Server Components by default. `API_BASE_URL` is server-only (health and profile pages). Browser calls use `NEXT_PUBLIC_API_BASE_URL` and CORS `WEB_ORIGIN`. Package manager is **pnpm** (Corepack `packageManager` `pnpm@12.18.0`). `npm install` / `yarn` in `frontend/` are rejected.

```bash
make frontend       # pnpm install && pnpm dev
make test-frontend  # vitest
make lint-frontend  # eslint
make typecheck      # next typegen && tsc --noEmit
```

## Mailpit

Local SMTP: `127.0.0.1:1025`, no username/password, `SMTP_STARTTLS=false`. From-address default: `Friendfold <friendfold@localhost>`.

- Sign-up and password-reset mail appears in http://localhost:8025.
- Optional test-only `MAILPIT_URL=http://127.0.0.1:8025` (see `.env.example`). The Mailpit round-trip test **skips** when SMTP `:1025` is unreachable.

Production SES/SMTP is a later env; do not put those credentials in git.

## Environment defaults

Names live in `.env.example`. Empty values fall back to these (see `backend/internal/platform/config` and `frontend/lib/apiBaseUrl.ts`).

These defaults apply only when `APP_ENV=development`. Otherwise the API does not start until these are set, and the error names the missing ones:

- `DATABASE_URL`, `REDIS_URL`, `WEB_ORIGIN`
- `SNOWFLAKE_WORKER_ID`, which must be different for every running API process
- `SMTP_HOST`, `SMTP_PORT`, `SMTP_FROM`, `SMTP_STARTTLS`
- `MEDIA_DRIVER`, `MEDIA_PUBLIC_BASE_URL`, and then `MEDIA_DIR` for `fs`, or the S3 endpoint, region, bucket and keys for `s3`

| Variable | Default | Used by |
| --- | --- | --- |
| `APP_ENV` | `production` (`make api` and `make dev` set `development`) | API |
| `DATABASE_URL` | `postgres://friendfold:friendfold@127.0.0.1:5435/friendfold?sslmode=disable` | API, `make migrate` |
| `DATABASE_READ_URL` | same as `DATABASE_URL` | API read pool; no query uses it yet, so ready does not check it |
| `REDIS_URL` | `redis://127.0.0.1:6377/0` | API |
| `API_ADDR` | `:8080` | API listen |
| `WEB_ORIGIN` | `http://localhost:3010` | API CORS allowlist; email links |
| `TRUSTED_PROXIES` | empty (trust nobody) | API; see [Client IP behind a proxy](#client-ip-behind-a-proxy) |
| `API_BASE_URL` | `http://localhost:8080` | Next.js server → API |
| `NEXT_PUBLIC_API_BASE_URL` | `http://localhost:8080` | Browser → API. Fixed when the web app is built, so set it for `pnpm build`, not only `pnpm start` |
| `SNOWFLAKE_WORKER_ID` | `1` (0–1023) | API |
| `LOG_LEVEL` | `info` | API (`debug`/`info`/`warn`/`error`) |
| `PGX_MAX_CONNS` | `10` (2–100) | API |
| `COOKIE_SECURE` | unset → false on `http` `WEB_ORIGIN`, true on `https` | API session cookie |
| `SMTP_HOST` | `127.0.0.1` | API |
| `SMTP_PORT` | `1025` | API |
| `SMTP_USERNAME` / `SMTP_PASSWORD` | empty | Mailpit has no auth |
| `SMTP_FROM` | `Friendfold <friendfold@localhost>` | API |
| `SMTP_STARTTLS` | `false` | API |
| `MEDIA_DRIVER` | `fs` (`make api` and `make dev` set `s3`) | `fs` or `s3` ([ADR 0009](../decisions/0009-object-storage.md)) |
| `MEDIA_DIR` | `data/media` | `fs` driver directory (gitignored), relative to where the API runs: `backend/data/media` with `make api` |
| `MEDIA_PUBLIC_BASE_URL` | `http://localhost:8080/v1/media` | Prefix for `avatarUrl` / `coverUrl` |
| `MEDIA_S3_ENDPOINT` | `http://127.0.0.1:9200` | RustFS host port |
| `MEDIA_S3_REGION` | `us-east-1` | SDK region; unused by local RustFS |
| `MEDIA_S3_BUCKET` | `friendfold-media` | Created on first `s3` driver start if missing |
| `MEDIA_S3_ACCESS_KEY` / `MEDIA_S3_SECRET_KEY` | `friendfold` | Local RustFS access/secret. Not for production. |
| `MEDIA_S3_USE_SSL` | `false` | |
| `MEDIA_S3_PATH_STYLE` | `true` | Required for local RustFS |
| `PORT` | `3010` | Next.js |

### Client IP behind a proxy

Per-IP rate limits use the address that connected to the API. Behind a load balancer, and for pages the Next.js server renders, that is the proxy's address, so all visitors would share one allowance.

Set `TRUSTED_PROXIES` to the IPs or CIDR ranges of every proxy that calls the API, **including the Next.js server**, for example `10.0.0.0/16`. The API then reads `X-Forwarded-For` from those addresses, from right to left, and uses the first one that is not a trusted proxy. From any other address the header is ignored.

- List only addresses you control. Anyone inside the range can claim any IP.
- In production, do not expose the Next.js server directly. Next.js passes on an `X-Forwarded-For` the visitor sent, so the proxy in front of it must append or overwrite that header.
- Local development works without it. Every request then counts as one visitor, as before.

## Other make targets

| Target | What it runs |
| --- | --- |
| `make help` | This list (default) |
| `make test` | Backend + frontend tests |
| `make lint` | golangci-lint, ESLint, OpenAPI (Redocly CLI 1.34.5) |
| `make openapi` | `npx --yes @redocly/cli@1.34.5 lint --config redocly.yaml` |
| `make openapi-types` | Regenerates `frontend/lib/api/schema.d.ts`; run it after every change to the spec |
| `make audit` | `govulncheck` and `pnpm audit --audit-level high` |
| `make typecheck` | Frontend `pnpm typecheck` |

CI (GitHub Actions) runs the same backend test/lint/sqlc-diff, frontend typecheck/test/lint/build, and OpenAPI lint. It also fails on known vulnerabilities (`make audit`) and when the generated API types do not match the spec. The backend test job also starts its own Postgres 16, applies the migrations up, down and up again with goose, and runs the store tests. CI does **not** start Compose or bind host 5435/6377.

## Troubleshooting

**`connection refused` on 5432 or Redis on 6379.** Host Compose ports are **5435** and **6377**. Update `.env` / `DATABASE_URL` / `REDIS_URL`. Config defaults already use the new ports if those vars are unset.

**`bind: address already in use` on 5435 or 6377.** Another process (or an old Compose project) owns the port. `docker compose ps`, `make down`, or stop the other process.

**`GET /v1/ready` → 503 / `/health` page says API is not ready.** Compose is down, Postgres/Redis not healthy yet, or the API cannot reach 5435/6377. `make up` and `make logs`. Health (`/v1/health`) staying 200 while ready is 503 is expected: health does not touch Postgres.

**goose `connection refused` / auth failed.** `make up` first. DSN user/password/db must match Compose (`friendfold` / `friendfold` / `friendfold`) on host port **5435**.

**Mailpit UI is empty.** API `SMTP_HOST`/`SMTP_PORT` must be `127.0.0.1:1025`. Sign-up still succeeds if SMTP fails (mail is best-effort).

**CORS / browser fetch fails.** `WEB_ORIGIN` must be exactly the Next.js origin (`http://localhost:3010` by default).

**`sqlc-diff` fails.** Regenerated code is stale. `make sqlc` and commit `backend/internal/**/sqlc`.

**Frontend `/health` → API unreachable.** API not running, or `API_BASE_URL` not `http://localhost:8080`.

**`npm install` in `frontend/` fails / “must be installed with pnpm”.** Use Corepack pnpm 12.18.0 (`pnpm install`). Do not commit `package-lock.json`.

**RustFS console login fails / the API stops with `blob: make bucket` / uploads fail.** Host port **9200**. Access/secret are the local-only Compose values `friendfold` / `friendfold`. `make api` needs RustFS running (`make up`); `make api MEDIA_DRIVER=fs` does not. The container user is `10001`; a named volume needs no extra `chown`. Health is `GET http://127.0.0.1:9200/health`.

**Older photos do not load after switching `MEDIA_DRIVER`.** Files are not copied between drivers. To copy `backend/data/media` into RustFS, start the API once with `make api` so the bucket exists, then run (needs the AWS CLI):

```bash
AWS_ACCESS_KEY_ID=friendfold AWS_SECRET_ACCESS_KEY=friendfold AWS_DEFAULT_REGION=us-east-1 \
  aws --endpoint-url http://127.0.0.1:9200 s3 sync backend/data/media s3://friendfold-media \
  --exclude '*' --include '*.jpg' --content-type image/jpeg
```

**`make lint-backend` downloads a lot on first run.** It uses `go run` golangci-lint **v2.16.0** (same pin as CI). Later runs are cached in the module cache.
