package post

import (
	"context"
	"errors"
	"testing"
)

// memLikes gives every post 3 likes, one of them by friendID.
type memLikes struct{ err error }

func (m *memLikes) LikesForPosts(_ context.Context, viewerID int64, ids []int64) (map[int64]Likes, error) {
	out := map[int64]Likes{}
	for _, id := range ids {
		out[id] = Likes{Count: 3, ByMe: viewerID == friendID}
	}
	return out, m.err
}

func TestPostsCarryLikes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFixture(t)
	likes := &memLikes{}
	f.svc.WithLikes(likes)
	p := f.create(t, "hi", "public")
	if p.Likes != (Likes{}) {
		t.Errorf("new post likes = %+v", p.Likes)
	}
	body := "edited"
	reads := map[string]func() (Post, error){
		"get": func() (Post, error) { return f.svc.Get(ctx, friendID, p.ID, "") },
		"profile": func() (Post, error) {
			return first(f.svc.ListByAuthor(ctx, friendID, "minh", "", 20, ""))
		},
		"feed": func() (Post, error) {
			return first(f.svc.ListForFeed(ctx, friendID, []int64{author}, "", 20))
		},
		"edit": func() (Post, error) { return f.svc.Update(ctx, author, p.ID, PatchInput{Body: &body}) },
	}
	for name, read := range reads {
		if got, err := read(); err != nil || got.Likes != (Likes{Count: 3, ByMe: name != "edit"}) {
			t.Errorf("%s: likes = %+v, %v", name, got.Likes, err)
		}
	}
	// Never shown as zero when the counts cannot be loaded.
	likes.err = errors.New("likes down")
	for name, read := range reads {
		if _, err := read(); !errors.Is(err, likes.err) {
			t.Errorf("%s with likes down: err = %v", name, err)
		}
	}
}

func first(page Page, err error) (Post, error) {
	if err != nil || len(page.Items) == 0 {
		return Post{}, err
	}
	return page.Items[0], nil
}
