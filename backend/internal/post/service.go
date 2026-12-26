package post

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/anhtuta/friendfold/backend/internal/platform/ratelimit"
)

const (
	createHourLimit = 10
	createDayLimit  = 50
	editLimit       = 60
	readLimit       = 120
	shortWindow     = 15 * time.Minute
	oneHour         = time.Hour
)

type idGen interface {
	Next(ctx context.Context) (int64, error)
}

// Friends answers graph questions. friend.Service implements it in cmd/api.
type Friends interface {
	AreFriends(ctx context.Context, a, b int64) (bool, error)
	// Blocked is one direction (blocker → blocked); callers check both.
	Blocked(ctx context.Context, blockerID, blockedID int64) (bool, error)
}

// People resolves author cards. Implemented over profile + auth in cmd/api.
// ByIDs omits users who no longer exist.
type People interface {
	ByUsername(ctx context.Context, username string) (Person, error)
	ByIDs(ctx context.Context, ids []int64) (map[int64]Person, error)
}

// LikeCounts gives posts their likes. reaction.Store implements it.
type LikeCounts interface {
	// LikesForPosts leaves out posts without likes. viewerID is 0 when signed
	// out.
	LikesForPosts(ctx context.Context, viewerID int64, postIDs []int64) (map[int64]Likes, error)
}

// CommentCounts gives posts their comment counts. comment.Store implements it.
type CommentCounts interface {
	// CommentCountsForPosts leaves out posts that never had a comment.
	CommentCountsForPosts(ctx context.Context, postIDs []int64) (map[int64]int, error)
}

// Events lets another module follow post changes, such as stored feed timelines
// if ADR 0012 is ever revisited. Errors are logged, never
// returned to the client.
type Events interface {
	PostCreated(ctx context.Context, p Post) error
	PostPrivacyChanged(ctx context.Context, p Post) error
}

// EventDeleted is the outbox event saved when a post is deleted. Its payload is
// a Deleted.
const EventDeleted = "post.deleted"

// Deleted names one deleted post.
type Deleted struct {
	PostID int64 `json:"postId,string"`
}

// NoopEvents ignores every event. The feed (06) reads posts directly (ADR 0012).
type NoopEvents struct{}

func (NoopEvents) PostCreated(context.Context, Post) error        { return nil }
func (NoopEvents) PostPrivacyChanged(context.Context, Post) error { return nil }

type limiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (ratelimit.Result, error)
}

// Service is the post use-case layer.
type Service struct {
	repo    repo
	friends Friends
	people  People
	events  Events
	ids     idGen
	limiter limiter
	logger  *slog.Logger
	now     func() time.Time

	likes    LikeCounts    // nil until WithLikes
	comments CommentCounts // nil until WithComments

	// Photos; nil until WithMedia.
	blobs      blobStore
	images     imageProcessor
	publicBase string
	newToken   func() (string, error)
}

// NewService wires dependencies. events, limiter, and logger may be nil.
func NewService(repo repo, friends Friends, people People, events Events, ids idGen, limiter limiter, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	if events == nil {
		events = NoopEvents{}
	}
	return &Service{
		repo:     repo,
		friends:  friends,
		people:   people,
		events:   events,
		ids:      ids,
		limiter:  limiter,
		logger:   logger,
		now:      time.Now,
		newToken: newPhotoToken,
	}
}

// WithLikes makes every post carry its likes. Without it they are all zero.
func (s *Service) WithLikes(likes LikeCounts) *Service {
	s.likes = likes
	return s
}

// WithComments makes every post carry its comment count. Without it they are
// all zero.
func (s *Service) WithComments(comments CommentCounts) *Service {
	s.comments = comments
	return s
}

// Create publishes a post by authorID.
func (s *Service) Create(ctx context.Context, authorID int64, in CreateInput) (Post, error) {
	if authorID == 0 {
		return Post{}, ErrUnauthenticated
	}
	body, err := normalizeBody(in.Body)
	if err != nil {
		return Post{}, err
	}
	if err := checkMediaIDs(in.MediaIDs); err != nil {
		return Post{}, err
	}
	if body == "" && len(in.MediaIDs) == 0 {
		return Post{}, ValidationError{Msg: "post must not be empty"}
	}
	privacy := PrivacyFriends
	if in.Privacy != "" {
		if privacy, err = parsePrivacy(in.Privacy); err != nil {
			return Post{}, err
		}
	}
	// No profile row yet means no username yet.
	author, err := s.author(ctx, authorID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return Post{}, ErrUsernameRequired
		}
		return Post{}, err
	}
	if author.Username == "" {
		return Post{}, ErrUsernameRequired
	}
	// Only valid requests count toward the limits.
	if err := s.hit(ctx, "create:hour", authorID, createHourLimit, time.Hour); err != nil {
		return Post{}, err
	}
	if err := s.hit(ctx, "create:day", authorID, createDayLimit, 24*time.Hour); err != nil {
		return Post{}, err
	}
	id, err := s.ids.Next(ctx)
	if err != nil {
		return Post{}, fmt.Errorf("post id: %w", err)
	}
	now := s.now().UTC()
	p := Post{ID: id, AuthorID: authorID, Body: body, Privacy: privacy, CreatedAt: now}
	if len(in.MediaIDs) == 0 {
		p, err = s.repo.Insert(ctx, p)
	} else {
		p, err = s.repo.InsertWithMedia(ctx, p, in.MediaIDs, now.Add(-UnattachedTTL))
	}
	if err != nil {
		return Post{}, err
	}
	p.Author = author
	s.emit(ctx, "created", p, s.events.PostCreated)
	return p, nil
}

// Get returns one post the viewer may see. viewerID 0 is signed out.
func (s *Service) Get(ctx context.Context, viewerID, id int64, ip string) (Post, error) {
	if err := s.hitRead(ctx, viewerID, ip); err != nil {
		return Post{}, err
	}
	p, err := s.visible(ctx, viewerID, id)
	if err != nil {
		return Post{}, err
	}
	one := []Post{p}
	if err := s.withDetails(ctx, viewerID, one); err != nil {
		return Post{}, err
	}
	return one[0], nil
}

// VisibleAuthor returns the author of a post viewerID may see, or ErrNotFound.
// It lets likes and comments apply the same rules as Get, without using up the
// viewer's limit for opening posts.
func (s *Service) VisibleAuthor(ctx context.Context, viewerID, id int64) (int64, error) {
	p, err := s.visible(ctx, viewerID, id)
	return p.AuthorID, err
}

// visible loads a post and its author, or ErrNotFound if viewerID may not see
// it. viewerID 0 is signed out.
func (s *Service) visible(ctx context.Context, viewerID, id int64) (Post, error) {
	p, err := s.repo.Live(ctx, id)
	if err != nil {
		return Post{}, err
	}
	allowed, err := s.allowedPrivacies(ctx, viewerID, p.AuthorID)
	if err != nil {
		return Post{}, err
	}
	if !contains(allowed, p.Privacy) {
		return Post{}, ErrNotFound
	}
	if p.Author, err = s.author(ctx, p.AuthorID); err != nil {
		return Post{}, err
	}
	return p, nil
}

// CanView reports whether viewerID (0 = signed out) may see p.
func (s *Service) CanView(ctx context.Context, viewerID int64, p Post) (bool, error) {
	allowed, err := s.allowedPrivacies(ctx, viewerID, p.AuthorID)
	if err != nil {
		return false, err
	}
	return contains(allowed, p.Privacy), nil
}

// ListByAuthor is the profile timeline: posts by username the viewer may see.
func (s *Service) ListByAuthor(ctx context.Context, viewerID int64, username, cursor string, limit int32, ip string) (Page, error) {
	if err := s.hitRead(ctx, viewerID, ip); err != nil {
		return Page{}, err
	}
	if limit < 1 || limit > MaxLimit {
		limit = DefaultLimit
	}
	name, ok := normalizeUsername(username)
	if !ok {
		return Page{}, ErrNotFound
	}
	author, err := s.people.ByUsername(ctx, name)
	if err != nil {
		return Page{}, err
	}
	allowed, err := s.allowedPrivacies(ctx, viewerID, author.ID)
	if err != nil {
		return Page{}, err
	}
	if len(allowed) == 0 {
		return Page{}, ErrNotFound
	}
	fetch := limit + 1
	var rows []Post
	if cursor == "" {
		rows, err = s.repo.ListByAuthor(ctx, author.ID, allowed, fetch)
	} else {
		at, id, cerr := DecodeCursor(cursor)
		if cerr != nil {
			return Page{}, cerr
		}
		rows, err = s.repo.ListByAuthorAfter(ctx, author.ID, allowed, at, id, fetch)
	}
	if err != nil {
		return Page{}, err
	}
	var page Page
	if int32(len(rows)) > limit {
		last := rows[limit-1]
		page.NextCursor = EncodeCursor(last.CreatedAt, last.ID)
		rows = rows[:limit]
	}
	for i := range rows {
		rows[i].Author = author
	}
	if err := s.withDetails(ctx, viewerID, rows); err != nil {
		return Page{}, err
	}
	page.Items = rows
	return page, nil
}

// ListForFeed is a page of posts by authorIDs that viewerID may see, newest
// first. It does not check friendships or blocks: the caller passes only the
// viewer and the viewer's friends. Posts whose author no longer exists are left
// out, so a page can be short while NextCursor is still set.
func (s *Service) ListForFeed(ctx context.Context, viewerID int64, authorIDs []int64, cursor string, limit int32) (Page, error) {
	if viewerID == 0 {
		return Page{}, ErrUnauthenticated
	}
	if limit < 1 || limit > MaxLimit {
		limit = DefaultLimit
	}
	fetch := limit + 1
	var rows []Post
	var err error
	if cursor == "" {
		rows, err = s.repo.ListFeed(ctx, viewerID, authorIDs, fetch)
	} else {
		at, id, cerr := DecodeCursor(cursor)
		if cerr != nil {
			return Page{}, cerr
		}
		rows, err = s.repo.ListFeedAfter(ctx, viewerID, authorIDs, at, id, fetch)
	}
	if err != nil {
		return Page{}, err
	}
	var page Page
	if int32(len(rows)) > limit {
		last := rows[limit-1]
		page.NextCursor = EncodeCursor(last.CreatedAt, last.ID)
		rows = rows[:limit]
	}
	if page.Items, err = s.withAuthors(ctx, rows); err != nil {
		return Page{}, err
	}
	if err := s.withDetails(ctx, viewerID, page.Items); err != nil {
		return Page{}, err
	}
	return page, nil
}

// withDetails fills in photos, likes, and comment counts, with one query each.
func (s *Service) withDetails(ctx context.Context, viewerID int64, posts []Post) error {
	if err := s.withPhotos(ctx, posts); err != nil {
		return err
	}
	if len(posts) == 0 {
		return nil
	}
	ids := postIDs(posts)
	if s.likes != nil {
		likes, err := s.likes.LikesForPosts(ctx, viewerID, ids)
		if err != nil {
			return err
		}
		for i := range posts {
			posts[i].Likes = likes[posts[i].ID]
		}
	}
	if s.comments != nil {
		counts, err := s.comments.CommentCountsForPosts(ctx, ids)
		if err != nil {
			return err
		}
		for i := range posts {
			posts[i].Comments = counts[posts[i].ID]
		}
	}
	return nil
}

func postIDs(posts []Post) []int64 {
	ids := make([]int64, 0, len(posts))
	for _, p := range posts {
		ids = append(ids, p.ID)
	}
	return ids
}

// withAuthors fills in author cards with one lookup, and drops posts whose
// author no longer exists.
func (s *Service) withAuthors(ctx context.Context, posts []Post) ([]Post, error) {
	if len(posts) == 0 {
		return posts, nil
	}
	seen := make(map[int64]bool, len(posts))
	ids := make([]int64, 0, len(posts))
	for _, p := range posts {
		if !seen[p.AuthorID] {
			seen[p.AuthorID] = true
			ids = append(ids, p.AuthorID)
		}
	}
	people, err := s.people.ByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("post authors: %w", err)
	}
	out := make([]Post, 0, len(posts))
	for _, p := range posts {
		if author, ok := people[p.AuthorID]; ok {
			p.Author = author
			out = append(out, p)
		}
	}
	return out, nil
}

// Update edits the body, the privacy, or both. Only the author may edit;
// everyone else gets ErrNotFound.
func (s *Service) Update(ctx context.Context, viewerID, id int64, in PatchInput) (Post, error) {
	if viewerID == 0 {
		return Post{}, ErrUnauthenticated
	}
	if in.Body == nil && in.Privacy == nil {
		return Post{}, ValidationError{Msg: "body or privacy is required"}
	}
	var body, privacy string
	var err error
	if in.Body != nil {
		if body, err = normalizeBody(*in.Body); err != nil {
			return Post{}, err
		}
	}
	if in.Privacy != nil {
		if privacy, err = parsePrivacy(*in.Privacy); err != nil {
			return Post{}, err
		}
	}
	if err := s.hit(ctx, "edit", viewerID, editLimit, shortWindow); err != nil {
		return Post{}, err
	}
	old, err := s.repo.Live(ctx, id)
	if err != nil {
		return Post{}, err
	}
	if old.AuthorID != viewerID {
		return Post{}, ErrNotFound
	}
	one := []Post{old}
	if err := s.withDetails(ctx, viewerID, one); err != nil {
		return Post{}, err
	}
	old = one[0]
	// A photo post may have no text; a text post must keep some.
	if in.Body != nil && body == "" && len(old.Photos) == 0 {
		return Post{}, ValidationError{Msg: "post must not be empty"}
	}
	next := old
	now := s.now().UTC()
	next.UpdatedAt = now
	if in.Body != nil && body != old.Body {
		next.Body = body
		next.EditedAt = now
	}
	if in.Privacy != nil {
		next.Privacy = privacy
	}
	if next.Body == old.Body && next.Privacy == old.Privacy {
		next.Author, err = s.author(ctx, old.AuthorID)
		return next, err
	}
	updated, err := s.repo.Update(ctx, next)
	if err != nil {
		return Post{}, err
	}
	updated.Photos, updated.Likes, updated.Comments = old.Photos, old.Likes, old.Comments
	if updated.Author, err = s.author(ctx, updated.AuthorID); err != nil {
		return Post{}, err
	}
	if updated.Privacy != old.Privacy {
		s.emit(ctx, "privacy_changed", updated, s.events.PostPrivacyChanged)
	}
	return updated, nil
}

// Delete soft-deletes the author's post. Everyone else gets ErrNotFound.
func (s *Service) Delete(ctx context.Context, viewerID, id int64) error {
	if viewerID == 0 {
		return ErrUnauthenticated
	}
	if err := s.hit(ctx, "edit", viewerID, editLimit, shortWindow); err != nil {
		return err
	}
	p, err := s.repo.SoftDelete(ctx, id, viewerID, s.now().UTC())
	if err != nil {
		return err
	}
	// The post is gone first, so its photos are no longer listed anywhere;
	// then the files go, so their URLs stop working (plan Q3).
	s.deletePostFiles(ctx, p)
	return nil
}

// allowedPrivacies lists the privacy values viewerID may see on authorID's
// posts. Empty means nothing, including when either has blocked the other.
// A failed graph lookup is an error, never a fallback to showing posts.
func (s *Service) allowedPrivacies(ctx context.Context, viewerID, authorID int64) ([]string, error) {
	if viewerID != 0 && viewerID == authorID {
		return []string{PrivacyPublic, PrivacyFriends, PrivacyOnlyMe}, nil
	}
	if viewerID == 0 {
		return []string{PrivacyPublic}, nil
	}
	for _, pair := range [][2]int64{{viewerID, authorID}, {authorID, viewerID}} {
		blocked, err := s.friends.Blocked(ctx, pair[0], pair[1])
		if err != nil {
			return nil, fmt.Errorf("post block check: %w", err)
		}
		if blocked {
			return nil, nil
		}
	}
	friends, err := s.friends.AreFriends(ctx, viewerID, authorID)
	if err != nil {
		return nil, fmt.Errorf("post friend check: %w", err)
	}
	if friends {
		return []string{PrivacyPublic, PrivacyFriends}, nil
	}
	return []string{PrivacyPublic}, nil
}

// author loads one author card; a user who no longer exists is ErrNotFound.
func (s *Service) author(ctx context.Context, id int64) (Person, error) {
	people, err := s.people.ByIDs(ctx, []int64{id})
	if err != nil {
		return Person{}, fmt.Errorf("post author: %w", err)
	}
	p, ok := people[id]
	if !ok {
		return Person{}, ErrNotFound
	}
	return p, nil
}

func (s *Service) emit(ctx context.Context, name string, p Post, fn func(context.Context, Post) error) {
	if err := fn(ctx, p); err != nil {
		s.logger.Error("post event",
			slog.String("event", name),
			slog.Int64("post_id", p.ID),
			slog.Int64("user_id", p.AuthorID),
			slog.String("error", err.Error()),
		)
	}
}

func (s *Service) hitRead(ctx context.Context, viewerID int64, ip string) error {
	if viewerID != 0 {
		return s.hit(ctx, "get", viewerID, readLimit, shortWindow)
	}
	return s.allow(ctx, "rate:post:get:ip:"+ip, readLimit, shortWindow)
}

func (s *Service) hit(ctx context.Context, action string, userID int64, limit int, window time.Duration) error {
	return s.allow(ctx, "rate:post:"+action+":"+strconv.FormatInt(userID, 10), limit, window)
}

// allow fails open when Redis is down, like the other modules.
func (s *Service) allow(ctx context.Context, key string, limit int, window time.Duration) error {
	if s.limiter == nil {
		return nil
	}
	res, err := s.limiter.Allow(ctx, key, limit, window)
	if err != nil {
		s.logger.Error("post rate limit", slog.String("error", err.Error()))
		return nil
	}
	if !res.Allowed {
		return RateLimitError{RetryAfter: res.RetryAfter}
	}
	return nil
}

// checkMediaIDs bounds the list and rejects repeats.
func checkMediaIDs(ids []int64) error {
	if len(ids) > MaxPhotos {
		return ValidationError{Msg: "a post can have at most 10 photos"}
	}
	seen := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if id <= 0 || seen[id] {
			return ValidationError{Msg: "mediaIds must be distinct photo ids"}
		}
		seen[id] = true
	}
	return nil
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
