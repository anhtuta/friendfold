// Package reaction owns likes on posts and their counts.
package reaction

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/anhtuta/friendfold/backend/internal/platform/ratelimit"
	"github.com/anhtuta/friendfold/backend/internal/post"
)

const (
	likeLimit  = 200
	likeWindow = time.Hour
)

var (
	ErrUnauthenticated  = errors.New("reaction: unauthenticated")
	ErrUsernameRequired = errors.New("reaction: username required")
	ErrRateLimited      = errors.New("reaction: rate limited")
)

// RateLimitError is a 429 with Retry-After.
type RateLimitError struct {
	RetryAfter time.Duration
}

func (e RateLimitError) Error() string {
	return fmt.Sprintf("reaction: rate limited, retry after %s", e.RetryAfter)
}
func (e RateLimitError) Unwrap() error { return ErrRateLimited }

// Posts answers whether a user can see a post. post.Service implements it.
type Posts interface {
	// VisibleAuthor returns the author of a post viewerID may see, or
	// post.ErrNotFound.
	VisibleAuthor(ctx context.Context, viewerID, postID int64) (int64, error)
}

// People resolves user cards. Implemented over profile + auth in cmd/api.
type People interface {
	ByIDs(ctx context.Context, ids []int64) (map[int64]post.Person, error)
}

// Like is one new like, for Events.
type Like struct {
	PostID       int64
	PostAuthorID int64
	UserID       int64
}

// Events lets notifications (08) follow likes. Errors are logged, never
// returned to the client.
type Events interface {
	PostLiked(ctx context.Context, l Like) error
}

// NoopEvents ignores every event.
type NoopEvents struct{}

func (NoopEvents) PostLiked(context.Context, Like) error { return nil }

type limiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (ratelimit.Result, error)
}

// Service is the reaction use-case layer.
type Service struct {
	repo    repo
	posts   Posts
	people  People
	events  Events
	limiter limiter
	logger  *slog.Logger
	now     func() time.Time
}

// NewService wires dependencies. events, limiter, and logger may be nil.
func NewService(repo repo, posts Posts, people People, events Events, limiter limiter, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	if events == nil {
		events = NoopEvents{}
	}
	return &Service{repo: repo, posts: posts, people: people, events: events, limiter: limiter, logger: logger, now: time.Now}
}

// Like makes userID like the post. Liking it again changes nothing.
func (s *Service) Like(ctx context.Context, userID, postID int64) (post.Likes, error) {
	authorID, err := s.check(ctx, userID, postID)
	if err != nil {
		return post.Likes{}, err
	}
	added, err := s.repo.Like(ctx, postID, userID, s.now().UTC())
	if err != nil {
		return post.Likes{}, err
	}
	if added {
		if err := s.events.PostLiked(ctx, Like{PostID: postID, PostAuthorID: authorID, UserID: userID}); err != nil {
			s.logger.Error("reaction event",
				slog.Int64("post_id", postID), slog.Int64("user_id", userID), slog.String("error", err.Error()))
		}
	}
	return s.likes(ctx, userID, postID)
}

// Unlike removes userID's like. Without one it changes nothing.
func (s *Service) Unlike(ctx context.Context, userID, postID int64) (post.Likes, error) {
	if _, err := s.check(ctx, userID, postID); err != nil {
		return post.Likes{}, err
	}
	if _, err := s.repo.Unlike(ctx, postID, userID); err != nil {
		return post.Likes{}, err
	}
	return s.likes(ctx, userID, postID)
}

// check applies the rate limit, then the visibility and username rules. It
// returns the post's author.
func (s *Service) check(ctx context.Context, userID, postID int64) (int64, error) {
	if userID == 0 {
		return 0, ErrUnauthenticated
	}
	if err := s.allow(ctx, userID); err != nil {
		return 0, err
	}
	authorID, err := s.posts.VisibleAuthor(ctx, userID, postID)
	if err != nil {
		return 0, err
	}
	people, err := s.people.ByIDs(ctx, []int64{userID})
	if err != nil {
		return 0, fmt.Errorf("reaction user: %w", err)
	}
	// No profile row yet means no username yet.
	if people[userID].Username == "" {
		return 0, ErrUsernameRequired
	}
	return authorID, nil
}

func (s *Service) likes(ctx context.Context, userID, postID int64) (post.Likes, error) {
	byPost, err := s.repo.LikesForPosts(ctx, userID, []int64{postID})
	if err != nil {
		return post.Likes{}, err
	}
	return byPost[postID], nil
}

// allow fails open when Redis is down, like the other modules.
func (s *Service) allow(ctx context.Context, userID int64) error {
	if s.limiter == nil {
		return nil
	}
	res, err := s.limiter.Allow(ctx, "rate:reaction:like:"+strconv.FormatInt(userID, 10), likeLimit, likeWindow)
	if err != nil {
		s.logger.Error("reaction rate limit", slog.Int64("user_id", userID), slog.String("error", err.Error()))
		return nil
	}
	if !res.Allowed {
		return RateLimitError{RetryAfter: res.RetryAfter}
	}
	return nil
}
