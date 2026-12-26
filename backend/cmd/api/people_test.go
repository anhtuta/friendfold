package main

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/anhtuta/friendfold/backend/internal/auth"
	authsqlc "github.com/anhtuta/friendfold/backend/internal/auth/sqlc"
	"github.com/anhtuta/friendfold/backend/internal/platform/dbtest"
	"github.com/anhtuta/friendfold/backend/internal/post"
	"github.com/anhtuta/friendfold/backend/internal/profile"
)

// countingDB counts the queries that return rows.
type countingDB struct {
	authsqlc.DBTX
	queries atomic.Int32
}

func (c *countingDB) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	c.queries.Add(1)
	return c.DBTX.Query(ctx, sql, args...)
}

func (c *countingDB) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	c.queries.Add(1)
	return c.DBTX.QueryRow(ctx, sql, args...)
}

// countingTxDB is countingDB for stores that also start transactions.
type countingTxDB struct {
	*countingDB
	post.TxDB
}

func (c countingTxDB) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return c.countingDB.Query(ctx, sql, args...)
}

func (c countingTxDB) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return c.countingDB.QueryRow(ctx, sql, args...)
}

func (c countingTxDB) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	return c.countingDB.Exec(ctx, sql, args...)
}

func TestFriendPeopleByIDs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := dbtest.New(t)
	now := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	setup := profile.NewStore(pool)
	for id, email := range map[int64]string{
		1: "minh@example.com", 2: "lan@example.com", 3: "deleted@example.com", 4: "noprofile@example.com",
	} {
		dbtest.InsertUser(t, pool, id, email)
		if id == 4 {
			continue
		}
		if _, err := setup.Upsert(ctx, id, now); err != nil {
			t.Fatalf("Upsert(%d): %v", id, err)
		}
	}
	if _, err := setup.UpdateUsername(ctx, 1, "minh", now); err != nil {
		t.Fatalf("UpdateUsername: %v", err)
	}
	const key = "profile/1/avatar/10.jpg"
	if _, err := setup.SetAvatar(ctx, 1, key, now); err != nil {
		t.Fatalf("SetAvatar: %v", err)
	}
	if err := auth.NewStore(pool).UpdateDisplayName(ctx, 1, "Minh", now); err != nil {
		t.Fatalf("UpdateDisplayName: %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE users SET deleted_at = now() WHERE id = 3"); err != nil {
		t.Fatalf("delete user: %v", err)
	}

	db := &countingDB{DBTX: pool}
	people := friendPeople{
		profiles: profile.NewStore(db), users: auth.NewStore(db), publicBase: "http://media.test",
	}
	got, err := people.ByIDs(ctx, []int64{1, 2, 3, 4, 99})
	if err != nil {
		t.Fatalf("ByIDs: %v", err)
	}
	if n := db.queries.Load(); n != 2 {
		t.Errorf("queries = %d, want 2", n)
	}
	if len(got) != 2 {
		t.Fatalf("people = %+v, want only 1 and 2", got)
	}
	if p := got[1]; p.ID != 1 || p.Username != "minh" || p.DisplayName != "Minh" || p.AvatarURL != "http://media.test/"+key {
		t.Errorf("person 1 = %+v", p)
	}
	if p := got[2]; p.ID != 2 || p.Username != "" || p.DisplayName != "Test User" || p.AvatarURL != "" {
		t.Errorf("person 2 = %+v", p)
	}

	db.queries.Store(0)
	if got, err := people.ByIDs(ctx, nil); err != nil || len(got) != 0 || db.queries.Load() != 0 {
		t.Errorf("ByIDs(nil) = %+v, %v after %d queries", got, err, db.queries.Load())
	}
}
