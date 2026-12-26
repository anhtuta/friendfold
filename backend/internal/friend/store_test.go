package friend

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/anhtuta/friendfold/backend/internal/platform/dbtest"
	"github.com/anhtuta/friendfold/backend/internal/platform/outbox/outboxtest"
)

var storeNow = time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)

// testStore returns a store over a fresh database holding users 1..users.
func testStore(t *testing.T, users int64) *Store {
	t.Helper()
	pool := dbtest.New(t)
	for id := int64(1); id <= users; id++ {
		dbtest.InsertUser(t, pool, id, fmt.Sprintf("user%d@example.com", id))
	}
	return NewStore(pool, outboxtest.NewWriter())
}

func insertPending(t *testing.T, s *Store, id, from, to int64, at time.Time) {
	t.Helper()
	if _, err := s.InsertRequest(context.Background(), Request{
		ID: id, FromUserID: from, ToUserID: to, Status: StatusPending, CreatedAt: at,
	}); err != nil {
		t.Fatalf("InsertRequest: %v", err)
	}
}

func TestStoreRequests(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := testStore(t, 4)
	insertPending(t, s, 10, 2, 1, storeNow)
	insertPending(t, s, 11, 3, 1, storeNow) // same time: id breaks the tie
	insertPending(t, s, 12, 4, 1, storeNow.Add(time.Minute))

	// A duplicate pending pair returns the existing row.
	dup, err := s.InsertRequest(ctx, Request{ID: 99, FromUserID: 2, ToUserID: 1, Status: StatusPending, CreatedAt: storeNow})
	if err != nil || dup.ID != 10 {
		t.Fatalf("duplicate = %+v, %v", dup, err)
	}

	first, err := s.ListIncoming(ctx, 1, 2)
	if err != nil || len(first) != 2 || first[0].ID != 12 || first[1].ID != 11 {
		t.Fatalf("first page = %+v, %v", first, err)
	}
	next, err := s.ListIncomingAfter(ctx, 1, first[1].CreatedAt, first[1].ID, 2)
	if err != nil || len(next) != 1 || next[0].ID != 10 {
		t.Fatalf("next page = %+v, %v", next, err)
	}

	if got, err := s.CancelPendingBetween(ctx, 1, 2, storeNow); err != nil || len(got) != 1 || got[0].ID != 10 {
		t.Fatalf("CancelPendingBetween = %+v, %v", got, err)
	}
	if got, err := s.RequestByID(ctx, 10); err != nil || got.Status != StatusCancelled || !got.HasResponded {
		t.Fatalf("cancelled = %+v, %v", got, err)
	}
	if n, err := s.CountPendingOutgoing(ctx, 2); err != nil || n != 0 {
		t.Fatalf("pending = %d, %v", n, err)
	}
}

func TestStoreFriendshipsAndBlocks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := testStore(t, 2)
	for range 2 { // inserting twice is a no-op
		if err := s.InsertFriendship(ctx, 1, 2, storeNow); err != nil {
			t.Fatalf("InsertFriendship: %v", err)
		}
		if _, err := s.InsertBlock(ctx, 1, 2, storeNow); err != nil {
			t.Fatalf("InsertBlock: %v", err)
		}
	}
	if n, err := s.CountFriends(ctx, 1); err != nil || n != 1 {
		t.Fatalf("friends = %d, %v", n, err)
	}
	if err := s.DeleteFriendshipPair(ctx, 2, 1); err != nil {
		t.Fatalf("DeleteFriendshipPair: %v", err)
	}
	if ok, err := s.AreFriends(ctx, 1, 2); err != nil || ok {
		t.Fatalf("AreFriends = %v, %v", ok, err)
	}
	if ok, err := s.Blocked(ctx, 1, 2); err != nil || !ok {
		t.Fatalf("Blocked = %v, %v", ok, err)
	}
	if ok, err := s.Blocked(ctx, 2, 1); err != nil || ok {
		t.Fatalf("reverse Blocked = %v, %v", ok, err)
	}
	if err := s.DeleteBlock(ctx, 1, 2); err != nil {
		t.Fatalf("DeleteBlock: %v", err)
	}
	if err := s.DeleteBlock(ctx, 1, 2); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second DeleteBlock err = %v", err)
	}
}

func TestStoreFriendIDs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := testStore(t, 5)
	for i, friendID := range []int64{2, 3, 4, 5} {
		if err := s.InsertFriendship(ctx, 1, friendID, storeNow.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	// Friendship rows left behind by a block in either direction.
	for _, pair := range [][2]int64{{1, 3}, {4, 1}} {
		if _, err := s.InsertBlock(ctx, pair[0], pair[1], storeNow); err != nil {
			t.Fatal(err)
		}
	}
	if ids, err := s.FriendIDs(ctx, 1, 10); err != nil || !slices.Equal(ids, []int64{5, 2}) {
		t.Fatalf("FriendIDs = %v, %v", ids, err)
	}
	if ids, err := s.FriendIDs(ctx, 1, 1); err != nil || !slices.Equal(ids, []int64{5}) {
		t.Fatalf("limited FriendIDs = %v, %v", ids, err)
	}
	if ids, err := s.FriendIDs(ctx, 2, 10); err != nil || len(ids) != 0 {
		t.Fatalf("FriendIDs without friends = %v, %v", ids, err)
	}
}

func TestStoreBlockedAmong(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := testStore(t, 5)
	// 1 blocked 2, 3 blocked 1, 1 and 4 blocked each other, 5 blocked 2.
	for _, pair := range [][2]int64{{1, 2}, {3, 1}, {1, 4}, {4, 1}, {5, 2}} {
		if _, err := s.InsertBlock(ctx, pair[0], pair[1], storeNow); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		user   int64
		others []int64
		want   []int64
	}{
		{1, []int64{1, 2, 3, 4, 5}, []int64{2, 3, 4}},
		{1, []int64{3, 5}, []int64{3}}, // only the people asked about
		{2, []int64{1, 3, 5}, []int64{1, 5}},
		{1, nil, nil},
	}
	for _, tc := range cases {
		got, err := s.BlockedAmong(ctx, tc.user, tc.others)
		slices.Sort(got)
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("BlockedAmong(%d, %v) = %v, %v, want %v", tc.user, tc.others, got, err, tc.want)
		}
	}
}

func TestStoreInTxRollsBack(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := testStore(t, 2)
	boom := errors.New("boom")
	err := s.InTx(ctx, func(tx repo) error {
		if err := tx.InsertFriendship(ctx, 1, 2, storeNow); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	if ok, err := s.AreFriends(ctx, 1, 2); err != nil || ok {
		t.Fatalf("AreFriends after rollback = %v, %v", ok, err)
	}
}

func TestSavesEventsWithRequests(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pool := dbtest.New(t)
	people := newMemPeople()
	for id, name := range map[int64]string{1: "minh", 2: "lan"} {
		dbtest.InsertUser(t, pool, id, name+"@example.com")
		people.put(Person{ID: id, Username: name, DisplayName: name})
	}
	s := NewStore(pool, outboxtest.NewWriter())
	svc := NewService(s, people, &seqGen{}, nil, nil)
	broken := NewService(NewStore(pool, outboxtest.Failing()), people, &seqGen{n: 100}, nil, nil)

	// Without its event, a change is not saved either.
	if _, err := broken.Send(ctx, 1, "lan", ""); !errors.Is(err, outboxtest.ErrSave) {
		t.Errorf("Send = %v, want the outbox error", err)
	}
	if id, err := svc.PendingRequest(ctx, 1, 2); err != nil || id != 0 {
		t.Errorf("pending after a failed send = %d, %v", id, err)
	}
	sent, err := svc.Send(ctx, 1, "lan", "")
	if err != nil {
		t.Fatal(err)
	}
	if id, err := svc.PendingRequest(ctx, 1, 2); err != nil || id != sent.Request.ID {
		t.Errorf("pending = %d, %v, want %d", id, err, sent.Request.ID)
	}
	if _, err := broken.Accept(ctx, 2, sent.Request.ID); !errors.Is(err, outboxtest.ErrSave) {
		t.Errorf("Accept = %v, want the outbox error", err)
	}
	if ok, err := s.AreFriends(ctx, 1, 2); err != nil || ok {
		t.Errorf("AreFriends after a failed accept = %v, %v", ok, err)
	}
	if _, err := svc.Accept(ctx, 2, sent.Request.ID); err != nil {
		t.Fatal(err)
	}
	const payload = `{"toUserId": "2", "requestId": "1", "fromUserId": "1"}`
	want := []string{"friend.request_sent " + payload, "friend.request_closed " + payload, "friend.request_accepted " + payload}
	if got := outboxtest.Saved(t, pool); !slices.Equal(got, want) {
		t.Errorf("events = %q, want %q", got, want)
	}

	if err := s.SaveEvent(ctx, "x", nil); err == nil {
		t.Error("an event was saved outside a transaction")
	}
}

// Sending the same request many times at once saves one request and one event.
func TestSimultaneousSends(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := testStore(t, 2)
	var wg sync.WaitGroup
	for id := int64(1); id <= 8; id++ {
		wg.Go(func() {
			err := s.InTx(ctx, func(tx repo) error {
				row, err := tx.InsertRequest(ctx, Request{ID: id, FromUserID: 1, ToUserID: 2, Status: StatusPending, CreatedAt: storeNow})
				if err != nil || row.ID != id {
					return err
				}
				return tx.SaveEvent(ctx, EventRequestSent, requestEvent(row))
			})
			if err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	var requests, events int
	if err := s.db.QueryRow(ctx, "SELECT (SELECT count(*) FROM friend_requests), (SELECT count(*) FROM outbox_events)").Scan(&requests, &events); err != nil {
		t.Fatal(err)
	}
	if requests != 1 || events != 1 {
		t.Errorf("requests = %d, events = %d, want 1 and 1", requests, events)
	}
}
