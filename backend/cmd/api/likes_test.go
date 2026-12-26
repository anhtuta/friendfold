package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/anhtuta/friendfold/backend/internal/post"
)

// A like is allowed exactly when the post can be opened, and the refusal is the
// same as for a post that does not exist.
func TestLikeFollowsPostVisibility(t *testing.T) {
	t.Parallel()
	f := newFeedFixture(t)
	const writer, pal, stranger, blockedByWriter, blockedWriter int64 = 1, 2, 3, 4, 5
	for id := writer; id <= blockedWriter; id++ {
		f.user(t, id)
	}
	f.befriend(t, writer, pal)
	f.block(t, writer, blockedByWriter)
	f.block(t, blockedWriter, writer)
	f.insert(t, 10, writer, post.PrivacyPublic, feedNow)
	f.insert(t, 11, writer, post.PrivacyFriends, feedNow)
	f.insert(t, 12, writer, post.PrivacyOnlyMe, feedNow)
	_, missing := f.do(t, pal, http.MethodPut, "/v1/posts/999/like", "")

	visible := map[int64]int{writer: 3, pal: 2, stranger: 1} // of posts 10, 11, 12
	for user := writer; user <= blockedWriter; user++ {
		for i := range 3 {
			path := fmt.Sprintf("/v1/posts/%d", 10+i)
			want := http.StatusNotFound
			if i < visible[user] {
				want = http.StatusOK
			}
			if code, _ := f.do(t, user, http.MethodGet, path, ""); code != want {
				t.Errorf("user %d GET %s = %d, want %d", user, path, code, want)
			}
			for _, method := range []string{http.MethodPut, http.MethodDelete} {
				code, body := f.do(t, user, method, path+"/like", "")
				if code != want || (want == http.StatusNotFound && body != missing) {
					t.Errorf("user %d %s %s/like = %d %s, want %d", user, method, path, code, body, want)
				}
			}
		}
	}
}

func TestLikesAreTheSameEverywhere(t *testing.T) {
	t.Parallel()
	f := newFeedFixture(t)
	for id := int64(1); id <= 3; id++ {
		f.user(t, id)
	}
	f.befriend(t, 1, 2)
	f.insert(t, 10, 1, post.PrivacyPublic, feedNow)
	for _, user := range []int64{2, 3} {
		if code, body := f.do(t, user, http.MethodPut, "/v1/posts/10/like", ""); code != http.StatusOK {
			t.Fatalf("like = %d %s", code, body)
		}
	}
	type counts struct {
		LikeCount int
		LikedByMe bool
	}
	for viewer, byMe := range map[int64]bool{1: false, 2: true} {
		want := counts{2, byMe}
		var one counts
		_, body := f.do(t, viewer, http.MethodGet, "/v1/posts/10", "")
		if err := json.Unmarshal([]byte(body), &one); err != nil || one != want {
			t.Errorf("viewer %d permalink = %s, want %+v", viewer, body, want)
		}
		for _, path := range []string{"/v1/feed", "/v1/users/user1/posts"} {
			var page struct{ Items []counts }
			_, body := f.do(t, viewer, http.MethodGet, path, "")
			if err := json.Unmarshal([]byte(body), &page); err != nil || len(page.Items) != 1 || page.Items[0] != want {
				t.Errorf("viewer %d %s = %s, want %+v", viewer, path, body, want)
			}
		}
	}
}

func TestProfileQueryCount(t *testing.T) {
	t.Parallel()
	f := newFeedFixture(t)
	f.user(t, 1)
	f.user(t, 2)
	f.insert(t, 10, 1, post.PrivacyPublic, feedNow)
	for i := range int64(50) {
		f.insert(t, 100+i, 2, post.PrivacyPublic, feedNow)
	}
	count := func(username string) int32 {
		f.db.queries.Store(0)
		if code, body := f.do(t, 0, http.MethodGet, "/v1/users/"+username+"/posts?limit=50", ""); code != http.StatusOK {
			t.Fatalf("posts = %d %s", code, body)
		}
		return f.db.queries.Load()
	}
	if one, fifty := count("user1"), count("user2"); one != fifty {
		t.Errorf("1 post took %d queries, 50 took %d", one, fifty)
	}
}
