package post

import (
	"context"
	"errors"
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
