package reaction

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/anhtuta/friendfold/backend/internal/platform/outbox"
	"github.com/anhtuta/friendfold/backend/internal/post"
	"github.com/anhtuta/friendfold/backend/internal/reaction/sqlc"
)

type repo interface {
	// Like reports whether it added a like, and saves EventPostLiked with it.
	// false means it was there already.
	Like(ctx context.Context, l Like, at time.Time) (bool, error)
	// Unlike reports whether it removed a like.
	Unlike(ctx context.Context, postID, userID int64) (bool, error)
	LikesForPosts(ctx context.Context, viewerID int64, postIDs []int64) (map[int64]post.Likes, error)
}

// Store is the Postgres implementation of repo. It also gives the post module
// its like counts.
type Store struct {
	db     post.TxDB
	q      *sqlc.Queries
	events *outbox.Writer
}

// NewStore wraps a pgx pool. Events are saved through events.
func NewStore(db post.TxDB, events *outbox.Writer) *Store {
	return &Store{db: db, q: sqlc.New(db), events: events}
}

func (s *Store) Like(ctx context.Context, l Like, at time.Time) (bool, error) {
	var added bool
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		n, err := sqlc.New(tx).AddLike(ctx, sqlc.AddLikeParams{
			PostID:    l.PostID,
			UserID:    l.UserID,
			CreatedAt: pgtype.Timestamptz{Time: at, Valid: true},
		})
		if err != nil || n == 0 {
			return err
		}
		added = true
		return s.events.Save(ctx, tx, EventPostLiked, l)
	})
	if err != nil {
		return false, fmt.Errorf("like: %w", err)
	}
	return added, nil
}

// Liked reports whether userID likes the post now.
func (s *Store) Liked(ctx context.Context, userID, postID int64) (bool, error) {
	liked, err := s.q.HasLike(ctx, sqlc.HasLikeParams{PostID: postID, UserID: userID})
	if err != nil {
		return false, fmt.Errorf("has like: %w", err)
	}
	return liked, nil
}

func (s *Store) Unlike(ctx context.Context, postID, userID int64) (bool, error) {
	n, err := s.q.RemoveLike(ctx, sqlc.RemoveLikeParams{PostID: postID, UserID: userID})
	if err != nil {
		return false, fmt.Errorf("unlike: %w", err)
	}
	return n > 0, nil
}

// LikesForPosts makes one query. Posts without likes are left out. viewerID is
// 0 when signed out.
func (s *Store) LikesForPosts(ctx context.Context, viewerID int64, postIDs []int64) (map[int64]post.Likes, error) {
	rows, err := s.q.LikesForPosts(ctx, sqlc.LikesForPostsParams{ViewerID: viewerID, PostIds: postIDs})
	if err != nil {
		return nil, fmt.Errorf("likes for posts: %w", err)
	}
	out := make(map[int64]post.Likes, len(rows))
	for _, row := range rows {
		out[row.PostID] = post.Likes{Count: int(row.LikeCount), ByMe: row.LikedByMe}
	}
	return out, nil
}
