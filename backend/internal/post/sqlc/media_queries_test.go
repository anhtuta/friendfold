package sqlc

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/anhtuta/friendfold/backend/internal/platform/dbtest"
)

func setupPool(t *testing.T) (*pgxpool.Pool, *Queries) {
	t.Helper()
	pool := dbtest.New(t)
	dbtest.InsertUser(t, pool, 1, "author@example.com")
	dbtest.InsertUser(t, pool, 2, "other@example.com")
	return pool, New(pool)
}

func mediaParams(id, author int64, at time.Time) InsertPostMediaParams {
	return InsertPostMediaParams{
		ID:         id,
		AuthorID:   author,
		FeedKey:    fmt.Sprintf("post/%032x/feed.jpg", id),
		FeedWidth:  1080,
		FeedHeight: 720,
		FullKey:    fmt.Sprintf("post/%032x/full.jpg", id),
		FullWidth:  2048,
		FullHeight: 1365,
		Bytes:      1000,
		CreatedAt:  ts(at),
	}
}

func insertMedia(t *testing.T, q *Queries, id, author int64, at time.Time) {
	t.Helper()
	if _, err := q.InsertPostMedia(context.Background(), mediaParams(id, author, at)); err != nil {
		t.Fatalf("InsertPostMedia %d: %v", id, err)
	}
}

func attach(ctx context.Context, q *Queries, post, author int64, since time.Time, ids ...int64) (int64, error) {
	return q.AttachMedia(ctx, AttachMediaParams{
		PostID:   pgtype.Int8{Int64: post, Valid: true},
		AuthorID: author,
		Since:    ts(since),
		MediaIds: ids,
	})
}

func TestPostMediaConstraints(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool, q := setupPool(t)
	insert(t, q, 10, 1, "public", t0)
	insertMedia(t, q, 20, 1, t0)

	tests := []struct {
		name string
		sql  string
	}{
		{"post without slot", `UPDATE post_media SET post_id = 10 WHERE id = 20`},
		{"slot without post", `UPDATE post_media SET sort_order = 0 WHERE id = 20`},
		{"slot above 9", `UPDATE post_media SET post_id = 10, sort_order = 10 WHERE id = 20`},
		{"negative slot", `UPDATE post_media SET post_id = 10, sort_order = -1 WHERE id = 20`},
		{"zero width", `UPDATE post_media SET feed_width = 0 WHERE id = 20`},
		{"zero bytes", `UPDATE post_media SET bytes = 0 WHERE id = 20`},
		{"unknown post", `UPDATE post_media SET post_id = 999, sort_order = 0 WHERE id = 20`},
	}
	for _, tc := range tests {
		if _, err := pool.Exec(ctx, tc.sql); err == nil {
			t.Errorf("%s: accepted", tc.name)
		}
	}

	dup := mediaParams(21, 1, t0)
	dup.FeedKey = mediaParams(20, 1, t0).FeedKey
	if _, err := q.InsertPostMedia(ctx, dup); err == nil {
		t.Error("duplicate feed key accepted")
	}
	dup = mediaParams(22, 1, t0)
	dup.FullKey = mediaParams(20, 1, t0).FullKey
	if _, err := q.InsertPostMedia(ctx, dup); err == nil {
		t.Error("duplicate full key accepted")
	}

	insertMedia(t, q, 23, 1, t0)
	if _, err := pool.Exec(ctx, `UPDATE post_media SET post_id = 10, sort_order = 0 WHERE id IN (20, 23)`); err == nil {
		t.Error("two photos in one slot accepted")
	}
}

func TestAttachMediaOrderAndRules(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	_, q := setupPool(t)
	now := t0.Add(time.Hour)
	since := now.Add(-24 * time.Hour)
	insert(t, q, 10, 1, "public", now)
	insert(t, q, 11, 1, "public", now)
	for _, id := range []int64{30, 31, 32} {
		insertMedia(t, q, id, 1, now)
	}
	insertMedia(t, q, 40, 2, now)                     // someone else's
	insertMedia(t, q, 41, 1, since.Add(-time.Second)) // too old
	insertMedia(t, q, 42, 1, since)                   // exactly 24 hours: too old

	n, err := attach(ctx, q, 10, 1, since, 32, 30, 31)
	if err != nil || n != 3 {
		t.Fatalf("attach = %d, %v", n, err)
	}
	rows, err := q.ListMediaForPosts(ctx, []int64{10, 11})
	if err != nil || len(rows) != 3 {
		t.Fatalf("list = %+v, %v", rows, err)
	}
	for i, want := range []int64{32, 30, 31} {
		if rows[i].ID != want || rows[i].PostID.Int64 != 10 || rows[i].SortOrder.Int32 != int32(i) {
			t.Errorf("row %d = %+v, want id %d slot %d", i, rows[i], want, i)
		}
	}

	for _, tc := range []struct {
		name string
		id   int64
	}{
		{"already used", 30},
		{"another user's", 40},
		{"older than 24 hours", 41},
		{"exactly 24 hours", 42},
		{"unknown", 999},
	} {
		if n, err := attach(ctx, q, 11, 1, since, tc.id); err != nil || n != 0 {
			t.Errorf("%s: attach = %d, %v; want 0 rows", tc.name, n, err)
		}
	}

	count, err := q.CountRecentUnattachedMedia(ctx, CountRecentUnattachedMediaParams{AuthorID: 1, Since: ts(since)})
	if err != nil || count != 0 {
		t.Errorf("recent unattached = %d, %v; want 0 (old ones stop counting)", count, err)
	}
}

func TestDeleteUnattachedMedia(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	_, q := setupPool(t)
	insert(t, q, 10, 1, "public", t0)
	insertMedia(t, q, 30, 1, t0)
	insertMedia(t, q, 31, 1, t0)
	if n, err := attach(ctx, q, 10, 1, t0.Add(-time.Hour), 31); err != nil || n != 1 {
		t.Fatalf("attach = %d, %v", n, err)
	}

	for _, tc := range []struct {
		name   string
		id     int64
		author int64
	}{
		{"another user's", 30, 2},
		{"attached", 31, 1},
		{"unknown", 999, 1},
	} {
		_, err := q.DeleteUnattachedMedia(ctx, DeleteUnattachedMediaParams{ID: tc.id, AuthorID: tc.author})
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Errorf("%s: err = %v, want no rows", tc.name, err)
		}
	}

	keys, err := q.DeleteUnattachedMedia(ctx, DeleteUnattachedMediaParams{ID: 30, AuthorID: 1})
	if err != nil || keys.FeedKey != mediaParams(30, 1, t0).FeedKey || keys.FullKey != mediaParams(30, 1, t0).FullKey {
		t.Fatalf("delete = %+v, %v", keys, err)
	}

	if err := q.DeletePostMediaRow(ctx, 31); err != nil {
		t.Fatalf("DeletePostMediaRow: %v", err)
	}
	rows, err := q.ListMediaForPosts(ctx, []int64{10})
	if err != nil || len(rows) != 0 {
		t.Errorf("after delete = %+v, %v", rows, err)
	}
}

// Two posts created at the same moment cannot both claim one photo, and a
// photo is never both attached and removed.
func TestAttachMediaConcurrent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool, q := setupPool(t)
	insert(t, q, 10, 1, "public", t0)
	insert(t, q, 11, 1, "public", t0)
	insertMedia(t, q, 30, 1, t0)
	since := t0.Add(-time.Hour)

	tx1, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx1.Rollback(ctx) }()
	if n, err := attach(ctx, q.WithTx(tx1), 10, 1, since, 30); err != nil || n != 1 {
		t.Fatalf("first attach = %d, %v", n, err)
	}

	// Both wait on tx1's row lock, then see the row as attached.
	var wg sync.WaitGroup
	var second int64
	var secondErr, removeErr error
	wg.Add(2)
	go func() {
		defer wg.Done()
		second, secondErr = attach(ctx, q, 11, 1, since, 30)
	}()
	go func() {
		defer wg.Done()
		_, removeErr = q.DeleteUnattachedMedia(ctx, DeleteUnattachedMediaParams{ID: 30, AuthorID: 1})
	}()
	time.Sleep(100 * time.Millisecond) // let both block on the lock
	if err := tx1.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	wg.Wait()

	if secondErr != nil || second != 0 {
		t.Errorf("second attach = %d, %v; want 0 rows", second, secondErr)
	}
	if !errors.Is(removeErr, pgx.ErrNoRows) {
		t.Errorf("remove = %v, want no rows", removeErr)
	}
	rows, err := q.ListMediaForPosts(ctx, []int64{10, 11})
	if err != nil || len(rows) != 1 || rows[0].PostID.Int64 != 10 {
		t.Errorf("rows = %+v, %v", rows, err)
	}
}
