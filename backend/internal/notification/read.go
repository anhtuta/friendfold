package notification

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/anhtuta/friendfold/backend/internal/post"
	"github.com/anhtuta/friendfold/backend/internal/reaction"
)

const (
	// maxUnread is where the unread count stops. The badge shows it as "99+".
	maxUnread = 100
	// likersToTry is how many of the latest likers may be hidden or gone before
	// a like notification names nobody.
	likersToTry = 5

	readLimit   = 300
	writeLimit  = 120
	streamLimit = 60
	limitWindow = 15 * time.Minute
)

// ErrRateLimited is behind every RateLimitError. Missing notifications are
// post.ErrNotFound, and bad input is a post.ValidationError, as for posts.
var ErrRateLimited = errors.New("notification: rate limited")

// RateLimitError is a 429 with Retry-After.
type RateLimitError struct {
	RetryAfter time.Duration
}

func (e RateLimitError) Error() string {
	return fmt.Sprintf("notification: rate limited, retry after %s", e.RetryAfter)
}
func (e RateLimitError) Unwrap() error { return ErrRateLimited }

// Notification is one notification as its recipient sees it.
type Notification struct {
	ID   int64
	Type string
	// Actor is who did it. For likes, the latest person who can be shown, or nil.
	Actor *post.Person
	// ActorCount is how many people it covers: 1, except for likes.
	ActorCount int
	// PostID and CommentID are 0 when they do not apply.
	PostID    int64
	CommentID int64
	// ReadAt is zero while unread.
	ReadAt    time.Time
	UpdatedAt time.Time

	actorID int64 // 0 for likes
}

// Page is a cursor page of notifications.
type Page struct {
	Items      []Notification
	NextCursor string
}

// List is a page of userID's notifications, latest activity first. Hidden ones
// are left out after the page is read, so it can be short while NextCursor is
// still set.
func (s *Service) List(ctx context.Context, userID int64, cursor string, limit int32) (Page, error) {
	if err := s.allow(ctx, "get", userID, readLimit); err != nil {
		return Page{}, err
	}
	var after position
	if cursor != "" {
		var err error
		if after.at, after.id, err = post.DecodeCursor(cursor); err != nil {
			return Page{}, err
		}
	}
	rows, err := s.store.list(ctx, userID, after, limit+1)
	if err != nil {
		return Page{}, err
	}
	var page Page
	if len(rows) > int(limit) {
		rows = rows[:limit]
		last := rows[limit-1]
		page.NextCursor = post.EncodeCursor(last.UpdatedAt, last.ID)
	}
	page.Items, err = s.withActors(ctx, userID, rows)
	return page, err
}

// withActors names the people in rows, and drops the rows userID may not see:
// about someone in a block with them, or who no longer exists. A failed block
// lookup is an error, never a fallback to showing them. The number of lookups
// does not depend on the number of rows.
func (s *Service) withActors(ctx context.Context, userID int64, rows []Notification) ([]Notification, error) {
	likers, err := s.likers(ctx, userID, rows)
	if err != nil {
		return nil, err
	}
	seen := map[int64]bool{}
	var ids []int64
	candidates := func(n Notification) []int64 {
		if n.Type == TypePostLike {
			return likers[n.PostID].Latest
		}
		return []int64{n.actorID}
	}
	for _, n := range rows {
		for _, id := range candidates(n) {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	blocked, err := s.friends.BlockedAmong(ctx, userID, ids)
	if err != nil {
		return nil, fmt.Errorf("notification block check: %w", err)
	}
	people, err := s.people.ByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("notification people: %w", err)
	}
	out := make([]Notification, 0, len(rows))
	for _, n := range rows {
		for _, id := range candidates(n) {
			if person, ok := people[id]; ok && !blocked[id] {
				n.Actor = &person
				break
			}
		}
		if n.Type == TypePostLike {
			n.ActorCount = likers[n.PostID].Count
			// The last like is gone, and its event is still waiting.
			if n.ActorCount == 0 {
				continue
			}
		} else if n.Actor == nil {
			continue
		}
		out = append(out, n)
	}
	return out, nil
}

// likers looks up who liked the posts in rows. They are all by userID, because
// only a post's author is told about its likes.
func (s *Service) likers(ctx context.Context, userID int64, rows []Notification) (map[int64]reaction.Likers, error) {
	var postIDs []int64
	for _, n := range rows {
		if n.Type == TypePostLike {
			postIDs = append(postIDs, n.PostID)
		}
	}
	if len(postIDs) == 0 {
		return nil, nil
	}
	found, err := s.likes.LatestLikers(ctx, userID, postIDs, likersToTry)
	if err != nil {
		return nil, fmt.Errorf("notification likers: %w", err)
	}
	return found, nil
}

// UnreadCount is how many of userID's notifications are unread, at most
// maxUnread.
func (s *Service) UnreadCount(ctx context.Context, userID int64) (int, error) {
	if err := s.allow(ctx, "get", userID, readLimit); err != nil {
		return 0, err
	}
	return s.store.unread(ctx, userID)
}

// MarkRead marks one notification as read and returns the unread count. Someone
// else's notification is post.ErrNotFound.
func (s *Service) MarkRead(ctx context.Context, userID, id int64) (int, error) {
	if err := s.allow(ctx, "write", userID, writeLimit); err != nil {
		return 0, err
	}
	if err := s.store.markRead(ctx, userID, id); err != nil {
		return 0, err
	}
	s.hub.Publish(context.WithoutCancel(ctx), userID)
	return s.store.unread(ctx, userID)
}

// MarkAllRead marks everything as read and returns the unread count, which is
// above 0 only if something arrived meanwhile.
func (s *Service) MarkAllRead(ctx context.Context, userID int64) (int, error) {
	if err := s.allow(ctx, "write", userID, writeLimit); err != nil {
		return 0, err
	}
	if err := s.store.markAllRead(ctx, userID); err != nil {
		return 0, err
	}
	s.hub.Publish(context.WithoutCancel(ctx), userID)
	return s.store.unread(ctx, userID)
}

// allow fails open when Redis is down, like the other modules.
func (s *Service) allow(ctx context.Context, action string, userID int64, limit int) error {
	if s.limiter == nil {
		return nil
	}
	res, err := s.limiter.Allow(ctx, "rate:notification:"+action+":"+strconv.FormatInt(userID, 10), limit, limitWindow)
	if err != nil {
		s.logger.Error("notification rate limit", slog.Int64("user_id", userID), slog.String("error", err.Error()))
		return nil
	}
	if !res.Allowed {
		return RateLimitError{RetryAfter: res.RetryAfter}
	}
	return nil
}
