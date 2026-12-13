package post

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/anhtuta/friendfold/backend/internal/platform/dbtest"
)

func TestStore(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := dbtest.New(t)
	dbtest.InsertUser(t, pool, 1, "minh@example.com")
	dbtest.InsertUser(t, pool, 2, "lan@example.com")
	s := NewStore(pool)
	at := time.Date(2026, 12, 13, 8, 0, 0, 0, time.UTC)

	p, err := s.Insert(ctx, Post{ID: 10, AuthorID: 1, Body: "hi", Privacy: PrivacyOnlyMe, CreatedAt: at})
	if err != nil || !p.CreatedAt.Equal(at) || !p.UpdatedAt.Equal(at) || !p.EditedAt.IsZero() {
		t.Fatalf("Insert = %+v, %v", p, err)
	}
	if _, err := s.Insert(ctx, Post{ID: 11, AuthorID: 1, Body: "hi", Privacy: "onlyMe", CreatedAt: at}); err == nil {
		t.Fatal("API spelling of privacy was stored")
	}

	p.Body, p.UpdatedAt, p.EditedAt = "edited", at.Add(time.Minute), at.Add(time.Minute)
	up, err := s.Update(ctx, p)
	if err != nil || up.Body != "edited" || !up.EditedAt.Equal(at.Add(time.Minute)) {
		t.Fatalf("Update = %+v, %v", up, err)
	}
	other := p
	other.AuthorID = 2
	if _, err := s.Update(ctx, other); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Update by another author err = %v", err)
	}

	got, err := s.ListByAuthor(ctx, 1, []string{PrivacyPublic}, 10)
	if err != nil || len(got) != 0 {
		t.Fatalf("public-only list = %+v, %v", got, err)
	}
	got, err = s.ListByAuthor(ctx, 1, []string{PrivacyPublic, PrivacyOnlyMe}, 10)
	if err != nil || len(got) != 1 {
		t.Fatalf("list = %+v, %v", got, err)
	}

	if _, err := s.SoftDelete(ctx, 10, 2, at); !errors.Is(err, ErrNotFound) {
		t.Fatalf("SoftDelete by another author err = %v", err)
	}
	if _, err := s.SoftDelete(ctx, 10, 1, at); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Live(ctx, 10); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Live after delete err = %v", err)
	}
}

func storeMedia(id, author int64, at time.Time) Media {
	return Media{
		ID: id, AuthorID: author,
		FeedKey: fmt.Sprintf("post/%032x/feed.jpg", id), FeedWidth: 1080, FeedHeight: 720,
		FullKey: fmt.Sprintf("post/%032x/full.jpg", id), FullWidth: 2048, FullHeight: 1365,
		Bytes: 100, CreatedAt: at,
	}
}

func TestStoreMedia(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := dbtest.New(t)
	dbtest.InsertUser(t, pool, 1, "minh@example.com")
	dbtest.InsertUser(t, pool, 2, "lan@example.com")
	s := NewStore(pool)
	at := time.Date(2026, 12, 13, 8, 0, 0, 0, time.UTC)
	since := at.Add(-UnattachedTTL)
	for _, id := range []int64{30, 31, 32} {
		if _, err := s.InsertMedia(ctx, storeMedia(id, 1, at)); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := s.CountRecentUnattached(ctx, 1, since); err != nil || n != 3 {
		t.Fatalf("count = %d, %v", n, err)
	}

	p, err := s.InsertWithMedia(ctx, Post{ID: 10, AuthorID: 1, Privacy: PrivacyPublic, CreatedAt: at}, []int64{32, 30}, since)
	if err != nil || fmt.Sprint(photoIDs(p.Photos)) != "[32 30]" || p.Photos[1].FeedWidth != 1080 {
		t.Fatalf("InsertWithMedia = %+v, %v", p, err)
	}

	// 31 is fine but 30 is used: nothing is saved, and 31 stays unattached.
	_, err = s.InsertWithMedia(ctx, Post{ID: 11, AuthorID: 1, Privacy: PrivacyPublic, CreatedAt: at}, []int64{31, 30}, since)
	if !errors.Is(err, ErrInvalidMedia) {
		t.Fatalf("reuse err = %v", err)
	}
	if _, err := s.Live(ctx, 11); !errors.Is(err, ErrNotFound) {
		t.Fatalf("failed create left a post: %v", err)
	}
	if n, _ := s.CountRecentUnattached(ctx, 1, since); n != 1 {
		t.Fatalf("unattached after rollback = %d, want 1", n)
	}

	byPost, err := s.MediaForPosts(ctx, []int64{10, 11})
	if err != nil || len(byPost) != 1 || len(byPost[10]) != 2 {
		t.Fatalf("MediaForPosts = %+v, %v", byPost, err)
	}
	if _, err := s.DeleteUnattachedMedia(ctx, 30, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete attached err = %v", err)
	}
	m, err := s.DeleteUnattachedMedia(ctx, 31, 1)
	if err != nil || m.FullKey != storeMedia(31, 1, at).FullKey {
		t.Fatalf("delete draft = %+v, %v", m, err)
	}
	if err := s.DeleteMediaRow(ctx, 30); err != nil {
		t.Fatal(err)
	}
	if byPost, _ := s.MediaForPosts(ctx, []int64{10}); len(byPost[10]) != 1 {
		t.Fatalf("after row delete = %+v", byPost)
	}
}

// Two posts created at once cannot both use one photo.
func TestStoreConcurrentAttach(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := dbtest.New(t)
	dbtest.InsertUser(t, pool, 1, "minh@example.com")
	s := NewStore(pool)
	at := time.Date(2026, 12, 13, 8, 0, 0, 0, time.UTC)
	if _, err := s.InsertMedia(ctx, storeMedia(30, 1, at)); err != nil {
		t.Fatal(err)
	}
	const n = 8
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = s.InsertWithMedia(ctx, Post{ID: int64(100 + i), AuthorID: 1, Privacy: PrivacyPublic, CreatedAt: at}, []int64{30}, at.Add(-time.Hour))
		}()
	}
	wg.Wait()
	ok := 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case !errors.Is(err, ErrInvalidMedia):
			t.Errorf("unexpected err: %v", err)
		}
	}
	if ok != 1 {
		t.Fatalf("%d creates succeeded, want 1", ok)
	}
	var posts int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM posts`).Scan(&posts); err != nil || posts != 1 {
		t.Fatalf("posts = %d, %v", posts, err)
	}
}
