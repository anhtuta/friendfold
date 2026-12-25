package post

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"github.com/anhtuta/friendfold/backend/internal/platform/imaging"
	"github.com/anhtuta/friendfold/backend/internal/platform/ratelimit"
)

const (
	author    int64 = 1
	friendID  int64 = 2
	stranger  int64 = 3
	blocker   int64 = 4 // the author blocked this user
	blockee   int64 = 5 // this user blocked the author
	signedOut int64 = 0
)

var svcNow = time.Date(2026, 12, 13, 8, 0, 0, 0, time.UTC)

type fixture struct {
	svc     *Service
	repo    *memRepo
	friends *memFriends
	people  *memPeople
	events  *memEvents
	blobs   *memBlobs
	mr      *miniredis.Miniredis
}

const testMediaBase = "http://localhost:8080/v1/media"

func newFixture(t *testing.T) *fixture {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	f := &fixture{
		repo:    newMemRepo(),
		friends: newMemFriends(),
		people:  newMemPeople(),
		events:  &memEvents{},
		mr:      mr,
	}
	f.people.put(Person{ID: author, Username: "minh", DisplayName: "Minh"})
	f.people.put(Person{ID: friendID, Username: "lan", DisplayName: "Lan"})
	f.people.put(Person{ID: stranger, Username: "hoa", DisplayName: "Hoa"})
	f.people.put(Person{ID: blocker, Username: "khoa", DisplayName: "Khoa"})
	f.people.put(Person{ID: blockee, Username: "an", DisplayName: "An"})
	f.friends.befriend(author, friendID)
	f.friends.befriend(author, blocker) // a block wins over a friendship row
	f.friends.block(author, blocker)
	f.friends.block(blockee, author)
	f.blobs = newMemBlobs()
	f.svc = NewService(f.repo, f.friends, f.people, f.events, &seqGen{}, ratelimit.New(rdb), nil).
		WithMedia(f.blobs, imaging.NewProcessor(imaging.DefaultSlots, imaging.DefaultWait), testMediaBase)
	f.svc.now = func() time.Time { return svcNow }
	var tokens atomic.Int64
	f.svc.newToken = func() (string, error) {
		return fmt.Sprintf("%032x", tokens.Add(1)), nil
	}
	return f
}

func (f *fixture) create(t *testing.T, body, privacy string) Post {
	t.Helper()
	p, err := f.svc.Create(context.Background(), author, CreateInput{Body: body, Privacy: privacy})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	return p
}

func TestVisibility(t *testing.T) {
	t.Parallel()
	viewers := []struct {
		name string
		id   int64
		want map[string]bool
	}{
		{"signed out", signedOut, map[string]bool{"public": true}},
		{"stranger", stranger, map[string]bool{"public": true}},
		{"friend", friendID, map[string]bool{"public": true, "friends": true}},
		{"author", author, map[string]bool{"public": true, "friends": true, "onlyMe": true}},
		{"blocked by author", blocker, map[string]bool{}},
		{"blocked the author", blockee, map[string]bool{}},
	}
	for _, v := range viewers {
		for _, privacy := range []string{"public", "friends", "onlyMe"} {
			t.Run(v.name+"/"+privacy, func(t *testing.T) {
				t.Parallel()
				f := newFixture(t)
				p := f.create(t, "hello", privacy)
				ctx := context.Background()

				_, err := f.svc.Get(ctx, v.id, p.ID, "203.0.113.9")
				if v.want[privacy] && err != nil {
					t.Fatalf("Get: %v, want visible", err)
				}
				if !v.want[privacy] && !errors.Is(err, ErrNotFound) {
					t.Fatalf("Get err = %v, want ErrNotFound", err)
				}

				page, err := f.svc.ListByAuthor(ctx, v.id, "minh", "", 20, "203.0.113.9")
				if len(v.want) == 0 {
					if !errors.Is(err, ErrNotFound) {
						t.Fatalf("List err = %v, want ErrNotFound for a blocked pair", err)
					}
					return
				}
				if err != nil {
					t.Fatalf("List: %v", err)
				}
				if got := len(page.Items) == 1; got != v.want[privacy] {
					t.Fatalf("List visible = %v, want %v", got, v.want[privacy])
				}
			})
		}
	}
}

func TestGraphFailureNeverShowsPost(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.create(t, "hello", "public")
	f.friends.err = errGraphDown
	ctx := context.Background()
	if _, err := f.svc.Get(ctx, stranger, p.ID, ""); !errors.Is(err, errGraphDown) {
		t.Fatalf("Get err = %v, want the graph error", err)
	}
	if _, err := f.svc.ListByAuthor(ctx, stranger, "minh", "", 20, ""); !errors.Is(err, errGraphDown) {
		t.Fatalf("List err = %v, want the graph error", err)
	}
}

func TestCreateValidation(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		body     string
		privacy  string
		wantBody string
		wantPriv string
		wantErr  error
	}{
		{"defaults to friends", "  hi  ", "", "hi", PrivacyFriends, nil},
		{"public", "hi", "public", "hi", PrivacyPublic, nil},
		{"only me", "hi", "onlyMe", "hi", PrivacyOnlyMe, nil},
		{"stored spelling is not accepted", "hi", "only_me", "", "", ErrValidation},
		{"unknown privacy", "hi", "secret", "", "", ErrValidation},
		{"empty", "   \n\t ", "", "", "", ErrValidation},
		{"CRLF becomes LF", "a\r\nb\rc", "", "a\nb\nc", PrivacyFriends, nil},
		{"tabs and newlines kept", "a\tb\nc", "", "a\tb\nc", PrivacyFriends, nil},
		{"control character", "a\x00b", "", "", "", ErrValidation},
		{"5000 characters", strings.Repeat("ế", 5000), "", strings.Repeat("ế", 5000), PrivacyFriends, nil},
		{"5001 characters", strings.Repeat("a", 5001), "", "", "", ErrValidation},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			p, err := f.svc.Create(context.Background(), author, CreateInput{Body: tc.body, Privacy: tc.privacy})
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				if len(f.repo.posts) != 0 {
					t.Fatal("an invalid post was saved")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if p.Body != tc.wantBody || p.Privacy != tc.wantPriv || p.Author.Username != "minh" {
				t.Fatalf("post = %+v", p)
			}
		})
	}
}

func TestCreateRequiresUsername(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.people.put(Person{ID: 9, DisplayName: "No Name"})
	ctx := context.Background()
	if _, err := f.svc.Create(ctx, 9, CreateInput{Body: "hi"}); !errors.Is(err, ErrUsernameRequired) {
		t.Fatalf("no username err = %v", err)
	}
	// No profile row at all means no username either.
	if _, err := f.svc.Create(ctx, 10, CreateInput{Body: "hi"}); !errors.Is(err, ErrUsernameRequired) {
		t.Fatalf("no profile err = %v", err)
	}
}

func TestCreateRateLimits(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	ctx := context.Background()
	for i := 0; i < createHourLimit; i++ {
		f.create(t, "hi", "")
	}
	_, err := f.svc.Create(ctx, author, CreateInput{Body: "hi"})
	var rl RateLimitError
	if !errors.As(err, &rl) || rl.RetryAfter <= 0 {
		t.Fatalf("11th post err = %v, want a rate limit", err)
	}
	// Invalid requests do not use up the allowance.
	g := newFixture(t)
	for i := 0; i < 20; i++ {
		_, _ = g.svc.Create(ctx, author, CreateInput{Body: ""})
	}
	g.create(t, "still allowed", "")
}

// recLimiter records each check and denies the keys in deny.
type recLimiter struct {
	calls []string
	deny  map[string]bool
}

func (l *recLimiter) Allow(_ context.Context, key string, limit int, window time.Duration) (ratelimit.Result, error) {
	l.calls = append(l.calls, fmt.Sprintf("%s %d %s", key, limit, window))
	if l.deny[key] {
		return ratelimit.Result{RetryAfter: time.Hour}, nil
	}
	return ratelimit.Result{Allowed: true}, nil
}

func TestCreateChecksHourAndDayLimits(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	lim := &recLimiter{deny: map[string]bool{"rate:post:create:day:1": true}}
	f.svc.limiter = lim
	_, err := f.svc.Create(context.Background(), author, CreateInput{Body: "hi"})
	if !errors.Is(err, ErrRateLimited) {
		t.Fatalf("err = %v, want the daily limit", err)
	}
	want := []string{"rate:post:create:hour:1 10 1h0m0s", "rate:post:create:day:1 50 24h0m0s"}
	if !slices.Equal(lim.calls, want) {
		t.Fatalf("checks = %v, want %v", lim.calls, want)
	}
	if len(f.repo.posts) != 0 {
		t.Fatal("a rate-limited post was saved")
	}
}

func TestReadLimitKeys(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.create(t, "hi", "public")
	lim := &recLimiter{}
	f.svc.limiter = lim
	ctx := context.Background()
	_, _ = f.svc.Get(ctx, signedOut, p.ID, "203.0.113.9")
	_, _ = f.svc.Get(ctx, stranger, p.ID, "203.0.113.9")
	_, _ = f.svc.ListByAuthor(ctx, signedOut, "minh", "", 20, "203.0.113.9")
	want := []string{
		"rate:post:get:ip:203.0.113.9 120 15m0s",
		"rate:post:get:3 120 15m0s",
		"rate:post:get:ip:203.0.113.9 120 15m0s",
	}
	if !slices.Equal(lim.calls, want) {
		t.Fatalf("checks = %v, want %v", lim.calls, want)
	}
}

func TestUpdate(t *testing.T) {
	t.Parallel()
	str := func(s string) *string { return &s }

	t.Run("body change sets editedAt", func(t *testing.T) {
		t.Parallel()
		f := newFixture(t)
		p := f.create(t, "hi", "friends")
		ctx := context.Background()
		f.svc.now = func() time.Time { return svcNow.Add(time.Minute) }
		out, err := f.svc.Update(ctx, author, p.ID, PatchInput{Body: str("hi!")})
		if err != nil || out.Body != "hi!" || !out.EditedAt.Equal(svcNow.Add(time.Minute)) {
			t.Fatalf("out = %+v, %v", out, err)
		}
	})
	t.Run("privacy only leaves editedAt unset and applies at once", func(t *testing.T) {
		t.Parallel()
		f := newFixture(t)
		p := f.create(t, "hi", "public")
		ctx := context.Background()
		out, err := f.svc.Update(ctx, author, p.ID, PatchInput{Privacy: str("friends")})
		if err != nil || !out.EditedAt.IsZero() || out.Privacy != PrivacyFriends {
			t.Fatalf("out = %+v, %v", out, err)
		}
		if _, err := f.svc.Get(ctx, signedOut, p.ID, ""); !errors.Is(err, ErrNotFound) {
			t.Fatalf("signed-out Get after privacy change err = %v", err)
		}
		if got := f.events.names(); !slices.Equal(got, []string{"created", "privacy"}) {
			t.Fatalf("events = %v", got)
		}
	})
	t.Run("same body leaves editedAt unset", func(t *testing.T) {
		t.Parallel()
		f := newFixture(t)
		p := f.create(t, "hi", "public")
		ctx := context.Background()
		out, err := f.svc.Update(ctx, author, p.ID, PatchInput{Body: str("  hi ")})
		if err != nil || !out.EditedAt.IsZero() {
			t.Fatalf("out = %+v, %v", out, err)
		}
	})
	t.Run("validation", func(t *testing.T) {
		t.Parallel()
		f := newFixture(t)
		p := f.create(t, "hi", "public")
		ctx := context.Background()
		for _, in := range []PatchInput{{}, {Body: str("  ")}, {Privacy: str("everyone")}} {
			if _, err := f.svc.Update(ctx, author, p.ID, in); !errors.Is(err, ErrValidation) {
				t.Fatalf("Update(%+v) err = %v", in, err)
			}
		}
	})
	t.Run("only the author", func(t *testing.T) {
		t.Parallel()
		f := newFixture(t)
		p := f.create(t, "hi", "public")
		ctx := context.Background()
		for _, viewer := range []int64{friendID, stranger, blocker} {
			if _, err := f.svc.Update(ctx, viewer, p.ID, PatchInput{Body: str("x")}); !errors.Is(err, ErrNotFound) {
				t.Fatalf("viewer %d err = %v", viewer, err)
			}
		}
		if got, _ := f.repo.Live(ctx, p.ID); got.Body != "hi" {
			t.Fatalf("body changed to %q", got.Body)
		}
	})
}

func TestDelete(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	p := f.create(t, "hi", "public")
	if err := f.svc.Delete(ctx, friendID, p.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete by friend err = %v", err)
	}
	if err := f.svc.Delete(ctx, author, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Get(ctx, author, p.ID, ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get deleted err = %v", err)
	}
	page, err := f.svc.ListByAuthor(ctx, author, "minh", "", 20, "")
	if err != nil || len(page.Items) != 0 {
		t.Fatalf("timeline after delete = %+v, %v", page, err)
	}
	if err := f.svc.Delete(ctx, author, p.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete err = %v", err)
	}
	if got := f.events.names(); !slices.Equal(got, []string{"created", "deleted"}) {
		t.Fatalf("events = %v", got)
	}
}

func TestEventErrorDoesNotFailRequest(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.events.err = errors.New("feed down")
	f.create(t, "hi", "public")
}

func TestTimelinePaging(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	var ids []int64
	for i := 0; i < 5; i++ {
		// Posts 0–2 share a timestamp, so the id must break the tie.
		at := svcNow
		if i >= 3 {
			at = svcNow.Add(time.Duration(i) * time.Minute)
		}
		f.svc.now = func() time.Time { return at }
		ids = append(ids, f.create(t, "hi", "public").ID)
	}
	var got []int64
	cursor := ""
	for {
		page, err := f.svc.ListByAuthor(ctx, stranger, "MINH", cursor, 2, "")
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range page.Items {
			got = append(got, p.ID)
		}
		if page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	want := []int64{ids[4], ids[3], ids[2], ids[1], ids[0]}
	if !slices.Equal(got, want) {
		t.Fatalf("pages = %v, want %v", got, want)
	}
	if _, err := f.svc.ListByAuthor(ctx, stranger, "minh", "not-a-cursor", 2, ""); !errors.Is(err, ErrValidation) {
		t.Fatalf("bad cursor err = %v", err)
	}
	for _, name := range []string{"nobody", "x", "bad name!"} {
		if _, err := f.svc.ListByAuthor(ctx, stranger, name, "", 2, ""); !errors.Is(err, ErrNotFound) {
			t.Fatalf("username %q err = %v", name, err)
		}
	}
}
