package notification

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/anhtuta/friendfold/backend/internal/notification/sqlc"
	"github.com/anhtuta/friendfold/backend/internal/post"
)

// row is a new notifications row. An ID of 0 is stored as NULL.
type row struct {
	id          int64
	recipientID int64
	kind        string
	actorID     int64
	postID      int64
	commentID   int64
	at          time.Time
}

// insert adds r, or renews the row it shares with earlier likes or requests.
func insert(ctx context.Context, db sqlc.DBTX, r row) error {
	q := sqlc.New(db)
	var err error
	switch r.kind {
	case TypeFriendRequest:
		err = q.UpsertFriendRequest(ctx, sqlc.UpsertFriendRequestParams{
			ID: r.id, RecipientID: r.recipientID, ActorID: pgID(r.actorID), At: pgTime(r.at),
		})
	case TypePostLike:
		err = q.UpsertPostLike(ctx, sqlc.UpsertPostLikeParams{
			ID: r.id, RecipientID: r.recipientID, PostID: pgID(r.postID), At: pgTime(r.at),
		})
	default:
		err = q.InsertNotification(ctx, sqlc.InsertNotificationParams{
			ID: r.id, RecipientID: r.recipientID, Type: r.kind,
			ActorID: pgID(r.actorID), PostID: pgID(r.postID), CommentID: pgID(r.commentID), At: pgTime(r.at),
		})
	}
	if err != nil {
		return fmt.Errorf("add %s notification: %w", r.kind, err)
	}
	return nil
}

// The remove functions return whose notifications they removed. Someone can be
// in the list more than once.

func removeRequest(ctx context.Context, db sqlc.DBTX, recipientID, senderID int64) ([]int64, error) {
	return removed(sqlc.New(db).RemoveFriendRequest(ctx, sqlc.RemoveFriendRequestParams{
		RecipientID: recipientID, ActorID: pgID(senderID),
	}))
}

func removeLike(ctx context.Context, db sqlc.DBTX, recipientID, postID int64) ([]int64, error) {
	return removed(sqlc.New(db).RemovePostLike(ctx, sqlc.RemovePostLikeParams{
		RecipientID: recipientID, PostID: pgID(postID),
	}))
}

func removeByPost(ctx context.Context, db sqlc.DBTX, postID int64) ([]int64, error) {
	return removed(sqlc.New(db).RemoveByPost(ctx, pgID(postID)))
}

func removeByComment(ctx context.Context, db sqlc.DBTX, commentID int64) ([]int64, error) {
	return removed(sqlc.New(db).RemoveByComment(ctx, pgID(commentID)))
}

// removeBetween removes everything two people have about each other.
func removeBetween(ctx context.Context, db sqlc.DBTX, a, b int64) ([]int64, error) {
	return removed(sqlc.New(db).RemoveBetween(ctx, sqlc.RemoveBetweenParams{
		UserA: a, UserB: b, Until: pgtype.Timestamptz{InfinityModifier: pgtype.Infinity, Valid: true},
	}))
}

// removeBetweenUntil is removeBetween, but keeps activity after until.
func removeBetweenUntil(ctx context.Context, db sqlc.DBTX, a, b int64, until time.Time) ([]int64, error) {
	return removed(sqlc.New(db).RemoveBetween(ctx, sqlc.RemoveBetweenParams{UserA: a, UserB: b, Until: pgTime(until)}))
}

func removed(recipients []int64, err error) ([]int64, error) {
	if err != nil {
		return nil, fmt.Errorf("remove notifications: %w", err)
	}
	return recipients, nil
}

// Store reads notifications and marks them as read.
type Store struct {
	q *sqlc.Queries
}

// NewStore wraps a pgx pool.
func NewStore(db sqlc.DBTX) *Store {
	return &Store{q: sqlc.New(db)}
}

// position is a place in the list; the zero value is the start.
type position struct {
	at time.Time
	id int64
}

func (s *Store) list(ctx context.Context, recipientID int64, after position, limit int32) ([]Notification, error) {
	var rows []sqlc.Notification
	var err error
	if after.id == 0 {
		rows, err = s.q.ListNotifications(ctx, sqlc.ListNotificationsParams{RecipientID: recipientID, FetchLimit: limit})
	} else {
		rows, err = s.q.ListNotificationsAfter(ctx, sqlc.ListNotificationsAfterParams{
			RecipientID: recipientID, UpdatedAt: pgTime(after.at), ID: after.id, FetchLimit: limit,
		})
	}
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	out := make([]Notification, 0, len(rows))
	for _, r := range rows {
		out = append(out, Notification{
			ID: r.ID, Type: r.Type, actorID: r.ActorID.Int64, PostID: r.PostID.Int64, CommentID: r.CommentID.Int64,
			ActorCount: 1, ReadAt: r.ReadAt.Time, UpdatedAt: r.UpdatedAt.Time,
		})
	}
	return out, nil
}

// unread counts at most maxUnread.
func (s *Store) unread(ctx context.Context, recipientID int64) (int, error) {
	n, err := s.q.CountUnread(ctx, sqlc.CountUnreadParams{RecipientID: recipientID, MaxCount: maxUnread})
	if err != nil {
		return 0, fmt.Errorf("count unread notifications: %w", err)
	}
	return int(n), nil
}

// markRead returns post.ErrNotFound if the recipient has no such notification.
func (s *Store) markRead(ctx context.Context, recipientID, id int64) error {
	n, err := s.q.MarkRead(ctx, sqlc.MarkReadParams{RecipientID: recipientID, ID: id})
	if err != nil {
		return fmt.Errorf("mark notification read: %w", err)
	}
	if n == 0 {
		return post.ErrNotFound
	}
	return nil
}

func (s *Store) markAllRead(ctx context.Context, recipientID int64) error {
	if err := s.q.MarkAllRead(ctx, recipientID); err != nil {
		return fmt.Errorf("mark all notifications read: %w", err)
	}
	return nil
}

func pgID(id int64) pgtype.Int8 { return pgtype.Int8{Int64: id, Valid: id != 0} }

func pgTime(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}
