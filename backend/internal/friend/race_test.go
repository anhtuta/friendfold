package friend

import (
	"context"
	"errors"
	"testing"
	"time"
)

// raceRepo runs hooks at the points where another request can interleave.
type raceRepo struct {
	*Store
	beforeTx     func() // after the caller's checks, before its transaction
	beforeCommit func() // after the transaction's writes, before commit
	beforeUpdate func() // before a status update outside a transaction
}

func (r *raceRepo) InTx(ctx context.Context, fn func(repo) error) error {
	if r.beforeTx != nil {
		r.beforeTx()
	}
	return r.Store.InTx(ctx, func(tx repo) error {
		if err := fn(tx); err != nil {
			return err
		}
		if r.beforeCommit != nil {
			r.beforeCommit()
		}
		return nil
	})
}

func (r *raceRepo) RespondToPending(ctx context.Context, id int64, status string, at time.Time) (Request, error) {
	if r.beforeUpdate != nil {
		r.beforeUpdate()
	}
	return r.Store.RespondToPending(ctx, id, status, at)
}

const raceRequestID = 10

// newRace sets up a pending request from minh (1) to lan (2). slow goes through
// the hooks; fast is the request that interleaves with it.
func newRace(t *testing.T) (slow, fast *Service, hooks *raceRepo) {
	t.Helper()
	store := testStore(t, 2)
	insertPending(t, store, raceRequestID, 1, 2, storeNow)
	people := newMemPeople()
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	people.put(Person{ID: 2, Username: "lan", DisplayName: "Lan"})
	hooks = &raceRepo{Store: store}
	slow = NewService(hooks, people, nil, &seqGen{}, nil, nil)
	fast = NewService(store, people, nil, &seqGen{}, nil, nil)
	return slow, fast, hooks
}

func assertGraph(ctx context.Context, t *testing.T, s *Store, wantFriends, wantBlocked bool, wantStatus string) {
	t.Helper()
	for _, pair := range [][2]int64{{1, 2}, {2, 1}} {
		if got, err := s.AreFriends(ctx, pair[0], pair[1]); err != nil || got != wantFriends {
			t.Errorf("AreFriends%v = %v, %v; want %v", pair, got, err, wantFriends)
		}
	}
	if got, err := s.Blocked(ctx, 1, 2); err != nil || got != wantBlocked {
		t.Errorf("Blocked = %v, %v; want %v", got, err, wantBlocked)
	}
	if got, err := s.RequestByID(ctx, raceRequestID); err != nil || got.Status != wantStatus {
		t.Errorf("request = %q, %v; want %q", got.Status, err, wantStatus)
	}
}

func TestAcceptLosesToBlockThatCommitsFirst(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	slow, fast, hooks := newRace(t)
	hooks.beforeTx = func() {
		if _, err := fast.Block(ctx, 1, "lan"); err != nil {
			t.Errorf("Block: %v", err)
		}
	}
	if _, err := slow.Accept(ctx, 2, raceRequestID); !errors.Is(err, ErrNotFound) {
		t.Errorf("Accept err = %v, want ErrNotFound", err)
	}
	assertGraph(ctx, t, hooks.Store, false, true, StatusCancelled)
}

func TestBlockRemovesFriendshipFromInFlightAccept(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	slow, fast, hooks := newRace(t)
	blockErr := make(chan error, 1)
	hooks.beforeCommit = func() {
		go func() {
			_, err := fast.Block(ctx, 1, "lan")
			blockErr <- err
		}()
		waitForLockWait(ctx, t, hooks.Store)
	}
	if _, err := slow.Accept(ctx, 2, raceRequestID); err != nil {
		t.Errorf("Accept: %v", err)
	}
	if err := <-blockErr; err != nil {
		t.Errorf("Block: %v", err)
	}
	assertGraph(ctx, t, hooks.Store, false, true, StatusAccepted)
}

// waitForLockWait returns once another connection to this test's database is
// waiting on a row lock.
func waitForLockWait(ctx context.Context, t *testing.T, s *Store) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var n int
		err := s.db.QueryRow(ctx, `
			SELECT COUNT(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&n)
		if err != nil {
			t.Errorf("pg_stat_activity: %v", err)
			return
		}
		if n > 0 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Error("no connection waited on a lock")
}

func TestAcceptLosesToCancelOrDecline(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		respond func(context.Context, *Service) error
		want    string
	}{
		"cancel":  {func(ctx context.Context, s *Service) error { _, err := s.Cancel(ctx, 1, raceRequestID); return err }, StatusCancelled},
		"decline": {func(ctx context.Context, s *Service) error { _, err := s.Decline(ctx, 2, raceRequestID); return err }, StatusDeclined},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			slow, fast, hooks := newRace(t)
			ctx := context.Background()
			hooks.beforeTx = func() {
				if err := tc.respond(ctx, fast); err != nil {
					t.Errorf("%s: %v", name, err)
				}
			}
			if _, err := slow.Accept(ctx, 2, raceRequestID); !errors.Is(err, ErrNotFound) {
				t.Errorf("Accept err = %v, want ErrNotFound", err)
			}
			assertGraph(ctx, t, hooks.Store, false, false, tc.want)
		})
	}
}

func TestCancelLosesToAccept(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	slow, fast, hooks := newRace(t)
	hooks.beforeUpdate = func() {
		if _, err := fast.Accept(ctx, 2, raceRequestID); err != nil {
			t.Errorf("Accept: %v", err)
		}
	}
	if _, err := slow.Cancel(ctx, 1, raceRequestID); !errors.Is(err, ErrNotFound) {
		t.Errorf("Cancel err = %v, want ErrNotFound", err)
	}
	assertGraph(ctx, t, hooks.Store, true, false, StatusAccepted)
}

func TestConcurrentAcceptsBothSucceed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	slow, fast, hooks := newRace(t)
	hooks.beforeTx = func() {
		if _, err := fast.Accept(ctx, 2, raceRequestID); err != nil {
			t.Errorf("first Accept: %v", err)
		}
	}
	got, err := slow.Accept(ctx, 2, raceRequestID)
	if err != nil || got.Status != StatusAccepted {
		t.Errorf("second Accept = %+v, %v", got, err)
	}
	assertGraph(ctx, t, hooks.Store, true, false, StatusAccepted)
}
