package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/anhtuta/friendfold/backend/internal/post"
)

// comment adds a comment, or a reply when parent is not empty, and returns its
// ID.
func (f *feedFixture) comment(t *testing.T, user, postID int64, parent string) string {
	t.Helper()
	code, body := f.tryComment(t, user, postID, parent)
	var out struct{ ID string }
	if err := json.Unmarshal([]byte(body), &out); err != nil || code != http.StatusCreated {
		t.Fatalf("comment by %d = %d %s", user, code, body)
	}
	return out.ID
}

func (f *feedFixture) tryComment(t *testing.T, user, postID int64, parent string) (int, string) {
	t.Helper()
	body := `{"body":"hi"}`
	if parent != "" {
		body = fmt.Sprintf(`{"body":"hi","parentId":%q}`, parent)
	}
	return f.do(t, user, http.MethodPost, fmt.Sprintf("/v1/posts/%d/comments", postID), body)
}

// wantCount checks commentCount on the permalink, the feed and the profile of
// user1, who wrote the only post.
func (f *feedFixture) wantCount(t *testing.T, step string, viewer, postID int64, want int) {
	t.Helper()
	type counts struct{ CommentCount *int }
	var one counts
	_, body := f.do(t, viewer, http.MethodGet, fmt.Sprintf("/v1/posts/%d", postID), "")
	if err := json.Unmarshal([]byte(body), &one); err != nil || one.CommentCount == nil || *one.CommentCount != want {
		t.Errorf("%s: permalink = %s, want count %d", step, body, want)
	}
	for _, path := range []string{"/v1/feed", "/v1/users/user1/posts"} {
		var page struct{ Items []counts }
		_, body := f.do(t, viewer, http.MethodGet, path, "")
		if err := json.Unmarshal([]byte(body), &page); err != nil || len(page.Items) != 1 ||
			page.Items[0].CommentCount == nil || *page.Items[0].CommentCount != want {
			t.Errorf("%s: %s = %s, want count %d", step, path, body, want)
		}
	}
}

// Every write cell of the plan's permission table, plus people who cannot see
// the post.
func TestCommentWritePermissions(t *testing.T) {
	t.Parallel()
	f := newFeedFixture(t)
	const writer, commenter, pal, stranger, blocked int64 = 1, 2, 3, 4, 5
	for id := writer; id <= blocked; id++ {
		f.user(t, id)
	}
	f.befriend(t, writer, commenter)
	f.befriend(t, writer, pal)
	f.befriend(t, writer, blocked)
	f.block(t, writer, blocked)
	f.insert(t, 10, writer, post.PrivacyFriends, feedNow)
	parent := f.comment(t, commenter, 10, "")
	_, missing := f.do(t, pal, http.MethodDelete, "/v1/comments/999", "")

	cases := []struct {
		name                 string
		user                 int64
		create, edit, delete int
	}{
		{"signed out", 0, 401, 401, 401},
		{"comment author", commenter, 201, 200, 204},
		{"post author", writer, 201, 404, 204},
		{"friend", pal, 201, 404, 404},
		{"cannot see the post", stranger, 404, 404, 404},
		{"blocked by the post's author", blocked, 404, 404, 404},
	}
	for _, tc := range cases {
		check := func(what string, code int, body string, want int) {
			if code != want || (want == http.StatusNotFound && body != missing) {
				t.Errorf("%s: %s = %d %s, want %d", tc.name, what, code, body, want)
			}
		}
		code, body := f.tryComment(t, tc.user, 10, "")
		check("comment", code, body, tc.create)
		code, body = f.tryComment(t, tc.user, 10, parent)
		check("reply", code, body, tc.create)
		for _, under := range []string{"", parent} {
			id := f.comment(t, commenter, 10, under)
			code, body = f.do(t, tc.user, http.MethodPatch, "/v1/comments/"+id, `{"body":"new"}`)
			check("edit", code, body, tc.edit)
			code, body = f.do(t, tc.user, http.MethodDelete, "/v1/comments/"+id, "")
			check("delete", code, body, tc.delete)
		}
	}
}

func TestReplyParents(t *testing.T) {
	t.Parallel()
	f := newFeedFixture(t)
	const writer, a, b int64 = 1, 2, 3
	for id := writer; id <= b; id++ {
		f.user(t, id)
	}
	f.insert(t, 10, writer, post.PrivacyPublic, feedNow)
	f.insert(t, 11, writer, post.PrivacyPublic, feedNow)
	top := f.comment(t, a, 10, "")
	reply := f.comment(t, writer, 10, top)
	other := f.comment(t, a, 11, "")
	deleted := f.comment(t, a, 10, "")
	if code, body := f.do(t, a, http.MethodDelete, "/v1/comments/"+deleted, ""); code != http.StatusNoContent {
		t.Fatalf("delete = %d %s", code, body)
	}
	steps := []struct {
		name, parent string
		want         int
	}{
		{"live comment", top, 201},
		{"reply to a reply", reply, 400},
		{"deleted", deleted, 404},
		{"on another post", other, 404},
		{"missing", "999", 404},
		{"bad id", "abc", 404},
	}
	for _, s := range steps {
		if code, body := f.tryComment(t, b, 10, s.parent); code != s.want {
			t.Errorf("%s = %d %s, want %d", s.name, code, body, s.want)
		}
	}
}

// A comment hidden by a block cannot be answered, changed or deleted, and
// neither can the replies under it.
func TestCommentWritesRespectBlocks(t *testing.T) {
	t.Parallel()
	const writer, a, b, c int64 = 1, 2, 3, 4
	cases := []struct {
		name             string
		blocker, blocked int64
		// Who acts on a's comment, and on b's reply under it.
		user int64
		want int
	}{
		{"no block", 0, 0, b, 201},
		{"viewer blocked the author", b, a, b, 404},
		{"author blocked the viewer", a, b, b, 404},
		{"post's author blocked the author", writer, a, b, 404},
		{"author blocked the post's author", a, writer, b, 404},
		{"someone else's block", c, a, b, 201},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFeedFixture(t)
			for id := writer; id <= c; id++ {
				f.user(t, id)
			}
			f.insert(t, 10, writer, post.PrivacyPublic, feedNow)
			top := f.comment(t, a, 10, "")
			reply := f.comment(t, tc.user, 10, top)
			if tc.blocker != 0 {
				f.block(t, tc.blocker, tc.blocked)
			}
			if code, body := f.tryComment(t, tc.user, 10, top); code != tc.want {
				t.Errorf("reply = %d %s, want %d", code, body, tc.want)
			}
			change, remove := http.StatusOK, http.StatusNoContent
			if tc.want == http.StatusNotFound {
				change, remove = tc.want, tc.want
			}
			if code, body := f.do(t, tc.user, http.MethodPatch, "/v1/comments/"+reply, `{"body":"new"}`); code != change {
				t.Errorf("edit own reply = %d %s, want %d", code, body, change)
			}
			if code, body := f.do(t, tc.user, http.MethodDelete, "/v1/comments/"+reply, ""); code != remove {
				t.Errorf("delete own reply = %d %s, want %d", code, body, remove)
			}
			// Post authors can delete only what they can see.
			seen := http.StatusNoContent
			if tc.blocker == writer || tc.blocked == writer {
				seen = http.StatusNotFound
			}
			if code, body := f.do(t, writer, http.MethodDelete, "/v1/comments/"+top, ""); code != seen {
				t.Errorf("post author deletes = %d %s, want %d", code, body, seen)
			}
		})
	}
}

func TestCommentCountEverywhere(t *testing.T) {
	t.Parallel()
	f := newFeedFixture(t)
	for id := int64(1); id <= 3; id++ {
		f.user(t, id)
	}
	f.befriend(t, 1, 2)
	f.insert(t, 10, 1, post.PrivacyPublic, feedNow)
	f.wantCount(t, "no comments", 2, 10, 0)
	top := f.comment(t, 3, 10, "")
	reply := f.comment(t, 2, 10, top)
	f.wantCount(t, "comment and reply", 2, 10, 2)
	// Hidden comments still count, so the number is the same for everyone.
	f.block(t, 2, 3)
	f.wantCount(t, "hidden by a block", 2, 10, 2)
	if code, body := f.do(t, 1, http.MethodDelete, "/v1/comments/"+top, ""); code != http.StatusNoContent {
		t.Fatalf("delete = %d %s", code, body)
	}
	f.wantCount(t, "deleted, reply stays", 1, 10, 1)
	if code, body := f.do(t, 1, http.MethodDelete, "/v1/comments/"+reply, ""); code != http.StatusNoContent {
		t.Fatalf("delete reply = %d %s", code, body)
	}
	f.wantCount(t, "all deleted", 1, 10, 0)
	// Editing the post keeps its count.
	f.comment(t, 1, 10, "")
	var out struct{ CommentCount int }
	_, body := f.do(t, 1, http.MethodPatch, "/v1/posts/10", `{"body":"edited"}`)
	if err := json.Unmarshal([]byte(body), &out); err != nil || out.CommentCount != 1 {
		t.Errorf("edited post = %s, want count 1", body)
	}
}
