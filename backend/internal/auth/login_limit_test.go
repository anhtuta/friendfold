package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/anhtuta/friendfold/backend/internal/platform/ratelimit"
)

func TestLoginLimits(t *testing.T) {
	t.Parallel()
	const email, owner = "minh@example.com", "198.51.100.7"
	guess := func(t *testing.T, svc *Service, ip string) error {
		t.Helper()
		_, err := svc.Login(context.Background(), LoginInput{Email: email, Password: "wrong-password", IP: ip})
		return err
	}
	signIn := func(svc *Service) error {
		_, err := svc.Login(context.Background(), LoginInput{Email: email, Password: validRegister(email).Password, IP: owner})
		return err
	}
	setup := func(t *testing.T) *Service {
		t.Helper()
		svc, _, _ := testService(t)
		if _, err := svc.Register(context.Background(), validRegister(email)); err != nil {
			t.Fatal(err)
		}
		return svc
	}

	t.Run("one stranger cannot lock the owner out", func(t *testing.T) {
		t.Parallel()
		svc := setup(t)
		for i := 0; i < loginLimit; i++ {
			if err := guess(t, svc, "203.0.113.9"); !errors.Is(err, ErrInvalidCredentials) {
				t.Fatalf("guess %d: %v", i, err)
			}
		}
		for i := 0; i < loginEmailLimit; i++ {
			if err := guess(t, svc, "203.0.113.9"); !errors.Is(err, ErrRateLimited) {
				t.Fatalf("extra guess %d: %v", i, err)
			}
		}
		if err := signIn(svc); err != nil {
			t.Fatalf("owner locked out: %v", err)
		}
	})

	t.Run("guessing from many addresses is capped", func(t *testing.T) {
		t.Parallel()
		svc := setup(t)
		for i := 0; i < loginEmailLimit; i++ {
			if err := guess(t, svc, fmt.Sprintf("203.0.113.%d", i/loginLimit)); !errors.Is(err, ErrInvalidCredentials) {
				t.Fatalf("guess %d: %v", i, err)
			}
		}
		if err := guess(t, svc, "192.0.2.1"); !errors.Is(err, ErrRateLimited) {
			t.Fatalf("guess past the cap: %v", err)
		}
	})

	t.Run("limited per email and address without the address limit", func(t *testing.T) {
		t.Parallel()
		svc := setup(t)
		svc.limiter = skipKeys{svc.limiter, "rate:auth:login:ip:"}
		for i := 0; i < loginLimit; i++ {
			if err := guess(t, svc, "203.0.113.9"); !errors.Is(err, ErrInvalidCredentials) {
				t.Fatalf("guess %d: %v", i, err)
			}
		}
		if err := guess(t, svc, "203.0.113.9"); !errors.Is(err, ErrRateLimited) {
			t.Fatalf("guess past the pair limit: %v", err)
		}
	})
}

// skipKeys always allows keys with a prefix, so the limit behind it can be seen.
type skipKeys struct {
	limiter
	prefix string
}

func (s skipKeys) Allow(ctx context.Context, key string, limit int, window time.Duration) (ratelimit.Result, error) {
	if strings.HasPrefix(key, s.prefix) {
		return ratelimit.Result{Allowed: true}, nil
	}
	return s.limiter.Allow(ctx, key, limit, window)
}
