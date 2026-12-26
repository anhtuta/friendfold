package comment

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/anhtuta/friendfold/backend/internal/platform/dbtest"
	"github.com/anhtuta/friendfold/backend/internal/platform/outbox/outboxtest"
	"github.com/anhtuta/friendfold/backend/internal/post"
)

var at = time.Date(2026, 12, 26, 8, 0, 0, 0, time.UTC)

func testStore(t *testing.T) (*pgxpool.Pool, *Store) {
	t.Helper()
	pool := dbtest.New(t)
	dbtest.InsertUser(t, pool, 1, "minh@example.com")
	p := post.Post{ID: 10, AuthorID: 1, Body: "hi", Privacy: post.PrivacyPublic, CreatedAt: at}
	if _, err := post.NewStore(pool, nil).Insert(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	return pool, NewStore(pool, outboxtest.NewWriter())
}

func add(t *testing.T, s *Store, id, parent int64) Comment {
	t.Helper()
	c, err := s.Insert(context.Background(), Comment{ID: id, PostID: 10, AuthorID: 1, ParentID: parent, Body: "hi", CreatedAt: at},
		Created{CommentID: id, PostID: 10, PostAuthorID: 1, AuthorID: 1})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// wantCounts checks the post's count, and that it and every reply_count equal
// the live rows.
func wantCounts(t *testing.T, pool *pgxpool.Pool, s *Store, step string, want int) {
	t.Helper()
	ctx := context.Background()
	got, err := s.CommentCountsForPosts(ctx, []int64{10})
	if err != nil {
		t.Fatal(err)
	}
	var rows, wrong int
	if err := pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE deleted_at IS NULL),
		count(*) FILTER (WHERE reply_count <> (SELECT count(*) FROM comments r WHERE r.parent_id = c.id AND r.deleted_at IS NULL))
		FROM comments c`).Scan(&rows, &wrong); err != nil {
		t.Fatal(err)
	}
	if got[10] != want || rows != want || wrong != 0 {
		t.Errorf("%s: count = %d, live rows = %d, wrong reply counts = %d, want %d", step, got[10], rows, wrong, want)
	}
}

func TestStoreWrites(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool, s := testStore(t)
	top := add(t, s, 1, 0)
	reply := add(t, s, 2, 1)
	if reply.ParentID != 1 || reply.Body != "hi" || !reply.CreatedAt.Equal(at) || !reply.EditedAt.IsZero() || !reply.DeletedAt.IsZero() {
		t.Errorf("reply = %+v", reply)
	}
	wantCounts(t, pool, s, "comment and reply", 2)

	later := at.Add(time.Minute)
	if c, err := s.UpdateBody(ctx, 2, 1, "new", later); err != nil || c.Body != "new" || !c.EditedAt.Equal(later) {
		t.Errorf("UpdateBody = %+v, %v", c, err)
	}
	if _, err := s.UpdateBody(ctx, 2, 99, "no", later); !errors.Is(err, post.ErrNotFound) {
		t.Errorf("UpdateBody by someone else = %v", err)
	}

	if err := s.Delete(ctx, top, later); err != nil {
		t.Fatal(err)
	}
	wantCounts(t, pool, s, "parent deleted", 1)
	if err := s.Delete(ctx, top, later); !errors.Is(err, post.ErrNotFound) {
		t.Errorf("second delete = %v", err)
	}
	if _, err := s.UpdateBody(ctx, 1, 1, "no", later); !errors.Is(err, post.ErrNotFound) {
		t.Errorf("UpdateBody on a deleted comment = %v", err)
	}
	for _, parent := range []int64{1, 2, 99} { // deleted, a reply, missing
		c := Comment{ID: 3, PostID: 10, AuthorID: 1, ParentID: parent, Body: "hi", CreatedAt: at}
		if _, err := s.Insert(ctx, c, Created{}); !errors.Is(err, post.ErrNotFound) {
			t.Errorf("reply to %d = %v", parent, err)
		}
	}
	if err := s.Delete(ctx, reply, later); err != nil {
		t.Fatal(err)
	}
	wantCounts(t, pool, s, "all deleted", 0)
}

// Replies race with deleting their parent and each other, and one comment is
// deleted several times at once.
func TestStoreSimultaneousWrites(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool, s := testStore(t)
	const threads, each = 8, 4
	var tops, replies []Comment
	for i := range int64(threads) {
		tops = append(tops, add(t, s, 1+i, 0))
		replies = append(replies, add(t, s, 100+i, 1+i))
	}
	var mu sync.Mutex
	added, deleted := 0, map[int64]int{}
	var wg sync.WaitGroup
	for i := range int64(threads) {
		for n := range int64(each) {
			wg.Go(func() {
				c := Comment{ID: 1000 + i*each + n, PostID: 10, AuthorID: 1, ParentID: 1 + i, Body: "hi", CreatedAt: at}
				_, err := s.Insert(ctx, c, Created{})
				if err != nil && !errors.Is(err, post.ErrNotFound) {
					t.Error(err)
				}
				if err == nil {
					mu.Lock()
					added++
					mu.Unlock()
				}
			})
			for _, c := range []Comment{tops[i], replies[i]} {
				wg.Go(func() {
					err := s.Delete(ctx, c, at)
					if err != nil && !errors.Is(err, post.ErrNotFound) {
						t.Error(err)
					}
					if err == nil {
						mu.Lock()
						deleted[c.ID]++
						mu.Unlock()
					}
				})
			}
		}
	}
	wg.Wait()
	for _, c := range append(tops, replies...) {
		if deleted[c.ID] != 1 {
			t.Errorf("comment %d was deleted %d times", c.ID, deleted[c.ID])
		}
	}
	wantCounts(t, pool, s, "after the race", added)
}

func TestStoreSavesEventsWithComments(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool, s := testStore(t)
	c := Comment{ID: 1, PostID: 10, AuthorID: 1, Body: "hi", CreatedAt: at}
	event := Created{CommentID: 1, PostID: 10, PostAuthorID: 1, AuthorID: 1}

	// Without its event, the comment is not saved either.
	if _, err := NewStore(pool, outboxtest.Failing()).Insert(ctx, c, event); !errors.Is(err, outboxtest.ErrSave) {
		t.Errorf("Insert = %v, want the outbox error", err)
	}
	wantCounts(t, pool, s, "event not saved", 0)
	if live, err := s.IsLive(ctx, 1); err != nil || live {
		t.Errorf("IsLive before = %v, %v", live, err)
	}

	add(t, s, 1, 0)
	want := []string{`comment.created {"postId": "10", "authorId": "1", "commentId": "1", "postAuthorId": "1", "parentAuthorId": "0"}`}
	if got := outboxtest.Saved(t, pool); !slices.Equal(got, want) {
		t.Errorf("events = %q, want %q", got, want)
	}
	if live, err := s.IsLive(ctx, 1); err != nil || !live {
		t.Errorf("IsLive = %v, %v", live, err)
	}
	if err := NewStore(pool, outboxtest.Failing()).Delete(ctx, c, at); !errors.Is(err, outboxtest.ErrSave) {
		t.Errorf("Delete = %v, want the outbox error", err)
	}
	wantCounts(t, pool, s, "delete event not saved", 1)
	if err := s.Delete(ctx, c, at); err != nil {
		t.Fatal(err)
	}
	if live, err := s.IsLive(ctx, 1); err != nil || live {
		t.Errorf("IsLive after deleting = %v, %v", live, err)
	}
	want = append(want, `comment.deleted {"commentId": "1"}`)
	if got := outboxtest.Saved(t, pool); !slices.Equal(got, want) {
		t.Errorf("events = %q, want %q", got, want)
	}
}
