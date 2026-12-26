package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/anhtuta/friendfold/backend/internal/post"
)

// row inserts a comment directly, to choose its ID and time. parent 0 is a
// top-level comment.
func (f *feedFixture) row(t *testing.T, id, postID, author, parent int64, at time.Time) {
	t.Helper()
	ctx := context.Background()
	if _, err := f.pool.Exec(ctx, `INSERT INTO comments (id, post_id, author_id, parent_id, body, created_at)
		VALUES ($1, $2, $3, NULLIF($4::bigint, 0), 'text of ' || $1::bigint, $5)`, id, postID, author, parent, at); err != nil {
		t.Fatal(err)
	}
	if _, err := f.pool.Exec(ctx, "UPDATE comments SET reply_count = reply_count + 1 WHERE id = $1", parent); err != nil {
		t.Fatal(err)
	}
}

func (f *feedFixture) deleteRow(t *testing.T, id int64) {
	t.Helper()
	if _, err := f.pool.Exec(context.Background(), `WITH gone AS (UPDATE comments SET deleted_at = now() WHERE id = $1 RETURNING parent_id)
		UPDATE comments SET reply_count = reply_count - 1 WHERE id = (SELECT parent_id FROM gone)`, id); err != nil {
		t.Fatal(err)
	}
}

type commentPage struct {
	Items []struct {
		ID      string
		Deleted bool
		Replies *commentPage
	}
	NextCursor string
}

// outline writes a page like "3 2[21 22+] x1[11]": x is a placeholder, and +
// means more follow.
func (p commentPage) outline() string {
	parts := make([]string, 0, len(p.Items))
	for _, c := range p.Items {
		s := c.ID
		if c.Deleted {
			s = "x" + s
		}
		if c.Replies != nil && len(c.Replies.Items)+len(c.Replies.NextCursor) > 0 {
			s += "[" + c.Replies.outline() + "]"
		}
		parts = append(parts, s)
	}
	out := strings.Join(parts, " ")
	if p.NextCursor != "" {
		out += "+"
	}
	return out
}

func (f *feedFixture) comments(t *testing.T, viewer int64, path, cursor string, limit int) commentPage {
	t.Helper()
	code, body := f.do(t, viewer, http.MethodGet, fmt.Sprintf("%s?limit=%d&cursor=%s", path, limit, url.QueryEscape(cursor)), "")
	var page commentPage
	if err := json.Unmarshal([]byte(body), &page); err != nil || code != http.StatusOK {
		t.Fatalf("GET %s = %d %s", path, code, body)
	}
	return page
}

func (f *feedFixture) wantComments(t *testing.T, step string, viewer int64, want string) {
	t.Helper()
	if got := f.comments(t, viewer, "/v1/posts/10/comments", "", 50).outline(); got != want {
		t.Errorf("%s: viewer %d sees %q, want %q", step, viewer, got, want)
	}
}

func TestCommentsFollowPostVisibility(t *testing.T) {
	t.Parallel()
	f := newFeedFixture(t)
	const writer, pal, stranger, blocked int64 = 1, 2, 3, 4
	for id := writer; id <= blocked; id++ {
		f.user(t, id)
	}
	f.befriend(t, writer, pal)
	f.block(t, writer, blocked)
	f.insert(t, 10, writer, post.PrivacyPublic, feedNow)
	f.insert(t, 11, writer, post.PrivacyFriends, feedNow)
	f.insert(t, 12, writer, post.PrivacyOnlyMe, feedNow)
	for postID := int64(10); postID <= 12; postID++ {
		f.row(t, postID*10, postID, writer, 0, feedNow)
	}
	_, missing := f.do(t, pal, http.MethodGet, "/v1/posts/999/comments", "")
	visible := map[int64]int{0: 1, writer: 3, pal: 2, stranger: 1, blocked: 0} // of posts 10, 11, 12
	for viewer, n := range visible {
		for i := range 3 {
			for _, path := range []string{fmt.Sprintf("/v1/posts/%d/comments", 10+i), fmt.Sprintf("/v1/comments/%d/replies", (10+i)*10)} {
				code, body := f.do(t, viewer, http.MethodGet, path, "")
				if want := i < n; (code == http.StatusOK) != want || (!want && body != missing) {
					t.Errorf("viewer %d GET %s = %d %s, visible %v", viewer, path, code, body, want)
				}
			}
		}
	}
}

func TestCommentsHiddenByBlocks(t *testing.T) {
	t.Parallel()
	const writer, a, b, c int64 = 1, 2, 3, 4
	// 20 by a has replies by b and c; 30 by b has a reply by a.
	const all = "30[31] 20[21 22]"
	cases := []struct {
		blocker, blocked int64
		want             map[int64]string // viewer to outline; others see all
	}{
		{b, a, map[int64]string{b: "30", a: "20[22]"}},
		{a, b, map[int64]string{b: "30", a: "20[22]"}},
		{writer, a, map[int64]string{0: "30", writer: "30", b: "30", c: "30"}},
		{a, writer, map[int64]string{0: "30", writer: "30", b: "30", c: "30"}},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%d blocks %d", tc.blocker, tc.blocked), func(t *testing.T) {
			t.Parallel()
			f := newFeedFixture(t)
			for id := writer; id <= c; id++ {
				f.user(t, id)
			}
			f.insert(t, 10, writer, post.PrivacyPublic, feedNow)
			f.row(t, 20, 10, a, 0, feedNow)
			f.row(t, 21, 10, b, 20, feedNow)
			f.row(t, 22, 10, c, 20, feedNow)
			f.row(t, 30, 10, b, 0, feedNow)
			f.row(t, 31, 10, a, 30, feedNow)
			viewers := []int64{0, writer, a, b, c}
			if tc.blocker == writer || tc.blocked == writer {
				viewers = []int64{0, writer, b, c} // a cannot see the post
			}
			f.block(t, tc.blocker, tc.blocked)
			for _, viewer := range viewers {
				want, ok := tc.want[viewer]
				if !ok {
					want = all
				}
				f.wantComments(t, "blocked", viewer, want)
				// The replies list hides the same comments.
				code, body := f.do(t, viewer, http.MethodGet, "/v1/comments/20/replies", "")
				if hidden := !strings.Contains(want, "20"); hidden != (code == http.StatusNotFound) {
					t.Errorf("viewer %d replies = %d %s, hidden %v", viewer, code, body, hidden)
				}
			}
			if err := f.friends.DeleteBlock(context.Background(), tc.blocker, tc.blocked); err != nil {
				t.Fatal(err)
			}
			for _, viewer := range []int64{0, writer, a, b, c} {
				f.wantComments(t, "unblocked", viewer, all)
			}
		})
	}
}

func TestCommentPlaceholders(t *testing.T) {
	t.Parallel()
	f := newFeedFixture(t)
	for id := int64(1); id <= 3; id++ {
		f.user(t, id)
	}
	f.insert(t, 10, 1, post.PrivacyPublic, feedNow)
	f.row(t, 20, 10, 2, 0, feedNow)
	f.row(t, 21, 10, 3, 20, feedNow)
	f.row(t, 30, 10, 2, 0, feedNow)
	f.wantComments(t, "live", 0, "30 20[21]")
	f.deleteRow(t, 30)
	f.wantComments(t, "deleted without replies", 0, "20[21]")
	f.deleteRow(t, 20)
	f.wantComments(t, "deleted with a reply", 0, "x20[21]")
	_, body := f.do(t, 0, http.MethodGet, "/v1/posts/10/comments", "")
	if strings.Contains(body, "text of 20") || strings.Contains(body, "user2") ||
		!strings.Contains(body, `"deleted":true,"author":null,"body":null`) {
		t.Errorf("placeholder = %s", body)
	}
	if got := f.comments(t, 0, "/v1/comments/20/replies", "", 50).outline(); got != "21" {
		t.Errorf("replies under a placeholder = %q", got)
	}
	f.deleteRow(t, 21)
	f.wantComments(t, "last reply deleted", 0, "")
	if code, body := f.do(t, 0, http.MethodGet, "/v1/comments/20/replies", ""); code != http.StatusNotFound {
		t.Errorf("replies to a gone comment = %d %s", code, body)
	}
}

func TestCommentPaging(t *testing.T) {
	t.Parallel()
	f := newFeedFixture(t)
	f.user(t, 1)
	f.insert(t, 10, 1, post.PrivacyPublic, feedNow)
	// Every group of four shares a timestamp.
	var tops, replies []string
	for i := range int64(13) {
		at := feedNow.Add(time.Duration(i/4) * time.Microsecond)
		f.row(t, 100+i, 10, 1, 0, at)
		f.row(t, 200+i, 10, 1, 100, at)
		tops = append([]string{fmt.Sprint(100 + i)}, tops...)
		replies = append(replies, fmt.Sprint(200+i))
	}
	walk := func(path, cursor string, limit int) []string {
		var got []string
		for range 20 {
			page := f.comments(t, 1, path, cursor, limit)
			for _, c := range page.Items {
				got = append(got, c.ID)
			}
			if cursor = page.NextCursor; cursor == "" {
				break
			}
		}
		return got
	}
	for _, limit := range []int{1, 2, 3, 5, 13, 50} {
		if got := walk("/v1/posts/10/comments", "", limit); !slices.Equal(got, tops) {
			t.Errorf("limit %d: comments = %v, want %v", limit, got, tops)
		}
		if got := walk("/v1/comments/100/replies", "", limit); !slices.Equal(got, replies) {
			t.Errorf("limit %d: replies = %v, want %v", limit, got, replies)
		}
	}
	// The embedded replies continue in the replies list.
	page := f.comments(t, 1, "/v1/posts/10/comments", "", 50)
	first := page.Items[12].Replies
	if got := first.outline(); got != "200 201 202+" {
		t.Fatalf("embedded replies = %q", got)
	}
	if got := walk("/v1/comments/100/replies", first.NextCursor, 5); !slices.Equal(got, replies[3:]) {
		t.Errorf("after the embedded replies = %v, want %v", got, replies[3:])
	}
}

// A page whose comments are all hidden is empty, and the cursor still moves on.
func TestCommentPagesCanBeShort(t *testing.T) {
	t.Parallel()
	f := newFeedFixture(t)
	for id := int64(1); id <= 4; id++ {
		f.user(t, id)
	}
	f.insert(t, 10, 1, post.PrivacyPublic, feedNow)
	f.row(t, 20, 10, 1, 0, feedNow)
	f.row(t, 21, 10, 2, 0, feedNow) // blocked below
	f.row(t, 22, 10, 3, 0, feedNow) // deleted account
	for i := range int64(4) {
		f.row(t, 30+i, 10, 2, 20, feedNow)
	}
	f.block(t, 4, 2)
	if _, err := f.pool.Exec(context.Background(), "UPDATE users SET deleted_at = now() WHERE id = 3"); err != nil {
		t.Fatal(err)
	}
	page := f.comments(t, 4, "/v1/posts/10/comments", "", 2)
	if len(page.Items) != 0 || page.NextCursor == "" {
		t.Fatalf("first page = %q", page.outline())
	}
	page = f.comments(t, 4, "/v1/posts/10/comments", page.NextCursor, 2)
	if got := page.outline(); got != "20[+]" {
		t.Fatalf("second page = %q", got)
	}
	if got := f.comments(t, 4, "/v1/comments/20/replies", page.Items[0].Replies.NextCursor, 2).outline(); got != "" {
		t.Errorf("last replies = %q", got)
	}
}

func TestCommentQueryCount(t *testing.T) {
	t.Parallel()
	f := newFeedFixture(t)
	f.user(t, 1)
	f.insert(t, 10, 1, post.PrivacyPublic, feedNow)
	f.insert(t, 11, 1, post.PrivacyPublic, feedNow)
	f.row(t, 1, 10, 1, 0, feedNow)
	f.row(t, 2, 10, 1, 1, feedNow)
	for i := range int64(50) {
		f.user(t, 100+i)
	}
	for i := range int64(50) {
		f.row(t, 100+i, 11, 100+i, 0, feedNow)
		for n := range int64(4) {
			f.row(t, 1000+i*4+n, 11, 100+(i+n)%50, 100+i, feedNow)
		}
		f.row(t, 2000+i, 11, 100+i, 100, feedNow)
	}
	count := func(path string, items int) int32 {
		f.db.queries.Store(0)
		if page := f.comments(t, 120, path, "", 50); len(page.Items) != items {
			t.Fatalf("%s has %d items, want %d", path, len(page.Items), items)
		}
		return f.db.queries.Load()
	}
	for _, paths := range [][2]string{
		{"/v1/posts/10/comments", "/v1/posts/11/comments"},
		{"/v1/comments/1/replies", "/v1/comments/100/replies"},
	} {
		if one, fifty := count(paths[0], 1), count(paths[1], 50); one != fifty {
			t.Errorf("%s: 1 comment took %d queries, 50 took %d", paths[1], one, fifty)
		}
	}
}
