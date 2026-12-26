package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/anhtuta/friendfold/backend/internal/platform/outbox"
	"github.com/anhtuta/friendfold/backend/internal/post"
)

// People in the notification tests. All of them exist after newNotifyFixture;
// writer wrote public post 10 and friends-only post 11.
const (
	writer int64 = iota + 1
	lan
	hoa
	an
)

func newNotifyFixture(t *testing.T) *feedFixture {
	t.Helper()
	f := newFeedFixture(t)
	for id := writer; id <= an; id++ {
		f.user(t, id)
	}
	f.insert(t, 10, writer, post.PrivacyPublic, feedNow)
	f.insert(t, 11, writer, post.PrivacyFriends, feedNow)
	return f
}

// ok sends a request that must succeed, and returns the response.
func (f *feedFixture) ok(t *testing.T, user int64, method, path, body string) string {
	t.Helper()
	code, out := f.do(t, user, method, path, body)
	if code < 200 || code > 299 {
		t.Fatalf("user %d %s %s = %d %s", user, method, path, code, out)
	}
	return out
}

func (f *feedFixture) like(t *testing.T, user, postID int64) {
	t.Helper()
	f.ok(t, user, http.MethodPut, fmt.Sprintf("/v1/posts/%d/like", postID), "")
}

// request sends a friend request and returns its path.
func (f *feedFixture) request(t *testing.T, from, to int64) string {
	t.Helper()
	var out struct{ ID string }
	body := f.ok(t, from, http.MethodPost, "/v1/friend-requests", fmt.Sprintf(`{"username":"user%d"}`, to))
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	return "/v1/friend-requests/" + out.ID
}

// runWorker handles the events that are due, like an API that just started.
func (f *feedFixture) runWorker(t *testing.T) {
	t.Helper()
	w := outbox.NewWorker(f.pool, f.notify.Handlers(), slog.New(slog.DiscardHandler))
	if err := w.RunDue(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// deliver runs the worker and checks that every event succeeded.
func (f *feedFixture) deliver(t *testing.T) {
	t.Helper()
	f.runWorker(t)
	if n := f.count(t, "SELECT count(*) FROM outbox_events"); n != 0 {
		t.Fatalf("%d events failed", n)
	}
}

func (f *feedFixture) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := f.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (f *feedFixture) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := f.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

// stored lists a user's rows as "type actor post", latest activity first. The
// actor of a like is 0, as is the post of a friend notification.
func (f *feedFixture) stored(t *testing.T, user int64) []string {
	t.Helper()
	rows, err := f.pool.Query(context.Background(), `
		SELECT concat_ws(' ', type, COALESCE(actor_id, 0), COALESCE(post_id, 0))
		FROM notifications WHERE recipient_id = $1 ORDER BY updated_at DESC, id DESC`, user)
	if err != nil {
		t.Fatal(err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func (f *feedFixture) wantStored(t *testing.T, step string, want map[int64][]string) {
	t.Helper()
	for user := writer; user <= an; user++ {
		if got := f.stored(t, user); !slices.Equal(got, want[user]) {
			t.Errorf("%s: user %d has %q, want %q", step, user, got, want[user])
		}
	}
}

func TestNotificationRecipients(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		act  func(*testing.T, *feedFixture)
		want map[int64][]string
	}{
		{"friend request", func(t *testing.T, f *feedFixture) { f.request(t, lan, hoa) },
			map[int64][]string{hoa: {"friend_request 2 0"}}},
		{"like", func(t *testing.T, f *feedFixture) { f.like(t, lan, 10) },
			map[int64][]string{writer: {"post_like 0 10"}}},
		{"comment", func(t *testing.T, f *feedFixture) { f.comment(t, lan, 10, "") },
			map[int64][]string{writer: {"post_comment 2 10"}}},
		{"own like, comment and reply", func(t *testing.T, f *feedFixture) {
			f.like(t, writer, 10)
			f.comment(t, writer, 10, f.comment(t, writer, 10, ""))
		}, nil},
		{"reply to a third person", func(t *testing.T, f *feedFixture) {
			parent := f.comment(t, lan, 10, "")
			f.deliver(t)
			f.exec(t, "DELETE FROM notifications")
			f.comment(t, hoa, 10, parent)
		}, map[int64][]string{writer: {"post_comment 3 10"}, lan: {"comment_reply 3 10"}}},
		{"reply to the post's author", func(t *testing.T, f *feedFixture) {
			f.comment(t, lan, 10, f.comment(t, writer, 10, ""))
		}, map[int64][]string{writer: {"comment_reply 2 10"}}},
		{"post's author replies", func(t *testing.T, f *feedFixture) {
			parent := f.comment(t, lan, 10, "")
			f.deliver(t)
			f.exec(t, "DELETE FROM notifications")
			f.comment(t, writer, 10, parent)
		}, map[int64][]string{lan: {"comment_reply 1 10"}}},
		{"reply to yourself", func(t *testing.T, f *feedFixture) {
			parent := f.comment(t, lan, 10, "")
			f.deliver(t)
			f.exec(t, "DELETE FROM notifications")
			f.comment(t, lan, 10, parent)
		}, map[int64][]string{writer: {"post_comment 2 10"}}},
		{"parent's author can no longer see the post", func(t *testing.T, f *feedFixture) {
			f.befriend(t, writer, lan)
			f.befriend(t, writer, hoa)
			parent := f.comment(t, lan, 11, "")
			f.deliver(t)
			f.exec(t, "DELETE FROM notifications")
			f.ok(t, lan, http.MethodDelete, "/v1/friends/1", "")
			f.comment(t, hoa, 11, parent)
		}, map[int64][]string{writer: {"post_comment 3 11"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newNotifyFixture(t)
			tc.act(t, f)
			f.deliver(t)
			f.wantStored(t, tc.name, tc.want)
		})
	}
}

func TestAcceptNotifiesTheSender(t *testing.T) {
	t.Parallel()
	for name, accept := range map[string]func(*testing.T, *feedFixture, string){
		"accept": func(t *testing.T, f *feedFixture, path string) { f.ok(t, hoa, http.MethodPost, path+"/accept", "") },
		// A request in the other direction accepts the first one.
		"request back": func(t *testing.T, f *feedFixture, _ string) { f.request(t, hoa, lan) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newNotifyFixture(t)
			accept(t, f, f.request(t, lan, hoa))
			f.deliver(t)
			f.wantStored(t, name, map[int64][]string{lan: {"friend_accept 3 0"}})
		})
	}
}

func TestSimultaneousLikesShareOneNotification(t *testing.T) {
	t.Parallel()
	const people = 50
	f := newNotifyFixture(t)
	for i := range int64(people) {
		f.user(t, 100+i)
	}
	var wg sync.WaitGroup
	for i := range int64(people) {
		wg.Go(func() {
			if code, body := f.do(t, 100+i, http.MethodPut, "/v1/posts/10/like", ""); code != http.StatusOK {
				t.Errorf("like = %d %s", code, body)
			}
		})
	}
	// Two replicas pick up events while the likes come in.
	for range 2 {
		wg.Go(func() { f.runWorker(t) })
	}
	wg.Wait()
	f.deliver(t)
	f.wantStored(t, "50 likes", map[int64][]string{writer: {"post_like 0 10"}})
}

func TestNewLikeRenewsTheNotification(t *testing.T) {
	t.Parallel()
	f := newNotifyFixture(t)
	f.like(t, lan, 10)
	f.comment(t, lan, 10, "")
	f.deliver(t)
	f.wantStored(t, "like, then comment", map[int64][]string{writer: {"post_comment 2 10", "post_like 0 10"}})
	f.exec(t, "UPDATE notifications SET read_at = now()")
	before := f.count(t, "SELECT id FROM notifications WHERE type = 'post_like'")

	f.like(t, hoa, 10)
	f.deliver(t)
	f.wantStored(t, "another like", map[int64][]string{writer: {"post_like 0 10", "post_comment 2 10"}})
	if n := f.count(t, "SELECT count(*) FROM notifications WHERE read_at IS NULL AND id = $1", before); n != 1 {
		t.Error("the like notification was replaced or is still read")
	}
	// Liking again changes nothing.
	f.exec(t, "UPDATE notifications SET read_at = now()")
	f.like(t, hoa, 10)
	f.deliver(t)
	if n := f.count(t, "SELECT count(*) FROM notifications WHERE read_at IS NULL"); n != 0 {
		t.Error("a repeated like marked something unread")
	}
}

// Events wait for the worker, so stopping the API right after an action, or a
// failure in this module, only delays the notification.
func TestNotificationsSurviveFailures(t *testing.T) {
	t.Parallel()
	f := newNotifyFixture(t)
	f.exec(t, "ALTER TABLE notifications RENAME TO broken")
	f.like(t, lan, 10)
	f.comment(t, lan, 10, "")
	f.request(t, lan, hoa)
	f.runWorker(t)
	if n := f.count(t, "SELECT count(*) FROM outbox_events WHERE attempts = 1"); n != 3 {
		t.Fatalf("%d events wait for a retry, want 3", n)
	}
	f.exec(t, "ALTER TABLE broken RENAME TO notifications")
	f.exec(t, "UPDATE outbox_events SET next_attempt_at = now()")
	f.deliver(t)
	f.wantStored(t, "after the restart", map[int64][]string{
		writer: {"post_comment 2 10", "post_like 0 10"}, hoa: {"friend_request 2 0"},
	})
}

// Each cause is gone before the worker sees its event.
func TestLateEventsCreateNothing(t *testing.T) {
	t.Parallel()
	block := func(t *testing.T, f *feedFixture) {
		f.ok(t, writer, http.MethodPost, "/v1/blocks", `{"username":"user2"}`)
	}
	cases := map[string]func(*testing.T, *feedFixture){
		"request cancelled": func(t *testing.T, f *feedFixture) {
			f.ok(t, lan, http.MethodPost, f.request(t, lan, writer)+"/cancel", "")
		},
		"request declined": func(t *testing.T, f *feedFixture) {
			f.ok(t, writer, http.MethodPost, f.request(t, lan, writer)+"/decline", "")
		},
		"unliked": func(t *testing.T, f *feedFixture) {
			f.like(t, lan, 10)
			f.ok(t, lan, http.MethodDelete, "/v1/posts/10/like", "")
		},
		"comment deleted": func(t *testing.T, f *feedFixture) {
			f.ok(t, lan, http.MethodDelete, "/v1/comments/"+f.comment(t, lan, 10, ""), "")
		},
		"post deleted": func(t *testing.T, f *feedFixture) {
			f.like(t, lan, 10)
			f.comment(t, lan, 10, "")
			f.ok(t, writer, http.MethodDelete, "/v1/posts/10", "")
		},
		"blocked": func(t *testing.T, f *feedFixture) {
			f.request(t, lan, writer)
			f.like(t, lan, 10)
			f.comment(t, lan, 10, "")
			block(t, f)
		},
		"accepted, then blocked": func(t *testing.T, f *feedFixture) {
			f.ok(t, lan, http.MethodPost, f.request(t, writer, lan)+"/accept", "")
			block(t, f)
		},
	}
	for name, act := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newNotifyFixture(t)
			act(t, f)
			f.deliver(t)
			f.wantStored(t, name, nil)
		})
	}
}

// Asking again after a declined request notifies again, in the same row.
func TestSecondFriendRequest(t *testing.T) {
	t.Parallel()
	f := newNotifyFixture(t)
	first := f.request(t, lan, hoa)
	f.deliver(t)
	f.exec(t, "UPDATE notifications SET read_at = now()")
	f.ok(t, hoa, http.MethodPost, first+"/decline", "")
	f.request(t, lan, hoa)
	f.deliver(t)
	f.wantStored(t, "asked again", map[int64][]string{hoa: {"friend_request 2 0"}})
	if n := f.count(t, "SELECT count(*) FROM notifications WHERE read_at IS NULL"); n != 1 {
		t.Error("the second request is not unread")
	}
}

func TestNotificationsAreRemovedWithTheirCause(t *testing.T) {
	t.Parallel()
	// setup returns the second half, which runs after the first was delivered.
	type half func(*testing.T, *feedFixture)
	unlike := func(t *testing.T, f *feedFixture, user int64) {
		f.ok(t, user, http.MethodDelete, "/v1/posts/10/like", "")
	}
	answer := func(user int64, how string) func(*testing.T, *feedFixture) half {
		return func(t *testing.T, f *feedFixture) half {
			path := f.request(t, lan, hoa)
			return func(t *testing.T, f *feedFixture) { f.ok(t, user, http.MethodPost, path+how, "") }
		}
	}
	accepted := map[int64][]string{lan: {"friend_accept 3 0"}}
	cases := []struct {
		name  string
		setup func(*testing.T, *feedFixture) half
		want  map[int64][]string
	}{
		{"accept", answer(hoa, "/accept"), accepted},
		{"decline", answer(hoa, "/decline"), nil},
		{"cancel", answer(lan, "/cancel"), nil},
		{"request in the other direction", func(t *testing.T, f *feedFixture) half {
			f.request(t, lan, hoa)
			return func(t *testing.T, f *feedFixture) { f.request(t, hoa, lan) }
		}, accepted},
		{"last unlike", func(t *testing.T, f *feedFixture) half {
			f.like(t, lan, 10)
			f.like(t, writer, 10) // your own like does not keep it
			return func(t *testing.T, f *feedFixture) { unlike(t, f, lan) }
		}, nil},
		{"one unlike of two", func(t *testing.T, f *feedFixture) half {
			f.like(t, lan, 10)
			f.like(t, hoa, 10)
			return func(t *testing.T, f *feedFixture) { unlike(t, f, hoa) }
		}, map[int64][]string{writer: {"post_like 0 10"}}},
		{"delete a reply", func(t *testing.T, f *feedFixture) half {
			reply := f.comment(t, hoa, 10, f.comment(t, lan, 10, ""))
			return func(t *testing.T, f *feedFixture) { f.ok(t, hoa, http.MethodDelete, "/v1/comments/"+reply, "") }
		}, map[int64][]string{writer: {"post_comment 2 10"}}},
		{"delete a post", func(t *testing.T, f *feedFixture) half {
			f.like(t, lan, 10)
			f.comment(t, hoa, 10, f.comment(t, lan, 10, ""))
			f.insert(t, 12, writer, post.PrivacyPublic, feedNow)
			f.like(t, lan, 12)
			return func(t *testing.T, f *feedFixture) { f.ok(t, writer, http.MethodDelete, "/v1/posts/10", "") }
		}, map[int64][]string{writer: {"post_like 0 12"}}},
		{"unfriend keeps the acceptance", func(t *testing.T, f *feedFixture) half {
			f.ok(t, hoa, http.MethodPost, f.request(t, lan, hoa)+"/accept", "")
			return func(t *testing.T, f *feedFixture) { f.ok(t, lan, http.MethodDelete, "/v1/friends/3", "") }
		}, accepted},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newNotifyFixture(t)
			change := tc.setup(t, f)
			f.deliver(t)
			change(t, f)
			f.deliver(t)
			f.wantStored(t, tc.name, tc.want)
		})
	}
}

func TestBlockRemovesNotificationsBothWays(t *testing.T) {
	t.Parallel()
	for _, unblock := range []bool{false, true} {
		t.Run(fmt.Sprintf("unblocked at once: %v", unblock), func(t *testing.T) {
			t.Parallel()
			f := newNotifyFixture(t)
			f.insert(t, 20, lan, post.PrivacyPublic, feedNow)
			f.comment(t, lan, 10, "")
			f.request(t, lan, writer)
			f.comment(t, writer, 20, "")
			f.comment(t, hoa, 10, "")
			f.comment(t, hoa, 20, "")
			f.deliver(t)
			f.ok(t, writer, http.MethodPost, "/v1/blocks", `{"username":"user2"}`)
			want := map[int64][]string{writer: {"post_comment 3 10"}, lan: {"post_comment 3 20"}}
			if unblock {
				f.ok(t, writer, http.MethodDelete, "/v1/blocks/2", "")
				// Newer than the block, so it stays.
				f.comment(t, lan, 10, "")
				want[writer] = []string{"post_comment 2 10", "post_comment 3 10"}
			}
			f.deliver(t)
			f.wantStored(t, "blocked", want)
		})
	}
}

// A "liked" event that failed runs again after the like is gone.
func TestLateLikeDoesNotComeBack(t *testing.T) {
	t.Parallel()
	f := newNotifyFixture(t)
	f.like(t, lan, 10)
	f.exec(t, "UPDATE outbox_events SET next_attempt_at = now() + interval '1 hour'")
	f.ok(t, lan, http.MethodDelete, "/v1/posts/10/like", "")
	f.runWorker(t)
	if got := f.count(t, "SELECT count(*) FROM outbox_events WHERE type = 'post.liked'"); got != 1 {
		t.Fatalf("%d liked events wait, want 1", got)
	}
	f.exec(t, "UPDATE outbox_events SET next_attempt_at = now()")
	f.deliver(t)
	f.wantStored(t, "late like", nil)
}

// One person likes a post at the moment the only other like is removed.
func TestLikeDuringTheLastUnlike(t *testing.T) {
	t.Parallel()
	f := newNotifyFixture(t)
	liker, other := lan, hoa
	f.like(t, liker, 10)
	f.deliver(t)
	for round := range 20 {
		var wg sync.WaitGroup
		for user, method := range map[int64]string{liker: http.MethodDelete, other: http.MethodPut} {
			wg.Go(func() {
				if code, body := f.do(t, user, method, "/v1/posts/10/like", ""); code != http.StatusOK {
					t.Errorf("%s = %d %s", method, code, body)
				}
			})
		}
		wg.Go(func() { f.runWorker(t) })
		wg.Wait()
		f.deliver(t)
		f.wantStored(t, fmt.Sprintf("round %d", round), map[int64][]string{writer: {"post_like 0 10"}})
		liker, other = other, liker
	}
}
