package auth

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/anhtuta/friendfold/backend/internal/platform/dbtest"
)

var storeNow = time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)

func testStoreUser(t *testing.T) (*Store, User) {
	t.Helper()
	s := NewStore(dbtest.New(t))
	u := User{
		ID: 1, Email: "minh@example.com", DisplayName: "Minh", PasswordHash: "old-hash",
		DateOfBirth:     time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC),
		TermsAcceptedAt: storeNow, CreatedAt: storeNow,
	}
	if err := s.Insert(context.Background(), u); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	return s, u
}

func issue(t *testing.T, s *Store, id int64, purpose string, hash []byte) {
	t.Helper()
	if err := s.IssueToken(context.Background(), AuthToken{
		ID: id, UserID: 1, Purpose: purpose, Hash: hash,
		ExpiresAt: storeNow.Add(time.Hour), CreatedAt: storeNow,
	}); err != nil {
		t.Fatalf("IssueToken: %v", err)
	}
}

func tokenHash(b byte) []byte { return bytes.Repeat([]byte{b}, 32) }

func TestStoreUsers(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, u := testStoreUser(t)

	got, err := s.ByEmail(ctx, u.Email)
	if err != nil {
		t.Fatalf("ByEmail: %v", err)
	}
	if got.ID != u.ID || got.DisplayName != u.DisplayName || got.PasswordHash != u.PasswordHash ||
		got.EmailVerified || !got.DateOfBirth.Equal(u.DateOfBirth) || !got.CreatedAt.Equal(u.CreatedAt) {
		t.Fatalf("ByEmail = %+v, want %+v", got, u)
	}
	dup := u
	dup.ID = 2
	if err := s.Insert(ctx, dup); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("duplicate insert err = %v, want ErrEmailTaken", err)
	}
	if err := s.UpdateDisplayName(ctx, u.ID, "Lan", storeNow); err != nil {
		t.Fatalf("UpdateDisplayName: %v", err)
	}
	if got, err := s.ByID(ctx, u.ID); err != nil || got.DisplayName != "Lan" {
		t.Fatalf("ByID = %+v, %v", got, err)
	}
	if _, err := s.ByID(ctx, 99); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing user err = %v", err)
	}
	if err := s.UpdateDisplayName(ctx, 99, "x", storeNow); !errors.Is(err, ErrNotFound) {
		t.Fatalf("update missing user err = %v", err)
	}
}

func TestStoreVerifyToken(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, u := testStoreUser(t)
	issue(t, s, 10, PurposeVerifyEmail, tokenHash(1))
	issue(t, s, 11, PurposeVerifyEmail, tokenHash(2)) // replaces the first

	if _, err := s.ConsumeVerifyToken(ctx, tokenHash(1), storeNow); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("replaced token err = %v", err)
	}
	if _, err := s.ConsumeVerifyToken(ctx, tokenHash(2), storeNow.Add(2*time.Hour)); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expired token err = %v", err)
	}
	if id, err := s.ConsumeVerifyToken(ctx, tokenHash(2), storeNow); err != nil || id != u.ID {
		t.Fatalf("consume = %d, %v", id, err)
	}
	if got, err := s.ByID(ctx, u.ID); err != nil || !got.EmailVerified {
		t.Fatalf("user = %+v, %v", got, err)
	}
	if _, err := s.ConsumeVerifyToken(ctx, tokenHash(2), storeNow); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("reused token err = %v", err)
	}
}

func TestStoreResetToken(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, u := testStoreUser(t)
	issue(t, s, 10, PurposeResetPassword, tokenHash(1))

	if _, err := s.ConsumeVerifyToken(ctx, tokenHash(1), storeNow); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("wrong purpose err = %v", err)
	}
	if got, err := s.LiveResetUser(ctx, tokenHash(1), storeNow); err != nil || got.ID != u.ID {
		t.Fatalf("LiveResetUser = %+v, %v", got, err)
	}
	if _, err := s.ConsumeResetAndSetPassword(ctx, tokenHash(1), "new-hash", storeNow); err != nil {
		t.Fatalf("consume reset: %v", err)
	}
	if got, err := s.ByID(ctx, u.ID); err != nil || got.PasswordHash != "new-hash" || !got.EmailVerified {
		t.Fatalf("user = %+v, %v", got, err)
	}
	if _, err := s.ConsumeResetAndSetPassword(ctx, tokenHash(1), "again", storeNow); !errors.Is(err, ErrInvalidResetToken) {
		t.Fatalf("reused reset err = %v", err)
	}
}

func TestStoreReplacePasswordHash(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, u := testStoreUser(t) // starts with "old-hash"
	steps := []struct {
		name     string
		old, new string
		wantErr  error
		want     string
	}{
		{"a stale hash changes nothing", "stale-hash", "x", ErrNotFound, "old-hash"},
		{"expecting no password changes nothing", "", "x", ErrNotFound, "old-hash"},
		{"the current hash is replaced", "old-hash", "new-hash", nil, "new-hash"},
		{"the password is removed", "new-hash", "", nil, ""},
		{"a hash does not match no password", "new-hash", "x", ErrNotFound, ""},
		{"a password is added when there is none", "", "added-hash", nil, "added-hash"},
	}
	for _, step := range steps { // each step continues from the previous one
		if err := s.ReplacePasswordHash(ctx, u.ID, step.old, step.new, storeNow); !errors.Is(err, step.wantErr) {
			t.Fatalf("%s: err = %v, want %v", step.name, err, step.wantErr)
		}
		if got, err := s.ByID(ctx, u.ID); err != nil || got.PasswordHash != step.want {
			t.Fatalf("%s: hash = %q, %v, want %q", step.name, got.PasswordHash, err, step.want)
		}
	}
	if err := s.ReplacePasswordHash(ctx, 99, "", "x", storeNow); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing user err = %v", err)
	}
}
