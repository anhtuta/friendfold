package friend

import (
	"context"
	"errors"
	"slices"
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
	svc := NewService(repo, people, &seqGen{}, ratelimit.New(rdb), nil)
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
	svc, repo, people, _ := testFriendService(t)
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
	if want := []string{"friend.request_sent 1→2"}; !slices.Equal(repo.events, want) {
		t.Errorf("events = %v, want %v", repo.events, want)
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

func TestUnfriendIsSymmetric(t *testing.T) {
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
	if err := svc.Unfriend(ctx, 1, 2); err != nil {
		t.Fatal(err)
	}
	ok, _ := repo.AreFriends(ctx, 1, 2)
	if ok {
		t.Fatal("1→2 still friends")
	}
	ok, _ = repo.AreFriends(ctx, 2, 1)
	if ok {
		t.Fatal("2→1 still friends")
	}
	if err := svc.Unfriend(ctx, 1, 2); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second unfriend: %v", err)
	}
}

func TestRelationshipStates(t *testing.T) {
	t.Parallel()
	svc, _, people, _ := testFriendService(t)
	ctx := context.Background()
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	people.put(Person{ID: 2, Username: "lan", DisplayName: "Lan"})
	self, err := svc.Relationship(ctx, 1, "minh")
	if err != nil || self.Status != RelSelf {
		t.Fatalf("%+v %v", self, err)
	}
	none, err := svc.Relationship(ctx, 1, "lan")
	if err != nil || none.Status != RelNone {
		t.Fatalf("%+v %v", none, err)
	}
	sent, err := svc.Send(ctx, 1, "lan", "")
	if err != nil {
		t.Fatal(err)
	}
	out, err := svc.Relationship(ctx, 1, "lan")
	if err != nil || out.Status != RelOutgoing || !out.HasRequest {
		t.Fatalf("%+v %v", out, err)
	}
	in, err := svc.Relationship(ctx, 2, "minh")
	if err != nil || in.Status != RelIncoming {
		t.Fatalf("%+v %v", in, err)
	}
	if _, err := svc.Accept(ctx, 2, sent.Request.ID); err != nil {
		t.Fatal(err)
	}
	fr, err := svc.Relationship(ctx, 1, "lan")
	if err != nil || fr.Status != RelFriends || fr.FriendCount != 1 {
		t.Fatalf("%+v %v", fr, err)
	}
}

func TestFriendsCursorStableWhenNewerAdded(t *testing.T) {
	t.Parallel()
	svc, _, people, _ := testFriendService(t)
	ctx := context.Background()
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	now := time.Date(2026, 11, 30, 8, 0, 0, 0, time.UTC)
	for i := 0; i < 3; i++ {
		id := int64(10 + i)
		name := "user" + itoa(i)
		people.put(Person{ID: id, Username: name, DisplayName: name})
		svc.now = func() time.Time { return now.Add(time.Duration(i) * time.Minute) }
		sent, err := svc.Send(ctx, 1, name, "")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := svc.Accept(ctx, id, sent.Request.ID); err != nil {
			t.Fatal(err)
		}
	}
	page1, err := svc.ListMine(ctx, 1, "", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(page1.Items) != 2 || page1.NextCursor == "" || page1.FriendCount != 3 {
		t.Fatalf("%+v", page1)
	}
	people.put(Person{ID: 99, Username: "newer", DisplayName: "Newer"})
	svc.now = func() time.Time { return now.Add(10 * time.Minute) }
	sent, err := svc.Send(ctx, 1, "newer", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Accept(ctx, 99, sent.Request.ID); err != nil {
		t.Fatal(err)
	}
	page2, err := svc.ListMine(ctx, 1, page1.NextCursor, 2)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int64]bool{}
	for _, item := range page1.Items {
		seen[item.ID] = true
	}
	for _, item := range page2.Items {
		if seen[item.ID] {
			t.Fatalf("duplicate %d", item.ID)
		}
	}
	if len(page2.Items) != 1 {
		t.Fatalf("page2=%+v", page2)
	}
}

func TestBlockRemovesGraphAndHides(t *testing.T) {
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
	item, err := svc.Block(ctx, 1, "lan")
	if err != nil {
		t.Fatal(err)
	}
	if item.Username != "lan" {
		t.Fatalf("%+v", item)
	}
	ok, _ := repo.AreFriends(ctx, 1, 2)
	if ok {
		t.Fatal("still friends")
	}
	ok, _ = repo.AreFriends(ctx, 2, 1)
	if ok {
		t.Fatal("reverse still friends")
	}
	rel, err := svc.Relationship(ctx, 1, "lan")
	if err != nil || rel.Status != RelBlocked {
		t.Fatalf("%+v %v", rel, err)
	}
	if _, err := svc.Relationship(ctx, 2, "minh"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("blocked-by-them relationship: %v", err)
	}
	if _, err := svc.ListOfUser(ctx, 2, "minh", "", 20); !errors.Is(err, ErrNotFound) {
		t.Fatalf("blocked list: %v", err)
	}
	if _, err := svc.Send(ctx, 2, "minh", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("send after block: %v", err)
	}
	again, err := svc.Block(ctx, 1, "lan")
	if err != nil {
		t.Fatal(err)
	}
	if !again.BlockedAt.Equal(item.BlockedAt) {
		t.Fatalf("idempotent %v vs %v", again.BlockedAt, item.BlockedAt)
	}
	if err := svc.Unblock(ctx, 1, 2); err != nil {
		t.Fatal(err)
	}
	ok, _ = repo.AreFriends(ctx, 1, 2)
	if ok {
		t.Fatal("unblocked restored friendship")
	}
	none, err := svc.Relationship(ctx, 1, "lan")
	if err != nil || none.Status != RelNone {
		t.Fatalf("after unblock %+v %v", none, err)
	}
	if _, err := svc.Send(ctx, 1, "lan", ""); err != nil {
		t.Fatalf("send after unblock: %v", err)
	}
}

func TestBlockCancelsPending(t *testing.T) {
	t.Parallel()
	svc, _, people, _ := testFriendService(t)
	ctx := context.Background()
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	people.put(Person{ID: 2, Username: "lan", DisplayName: "Lan"})
	if _, err := svc.Send(ctx, 1, "lan", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Block(ctx, 2, "minh"); err != nil {
		t.Fatal(err)
	}
	out, err := svc.ListRequests(ctx, 1, BoxOutgoing, "", 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Items) != 0 {
		t.Fatalf("outgoing %+v", out)
	}
	in, err := svc.ListRequests(ctx, 2, BoxIncoming, "", 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(in.Items) != 0 {
		t.Fatalf("incoming %+v", in)
	}
}

func TestBlockSelf(t *testing.T) {
	t.Parallel()
	svc, _, people, _ := testFriendService(t)
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	if _, err := svc.Block(context.Background(), 1, "minh"); !errors.Is(err, ErrValidation) {
		t.Fatalf("got %v", err)
	}
}

func TestBlockWhenTheyBlockedMe(t *testing.T) {
	t.Parallel()
	svc, _, people, _ := testFriendService(t)
	ctx := context.Background()
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	people.put(Person{ID: 2, Username: "lan", DisplayName: "Lan"})
	if _, err := svc.Block(ctx, 2, "minh"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Block(ctx, 1, "lan"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestListBlocks(t *testing.T) {
	t.Parallel()
	svc, _, people, _ := testFriendService(t)
	ctx := context.Background()
	people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
	people.put(Person{ID: 2, Username: "lan", DisplayName: "Lan"})
	people.put(Person{ID: 3, Username: "tuan", DisplayName: "Tuan"})
	if _, err := svc.Block(ctx, 1, "lan"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Block(ctx, 1, "tuan"); err != nil {
		t.Fatal(err)
	}
	page, err := svc.ListBlocks(ctx, 1, "", 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 {
		t.Fatalf("%+v", page)
	}
	if err := svc.Unblock(ctx, 1, 99); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unblock missing: %v", err)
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

func TestEventsWhenRequestsEnd(t *testing.T) {
	t.Parallel()
	const sent, closed = "friend.request_sent 1→2", "friend.request_closed 1→2"
	cases := map[string]struct {
		act  func(context.Context, *Service, int64) error
		want []string
	}{
		"accept": {func(ctx context.Context, s *Service, id int64) error { _, err := s.Accept(ctx, 2, id); return err },
			[]string{sent, closed, "friend.request_accepted 1→2"}},
		"request back": {func(ctx context.Context, s *Service, _ int64) error { _, err := s.Send(ctx, 2, "minh", ""); return err },
			[]string{sent, closed, "friend.request_accepted 1→2"}},
		"decline": {func(ctx context.Context, s *Service, id int64) error { _, err := s.Decline(ctx, 2, id); return err }, []string{sent, closed}},
		"cancel":  {func(ctx context.Context, s *Service, id int64) error { _, err := s.Cancel(ctx, 1, id); return err }, []string{sent, closed}},
		"block":   {func(ctx context.Context, s *Service, _ int64) error { _, err := s.Block(ctx, 2, "minh"); return err }, []string{sent, "friend.blocked 2→1"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			svc, repo, people, _ := testFriendService(t)
			people.put(Person{ID: 1, Username: "minh", DisplayName: "Minh"})
			people.put(Person{ID: 2, Username: "lan", DisplayName: "Lan"})
			res, err := svc.Send(ctx, 1, "lan", "")
			if err != nil {
				t.Fatal(err)
			}
			if err := tc.act(ctx, svc, res.Request.ID); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(repo.events, tc.want) {
				t.Errorf("events = %v, want %v", repo.events, tc.want)
			}
		})
	}
}
