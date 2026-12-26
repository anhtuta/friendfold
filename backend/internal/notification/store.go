package notification

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/anhtuta/friendfold/backend/internal/notification/sqlc"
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

func pgID(id int64) pgtype.Int8 { return pgtype.Int8{Int64: id, Valid: id != 0} }

func pgTime(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}
