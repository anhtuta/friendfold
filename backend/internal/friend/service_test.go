package friend

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"github.com/anhtuta/friendfold/backend/internal/platform/ratelimit"
)

func testFriendService(t *testing.T) (*Service, *memRepo, *memPeople, *redis.Client) {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	repo := newMemRepo()
	people := newMemPeople()
	svc := NewService(repo, people, NoopEvents{}, &seqGen{}, ratelimit.New(rdb), nil)
	svc.now = func() time.Time {
		return time.Date(2026, 11, 30, 8, 0, 0, 0, time.UTC)
	}
	return svc, repo, people, rdb
}

func TestSendAcceptCreatesBothEdges(t *testing.T) {
	t.Parallel()
	svc, repo, people, _ := testFriendService(t)
	ctx := context.Background()
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	people.put(Person{ID: 2, Username: "lan", DisplayName: "Lan"})

	sent, err := svc.Send(ctx, 1, "Lan", "203.0.113.9")
	if err != nil {
		t.Fatal(err)
	}
	if !sent.Created || sent.Request.Status != StatusPending {
		t.Fatalf("%+v", sent)
	}
	accepted, err := svc.Accept(ctx, 2, sent.Request.ID)
	if err != nil {
		t.Fatal(err)
	}
	if accepted.Status != StatusAccepted {
		t.Fatalf("%+v", accepted)
	}
	ok, err := repo.AreFriends(ctx, 1, 2)
	if err != nil || !ok {
		t.Fatalf("1→2 friends=%v err=%v", ok, err)
	}
	ok, err = repo.AreFriends(ctx, 2, 1)
	if err != nil || !ok {
		t.Fatalf("2→1 friends=%v err=%v", ok, err)
	}
}

func TestSendIdempotentPending(t *testing.T) {
	t.Parallel()
	svc, _, people, _ := testFriendService(t)
	ctx := context.Background()
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	people.put(Person{ID: 2, Username: "lan", DisplayName: "Lan"})
	first, err := svc.Send(ctx, 1, "lan", "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.Send(ctx, 1, "lan", "")
	if err != nil {
		t.Fatal(err)
	}
	if second.Created || second.Request.ID != first.Request.ID {
		t.Fatalf("first=%+v second=%+v", first, second)
	}
}

func TestSendAutoAcceptsIncoming(t *testing.T) {
	t.Parallel()
	svc, repo, people, _ := testFriendService(t)
	ctx := context.Background()
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	people.put(Person{ID: 2, Username: "lan", DisplayName: "Lan"})
	sent, err := svc.Send(ctx, 2, "minh", "")
	if err != nil {
		t.Fatal(err)
	}
	out, err := svc.Send(ctx, 1, "lan", "")
	if err != nil {
		t.Fatal(err)
	}
	if out.Created || out.Request.Status != StatusAccepted || out.Request.ID != sent.Request.ID {
		t.Fatalf("%+v", out)
	}
	ok, _ := repo.AreFriends(ctx, 1, 2)
	if !ok {
		t.Fatal("expected friends")
	}
}

func TestSendSelfAndUnknown(t *testing.T) {
	t.Parallel()
	svc, _, people, _ := testFriendService(t)
	ctx := context.Background()
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	if _, err := svc.Send(ctx, 1, "minh", ""); !errors.Is(err, ErrValidation) {
		t.Fatalf("self: %v", err)
	}
	if _, err := svc.Send(ctx, 1, "ghost", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown: %v", err)
	}
}

func TestDeclineDoesNotCreateFriendship(t *testing.T) {
	t.Parallel()
	svc, repo, people, _ := testFriendService(t)
	ctx := context.Background()
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	people.put(Person{ID: 2, Username: "lan", DisplayName: "Lan"})
	sent, err := svc.Send(ctx, 1, "lan", "")
	if err != nil {
		t.Fatal(err)
	}
	declined, err := svc.Decline(ctx, 2, sent.Request.ID)
	if err != nil {
		t.Fatal(err)
	}
	if declined.Status != StatusDeclined {
		t.Fatalf("%+v", declined)
	}
	ok, _ := repo.AreFriends(ctx, 1, 2)
	if ok {
		t.Fatal("decline must not friend")
	}
}

func TestAcceptWrongPartyIsNotFound(t *testing.T) {
	t.Parallel()
	svc, _, people, _ := testFriendService(t)
	ctx := context.Background()
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	people.put(Person{ID: 2, Username: "lan", DisplayName: "Lan"})
	people.put(Person{ID: 3, Username: "an", DisplayName: "An"})
	sent, err := svc.Send(ctx, 1, "lan", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Accept(ctx, 3, sent.Request.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
	if _, err := svc.Cancel(ctx, 2, sent.Request.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cancel by recipient: %v", err)
	}
}

func TestAcceptIdempotent(t *testing.T) {
	t.Parallel()
	svc, repo, people, _ := testFriendService(t)
	ctx := context.Background()
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	people.put(Person{ID: 2, Username: "lan", DisplayName: "Lan"})
	sent, err := svc.Send(ctx, 1, "lan", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Accept(ctx, 2, sent.Request.ID); err != nil {
		t.Fatal(err)
	}
	again, err := svc.Accept(ctx, 2, sent.Request.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Status != StatusAccepted {
		t.Fatalf("%+v", again)
	}
	n, _ := repo.CountFriends(ctx, 1)
	if n != 1 {
		t.Fatalf("count=%d", n)
	}
}

func TestSendBlockedIsNotFound(t *testing.T) {
	t.Parallel()
	svc, repo, people, _ := testFriendService(t)
	ctx := context.Background()
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	people.put(Person{ID: 2, Username: "lan", DisplayName: "Lan"})
	repo.putBlock(2, 1, time.Now().UTC())
	if _, err := svc.Send(ctx, 1, "lan", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestPendingLimit(t *testing.T) {
	t.Parallel()
	svc, _, people, _ := testFriendService(t)
	ctx := context.Background()
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	for i := 0; i < PendingCap; i++ {
		id := int64(100 + i)
		name := "user" + itoa(i)
		people.put(Person{ID: id, Username: name, DisplayName: name})
		if _, err := svc.Send(ctx, 1, name, ""); err != nil {
			t.Fatalf("send %d: %v", i, err)
		}
	}
	people.put(Person{ID: 999, Username: "overflow", DisplayName: "Overflow"})
	if _, err := svc.Send(ctx, 1, "overflow", ""); !errors.Is(err, ErrPendingLimit) {
		t.Fatalf("got %v", err)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
