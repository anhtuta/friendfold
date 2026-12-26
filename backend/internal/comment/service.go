// Package comment owns comments on posts, their replies, and their counts.
package comment

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/anhtuta/friendfold/backend/internal/platform/plaintext"
	"github.com/anhtuta/friendfold/backend/internal/platform/ratelimit"
	"github.com/anhtuta/friendfold/backend/internal/post"
)

const (
	// MaxBodyRunes is the longest comment, in Unicode code points.
	MaxBodyRunes = 2000

	// firstReplies is how many replies come with each top-level comment.
	firstReplies = 3

	createLimit  = 30
	createWindow = time.Hour
	editLimit    = 60
	readLimit    = 120
	shortWindow  = 15 * time.Minute
)

// Missing and hidden comments are post.ErrNotFound, and bad input is a
// post.ValidationError, as for posts.
var (
	ErrUnauthenticated  = errors.New("comment: unauthenticated")
	ErrUsernameRequired = errors.New("comment: username required")
	ErrRateLimited      = errors.New("comment: rate limited")
)

// RateLimitError is a 429 with Retry-After.
type RateLimitError struct {
	RetryAfter time.Duration
}

func (e RateLimitError) Error() string {
	return fmt.Sprintf("comment: rate limited, retry after %s", e.RetryAfter)
}
func (e RateLimitError) Unwrap() error { return ErrRateLimited }

// Comment is one comments row, plus its author once loaded.
type Comment struct {
	ID       int64
	PostID   int64
	AuthorID int64
	Author   post.Person
	// ParentID is 0 for a top-level comment.
	ParentID   int64
	Body       string
	ReplyCount int
	CreatedAt  time.Time
	// EditedAt is zero when the text never changed.
	EditedAt time.Time
	// DeletedAt is zero for a live comment.
	DeletedAt time.Time
	// Replies is set only on top-level comments, when listed or just created.
	Replies *Page
}

// Page is a cursor page of comments or replies.
type Page struct {
	Items      []Comment
	NextCursor string
}

// Posts answers whether a user can see a post. post.Service implements it.
type Posts interface {
	// VisibleAuthor returns the author of a post viewerID may see, or
	// post.ErrNotFound.
	VisibleAuthor(ctx context.Context, viewerID, postID int64) (int64, error)
}

// Blocks finds blocks between users. friend.Service implements it.
type Blocks interface {
	// BlockedAmong returns which of otherIDs are in a block with userID, in
	// either direction.
	BlockedAmong(ctx context.Context, userID int64, otherIDs []int64) (map[int64]bool, error)
}

// People resolves author cards. Implemented over profile + auth in cmd/api.
// ByIDs omits users who no longer exist.
type People interface {
	ByIDs(ctx context.Context, ids []int64) (map[int64]post.Person, error)
}

// Created is one new comment or reply, for Events.
type Created struct {
	CommentID    int64
	PostID       int64
	PostAuthorID int64
	AuthorID     int64
	// ParentID and ParentAuthorID are 0 for a top-level comment.
	ParentID       int64
	ParentAuthorID int64
}

// Events lets notifications (08) follow comments. Errors are logged, never
// returned to the client.
type Events interface {
	CommentCreated(ctx context.Context, c Created) error
}

// NoopEvents ignores every event.
type NoopEvents struct{}

func (NoopEvents) CommentCreated(context.Context, Created) error { return nil }

type idGen interface {
	Next(ctx context.Context) (int64, error)
}

type limiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (ratelimit.Result, error)
}

// Service is the comment use-case layer.
type Service struct {
	repo    repo
	posts   Posts
	blocks  Blocks
	people  People
	events  Events
	ids     idGen
	limiter limiter
	logger  *slog.Logger
	now     func() time.Time
}

// NewService wires dependencies. events, limiter, and logger may be nil.
func NewService(repo repo, posts Posts, blocks Blocks, people People, events Events, ids idGen, limiter limiter, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	if events == nil {
		events = NoopEvents{}
	}
	return &Service{
		repo: repo, posts: posts, blocks: blocks, people: people, events: events,
		ids: ids, limiter: limiter, logger: logger, now: time.Now,
	}
}

// Create adds a comment by userID, or a reply when parentID is not 0.
func (s *Service) Create(ctx context.Context, userID, postID, parentID int64, rawBody string) (Comment, error) {
	if userID == 0 {
		return Comment{}, ErrUnauthenticated
	}
	body, err := normalizeBody(rawBody)
	if err != nil {
		return Comment{}, err
	}
	postAuthorID, err := s.posts.VisibleAuthor(ctx, userID, postID)
	if err != nil {
		return Comment{}, err
	}
	people, err := s.people.ByIDs(ctx, []int64{userID})
	if err != nil {
		return Comment{}, fmt.Errorf("comment author: %w", err)
	}
	author := people[userID]
	// No profile row yet means no username yet.
	if author.Username == "" {
		return Comment{}, ErrUsernameRequired
	}
	var parent Comment
	if parentID != 0 {
		if parent, err = s.parent(ctx, userID, postID, postAuthorID, parentID); err != nil {
			return Comment{}, err
		}
	}
	// Only valid requests count toward the limit.
	if err := s.hit(ctx, "create", userID, createLimit, createWindow); err != nil {
		return Comment{}, err
	}
	id, err := s.ids.Next(ctx)
	if err != nil {
		return Comment{}, fmt.Errorf("comment id: %w", err)
	}
	c, err := s.repo.Insert(ctx, Comment{
		ID: id, PostID: postID, AuthorID: userID, ParentID: parentID, Body: body, CreatedAt: s.now().UTC(),
	})
	if err != nil {
		return Comment{}, err
	}
	c.Author = author
	if parentID == 0 {
		c.Replies = &Page{}
	}
	if err := s.events.CommentCreated(ctx, Created{
		CommentID: c.ID, PostID: postID, PostAuthorID: postAuthorID, AuthorID: userID,
		ParentID: parentID, ParentAuthorID: parent.AuthorID,
	}); err != nil {
		s.logger.Error("comment event",
			slog.Int64("comment_id", c.ID), slog.Int64("user_id", userID), slog.String("error", err.Error()))
	}
	return c, nil
}

// parent loads the comment a reply answers. Everything the viewer cannot see
// is not found before the reply-to-a-reply rule applies.
func (s *Service) parent(ctx context.Context, viewerID, postID, postAuthorID, id int64) (Comment, error) {
	c, err := s.live(ctx, id)
	if err != nil {
		return Comment{}, err
	}
	if c.PostID != postID {
		return Comment{}, post.ErrNotFound
	}
	if c, err = s.shown(ctx, viewerID, postAuthorID, c); err != nil {
		return Comment{}, err
	}
	if c.ParentID != 0 {
		return Comment{}, post.ValidationError{Msg: "a reply cannot be replied to"}
	}
	return c, nil
}

// List is a page of a post's top-level comments, newest first, each with its
// first replies. viewerID 0 is signed out. Hidden comments are left out after
// the page is read, so it can be short while NextCursor is still set.
func (s *Service) List(ctx context.Context, viewerID, postID int64, cursor string, limit int32, ip string) (Page, error) {
	if err := s.hitRead(ctx, viewerID, ip); err != nil {
		return Page{}, err
	}
	postAuthorID, err := s.posts.VisibleAuthor(ctx, viewerID, postID)
	if err != nil {
		return Page{}, err
	}
	after, err := parseCursor(cursor)
	if err != nil {
		return Page{}, err
	}
	rows, err := s.repo.ListTop(ctx, postID, after, limit+1)
	if err != nil {
		return Page{}, err
	}
	page := newPage(rows, int(limit))
	if len(page.Items) == 0 {
		return page, nil
	}
	parentIDs := make([]int64, 0, len(page.Items))
	for _, c := range page.Items {
		parentIDs = append(parentIDs, c.ID)
	}
	replies, err := s.repo.FirstReplies(ctx, parentIDs, firstReplies+1)
	if err != nil {
		return Page{}, err
	}
	authors, err := s.visibleAuthors(ctx, viewerID, postAuthorID, append(replies, page.Items...))
	if err != nil {
		return Page{}, err
	}
	byParent := make(map[int64][]Comment, len(page.Items))
	for _, r := range replies {
		byParent[r.ParentID] = append(byParent[r.ParentID], r)
	}
	page.Items = keep(page.Items, authors)
	for i, c := range page.Items {
		thread := newPage(byParent[c.ID], firstReplies)
		thread.Items = keep(thread.Items, authors)
		page.Items[i].Replies = &thread
	}
	return page, nil
}

// ListReplies is a page of replies to a top-level comment, oldest first. Like
// List, it can be short while NextCursor is still set.
func (s *Service) ListReplies(ctx context.Context, viewerID, id int64, cursor string, limit int32, ip string) (Page, error) {
	if err := s.hitRead(ctx, viewerID, ip); err != nil {
		return Page{}, err
	}
	parent, err := s.repo.Get(ctx, id)
	if err != nil {
		return Page{}, err
	}
	// A deleted comment exists only as a placeholder above its replies.
	if parent.ParentID != 0 || (!parent.DeletedAt.IsZero() && parent.ReplyCount == 0) {
		return Page{}, post.ErrNotFound
	}
	postAuthorID, err := s.posts.VisibleAuthor(ctx, viewerID, parent.PostID)
	if err != nil {
		return Page{}, err
	}
	after, err := parseCursor(cursor)
	if err != nil {
		return Page{}, err
	}
	rows, err := s.repo.ListReplies(ctx, id, after, limit+1)
	if err != nil {
		return Page{}, err
	}
	page := newPage(rows, int(limit))
	authors, err := s.visibleAuthors(ctx, viewerID, postAuthorID, append([]Comment{parent}, page.Items...))
	if err != nil {
		return Page{}, err
	}
	if _, ok := authors[parent.AuthorID]; !ok {
		return Page{}, post.ErrNotFound
	}
	page.Items = keep(page.Items, authors)
	return page, nil
}

// newPage cuts rows, read with one extra, to limit. The cursor follows the last
// row read, even if that row is hidden later.
func newPage(rows []Comment, limit int) Page {
	if len(rows) <= limit {
		return Page{Items: rows}
	}
	last := rows[limit-1]
	return Page{Items: rows[:limit], NextCursor: post.EncodeCursor(last.CreatedAt, last.ID)}
}

// keep returns the comments by visible authors, with their author cards.
func keep(comments []Comment, authors map[int64]post.Person) []Comment {
	out := make([]Comment, 0, len(comments))
	for _, c := range comments {
		if author, ok := authors[c.AuthorID]; ok {
			c.Author = author
			out = append(out, c)
		}
	}
	return out
}

func parseCursor(raw string) (position, error) {
	if raw == "" {
		return position{}, nil
	}
	at, id, err := post.DecodeCursor(raw)
	return position{at: at, id: id}, err
}

// Update changes the text. Only the author may; everyone else gets
// post.ErrNotFound.
func (s *Service) Update(ctx context.Context, userID, id int64, rawBody string) (Comment, error) {
	if userID == 0 {
		return Comment{}, ErrUnauthenticated
	}
	body, err := normalizeBody(rawBody)
	if err != nil {
		return Comment{}, err
	}
	old, _, err := s.forChange(ctx, userID, id)
	if err != nil {
		return Comment{}, err
	}
	if old.AuthorID != userID {
		return Comment{}, post.ErrNotFound
	}
	if body == old.Body {
		return old, nil
	}
	c, err := s.repo.UpdateBody(ctx, id, userID, body, s.now().UTC())
	if err != nil {
		return Comment{}, err
	}
	c.Author = old.Author
	return c, nil
}

// Delete removes a comment for its author or the post's author. Everyone else
// gets post.ErrNotFound.
func (s *Service) Delete(ctx context.Context, userID, id int64) error {
	if userID == 0 {
		return ErrUnauthenticated
	}
	c, postAuthorID, err := s.forChange(ctx, userID, id)
	if err != nil {
		return err
	}
	if userID != c.AuthorID && userID != postAuthorID {
		return post.ErrNotFound
	}
	return s.repo.Delete(ctx, c, s.now().UTC())
}

// forChange applies the edit limit, then loads a live comment userID can see
// and the author of its post.
func (s *Service) forChange(ctx context.Context, userID, id int64) (Comment, int64, error) {
	if err := s.hit(ctx, "edit", userID, editLimit, shortWindow); err != nil {
		return Comment{}, 0, err
	}
	c, err := s.live(ctx, id)
	if err != nil {
		return Comment{}, 0, err
	}
	postAuthorID, err := s.posts.VisibleAuthor(ctx, userID, c.PostID)
	if err != nil {
		return Comment{}, 0, err
	}
	c, err = s.shown(ctx, userID, postAuthorID, c)
	return c, postAuthorID, err
}

func (s *Service) live(ctx context.Context, id int64) (Comment, error) {
	c, err := s.repo.Get(ctx, id)
	if err != nil {
		return Comment{}, err
	}
	if !c.DeletedAt.IsZero() {
		return Comment{}, post.ErrNotFound
	}
	return c, nil
}

// shown returns c with its author, or post.ErrNotFound if c, or the comment it
// replies to, is hidden from viewerID.
func (s *Service) shown(ctx context.Context, viewerID, postAuthorID int64, c Comment) (Comment, error) {
	thread := []Comment{c}
	if c.ParentID != 0 {
		parent, err := s.repo.Get(ctx, c.ParentID)
		if err != nil {
			return Comment{}, err
		}
		thread = append(thread, parent)
	}
	authors, err := s.visibleAuthors(ctx, viewerID, postAuthorID, thread)
	if err != nil {
		return Comment{}, err
	}
	for _, x := range thread {
		if _, ok := authors[x.AuthorID]; !ok {
			return Comment{}, post.ErrNotFound
		}
	}
	c.Author = authors[c.AuthorID]
	return c, nil
}

// visibleAuthors returns the authors whose comments viewerID (0 = signed out)
// may see: they still exist, and are in no block with the viewer or the post's
// author. A failed lookup is an error, never a fallback to showing comments.
// The number of lookups does not depend on the number of comments.
func (s *Service) visibleAuthors(ctx context.Context, viewerID, postAuthorID int64, comments []Comment) (map[int64]post.Person, error) {
	seen := make(map[int64]bool, len(comments))
	ids := make([]int64, 0, len(comments))
	for _, c := range comments {
		if !seen[c.AuthorID] {
			seen[c.AuthorID] = true
			ids = append(ids, c.AuthorID)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	authors, err := s.people.ByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("comment authors: %w", err)
	}
	sides := []int64{postAuthorID}
	if viewerID != 0 && viewerID != postAuthorID {
		sides = append(sides, viewerID)
	}
	for _, side := range sides {
		blocked, err := s.blocks.BlockedAmong(ctx, side, ids)
		if err != nil {
			return nil, fmt.Errorf("comment block check: %w", err)
		}
		for id := range blocked {
			delete(authors, id)
		}
	}
	return authors, nil
}

func (s *Service) hitRead(ctx context.Context, viewerID int64, ip string) error {
	if viewerID != 0 {
		return s.hit(ctx, "get", viewerID, readLimit, shortWindow)
	}
	return s.allow(ctx, "rate:comment:get:ip:"+ip, readLimit, shortWindow)
}

func (s *Service) hit(ctx context.Context, action string, userID int64, limit int, window time.Duration) error {
	return s.allow(ctx, "rate:comment:"+action+":"+strconv.FormatInt(userID, 10), limit, window)
}

// allow fails open when Redis is down, like the other modules.
func (s *Service) allow(ctx context.Context, key string, limit int, window time.Duration) error {
	if s.limiter == nil {
		return nil
	}
	res, err := s.limiter.Allow(ctx, key, limit, window)
	if err != nil {
		s.logger.Error("comment rate limit", slog.String("error", err.Error()))
		return nil
	}
	if !res.Allowed {
		return RateLimitError{RetryAfter: res.RetryAfter}
	}
	return nil
}

func normalizeBody(raw string) (string, error) {
	s, err := plaintext.Normalize(raw, MaxBodyRunes)
	switch {
	case errors.Is(err, plaintext.ErrControl):
		return "", post.ValidationError{Msg: "body must not contain control characters"}
	case errors.Is(err, plaintext.ErrTooLong):
		return "", post.ValidationError{Msg: fmt.Sprintf("body must be at most %d characters", MaxBodyRunes)}
	case err != nil:
		return "", err
	case s == "":
		return "", post.ValidationError{Msg: "comment must not be empty"}
	}
	return s, nil
}
