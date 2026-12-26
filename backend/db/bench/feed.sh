#!/usr/bin/env bash
# Times GET /v1/feed for accounts with 200 and 5,000 friends.
# Results and their limits: docs/features/06-news-feed.md, "Measured speed".
#
#   make up && backend/db/bench/feed.sh
#
# Local only. Needs Docker, Go, curl and python3. It recreates and then drops
# the friendfold_perf database, uses Redis database 5, and restarts the Compose
# Postgres, which briefly disconnects anything else using it.
#
# All data is generated: 20,000 users and 2 million posts without photos. Each
# account sends 1 first request, 60 repeats of the first page, then 40 older
# pages, one at a time. Postgres restarts once, before run 1, so only the very
# first request (200 friends) meets a freshly restarted database.
set -euo pipefail
cd "$(dirname "$0")/../../.."

DB=friendfold_perf
PORT=8090
API="http://127.0.0.1:$PORT"
COMPOSE=${COMPOSE:-docker compose}
TMP=$(mktemp -d)
APID=

export DATABASE_URL="postgres://friendfold:friendfold@127.0.0.1:${POSTGRES_HOST_PORT:-5435}/$DB?sslmode=disable"
export REDIS_URL=redis://127.0.0.1:6377/5 COOKIE_SECURE=false
export API_ADDR="127.0.0.1:$PORT" MEDIA_DIR="$TMP/media" SMTP_PORT=1

pg() { $COMPOSE exec -T postgres "$@"; }
sql() { pg psql -q -v ON_ERROR_STOP=1 -U friendfold "$DB"; }
clear_limits() {
	$COMPOSE exec -T redis sh -c 'redis-cli -n 5 --scan --pattern "rate:*" | xargs -r redis-cli -n 5 del' >/dev/null
}
cleanup() {
	if [ -n "$APID" ]; then kill "$APID" 2>/dev/null || true; wait "$APID" 2>/dev/null || true; fi
	pg dropdb --if-exists --force -U friendfold "$DB" || true
	rm -rf "$TMP"
}
trap cleanup EXIT

if curl -s -o /dev/null "$API"; then
	echo "Port $PORT is already in use" >&2
	exit 1
fi

start_api() {
	"$TMP/api" >"$TMP/api.log" 2>&1 &
	APID=$!
	for _ in $(seq 50); do
		if curl -s -o /dev/null "$API"; then return; fi
		sleep 0.2
	done
	tail "$TMP/api.log" >&2
	exit 1
}

echo "Building the API and creating $DB"
(cd backend && CGO_ENABLED=0 go build -o "$TMP/api" ./cmd/api)
pg dropdb --if-exists --force -U friendfold "$DB"
pg createdb -U friendfold "$DB"
make -s migrate DATABASE_URL="$DATABASE_URL" >"$TMP/migrate.log" 2>&1 || { cat "$TMP/migrate.log" >&2; exit 1; }

echo "Loading 2 million posts"
# Replica mode skips foreign key checks, which makes the load much faster.
sql <<'SQL'
SET session_replication_role = replica;
SET synchronous_commit = off;
INSERT INTO users (id, email, display_name, date_of_birth, terms_accepted_at, created_at, updated_at)
SELECT n, 'u' || n || '@example.com', 'User ' || n, '2000-01-01', now(), now(), now()
FROM generate_series(1, 20000) AS n;
INSERT INTO profiles (user_id, username, created_at, updated_at)
SELECT n, 'user' || n, now(), now() FROM generate_series(1, 20000) AS n;
INSERT INTO posts (id, author_id, body, privacy, created_at, updated_at)
SELECT n, 1 + (random() * 19999)::int, repeat('word ', 30),
    (ARRAY['public', 'friends', 'friends', 'only_me'])[1 + (random() * 3)::int],
    now() - random() * interval '365 days', now()
FROM generate_series(1, 2000000) AS n;
-- Rebuilt after the load so that it starts compact.
REINDEX INDEX posts_feed_idx;
SQL

clear_limits
start_api
for n in 200 5000; do
	curl -sS --fail-with-body -o /dev/null -c "$TMP/jar_$n" "$API/v1/auth/register" \
		-H 'Origin: http://localhost:3000' -H 'Content-Type: application/json' \
		-d "{\"email\":\"perf-$n@example.com\",\"password\":\"example-password-123\",\"displayName\":\"Perf $n\",\"dateOfBirth\":\"2000-01-01\",\"termsAccepted\":true}"
	# Only the direction that the feed reads.
	sql <<SQL
INSERT INTO friendships
SELECT u.id, n, now() FROM users AS u, generate_series(1, $n) AS n WHERE u.email = 'perf-$n@example.com';
SQL
done
kill "$APID"; wait "$APID" 2>/dev/null || true; APID=

# Not parallel: a parallel vacuum can run out of shared memory in Docker.
sql <<<'VACUUM (ANALYZE, PARALLEL 0);'
$COMPOSE restart postgres >/dev/null 2>&1
until pg pg_isready -q -h 127.0.0.1 -U friendfold; do sleep 0.5; done
start_api

cat >"$TMP/time.py" <<'PY'
import http.client
import json
import sys
import time

tmp, port = sys.argv[1], int(sys.argv[2])


def pct(values, p):
    return sorted(values)[min(len(values) - 1, int(len(values) * p))]


for n in (200, 5000):
    with open(f"{tmp}/jar_{n}") as jar:
        sid = next(l.split("\t")[6].strip() for l in jar if "friendfold_session" in l)
    conn = http.client.HTTPConnection("127.0.0.1", port)

    def get(cursor=""):
        path = "/v1/feed" + (f"?cursor={cursor}" if cursor else "")
        start = time.perf_counter()
        conn.request("GET", path, headers={"Cookie": f"friendfold_session={sid}"})
        res = conn.getresponse()
        body = res.read()
        ms = (time.perf_counter() - start) * 1000
        if res.status != 200:
            sys.exit(f"{path}: {res.status} {body[:200]!r}")
        page = json.loads(body)
        if len(page["items"]) != 20:
            sys.exit(f"{path}: {len(page['items'])} posts, want 20")
        return ms, page["nextCursor"]

    first, cursor = get()
    repeats = [get()[0] for _ in range(60)]
    older = []
    for _ in range(40):
        ms, cursor = get(cursor)
        older.append(ms)
    print(
        f"  {n} friends: first request {first:.0f} ms;"
        f" first page p50 {pct(repeats, 0.5):.1f} / p95 {pct(repeats, 0.95):.1f} ms;"
        f" older pages p50 {pct(older, 0.5):.1f} / p95 {pct(older, 0.95):.1f} ms"
    )
PY

for run in 1 2; do
	clear_limits
	echo "Run $run"
	python3 "$TMP/time.py" "$TMP" "$PORT"
done
