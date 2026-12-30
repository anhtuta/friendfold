package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/anhtuta/friendfold/backend/internal/auth"
	"github.com/anhtuta/friendfold/backend/internal/comment"
	"github.com/anhtuta/friendfold/backend/internal/feed"
	"github.com/anhtuta/friendfold/backend/internal/friend"
	"github.com/anhtuta/friendfold/backend/internal/notification"
	"github.com/anhtuta/friendfold/backend/internal/platform/dbtest"
	httpx "github.com/anhtuta/friendfold/backend/internal/platform/http"
	"github.com/anhtuta/friendfold/backend/internal/platform/outbox"
	"github.com/anhtuta/friendfold/backend/internal/platform/session"
	"github.com/anhtuta/friendfold/backend/internal/post"
	"github.com/anhtuta/friendfold/backend/internal/profile"
	"github.com/anhtuta/friendfold/backend/internal/reaction"
)

var feedNow = time.Date(2026, 12, 13, 8, 0, 0, 0, time.UTC)

const testOrigin = "http://web.test"

// feedFixture runs the feed, posts, likes, comments, friends and notifications
// over the real modules and Postgres.
type feedFixture struct {
	pool    *pgxpool.Pool
	db      *countingDB
	friends *friend.Store
	friend  *friend.Service
	posts   *post.Store
	post    *post.Service
	sess    *session.Store
	ids     testIDs
	notify  *notification.Service
	// notifyDeps makes more instances of notify.
	notifyDeps notification.Deps
	redis      *miniredis.Miniredis
	other      http.Handler // every route except notifications
	h          http.Handler
}

// testIDs counts up from 1001.
type testIDs struct{ n atomic.Int64 }

func (i *testIDs) Next(context.Context) (int64, error) { return 1000 + i.n.Add(1), nil }

func newFeedFixture(t *testing.T) *feedFixture {
	t.Helper()
	pool := dbtest.New(t)
	db := &countingDB{DBTX: pool}
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	people := friendPeople{profiles: profile.NewStore(db), users: auth.NewStore(db)}
	txDB := countingTxDB{countingDB: db, TxDB: pool}
	f := &feedFixture{pool: pool, db: db, sess: session.NewStore(rdb), redis: mr}
	events := outbox.NewWriter(&f.ids)
	f.friends = friend.NewStore(txDB, events)
	f.posts = post.NewStore(txDB, events)
	f.friend = friend.NewService(f.friends, people, &f.ids, nil, nil)
	f.post = post.NewService(f.posts, f.friend, postPeople{people: people}, nil, nil, nil, nil)
	likes := reaction.NewStore(txDB, events)
	comments := comment.NewStore(txDB, events)
	f.post.WithLikes(likes).WithComments(comments)
	f.notifyDeps = notification.Deps{
		Store: notification.NewStore(db), Posts: f.post, Friends: f.friend, Likes: likes, Comments: comments,
		People: postPeople{people: people}, IDs: &f.ids,
	}
	f.notify = notification.NewService(f.notifyDeps)
	r := chi.NewRouter()
	friend.NewHandler(f.friend, f.sess, testOrigin).Mount(r)
	post.NewHandler(f.post, f.sess, testOrigin).Mount(r)
	reaction.NewHandler(reaction.NewService(likes, f.post, postPeople{people: people}, nil, nil), f.sess, testOrigin).Mount(r)
	comment.NewHandler(comment.NewService(comments, f.post, f.friend, postPeople{people: people}, &f.ids, nil, nil), f.sess, testOrigin).Mount(r)
	feed.NewHandler(feed.NewService(f.friend, f.post, nil, nil), f.sess, "http://media.test").Mount(r)
	f.other = r
	f.useNotify(f.notify)
	return f
}

// useNotify makes the API and the worker use svc for notifications.
func (f *feedFixture) useNotify(svc *notification.Service) {
	f.notify = svc
	r := chi.NewRouter()
	notification.NewHandler(svc, f.sess, testOrigin).Mount(r)
	r.Mount("/", f.other)
	f.h = r
}

func (f *feedFixture) user(t *testing.T, id int64) {
	t.Helper()
	ctx := context.Background()
	dbtest.InsertUser(t, f.pool, id, fmt.Sprintf("user%d@example.com", id))
	s := profile.NewStore(f.pool)
	if _, err := s.Upsert(ctx, id, feedNow); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateUsername(ctx, id, fmt.Sprintf("user%d", id), feedNow); err != nil {
		t.Fatal(err)
	}
}

func (f *feedFixture) befriend(t *testing.T, a, b int64) {
	t.Helper()
	for _, pair := range [][2]int64{{a, b}, {b, a}} {
		if err := f.friends.InsertFriendship(context.Background(), pair[0], pair[1], feedNow); err != nil {
			t.Fatal(err)
		}
	}
}

func (f *feedFixture) block(t *testing.T, blocker, blocked int64) {
	t.Helper()
	if _, err := f.friends.InsertBlock(context.Background(), blocker, blocked, feedNow); err != nil {
		t.Fatal(err)
	}
}

// do sends one request as viewer (0 is signed out) and returns the response.
func (f *feedFixture) do(t *testing.T, viewer int64, method, path, body string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Origin", testOrigin)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if viewer != 0 {
		sid, err := f.sess.Create(context.Background(), session.Record{UserID: viewer, UserAgent: "t", IP: "127.0.0.1"})
		if err != nil {
			t.Fatal(err)
		}
		req.AddCookie(&http.Cookie{Name: httpx.SessionCookieName, Value: sid})
	}
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func (f *feedFixture) insert(t *testing.T, id, author int64, privacy string, at time.Time) post.Post {
	t.Helper()
	p, err := f.posts.Insert(context.Background(), post.Post{ID: id, AuthorID: author, Body: "hi", Privacy: privacy, CreatedAt: at})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// page returns one page of viewer's feed as post IDs.
func (f *feedFixture) page(t *testing.T, viewer int64, cursor string, limit int) ([]int64, string) {
	t.Helper()
	code, raw := f.do(t, viewer, http.MethodGet, fmt.Sprintf("/v1/feed?limit=%d&cursor=%s", limit, url.QueryEscape(cursor)), "")
	if code != http.StatusOK {
		t.Fatalf("feed = %d %s", code, raw)
	}
	var body struct {
		Items      []struct{ ID string }
		NextCursor string
	}
	if err := json.Unmarshal([]byte(raw), &body); err != nil {
		t.Fatal(err)
	}
	ids := make([]int64, 0, len(body.Items))
	for _, item := range body.Items {
		id, err := strconv.ParseInt(item.ID, 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	return ids, body.NextCursor
}

func (f *feedFixture) want(t *testing.T, step string, viewer int64, want ...int64) {
	t.Helper()
	if got, _ := f.page(t, viewer, "", 50); !slices.Equal(got, want) {
		t.Errorf("%s: feed = %v, want %v", step, got, want)
	}
}

func TestFeedVisibility(t *testing.T) {
	t.Parallel()
	f := newFeedFixture(t)
	const viewer, pal, stranger, blockedByViewer, blockedViewer int64 = 1, 2, 3, 4, 5
	authors := []int64{viewer, pal, stranger, blockedByViewer, blockedViewer}
	for _, id := range authors {
		f.user(t, id)
	}
	f.befriend(t, viewer, pal)
	// A block wins over a friendship row left behind.
	f.befriend(t, viewer, blockedByViewer)
	f.befriend(t, viewer, blockedViewer)
	f.block(t, viewer, blockedByViewer)
	f.block(t, blockedViewer, viewer)
	// Post IDs are author*10 + 0 public, 1 friends, 2 only me.
	for _, author := range authors {
		for i, privacy := range []string{post.PrivacyPublic, post.PrivacyFriends, post.PrivacyOnlyMe} {
			f.insert(t, author*10+int64(i), author, privacy, feedNow)
		}
	}
	got, next := f.page(t, viewer, "", 50)
	if next != "" {
		t.Errorf("next cursor = %q on the last page", next)
	}
	visible := map[int64]bool{10: true, 11: true, 12: true, 20: true, 21: true}
	for _, author := range authors {
		for i := range int64(3) {
			id := author*10 + i
			if slices.Contains(got, id) != visible[id] {
				t.Errorf("post %d in feed = %v, want %v", id, !visible[id], visible[id])
			}
		}
	}
}

func TestFeedFollowsChanges(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFeedFixture(t)
	for id := int64(1); id <= 3; id++ {
		f.user(t, id)
	}
	f.insert(t, 20, 2, post.PrivacyFriends, feedNow)
	kept := f.insert(t, 21, 2, post.PrivacyPublic, feedNow.Add(time.Minute))
	f.insert(t, 30, 3, post.PrivacyFriends, feedNow.Add(2*time.Minute))
	f.insert(t, 10, 1, post.PrivacyFriends, feedNow.Add(3*time.Minute))
	f.want(t, "no friends", 1, 10)

	// Older posts appear at their original dates.
	f.befriend(t, 1, 2)
	f.befriend(t, 1, 3)
	f.want(t, "new friends", 1, 10, 30, 21, 20)

	if _, err := f.posts.SoftDelete(ctx, 20, 2, feedNow); err != nil {
		t.Fatal(err)
	}
	f.want(t, "deleted", 1, 10, 30, 21)

	kept.Privacy, kept.UpdatedAt = post.PrivacyOnlyMe, feedNow.Add(time.Hour)
	if _, err := f.posts.Update(ctx, kept); err != nil {
		t.Fatal(err)
	}
	f.want(t, "made private", 1, 10, 30)
	kept.Privacy, kept.Body, kept.EditedAt = post.PrivacyFriends, "edited", feedNow.Add(time.Hour)
	if _, err := f.posts.Update(ctx, kept); err != nil {
		t.Fatal(err)
	}
	f.want(t, "edited, same place", 1, 10, 30, 21)

	if err := f.friend.Unfriend(ctx, 1, 2); err != nil {
		t.Fatal(err)
	}
	f.want(t, "unfriended", 1, 10, 30)

	if _, err := f.friend.Block(ctx, 3, "user1"); err != nil {
		t.Fatal(err)
	}
	f.want(t, "blocked by a friend", 1, 10)
}

func TestFeedPaging(t *testing.T) {
	t.Parallel()
	f := newFeedFixture(t)
	for id := int64(1); id <= 3; id++ {
		f.user(t, id)
	}
	f.befriend(t, 1, 2)
	f.befriend(t, 1, 3)
	// Every group of four posts shares a timestamp, across authors.
	var want []int64
	for i := int64(0); i < 13; i++ {
		id := 100 + i
		f.insert(t, id, i%3+1, post.PrivacyFriends, feedNow.Add(time.Duration(i/4)*time.Microsecond))
		want = append([]int64{id}, want...)
	}
	for _, limit := range []int{1, 2, 3, 5} {
		var got []int64
		cursor := ""
		for range len(want) + 1 {
			ids, next := f.page(t, 1, cursor, limit)
			got = append(got, ids...)
			if cursor = next; cursor == "" {
				break
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("limit %d: pages = %v, want %v", limit, got, want)
		}
	}
}

// A page can be short when an author is gone, and the cursor still moves on.
func TestFeedSkipsDeletedAuthors(t *testing.T) {
	t.Parallel()
	f := newFeedFixture(t)
	for id := int64(1); id <= 2; id++ {
		f.user(t, id)
	}
	f.befriend(t, 1, 2)
	f.insert(t, 10, 1, post.PrivacyFriends, feedNow)
	f.insert(t, 20, 2, post.PrivacyFriends, feedNow.Add(time.Minute))
	f.insert(t, 21, 2, post.PrivacyFriends, feedNow.Add(2*time.Minute))
	if _, err := f.pool.Exec(context.Background(), "UPDATE users SET deleted_at = now() WHERE id = 2"); err != nil {
		t.Fatal(err)
	}
	ids, next := f.page(t, 1, "", 2)
	if len(ids) != 0 || next == "" {
		t.Fatalf("first page = %v, cursor %q", ids, next)
	}
	if ids, next = f.page(t, 1, next, 2); !slices.Equal(ids, []int64{10}) || next != "" {
		t.Fatalf("second page = %v, cursor %q", ids, next)
	}
}

func TestFeedQueryCount(t *testing.T) {
	t.Parallel()
	f := newFeedFixture(t)
	// User 1 has one friend. User 100 has 49, so 50 authors with themselves.
	for id := int64(1); id <= 2; id++ {
		f.user(t, id)
	}
	f.befriend(t, 1, 2)
	f.insert(t, 1, 1, post.PrivacyFriends, feedNow)
	for id := int64(100); id < 150; id++ {
		f.user(t, id)
		f.insert(t, id, id, post.PrivacyFriends, feedNow)
		if id > 100 {
			f.befriend(t, 100, id)
		}
	}
	for viewer, posts := range map[int64]int{1: 1, 100: 50} {
		f.db.queries.Store(0)
		ids, _ := f.page(t, viewer, "", 50)
		if n := f.db.queries.Load(); n != 7 || len(ids) != posts {
			t.Errorf("%d posts took %d queries, want %d posts and 7 queries", len(ids), n, posts)
		}
	}
}
