package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"testing"
	"time"

	"github.com/anhtuta/friendfold/backend/internal/post"
)

type shown struct {
	ID, Type   string
	Actor      *struct{ ID string }
	ActorCount int
}

type shownPage struct {
	Items      []shown
	NextCursor string
}

func (f *feedFixture) notifications(t *testing.T, user int64, cursor string, limit int) shownPage {
	t.Helper()
	body := f.ok(t, user, http.MethodGet, fmt.Sprintf("/v1/notifications?limit=%d&cursor=%s", limit, url.QueryEscape(cursor)), "")
	var page shownPage
	if err := json.Unmarshal([]byte(body), &page); err != nil {
		t.Fatal(err)
	}
	return page
}

// wantShown checks the list as "type actor count". The actor is "-" when nobody
// can be named.
func (f *feedFixture) wantShown(t *testing.T, step string, user int64, want ...string) {
	t.Helper()
	var got []string
	for _, n := range f.notifications(t, user, "", 50).Items {
		actor := "-"
		if n.Actor != nil {
			actor = n.Actor.ID
		}
		got = append(got, fmt.Sprintf("%s %s %d", n.Type, actor, n.ActorCount))
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s: user %d sees %q, want %q", step, user, got, want)
	}
}

// A block hides notifications in either direction, even before the worker has
// removed them.
func TestListHidesBlockedPeople(t *testing.T) {
	t.Parallel()
	for _, pair := range [][2]int64{{writer, lan}, {lan, writer}} {
		t.Run(fmt.Sprintf("%d blocks %d", pair[0], pair[1]), func(t *testing.T) {
			t.Parallel()
			f := newNotifyFixture(t)
			f.comment(t, lan, 10, "")
			f.comment(t, hoa, 10, "")
			f.deliver(t)
			f.wantShown(t, "before", writer, "post_comment 3 1", "post_comment 2 1")
			f.block(t, pair[0], pair[1])
			f.wantShown(t, "blocked", writer, "post_comment 3 1")
			if page := f.notifications(t, writer, "", 1); len(page.Items) != 1 || page.NextCursor == "" {
				t.Errorf("first page = %+v", page)
			} else if page = f.notifications(t, writer, page.NextCursor, 1); len(page.Items) != 0 || page.NextCursor != "" {
				t.Errorf("last page = %+v, want it empty", page)
			}
		})
	}
}

func TestListHidesDeletedAccounts(t *testing.T) {
	t.Parallel()
	f := newNotifyFixture(t)
	f.comment(t, lan, 10, "")
	f.like(t, lan, 10)
	f.deliver(t)
	f.exec(t, "UPDATE users SET deleted_at = now() WHERE id = $1", lan)
	f.wantShown(t, "account deleted", writer, "post_like - 1")
}

func TestLikeNotificationNames(t *testing.T) {
	t.Parallel()
	f := newNotifyFixture(t)
	f.like(t, writer, 10) // never counted for its author
	f.like(t, lan, 10)
	f.like(t, hoa, 10)
	f.like(t, an, 10)
	f.deliver(t)
	f.wantShown(t, "three likes", writer, "post_like 4 3")
	f.block(t, writer, an)
	f.wantShown(t, "latest is blocked", writer, "post_like 3 3")
	f.block(t, hoa, writer)
	f.block(t, writer, lan)
	f.wantShown(t, "all blocked", writer, "post_like - 3")
	// The likes are gone, but the worker has not seen it yet.
	f.exec(t, "DELETE FROM reactions WHERE user_id <> 1")
	f.exec(t, "UPDATE reaction_counts SET like_count = 1")
	f.wantShown(t, "no likes left", writer)
}

func TestNotificationPaging(t *testing.T) {
	t.Parallel()
	f := newNotifyFixture(t)
	for range 13 {
		f.comment(t, lan, 10, "")
	}
	f.deliver(t)
	// Groups of four share a timestamp, so the ID must break the tie.
	f.exec(t, `UPDATE notifications AS n SET updated_at = $1::timestamptz + (o.rank / 4) * interval '1 microsecond'
		FROM (SELECT id, row_number() OVER (ORDER BY id) AS rank FROM notifications) AS o WHERE o.id = n.id`, feedNow)
	all := f.notifications(t, writer, "", 50)
	if len(all.Items) != 13 || all.NextCursor != "" {
		t.Fatalf("all = %+v", all)
	}
	for _, limit := range []int{1, 2, 3, 5} {
		var got []string
		cursor := ""
		for range len(all.Items) + 1 {
			page := f.notifications(t, writer, cursor, limit)
			for _, n := range page.Items {
				got = append(got, n.ID)
			}
			if cursor = page.NextCursor; cursor == "" {
				break
			}
		}
		if !slices.EqualFunc(got, all.Items, func(id string, n shown) bool { return id == n.ID }) {
			t.Errorf("limit %d: pages = %v", limit, got)
		}
	}
}

func TestUnreadCountStopsAt100(t *testing.T) {
	t.Parallel()
	f := newNotifyFixture(t)
	insert := func(from, to int) {
		f.exec(t, `INSERT INTO notifications (id, recipient_id, type, actor_id, created_at, updated_at)
			SELECT n, 1, 'friend_accept', 2, now(), now() FROM generate_series($1::int, $2::int) AS n`, from, to)
	}
	insert(1, 99)
	for _, want := range []string{`{"unreadCount":99}`, `{"unreadCount":100}`, `{"unreadCount":100}`} {
		if got := f.ok(t, writer, http.MethodGet, "/v1/notifications/unread-count", ""); got != want+"\n" {
			t.Errorf("count = %s, want %s", got, want)
		}
		n := f.count(t, "SELECT count(*) FROM notifications") + 1
		insert(n, n)
	}
}

func TestNotificationQueryCount(t *testing.T) {
	t.Parallel()
	f := newNotifyFixture(t)
	// writer gets one like and one comment, by one person. hoa gets 25 of each,
	// on different posts and by different people.
	f.like(t, lan, 10)
	f.comment(t, lan, 10, "")
	for i := range int64(25) {
		f.user(t, 100+i)
		f.insert(t, 200+i, hoa, post.PrivacyPublic, feedNow.Add(time.Duration(i)*time.Minute))
		f.like(t, 100+i, 200+i)
		f.comment(t, 100+i, 200+i, "")
	}
	f.deliver(t)
	queries := func(user int64, items int) int32 {
		f.db.queries.Store(0)
		if page := f.notifications(t, user, "", 50); len(page.Items) != items {
			t.Fatalf("user %d has %d items, want %d", user, len(page.Items), items)
		}
		return f.db.queries.Load()
	}
	if two, fifty := queries(writer, 2), queries(hoa, 50); two != fifty {
		t.Errorf("2 notifications took %d queries, 50 took %d", two, fifty)
	}
}
