package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/anhtuta/friendfold/backend/internal/platform/session"
)

const raceEmail, raceNewPassword = "minh@example.com", "a-brand-new-password"

// hookSessions runs beforeCreate just before a session is stored, and can make
// BumpGeneration fail.
type hookSessions struct {
	*session.Store
	beforeCreate func()
	bumps        int
	failBump     func(n int) bool
}

func (h *hookSessions) runHook() {
	if hook := h.beforeCreate; hook != nil {
		h.beforeCreate = nil // the hook itself may create sessions
		hook()
	}
}

func (h *hookSessions) Create(ctx context.Context, rec session.Record) (string, error) {
	h.runHook()
	return h.Store.Create(ctx, rec)
}

func (h *hookSessions) CreateAt(ctx context.Context, rec session.Record, gen int64) (string, error) {
	h.runHook()
	return h.Store.CreateAt(ctx, rec, gen)
}

func (h *hookSessions) BumpGeneration(ctx context.Context, userID int64) (int64, error) {
	h.bumps++
	if h.failBump != nil && h.failBump(h.bumps) {
		return 0, errors.New("redis is down")
	}
	return h.Store.BumpGeneration(ctx, userID)
}

// hookRepo runs beforeSave just before a new password is written.
type hookRepo struct {
	*memStore
	beforeSave func()
}

func (h *hookRepo) ConsumeResetAndSetPassword(ctx context.Context, hash []byte, pw string, now time.Time) (int64, error) {
	h.beforeSave()
	return h.memStore.ConsumeResetAndSetPassword(ctx, hash, pw, now)
}

func (h *hookRepo) ReplacePasswordHash(ctx context.Context, id int64, oldHash, newHash string, now time.Time) error {
	h.beforeSave()
	return h.memStore.ReplacePasswordHash(ctx, id, oldHash, newHash, now)
}

type raceFixture struct {
	svc      *Service
	sessions *hookSessions
	repo     *hookRepo
	mail     *recordingMail
	// setPassword changes the password by reset or change, and returns this
	// device's new session ("" for a reset).
	setPassword func() (string, error)
}

func newRaceFixture(t *testing.T, how string) *raceFixture {
	t.Helper()
	ctx := context.Background()
	svc, users, mail := testService(t)
	out, err := svc.Register(ctx, validRegister(raceEmail))
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.VerifyEmail(ctx, tokenFromMail(t, mail.last()), ""); err != nil {
		t.Fatal(err)
	}
	f := &raceFixture{
		svc:      svc,
		sessions: &hookSessions{Store: svc.sessions.(*session.Store)},
		repo:     &hookRepo{memStore: users, beforeSave: func() {}},
		mail:     mail,
	}
	svc.sessions, svc.users = f.sessions, f.repo
	if how == "change" {
		f.setPassword = func() (string, error) {
			return svc.ChangePassword(ctx, out.SessionID, validRegister(raceEmail).Password, raceNewPassword, "", "")
		}
		return f
	}
	if err := svc.ForgotPassword(ctx, raceEmail, ""); err != nil {
		t.Fatal(err)
	}
	token := tokenFromMail(t, mail.last())
	f.setPassword = func() (string, error) { return "", svc.ResetPassword(ctx, token, raceNewPassword, "") }
	return f
}

func (f *raceFixture) loginWithOldPassword() (string, error) {
	out, err := f.svc.Login(context.Background(), LoginInput{Email: raceEmail, Password: validRegister(raceEmail).Password})
	return out.SessionID, err
}

func (f *raceFixture) assertSignedOut(t *testing.T, sid string) {
	t.Helper()
	if sid == "" {
		t.Fatal("no session was created, so the race was not tested")
	}
	if _, err := f.svc.Me(context.Background(), sid); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("the old-password session still works: err = %v", err)
	}
}

func TestOldPasswordLoginDoesNotSurvivePasswordChange(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"reset", "change"} {
		t.Run(how+" while a login has checked the password", func(t *testing.T) {
			t.Parallel()
			f := newRaceFixture(t, how)
			var device string
			f.sessions.beforeCreate = func() {
				var err error
				if device, err = f.setPassword(); err != nil {
					t.Errorf("set password: %v", err)
				}
			}
			sid, err := f.loginWithOldPassword()
			if err != nil {
				t.Fatal(err)
			}
			f.assertSignedOut(t, sid)
			f.assertDevice(t, how, device)
		})
		t.Run(how+" with a login just before the save", func(t *testing.T) {
			t.Parallel()
			f := newRaceFixture(t, how)
			var sid string
			f.repo.beforeSave = func() {
				var err error
				if sid, err = f.loginWithOldPassword(); err != nil {
					t.Errorf("login: %v", err)
				}
			}
			device, err := f.setPassword()
			if err != nil {
				t.Fatal(err)
			}
			f.assertSignedOut(t, sid)
			f.assertDevice(t, how, device)
		})
	}
}

func (f *raceFixture) assertDevice(t *testing.T, how, sid string) {
	t.Helper()
	if how != "change" {
		return
	}
	if _, err := f.svc.Me(context.Background(), sid); err != nil {
		t.Fatalf("a change must keep this device signed in: %v", err)
	}
}

func TestSecondRevokeIsRetriedAndNeverFailsTheRequest(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"reset", "change"} {
		t.Run(how+" recovers on a retry", func(t *testing.T) {
			t.Parallel()
			f := newRaceFixture(t, how)
			f.sessions.failBump = func(n int) bool { return n == 2 }
			var sid string
			f.repo.beforeSave = func() { sid, _ = f.loginWithOldPassword() }
			device, err := f.setPassword()
			if err != nil {
				t.Fatal(err)
			}
			f.assertSignedOut(t, sid)
			f.assertDevice(t, how, device)
		})
		t.Run(how+" succeeds when every retry fails", func(t *testing.T) {
			t.Parallel()
			f := newRaceFixture(t, how)
			f.sessions.failBump = func(n int) bool { return n > 1 }
			device, err := f.setPassword()
			if err != nil {
				t.Fatalf("the password was saved, so this must succeed: %v", err)
			}
			f.assertDevice(t, how, device)
		})
		t.Run(how+" saves nothing when the first revoke fails", func(t *testing.T) {
			t.Parallel()
			f := newRaceFixture(t, how)
			f.sessions.failBump = func(int) bool { return true }
			if _, err := f.setPassword(); err == nil {
				t.Fatal("want an error")
			}
			if _, err := f.loginWithOldPassword(); err != nil {
				t.Fatalf("old password should still work: %v", err)
			}
		})
	}
}

func TestSecondRevokeSurvivesADisconnect(t *testing.T) {
	t.Parallel()
	f := newRaceFixture(t, "reset")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	u, err := f.repo.ByEmail(ctx, raceEmail)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f.svc.revokeAfterSave(ctx, u.ID); !ok {
		t.Fatal("the revoke gave up because the client disconnected")
	}
}

func TestChangeDoesNotOverwriteAResetThatJustFinished(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	const resetPassword = "the-password-from-the-reset"
	f := newRaceFixture(t, "change")
	if err := f.svc.ForgotPassword(ctx, raceEmail, ""); err != nil {
		t.Fatal(err)
	}
	token := tokenFromMail(t, f.mail.last())
	f.repo.beforeSave = func() {
		f.repo.beforeSave = func() {} // the reset saves a password too
		if err := f.svc.ResetPassword(ctx, token, resetPassword, ""); err != nil {
			t.Errorf("reset: %v", err)
		}
	}
	sid, err := f.setPassword()
	if !errors.Is(err, ErrInvalidCredentials) || sid != "" {
		t.Errorf("change = %q, %v, want no session and ErrInvalidCredentials", sid, err)
	}
	if _, err := f.svc.Login(ctx, LoginInput{Email: raceEmail, Password: resetPassword}); err != nil {
		t.Errorf("the password from the reset must work: %v", err)
	}
	if _, err := f.svc.Login(ctx, LoginInput{Email: raceEmail, Password: raceNewPassword}); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("the password from the change must not work: %v", err)
	}
}
