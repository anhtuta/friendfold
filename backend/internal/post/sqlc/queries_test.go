package sqlc

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/anhtuta/friendfold/backend/internal/platform/dbtest"
)

var t0 = time.Date(2026, 12, 13, 8, 0, 0, 0, time.UTC)

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func setup(t *testing.T) *Queries {
	t.Helper()
	pool := dbtest.New(t)
	dbtest.InsertUser(t, pool, 1, "author@example.com")
	dbtest.InsertUser(t, pool, 2, "other@example.com")
	return New(pool)
}

func insert(t *testing.T, q *Queries, id, author int64, privacy string, at time.Time) {
	t.Helper()
	if _, err := q.InsertPost(context.Background(), InsertPostParams{
		ID: id, AuthorID: author, Body: "hello", Privacy: privacy, CreatedAt: ts(at),
	}); err != nil {
		t.Fatalf("InsertPost %d: %v", id, err)
	}
}

func TestPostConstraints(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	q := setup(t)

	tests := []struct {
		name    string
		body    string
		privacy string
		wantErr bool
	}{
		{"public", "hi", "public", false},
		{"friends", "hi", "friends", false},
		{"only me", "hi", "only_me", false},
		{"json spelling is not stored", "hi", "onlyMe", true},
		{"unknown privacy", "hi", "secret", true},
		// 5000 two-byte code points: the limit counts characters, not bytes.
		{"5000 characters", strings.Repeat("ế", 5000), "public", false},
		{"5001 characters", strings.Repeat("a", 5001), "public", true},
	}
	for i, tc := range tests {
		_, err := q.InsertPost(ctx, InsertPostParams{
			ID: int64(100 + i), AuthorID: 1, Body: tc.body, Privacy: tc.privacy, CreatedAt: ts(t0),
		})
		if (err != nil) != tc.wantErr {
			t.Errorf("%s: err = %v, wantErr %v", tc.name, err, tc.wantErr)
		}
	}
}

func TestPostQueries(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	q := setup(t)
	insert(t, q, 10, 1, "public", t0)
	insert(t, q, 11, 1, "friends", t0) // same time: id breaks the tie
	insert(t, q, 12, 1, "only_me", t0.Add(time.Minute))
	insert(t, q, 13, 2, "public", t0.Add(2*time.Minute))

	all := []string{"public", "friends", "only_me"}
	page, err := q.ListAuthorPosts(ctx, ListAuthorPostsParams{AuthorID: 1, Privacies: all, FetchLimit: 2})
	if err != nil || len(page) != 2 || page[0].ID != 12 || page[1].ID != 11 {
		t.Fatalf("first page = %+v, %v", page, err)
	}
	next, err := q.ListAuthorPostsAfter(ctx, ListAuthorPostsAfterParams{
		AuthorID: 1, Privacies: all, CreatedAt: page[1].CreatedAt, ID: page[1].ID, FetchLimit: 2,
	})
	if err != nil || len(next) != 1 || next[0].ID != 10 {
		t.Fatalf("next page = %+v, %v", next, err)
	}
	public, err := q.ListAuthorPosts(ctx, ListAuthorPostsParams{AuthorID: 1, Privacies: []string{"public"}, FetchLimit: 10})
	if err != nil || len(public) != 1 || public[0].ID != 10 {
		t.Fatalf("public only = %+v, %v", public, err)
	}

	// Only the author can update; others match no row.
	if _, err := q.UpdatePost(ctx, UpdatePostParams{ID: 10, AuthorID: 2, Body: "x", Privacy: "public", UpdatedAt: ts(t0)}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("update by another user err = %v, want ErrNoRows", err)
	}
	edited, err := q.UpdatePost(ctx, UpdatePostParams{
		ID: 10, AuthorID: 1, Body: "edited", Privacy: "friends", UpdatedAt: ts(t0.Add(time.Hour)), EditedAt: ts(t0.Add(time.Hour)),
	})
	if err != nil || edited.Body != "edited" || edited.Privacy != "friends" || !edited.EditedAt.Valid {
		t.Fatalf("update = %+v, %v", edited, err)
	}

	// Soft delete hides the post from reads and from a second delete.
	if _, err := q.SoftDeletePost(ctx, SoftDeletePostParams{ID: 10, AuthorID: 2, DeletedAt: ts(t0)}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("delete by another user err = %v, want ErrNoRows", err)
	}
	if _, err := q.SoftDeletePost(ctx, SoftDeletePostParams{ID: 10, AuthorID: 1, DeletedAt: ts(t0)}); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := q.GetLivePost(ctx, 10); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("get deleted err = %v, want ErrNoRows", err)
	}
	if _, err := q.SoftDeletePost(ctx, SoftDeletePostParams{ID: 10, AuthorID: 1, DeletedAt: ts(t0)}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("second delete err = %v, want ErrNoRows", err)
	}
	rest, err := q.ListAuthorPosts(ctx, ListAuthorPostsParams{AuthorID: 1, Privacies: all, FetchLimit: 10})
	if err != nil || len(rest) != 2 {
		t.Fatalf("after delete = %+v, %v", rest, err)
	}
}
