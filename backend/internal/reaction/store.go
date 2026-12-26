package reaction

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/anhtuta/friendfold/backend/internal/post"
	"github.com/anhtuta/friendfold/backend/internal/reaction/sqlc"
)

type repo interface {
	// Like reports whether it added a like; false means it was there already.
	Like(ctx context.Context, postID, userID int64, at time.Time) (bool, error)
	// Unlike reports whether it removed a like.
	Unlike(ctx context.Context, postID, userID int64) (bool, error)
	LikesForPosts(ctx context.Context, viewerID int64, postIDs []int64) (map[int64]post.Likes, error)
}

// Store is the Postgres implementation of repo. It also gives the post module
// its like counts.
type Store struct {
	q *sqlc.Queries
}

// NewStore wraps a pgx pool.
func NewStore(db sqlc.DBTX) *Store {
	return &Store{q: sqlc.New(db)}
}

func (s *Store) Like(ctx context.Context, postID, userID int64, at time.Time) (bool, error) {
	n, err := s.q.AddLike(ctx, sqlc.AddLikeParams{
		PostID:    postID,
		UserID:    userID,
		CreatedAt: pgtype.Timestamptz{Time: at, Valid: true},
	})
	if err != nil {
		return false, fmt.Errorf("like: %w", err)
	}
	return n > 0, nil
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
