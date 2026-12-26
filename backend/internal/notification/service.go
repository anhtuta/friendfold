// Package notification owns what people are told about: friend requests, likes,
// comments and replies. Other modules save events (ADR 0014), and this one
// turns them into notifications.
package notification

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/anhtuta/friendfold/backend/internal/comment"
	"github.com/anhtuta/friendfold/backend/internal/friend"
	"github.com/anhtuta/friendfold/backend/internal/platform/outbox"
	"github.com/anhtuta/friendfold/backend/internal/platform/ratelimit"
	"github.com/anhtuta/friendfold/backend/internal/post"
	"github.com/anhtuta/friendfold/backend/internal/reaction"
)

// Notification types, as stored and as in the API.
const (
	TypeFriendRequest = "friend_request"
	TypeFriendAccept  = "friend_accept"
	TypePostLike      = "post_like"
	TypePostComment   = "post_comment"
	TypeCommentReply  = "comment_reply"
)

// Posts answers whether a user can see a post. post.Service implements it.
type Posts interface {
	// VisibleAuthor returns the author of a post viewerID may see, or
	// post.ErrNotFound.
	VisibleAuthor(ctx context.Context, viewerID, postID int64) (int64, error)
}

// Friends answers questions about two people. friend.Service implements it.
type Friends interface {
	// PendingRequest returns the ID of the pending request from one user to
	// another, or 0.
	PendingRequest(ctx context.Context, fromID, toID int64) (int64, error)
	// BlockedAmong returns which of otherIDs are in a block with userID, in
	// either direction.
	BlockedAmong(ctx context.Context, userID int64, otherIDs []int64) (map[int64]bool, error)
}

// Likes answers who likes a post now. reaction.Store implements it.
type Likes interface {
	Liked(ctx context.Context, userID, postID int64) (bool, error)
	// LikedByOthers reports whether anyone except authorID likes the post.
	LikedByOthers(ctx context.Context, postID, authorID int64) (bool, error)
	// LatestLikers returns, for posts by authorID, the last perPost people who
	// liked each, and how many did, both without authorID.
	LatestLikers(ctx context.Context, authorID int64, postIDs []int64, perPost int32) (map[int64]reaction.Likers, error)
}

// Comments answers whether a comment is still there. comment.Store implements
// it.
type Comments interface {
	IsLive(ctx context.Context, commentID int64) (bool, error)
}

// People resolves user cards. Implemented over profile + auth in cmd/api.
// ByIDs omits users who no longer exist.
type People interface {
	ByIDs(ctx context.Context, ids []int64) (map[int64]post.Person, error)
}

type idGen interface {
	Next(ctx context.Context) (int64, error)
}

type limiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (ratelimit.Result, error)
}

// Deps is what a Service needs. Limiter and Logger may be nil.
type Deps struct {
	Store    *Store
	Posts    Posts
	Friends  Friends
	Likes    Likes
	Comments Comments
	People   People
	IDs      idGen
	Limiter  limiter
	Logger   *slog.Logger
}

// Service turns events into notifications (this file) and shows them to their
// recipient (read.go).
type Service struct {
	store    *Store
	posts    Posts
	friends  Friends
	likes    Likes
	comments Comments
	people   People
	ids      idGen
	limiter  limiter
	logger   *slog.Logger
}

// NewService wires dependencies.
func NewService(d Deps) *Service {
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	return &Service{
		store: d.Store, posts: d.Posts, friends: d.Friends, likes: d.Likes, comments: d.Comments,
		people: d.People, ids: d.IDs, limiter: d.Limiter, logger: d.Logger,
	}
}

// Handlers is what the outbox worker calls for each event type.
//
// An event can be handled late, and after newer ones, so each handler checks
// that what it describes is still true. The checks read committed data outside
// the event's transaction. A change made just after a check has its own event,
// which is handled next.
func (s *Service) Handlers() map[string]outbox.Handler {
	return map[string]outbox.Handler{
		friend.EventRequestSent:     on(s.requestSent),
		friend.EventRequestAccepted: on(s.requestAccepted),
		friend.EventRequestClosed:   on(s.requestClosed),
		friend.EventBlocked:         on(s.userBlocked),
		reaction.EventPostLiked:     on(s.postLiked),
		reaction.EventPostUnliked:   on(s.postUnliked),
		comment.EventCreated:        on(s.commentCreated),
		comment.EventDeleted:        on(s.commentDeleted),
		post.EventDeleted:           on(s.postDeleted),
	}
}

// on decodes an event's payload for h, along with the time of the change.
func on[T any](h func(ctx context.Context, tx pgx.Tx, payload T, at time.Time) error) outbox.Handler {
	return func(ctx context.Context, tx pgx.Tx, e outbox.Event) error {
		var payload T
		if err := json.Unmarshal(e.Payload, &payload); err != nil {
			return fmt.Errorf("notification decode %s: %w", e.Type, err)
		}
		return h(ctx, tx, payload, e.CreatedAt)
	}
}

func (s *Service) requestSent(ctx context.Context, tx pgx.Tx, r friend.RequestEvent, at time.Time) error {
	pending, err := s.friends.PendingRequest(ctx, r.FromUserID, r.ToUserID)
	if err != nil {
		return err
	}
	// Answered since. A newer request has its own event.
	if pending != r.RequestID {
		return nil
	}
	return s.addUnlessBlocked(ctx, tx, row{
		recipientID: r.ToUserID, kind: TypeFriendRequest, actorID: r.FromUserID, at: at,
	})
}

func (s *Service) requestAccepted(ctx context.Context, tx pgx.Tx, r friend.RequestEvent, at time.Time) error {
	return s.addUnlessBlocked(ctx, tx, row{
		recipientID: r.FromUserID, kind: TypeFriendAccept, actorID: r.ToUserID, at: at,
	})
}

func (s *Service) requestClosed(ctx context.Context, tx pgx.Tx, r friend.RequestEvent, _ time.Time) error {
	pending, err := s.friends.PendingRequest(ctx, r.FromUserID, r.ToUserID)
	if err != nil {
		return err
	}
	// They asked again since, so the notification is about the new request.
	if pending != 0 {
		return nil
	}
	return removeRequest(ctx, tx, r.ToUserID, r.FromUserID)
}

func (s *Service) userBlocked(ctx context.Context, tx pgx.Tx, b friend.BlockEvent, at time.Time) error {
	blocked, err := s.blocked(ctx, b.BlockerID, b.BlockedID)
	if err != nil {
		return err
	}
	if blocked {
		return removeBetween(ctx, tx, b.BlockerID, b.BlockedID)
	}
	// Unblocked since. What happened before the block stays gone (plan Q8), but
	// anything newer is kept.
	return removeBetweenUntil(ctx, tx, b.BlockerID, b.BlockedID, at)
}

func (s *Service) postLiked(ctx context.Context, tx pgx.Tx, l reaction.Like, at time.Time) error {
	if l.UserID == l.PostAuthorID {
		return nil
	}
	liked, err := s.likes.Liked(ctx, l.UserID, l.PostID)
	if err != nil || !liked {
		return err
	}
	blocked, err := s.blocked(ctx, l.PostAuthorID, l.UserID)
	if err != nil || blocked {
		return err
	}
	visible, err := s.canSee(ctx, l.PostAuthorID, l.PostID)
	if err != nil || !visible {
		return err
	}
	// The row covers every like on the post, so it names nobody.
	return s.add(ctx, tx, row{recipientID: l.PostAuthorID, kind: TypePostLike, postID: l.PostID, at: at})
}

func (s *Service) postUnliked(ctx context.Context, tx pgx.Tx, l reaction.Like, _ time.Time) error {
	// A like saved just after this check has its own event, which adds the
	// notification again.
	liked, err := s.likes.LikedByOthers(ctx, l.PostID, l.PostAuthorID)
	if err != nil || liked {
		return err
	}
	return removeLike(ctx, tx, l.PostAuthorID, l.PostID)
}

// commentDeleted needs no check: a deleted comment never comes back.
func (s *Service) commentDeleted(ctx context.Context, tx pgx.Tx, c comment.Deleted, _ time.Time) error {
	return removeByComment(ctx, tx, c.CommentID)
}

// postDeleted needs no check: a deleted post never comes back.
func (s *Service) postDeleted(ctx context.Context, tx pgx.Tx, p post.Deleted, _ time.Time) error {
	return removeByPost(ctx, tx, p.PostID)
}

func (s *Service) commentCreated(ctx context.Context, tx pgx.Tx, c comment.Created, at time.Time) error {
	live, err := s.comments.IsLive(ctx, c.CommentID)
	if err != nil || !live {
		return err
	}
	// A comment by someone in a block with the post's author is hidden from
	// everyone.
	blocked, err := s.blocked(ctx, c.PostAuthorID, c.AuthorID)
	if err != nil || blocked {
		return err
	}
	recipients := map[int64]string{c.PostAuthorID: TypePostComment}
	if c.ParentAuthorID != 0 {
		// Replaces the entry above when the post's author wrote the parent: one
		// reply, one notification (plan Q6).
		recipients[c.ParentAuthorID] = TypeCommentReply
	}
	delete(recipients, c.AuthorID)
	for recipientID, kind := range recipients {
		visible, err := s.canSee(ctx, recipientID, c.PostID)
		if err != nil {
			return err
		}
		if !visible {
			continue
		}
		if err := s.addUnlessBlocked(ctx, tx, row{
			recipientID: recipientID, kind: kind, actorID: c.AuthorID, postID: c.PostID, commentID: c.CommentID, at: at,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) addUnlessBlocked(ctx context.Context, tx pgx.Tx, r row) error {
	blocked, err := s.blocked(ctx, r.recipientID, r.actorID)
	if err != nil || blocked {
		return err
	}
	return s.add(ctx, tx, r)
}

func (s *Service) add(ctx context.Context, tx pgx.Tx, r row) error {
	id, err := s.ids.Next(ctx)
	if err != nil {
		return fmt.Errorf("notification id: %w", err)
	}
	r.id = id
	return insert(ctx, tx, r)
}

// blocked reports a block between two people, in either direction.
func (s *Service) blocked(ctx context.Context, a, b int64) (bool, error) {
	if a == b {
		return false, nil
	}
	found, err := s.friends.BlockedAmong(ctx, a, []int64{b})
	if err != nil {
		return false, fmt.Errorf("notification block check: %w", err)
	}
	return found[b], nil
}

func (s *Service) canSee(ctx context.Context, userID, postID int64) (bool, error) {
	_, err := s.posts.VisibleAuthor(ctx, userID, postID)
	if errors.Is(err, post.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("notification post check: %w", err)
	}
	return true, nil
}
