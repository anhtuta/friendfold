package profile

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func ptr(s string) *string { return &s }

func TestPatchRejectedLeavesProfileUnchanged(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		in   PatchInput
		want error
	}{
		"username taken":    {PatchInput{Username: ptr("lan")}, ErrUsernameTaken},
		"username reserved": {PatchInput{Username: ptr("admin")}, ErrUsernameReserved},
		"username invalid":  {PatchInput{Username: ptr("no spaces")}, ErrUsernameInvalid},
		"username cooldown": {PatchInput{Username: ptr("minh2")}, ErrUsernameCooldown},
		"bio too long":      {PatchInput{Username: ptr("minh2"), Bio: ptr(strings.Repeat("x", maxBioRunes+1))}, ErrValidation},
		"name empty":        {PatchInput{Username: ptr("minh2"), DisplayName: ptr(" ")}, ErrValidation},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			svc, _, acct, _ := testProfileService(t)
			acct.put(Account{ID: 1, Email: "minh@example.com", DisplayName: "Minh"})
			acct.put(Account{ID: 2, Email: "lan@example.com", DisplayName: "Lan"})
			if _, err := svc.PatchMe(ctx, PatchInput{UserID: 1, Username: ptr("minh"), Bio: ptr("old bio")}); err != nil {
				t.Fatal(err)
			}
			if _, err := svc.PatchMe(ctx, PatchInput{UserID: 2, Username: ptr("lan")}); err != nil {
				t.Fatal(err)
			}
			if !errors.Is(tc.want, ErrUsernameCooldown) {
				after := svc.now().Add(usernameCooldown)
				svc.now = func() time.Time { return after }
			}

			in := tc.in
			in.UserID = 1
			if in.Bio == nil {
				in.Bio = ptr("new bio")
			}
			if in.DisplayName == nil {
				in.DisplayName = ptr("New Name")
			}
			if _, err := svc.PatchMe(ctx, in); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			me, err := svc.GetMe(ctx, 1)
			if err != nil {
				t.Fatal(err)
			}
			if me.Username != "minh" || me.Bio != "old bio" || me.DisplayName != "Minh" {
				t.Fatalf("profile changed: %+v", me.Public)
			}
		})
	}
}

type failingNameAccounts struct{ *memAccounts }

var errNameWrite = errors.New("name write failed")

func (failingNameAccounts) UpdateDisplayName(context.Context, int64, string, time.Time) error {
	return errNameWrite
}

func TestPatchClearsCacheAfterPartialWrite(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc, _, acct, _ := testProfileService(t)
	acct.put(Account{ID: 1, Email: "minh@example.com", DisplayName: "Minh"})
	if _, err := svc.PatchMe(ctx, PatchInput{UserID: 1, Username: ptr("minh"), Bio: ptr("old bio")}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetPublic(ctx, "minh", 0, "203.0.113.9"); err != nil { // fills the cache
		t.Fatal(err)
	}
	svc.accounts = failingNameAccounts{acct}
	_, err := svc.PatchMe(ctx, PatchInput{UserID: 1, Bio: ptr("new bio"), DisplayName: ptr("New Name")})
	if !errors.Is(err, errNameWrite) {
		t.Fatalf("err = %v", err)
	}
	pub, err := svc.GetPublic(ctx, "minh", 0, "203.0.113.9")
	if err != nil {
		t.Fatal(err)
	}
	if pub.Bio != "new bio" {
		t.Fatalf("stale cached bio %q", pub.Bio)
	}
}
