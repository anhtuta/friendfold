# Local development. `make help` is the default.
# Pins match docs/features/01-project-foundation.md and CI.
#
# Host ports (docker-compose.yml): Postgres 5435→5432, Redis 6377→6379, RustFS 9200→9000, 9201→9001.

GOOSE_VERSION     := v3.24.3
SQLC_VERSION      := v1.29.0
GOLANGCI_VERSION  := v2.16.0
REDOCLY_VERSION   := 1.34.5
GOVULNCHECK_VERSION := v1.11.0

POSTGRES_HOST_PORT ?= 5435
LOCAL_DATABASE_URL := postgres://friendfold:friendfold@127.0.0.1:$(POSTGRES_HOST_PORT)/friendfold?sslmode=disable

# Loads the root .env into a recipe. Variables that are already set win.
LOAD_ENV := . backend/scripts/load-env.sh

COMPOSE   ?= docker compose
GOTOOLCHAIN ?= auto

GOOSE := go run github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION)
SQLC  := go run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION)

.DEFAULT_GOAL := help

.PHONY: help up down logs migrate migrate-down seed \
  api backend frontend dev \
  test test-backend test-db test-frontend \
  lint lint-backend lint-frontend openapi openapi-types \
  audit \
  sqlc sqlc-diff typecheck

help: ## List targets
	@printf '%s\n' \
		'Friendfold local development. GNU make, macOS or Linux.' \
		'' \
		'Usage: make <target>' \
		'' \
		'Compose' \
		'  up              Start Postgres, Redis, Mailpit, RustFS (docker compose up -d)' \
		'  down            Stop Compose (keeps volumes)' \
		'  logs            Follow Compose logs' \
		'' \
		'Migrations' \
		'  migrate         goose $(GOOSE_VERSION) up (DATABASE_URL, default host port $(POSTGRES_HOST_PORT))' \
		'  migrate-down    goose down (local/dev only)' \
		'  seed            recreate friendfold_test with generated data (needs make up)' \
		'' \
		'Apps' \
		'  api, backend    go run ./cmd/api (host :8080), media in RustFS' \
		'                  (MEDIA_DRIVER=fs for a local folder)' \
		'                  api and migrate read .env' \
		'  frontend        pnpm install && pnpm dev (host :3010)' \
		'  dev             up + migrate, then api and frontend together' \
		'' \
		'Checks' \
		'  test            Backend + frontend tests' \
		'  test-backend    CGO_ENABLED=0 go test ./...' \
		'  test-db         test-backend plus store tests on Compose Postgres (needs make up)' \
		'  test-frontend   frontend pnpm test' \
		'  lint            golangci-lint, ESLint, OpenAPI' \
		'  lint-backend    golangci-lint $(GOLANGCI_VERSION)' \
		'  lint-frontend   frontend pnpm lint' \
		'  openapi         Redocly CLI $(REDOCLY_VERSION)' \
		'  openapi-types   regenerate the frontend API types from the spec' \
		'  audit           govulncheck and pnpm audit (CI check)' \
		'  sqlc            sqlc $(SQLC_VERSION) generate' \
		'  sqlc-diff       sqlc diff (CI check)' \
		'  typecheck       frontend pnpm typecheck'

up: ## Start Compose services
	$(COMPOSE) up -d

down: ## Stop Compose services
	$(COMPOSE) down

logs: ## Follow Compose logs
	$(COMPOSE) logs -f

# DATABASE_URL, from .env or the caller, picks the database. The default is Compose Postgres.
migrate: ## Apply goose migrations
	@$(LOAD_ENV) && cd backend && GOTOOLCHAIN=$(GOTOOLCHAIN) $(GOOSE) -dir db/migrations postgres "$${DATABASE_URL:-$(LOCAL_DATABASE_URL)}" up

migrate-down: ## Roll back the last goose migration
	@$(LOAD_ENV) && cd backend && GOTOOLCHAIN=$(GOTOOLCHAIN) $(GOOSE) -dir db/migrations postgres "$${DATABASE_URL:-$(LOCAL_DATABASE_URL)}" down

seed: ## Recreate friendfold_test with generated data
	backend/db/seed/seed.sh

# Media goes to Compose RustFS. MEDIA_DRIVER=fs uses backend/data/media instead.
api: ## Run the Go API on the host
	@$(LOAD_ENV) && cd backend && APP_ENV="$${APP_ENV:-development}" MEDIA_DRIVER="$${MEDIA_DRIVER:-s3}" CGO_ENABLED=0 go run ./cmd/api

backend: api ## Alias for api

frontend: ## Install JS deps and run Next.js
	cd frontend && pnpm install && pnpm dev

dev: ## Compose + migrate + API and Next.js
	$(MAKE) up
	$(MAKE) migrate
	$(MAKE) -j2 api frontend

test: test-backend test-frontend ## Run all tests

test-backend: ## Go tests
	cd backend && CGO_ENABLED=0 go test ./...

test-db: ## Go tests, including store tests on throwaway databases in Compose Postgres
	cd backend && CGO_ENABLED=0 TEST_DATABASE_URL="$(or $(DATABASE_URL),$(LOCAL_DATABASE_URL))" go test ./...

test-frontend: ## Frontend unit tests
	cd frontend && pnpm install && pnpm test

lint: lint-backend lint-frontend openapi ## Lint Go, frontend, and OpenAPI

lint-backend: ## golangci-lint (CI pin)
	cd backend && GOTOOLCHAIN=$(GOTOOLCHAIN) $(GOLANGCI_LINT) run --config .golangci.yml ./...

lint-frontend: ## ESLint
	cd frontend && pnpm install && pnpm lint

openapi: ## Lint OpenAPI spec
	npx --yes @redocly/cli@$(REDOCLY_VERSION) lint --config redocly.yaml

openapi-types: ## Regenerate frontend API types from the spec
	cd frontend && pnpm install && pnpm openapi:types

audit: ## Known vulnerabilities in dependencies (CI check)
	cd backend && GOTOOLCHAIN=$(GOTOOLCHAIN) go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...
	cd frontend && pnpm audit --audit-level high

sqlc: ## Generate sqlc code
	cd backend && GOTOOLCHAIN=$(GOTOOLCHAIN) $(SQLC) generate

sqlc-diff: ## Fail if generated sqlc code is stale
	cd backend && GOTOOLCHAIN=$(GOTOOLCHAIN) $(SQLC) diff

typecheck: ## Frontend typecheck
	cd frontend && pnpm install && pnpm typecheck
