package profile

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/anhtuta/friendfold/backend/internal/platform/dbtest"
)

func TestStoreProfile(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := dbtest.New(t)
	dbtest.InsertUser(t, pool, 1, "minh@example.com")
	dbtest.InsertUser(t, pool, 2, "lan@example.com")
	s := NewStore(pool)
	now := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)

	if _, err := s.ByUserID(ctx, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("before upsert err = %v", err)
	}
	for _, id := range []int64{1, 1, 2} { // a repeated upsert is a no-op
		if _, err := s.Upsert(ctx, id, now); err != nil {
			t.Fatalf("Upsert(%d): %v", id, err)
		}
	}
	if _, err := s.UpdateUsername(ctx, 1, "minh", now); err != nil {
		t.Fatalf("UpdateUsername: %v", err)
	}
	if _, err := s.UpdateUsername(ctx, 2, "minh", now); !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("taken username err = %v", err)
	}
	if _, err := s.UpdateBio(ctx, 1, "hello", now); err != nil {
		t.Fatalf("UpdateBio: %v", err)
	}
	key := "profile/1/avatar/10.jpg"
	if err := s.InsertMedia(ctx, Media{
		ID: 10, UserID: 1, Kind: KindAvatar, ObjectKey: key, MIME: "image/jpeg",
		Bytes: 100, Width: 10, Height: 10, CreatedAt: now,
	}); err != nil {
		t.Fatalf("InsertMedia: %v", err)
	}
	if _, err := s.SetAvatar(ctx, 1, key, now); err != nil {
		t.Fatalf("SetAvatar: %v", err)
	}
	if _, err := s.SetCover(ctx, 1, "", now); err != nil {
		t.Fatalf("SetCover: %v", err)
	}
	got, err := s.ByUsername(ctx, "minh")
	if err != nil {
		t.Fatalf("ByUsername: %v", err)
	}
	if got.UserID != 1 || got.Bio != "hello" || got.AvatarObjectKey != key ||
		got.CoverObjectKey != "" || !got.UsernameChangedAt.Equal(now) {
		t.Fatalf("record = %+v", got)
	}
}
