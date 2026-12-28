#!/usr/bin/env bash
# Recreates the friendfold_test database and fills it with generated data.
# Run it with `make seed`. Plan: docs/features/11-local-dev-tooling.md.
#
# Local only. The database name is fixed, and everything goes through the
# Compose Postgres container, so no other database or server can be changed.
# It ignores DATABASE_URL, in .env or the shell, on purpose: it drops its target.
set -euo pipefail
cd "$(dirname "$0")/../../.."

DB=friendfold_test
COMPOSE=${COMPOSE:-docker compose}
URL="postgres://friendfold:friendfold@127.0.0.1:${POSTGRES_HOST_PORT:-5435}/$DB?sslmode=disable"

pg() { $COMPOSE exec -T postgres "$@"; }
sql() { pg psql -q -X -U friendfold "$DB"; }

if ! pg pg_isready -q -U friendfold; then
	echo "Postgres is not running. Start it with: make up" >&2
	exit 1
fi

echo "Recreating $DB"
pg dropdb --if-exists --force -U friendfold "$DB"
pg createdb -U friendfold "$DB"
# make migrate reads .env too, but a value given here wins.
make -s migrate DATABASE_URL="$URL"

sql <backend/db/seed/seed.sql
echo "Vacuum and analyze"
sql <<<'VACUUM (ANALYZE, PARALLEL 0);'
echo "Checking the data"
sql <backend/db/seed/verify.sql

echo "Done in $((SECONDS / 60))m $((SECONDS % 60))s. Log in as user1@example.com, password password123."
echo "To use $DB, see \"Switching databases\" in docs/deployment/deployment-local.md."
