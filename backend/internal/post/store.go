package post

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/anhtuta/friendfold/backend/internal/platform/outbox"
	"github.com/anhtuta/friendfold/backend/internal/post/sqlc"
)

type repo interface {
	Insert(ctx context.Context, p Post) (Post, error)
	// Live returns a post that is not deleted, or ErrNotFound.
	Live(ctx context.Context, id int64) (Post, error)
	// Update changes body, privacy, updated_at and edited_at of the author's
	// live post. ErrNotFound if there is no such row.
	Update(ctx context.Context, p Post) (Post, error)
	// SoftDelete marks the author's live post deleted, and saves EventDeleted
	// with it. ErrNotFound if none.
	SoftDelete(ctx context.Context, id, authorID int64, at time.Time) (Post, error)
	ListByAuthor(ctx context.Context, authorID int64, privacies []string, limit int32) ([]Post, error)
	ListByAuthorAfter(ctx context.Context, authorID int64, privacies []string, at time.Time, id int64, limit int32) ([]Post, error)
	// ListFeed returns the newest live posts by authorIDs: public and friends
	// posts, and any privacy when the author is viewerID.
	ListFeed(ctx context.Context, viewerID int64, authorIDs []int64, limit int32) ([]Post, error)
	ListFeedAfter(ctx context.Context, viewerID int64, authorIDs []int64, at time.Time, id int64, limit int32) ([]Post, error)

	// InsertWithMedia inserts p and claims mediaIDs for it in one
	// transaction. Each photo must be the author's, unattached, and created
	// after since; otherwise nothing is saved and the error is
	// ErrInvalidMedia. The returned post carries its photos.
	InsertWithMedia(ctx context.Context, p Post, mediaIDs []int64, since time.Time) (Post, error)
	InsertMedia(ctx context.Context, m Media) (Media, error)
	CountRecentUnattached(ctx context.Context, authorID int64, since time.Time) (int, error)
	// DeleteUnattachedMedia removes the author's unattached photo row and
	// returns it, so its files can be deleted. ErrNotFound if there is none.
	DeleteUnattachedMedia(ctx context.Context, id, authorID int64) (Media, error)
	// MediaForPosts returns photos by post id, each list in display order.
	MediaForPosts(ctx context.Context, postIDs []int64) (map[int64][]Media, error)
	DeleteMediaRow(ctx context.Context, id int64) error
}

// TxDB is a pool that can also start transactions (a *pgxpool.Pool).
type TxDB interface {
	sqlc.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Store is the Postgres implementation of repo.
type Store struct {
	db     TxDB
	q      *sqlc.Queries
	events *outbox.Writer
}

// NewStore wraps a pgx pool. Events are saved through events.
func NewStore(db TxDB, events *outbox.Writer) *Store {
	return &Store{db: db, q: sqlc.New(db), events: events}
}

func (s *Store) Insert(ctx context.Context, p Post) (Post, error) {
	row, err := s.q.InsertPost(ctx, sqlc.InsertPostParams{
		ID:        p.ID,
		AuthorID:  p.AuthorID,
		Body:      p.Body,
		Privacy:   p.Privacy,
		CreatedAt: pgTime(p.CreatedAt),
	})
	if err != nil {
		return Post{}, fmt.Errorf("post insert: %w", err)
	}
	return fromRow(row), nil
}

func (s *Store) Live(ctx context.Context, id int64) (Post, error) {
	row, err := s.q.GetLivePost(ctx, id)
	if err != nil {
		return Post{}, mapErr("post get", err)
	}
	return fromRow(row), nil
}

func (s *Store) Update(ctx context.Context, p Post) (Post, error) {
	row, err := s.q.UpdatePost(ctx, sqlc.UpdatePostParams{
		ID:        p.ID,
		AuthorID:  p.AuthorID,
		Body:      p.Body,
		Privacy:   p.Privacy,
		UpdatedAt: pgTime(p.UpdatedAt),
		EditedAt:  pgTime(p.EditedAt),
	})
	if err != nil {
		return Post{}, mapErr("post update", err)
	}
	return fromRow(row), nil
}

func (s *Store) SoftDelete(ctx context.Context, id, authorID int64, at time.Time) (Post, error) {
	var out Post
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		row, err := s.q.WithTx(tx).SoftDeletePost(ctx, sqlc.SoftDeletePostParams{ID: id, AuthorID: authorID, DeletedAt: pgTime(at)})
		if err != nil {
			return err
		}
		out = fromRow(row)
		return s.events.Save(ctx, tx, EventDeleted, Deleted{PostID: id})
	})
	if err != nil {
		return Post{}, mapErr("post delete", err)
	}
	return out, nil
}

func (s *Store) ListByAuthor(ctx context.Context, authorID int64, privacies []string, limit int32) ([]Post, error) {
	rows, err := s.q.ListAuthorPosts(ctx, sqlc.ListAuthorPostsParams{AuthorID: authorID, Privacies: privacies, FetchLimit: limit})
	if err != nil {
		return nil, fmt.Errorf("post list: %w", err)
	}
	return fromRows(rows), nil
}

func (s *Store) ListByAuthorAfter(ctx context.Context, authorID int64, privacies []string, at time.Time, id int64, limit int32) ([]Post, error) {
	rows, err := s.q.ListAuthorPostsAfter(ctx, sqlc.ListAuthorPostsAfterParams{
		AuthorID:   authorID,
		Privacies:  privacies,
		CreatedAt:  pgTime(at),
		ID:         id,
		FetchLimit: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("post list: %w", err)
	}
	return fromRows(rows), nil
}

func (s *Store) ListFeed(ctx context.Context, viewerID int64, authorIDs []int64, limit int32) ([]Post, error) {
	rows, err := s.q.ListFeedPosts(ctx, sqlc.ListFeedPostsParams{AuthorIds: authorIDs, ViewerID: viewerID, FetchLimit: limit})
	if err != nil {
		return nil, fmt.Errorf("post feed: %w", err)
	}
	return fromRows(rows), nil
}

func (s *Store) ListFeedAfter(ctx context.Context, viewerID int64, authorIDs []int64, at time.Time, id int64, limit int32) ([]Post, error) {
	rows, err := s.q.ListFeedPostsAfter(ctx, sqlc.ListFeedPostsAfterParams{
		AuthorIds:  authorIDs,
		ViewerID:   viewerID,
		CreatedAt:  pgTime(at),
		ID:         id,
		FetchLimit: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("post feed: %w", err)
	}
	return fromRows(rows), nil
}

func (s *Store) InsertWithMedia(ctx context.Context, p Post, mediaIDs []int64, since time.Time) (out Post, err error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return Post{}, fmt.Errorf("post begin: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()
	q := s.q.WithTx(tx)
	row, err := q.InsertPost(ctx, sqlc.InsertPostParams{
		ID:        p.ID,
		AuthorID:  p.AuthorID,
		Body:      p.Body,
		Privacy:   p.Privacy,
		CreatedAt: pgTime(p.CreatedAt),
	})
	if err != nil {
		return Post{}, fmt.Errorf("post insert: %w", err)
	}
	claimed, err := q.AttachMedia(ctx, sqlc.AttachMediaParams{
		PostID:   pgtype.Int8{Int64: p.ID, Valid: true},
		AuthorID: p.AuthorID,
		Since:    pgTime(since),
		MediaIds: mediaIDs,
	})
	if err != nil {
		return Post{}, fmt.Errorf("post attach media: %w", err)
	}
	if claimed != int64(len(mediaIDs)) {
		return Post{}, ErrInvalidMedia
	}
	rows, err := q.ListMediaForPosts(ctx, []int64{p.ID})
	if err != nil {
		return Post{}, fmt.Errorf("post list media: %w", err)
	}
	if err = tx.Commit(ctx); err != nil {
		return Post{}, fmt.Errorf("post commit: %w", err)
	}
	out = fromRow(row)
	out.Photos = mediaFromRows(rows)
	return out, nil
}

func (s *Store) InsertMedia(ctx context.Context, m Media) (Media, error) {
	row, err := s.q.InsertPostMedia(ctx, sqlc.InsertPostMediaParams{
		ID:         m.ID,
		AuthorID:   m.AuthorID,
		FeedKey:    m.FeedKey,
		FeedWidth:  int32(m.FeedWidth),
		FeedHeight: int32(m.FeedHeight),
		FullKey:    m.FullKey,
		FullWidth:  int32(m.FullWidth),
		FullHeight: int32(m.FullHeight),
		Bytes:      int32(m.Bytes),
		CreatedAt:  pgTime(m.CreatedAt),
	})
	if err != nil {
		return Media{}, fmt.Errorf("post media insert: %w", err)
	}
	return mediaFromRow(row), nil
}

func (s *Store) CountRecentUnattached(ctx context.Context, authorID int64, since time.Time) (int, error) {
	n, err := s.q.CountRecentUnattachedMedia(ctx, sqlc.CountRecentUnattachedMediaParams{AuthorID: authorID, Since: pgTime(since)})
	if err != nil {
		return 0, fmt.Errorf("post media count: %w", err)
	}
	return int(n), nil
}

func (s *Store) DeleteUnattachedMedia(ctx context.Context, id, authorID int64) (Media, error) {
	row, err := s.q.DeleteUnattachedMedia(ctx, sqlc.DeleteUnattachedMediaParams{ID: id, AuthorID: authorID})
	if err != nil {
		return Media{}, mapErr("post media delete", err)
	}
	return Media{ID: id, AuthorID: authorID, FeedKey: row.FeedKey, FullKey: row.FullKey}, nil
}

func (s *Store) MediaForPosts(ctx context.Context, postIDs []int64) (map[int64][]Media, error) {
	out := map[int64][]Media{}
	if len(postIDs) == 0 {
		return out, nil
	}
	rows, err := s.q.ListMediaForPosts(ctx, postIDs)
	if err != nil {
		return nil, fmt.Errorf("post media list: %w", err)
	}
	for _, m := range mediaFromRows(rows) {
		out[m.PostID] = append(out[m.PostID], m)
	}
	return out, nil
}

func (s *Store) DeleteMediaRow(ctx context.Context, id int64) error {
	if err := s.q.DeletePostMediaRow(ctx, id); err != nil {
		return fmt.Errorf("post media row delete: %w", err)
	}
	return nil
}

func mediaFromRows(rows []sqlc.PostMedia) []Media {
	out := make([]Media, 0, len(rows))
	for _, row := range rows {
		out = append(out, mediaFromRow(row))
	}
	return out
}

func mediaFromRow(row sqlc.PostMedia) Media {
	return Media{
		ID:         row.ID,
		AuthorID:   row.AuthorID,
		PostID:     row.PostID.Int64,
		SortOrder:  int(row.SortOrder.Int32),
		FeedKey:    row.FeedKey,
		FeedWidth:  int(row.FeedWidth),
		FeedHeight: int(row.FeedHeight),
		FullKey:    row.FullKey,
		FullWidth:  int(row.FullWidth),
		FullHeight: int(row.FullHeight),
		Bytes:      int(row.Bytes),
		CreatedAt:  row.CreatedAt.Time.UTC(),
	}
}

func mapErr(op string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return fmt.Errorf("%s: %w", op, err)
}

func fromRows(rows []sqlc.Post) []Post {
	out := make([]Post, 0, len(rows))
	for _, row := range rows {
		out = append(out, fromRow(row))
	}
	return out
}

func fromRow(row sqlc.Post) Post {
	p := Post{
		ID:        row.ID,
		AuthorID:  row.AuthorID,
		Body:      row.Body,
		Privacy:   row.Privacy,
		CreatedAt: row.CreatedAt.Time.UTC(),
		UpdatedAt: row.UpdatedAt.Time.UTC(),
	}
	if row.EditedAt.Valid {
		p.EditedAt = row.EditedAt.Time.UTC()
	}
	return p
}

// pgTime maps the zero time to NULL.
func pgTime(t time.Time) pgtype.Timestamptz {
	if t.IsZero() {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: t, Valid: true}
}
