// Package dbtest gives store tests a real, migrated Postgres database.
package dbtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// EnvURL names the server to test against. Its database is only used to
// connect; tests never touch its tables.
const EnvURL = "TEST_DATABASE_URL"

const setupTimeout = 30 * time.Second

// New creates a database private to t with every migration applied, and drops it
// when t ends. Without TEST_DATABASE_URL the test is skipped locally, but fails
// in CI so the suite cannot silently stop running.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := strings.TrimSpace(os.Getenv(EnvURL))
	if url == "" {
		if os.Getenv("CI") != "" {
			t.Fatalf("%s must be set in CI", EnvURL)
		}
		t.Skipf("%s not set; run `make test-db`", EnvURL)
	}
	ctx, cancel := context.WithTimeout(context.Background(), setupTimeout)
	defer cancel()

	name := "friendfold_test_" + randomSuffix(t)
	adminExec(ctx, t, url, "CREATE DATABASE "+name)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), setupTimeout)
		defer cancel()
		adminExec(ctx, t, url, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
	})

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatalf("parse %s: %v", EnvURL, err)
	}
	cfg.ConnConfig.Database = name
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(pool.Close)
	migrate(ctx, t, pool)
	return pool
}

// InsertUser adds a minimal live user, for tables that reference users.
func InsertUser(t *testing.T, pool *pgxpool.Pool, id int64, email string) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO users (id, email, display_name, date_of_birth, terms_accepted_at, created_at, updated_at)
		VALUES ($1, $2, 'Test User', '2000-01-01', now(), now(), now())`, id, email)
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
}

func adminExec(ctx context.Context, t *testing.T, url, sql string) {
	t.Helper()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect %s: %v", EnvURL, err)
	}
	defer func() { _ = conn.Close(ctx) }()
	if _, err := conn.Exec(ctx, sql); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

// migrate runs the Up section of each goose file in order. CI runs the same
// files through goose itself, up and down.
func migrate(ctx context.Context, t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller")
	}
	files, err := filepath.Glob(filepath.Join(filepath.Dir(thisFile), "../../../db/migrations/*.sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no migrations found: %v", err)
	}
	for _, file := range files { // Glob returns sorted names.
		body, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read migration: %v", err)
		}
		head, up, found := strings.Cut(string(body), "-- +goose Up")
		if !found {
			t.Fatalf("%s: no goose Up section", filepath.Base(file))
		}
		up, _, _ = strings.Cut(up, "-- +goose Down")
		// The simple protocol accepts a script of several statements, but runs
		// it as one transaction. A NO TRANSACTION file goes one statement at a
		// time; such files must not have a semicolon inside a statement.
		scripts := []string{up}
		if strings.Contains(head, "-- +goose NO TRANSACTION") {
			scripts = strings.SplitAfter(strings.TrimSpace(up), ";")
		}
		for _, script := range scripts {
			if _, err := pool.Exec(ctx, script, pgx.QueryExecModeSimpleProtocol); err != nil {
				t.Fatalf("apply %s: %v", filepath.Base(file), err)
			}
		}
	}
}

func randomSuffix(t *testing.T) string {
	t.Helper()
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatalf("random name: %v", err)
	}
	return hex.EncodeToString(b[:])
}
