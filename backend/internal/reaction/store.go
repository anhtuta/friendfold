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
	// Unlike reports whether it removed a like, and saves EventPostUnliked if so.
	Unlike(ctx context.Context, l Like) (bool, error)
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
	added, err := s.change(ctx, EventPostLiked, l, func(q *sqlc.Queries) (int64, error) {
		return q.AddLike(ctx, sqlc.AddLikeParams{
			PostID:    l.PostID,
			UserID:    l.UserID,
			CreatedAt: pgtype.Timestamptz{Time: at, Valid: true},
		})
	})
	if err != nil {
		return false, fmt.Errorf("like: %w", err)
	}
	return added, nil
}

// change runs write, and saves an event with it if it changed a row.
func (s *Store) change(ctx context.Context, event string, l Like, write func(*sqlc.Queries) (int64, error)) (bool, error) {
	var changed bool
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		n, err := write(sqlc.New(tx))
		if err != nil || n == 0 {
			return err
		}
		changed = true
		return s.events.Save(ctx, tx, event, l)
	})
	return changed && err == nil, err
}

// Liked reports whether userID likes the post now.
func (s *Store) Liked(ctx context.Context, userID, postID int64) (bool, error) {
	liked, err := s.q.HasLike(ctx, sqlc.HasLikeParams{PostID: postID, UserID: userID})
	if err != nil {
		return false, fmt.Errorf("has like: %w", err)
	}
	return liked, nil
}

func (s *Store) Unlike(ctx context.Context, l Like) (bool, error) {
	removed, err := s.change(ctx, EventPostUnliked, l, func(q *sqlc.Queries) (int64, error) {
		return q.RemoveLike(ctx, sqlc.RemoveLikeParams{PostID: l.PostID, UserID: l.UserID})
	})
	if err != nil {
		return false, fmt.Errorf("unlike: %w", err)
	}
	return removed, nil
}

// LikedByOthers reports whether anyone except authorID likes the post now.
func (s *Store) LikedByOthers(ctx context.Context, postID, authorID int64) (bool, error) {
	liked, err := s.q.HasLikeByOthers(ctx, sqlc.HasLikeByOthersParams{PostID: postID, AuthorID: authorID})
	if err != nil {
		return false, fmt.Errorf("has like by others: %w", err)
	}
	return liked, nil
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

// Likers is who likes a post, without its author.
type Likers struct {
	// Latest are the last few people who liked it, newest first.
	Latest []int64
	// Count is everyone who likes it.
	Count int
}

// LatestLikers makes one query for posts that are all by authorID, and names at
// most perPost people for each. Posts that never had a like are left out.
func (s *Store) LatestLikers(ctx context.Context, authorID int64, postIDs []int64, perPost int32) (map[int64]Likers, error) {
	rows, err := s.q.LatestLikers(ctx, sqlc.LatestLikersParams{AuthorID: authorID, PostIds: postIDs, PerPost: perPost})
	if err != nil {
		return nil, fmt.Errorf("latest likers: %w", err)
	}
	out := make(map[int64]Likers, len(rows))
	for _, row := range rows {
		out[row.PostID] = Likers{Latest: row.Latest, Count: int(row.Others)}
	}
	return out, nil
}
