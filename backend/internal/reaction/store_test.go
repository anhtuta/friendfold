package reaction

import (
	"context"
	"errors"
	"fmt"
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

func insertPost(t *testing.T, pool *pgxpool.Pool, id, author int64) {
	t.Helper()
	p := post.Post{ID: id, AuthorID: author, Body: "hi", Privacy: post.PrivacyPublic, CreatedAt: at}
	if _, err := post.NewStore(pool, nil).Insert(context.Background(), p); err != nil {
		t.Fatal(err)
	}
}

// want checks the stored count, and that it equals the number of rows.
func want(t *testing.T, pool *pgxpool.Pool, s *Store, step string, postID int64, count int) {
	t.Helper()
	ctx := context.Background()
	got, err := s.LikesForPosts(ctx, 0, []int64{postID})
	if err != nil {
		t.Fatal(err)
	}
	var rows int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM reactions WHERE post_id = $1", postID).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if got[postID].Count != count || rows != count {
		t.Errorf("%s: count = %d, rows = %d, want %d", step, got[postID].Count, rows, count)
	}
}

func TestStoreLikes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := dbtest.New(t)
	dbtest.InsertUser(t, pool, 1, "minh@example.com")
	dbtest.InsertUser(t, pool, 2, "lan@example.com")
	insertPost(t, pool, 10, 1)
	insertPost(t, pool, 11, 1)
	s := NewStore(pool, outboxtest.NewWriter())

	steps := []struct {
		name    string
		user    int64
		like    bool
		changed bool
		count   int
	}{
		{"unlike before any like", 1, false, false, 0},
		{"like", 1, true, true, 1},
		{"like again", 1, true, false, 1},
		{"another user", 2, true, true, 2},
		{"unlike", 1, false, true, 1},
		{"unlike again", 1, false, false, 1},
		{"like after unlike", 1, true, true, 2},
	}
	for _, step := range steps {
		var changed bool
		var err error
		if step.like {
			changed, err = s.Like(ctx, Like{PostID: 10, PostAuthorID: 1, UserID: step.user}, at)
		} else {
			changed, err = s.Unlike(ctx, Like{PostID: 10, PostAuthorID: 1, UserID: step.user})
		}
		if err != nil || changed != step.changed {
			t.Fatalf("%s: changed = %v, %v, want %v", step.name, changed, err, step.changed)
		}
		want(t, pool, s, step.name, 10, step.count)
	}

	if _, err := s.Unlike(ctx, Like{PostID: 10, PostAuthorID: 1, UserID: 2}); err != nil {
		t.Fatal(err)
	}
	for viewer, mine := range map[int64]bool{0: false, 1: true, 2: false} {
		got, err := s.LikesForPosts(ctx, viewer, []int64{10, 11})
		if err != nil || len(got) != 1 || got[10] != (post.Likes{Count: 1, ByMe: mine}) {
			t.Errorf("viewer %d: likes = %+v, %v", viewer, got, err)
		}
	}
}

func TestStoreSimultaneousLikes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := dbtest.New(t)
	const users = 12
	for id := int64(1); id <= users; id++ {
		dbtest.InsertUser(t, pool, id, fmt.Sprintf("user%d@example.com", id))
	}
	insertPost(t, pool, 10, 1)
	s := NewStore(pool, outboxtest.NewWriter())
	// everyone runs fn for each user three times at once.
	everyone := func(fn func(user int64) error) {
		var wg sync.WaitGroup
		for user := int64(1); user <= users; user++ {
			for range 3 {
				wg.Go(func() {
					if err := fn(user); err != nil {
						t.Error(err)
					}
				})
			}
		}
		wg.Wait()
	}
	everyone(func(user int64) error {
		_, err := s.Like(ctx, Like{PostID: 10, PostAuthorID: 1, UserID: user}, at)
		return err
	})
	want(t, pool, s, "all like", 10, users)
	everyone(func(user int64) error {
		_, err := s.Unlike(ctx, Like{PostID: 10, PostAuthorID: 1, UserID: user})
		return err
	})
	want(t, pool, s, "all unlike", 10, 0)
}

func TestStoreSavesEventsWithLikes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := dbtest.New(t)
	dbtest.InsertUser(t, pool, 1, "minh@example.com")
	dbtest.InsertUser(t, pool, 2, "lan@example.com")
	insertPost(t, pool, 10, 1)
	like := Like{PostID: 10, PostAuthorID: 1, UserID: 2}

	// Without its event, the like is not saved either.
	if _, err := NewStore(pool, outboxtest.Failing()).Like(ctx, like, at); !errors.Is(err, outboxtest.ErrSave) {
		t.Errorf("Like = %v, want the outbox error", err)
	}
	s := NewStore(pool, outboxtest.NewWriter())
	want(t, pool, s, "event not saved", 10, 0)

	for range 2 { // the second like changes nothing
		if _, err := s.Like(ctx, like, at); err != nil {
			t.Fatal(err)
		}
	}
	const payload = `{"postId": "10", "userId": "2", "postAuthorId": "1"}`
	events := []string{"post.liked " + payload}
	if got := outboxtest.Saved(t, pool); !slices.Equal(got, events) {
		t.Errorf("events = %q, want %q", got, events)
	}
	for user, liked := range map[int64]bool{1: false, 2: true} {
		if got, err := s.Liked(ctx, user, 10); err != nil || got != liked {
			t.Errorf("Liked by %d = %v, %v", user, got, err)
		}
	}
	// The author's own like does not count as one by others.
	if _, err := s.Like(ctx, Like{PostID: 10, PostAuthorID: 1, UserID: 1}, at); err != nil {
		t.Fatal(err)
	}
	if got, err := s.LikedByOthers(ctx, 10, 1); err != nil || !got {
		t.Errorf("LikedByOthers = %v, %v", got, err)
	}
	if _, err := NewStore(pool, outboxtest.Failing()).Unlike(ctx, like); !errors.Is(err, outboxtest.ErrSave) {
		t.Errorf("Unlike = %v, want the outbox error", err)
	}
	want(t, pool, s, "unlike event not saved", 10, 2)
	for range 2 {
		if _, err := s.Unlike(ctx, like); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := s.LikedByOthers(ctx, 10, 1); err != nil || got {
		t.Errorf("LikedByOthers after the unlike = %v, %v", got, err)
	}
	if got := outboxtest.Saved(t, pool); len(got) != 3 || got[2] != "post.unliked "+payload {
		t.Errorf("events = %q, want one unlike last", got)
	}
}
