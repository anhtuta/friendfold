// Package feed serves the home feed: posts by the viewer and their friends,
// newest first. It owns no tables; it asks the friend module whose posts to
// show and the post module for the posts (ADR 0012).
package feed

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
	readLimit  = 120
	readWindow = 15 * time.Minute
)

// ErrRateLimited is matched by every RateLimitError.
var ErrRateLimited = errors.New("feed: rate limited")

// RateLimitError is a 429 with Retry-After.
type RateLimitError struct {
	RetryAfter time.Duration
}

func (e RateLimitError) Error() string {
	return fmt.Sprintf("feed: rate limited, retry after %s", e.RetryAfter)
}
func (e RateLimitError) Unwrap() error { return ErrRateLimited }

// Friends lists the viewer's friends. friend.Service implements it.
type Friends interface {
	// FriendIDs returns at most 5,000 IDs, without blocked pairs.
	FriendIDs(ctx context.Context, userID int64) ([]int64, error)
}

// Posts loads posts. post.Service implements it.
type Posts interface {
	// ListForFeed returns posts by authorIDs that viewerID may see, with
	// authors and photos. The caller passes only the viewer and the viewer's
	// friends.
	ListForFeed(ctx context.Context, viewerID int64, authorIDs []int64, cursor string, limit int32) (post.Page, error)
}

type limiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (ratelimit.Result, error)
}

// Service is the feed use-case layer.
type Service struct {
	friends Friends
	posts   Posts
	limiter limiter
	logger  *slog.Logger
}

// NewService wires dependencies. limiter and logger may be nil.
func NewService(friends Friends, posts Posts, limiter limiter, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{friends: friends, posts: posts, limiter: limiter, logger: logger}
}

// List is one page of viewerID's feed. A failed friendship lookup is an error,
// never a fallback to other posts.
func (s *Service) List(ctx context.Context, viewerID int64, cursor string, limit int32) (post.Page, error) {
	if err := s.allow(ctx, viewerID); err != nil {
		return post.Page{}, err
	}
	friendIDs, err := s.friends.FriendIDs(ctx, viewerID)
	if err != nil {
		return post.Page{}, fmt.Errorf("feed friends: %w", err)
	}
	authorIDs := make([]int64, 0, len(friendIDs)+1)
	authorIDs = append(append(authorIDs, viewerID), friendIDs...)
	page, err := s.posts.ListForFeed(ctx, viewerID, authorIDs, cursor, limit)
	if err != nil {
		return post.Page{}, fmt.Errorf("feed posts: %w", err)
	}
	return page, nil
}

// allow fails open when Redis is down, like the other modules.
func (s *Service) allow(ctx context.Context, viewerID int64) error {
	if s.limiter == nil {
		return nil
	}
	res, err := s.limiter.Allow(ctx, "rate:feed:get:"+strconv.FormatInt(viewerID, 10), readLimit, readWindow)
	if err != nil {
		s.logger.Error("feed rate limit", slog.Int64("user_id", viewerID), slog.String("error", err.Error()))
		return nil
	}
	if !res.Allowed {
		return RateLimitError{RetryAfter: res.RetryAfter}
	}
	return nil
}
