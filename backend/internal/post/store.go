package post

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/anhtuta/friendfold/backend/internal/post/sqlc"
)

type repo interface {
	Insert(ctx context.Context, p Post) (Post, error)
	// Live returns a post that is not deleted, or ErrNotFound.
	Live(ctx context.Context, id int64) (Post, error)
	// Update changes body, privacy, updated_at and edited_at of the author's
	// live post. ErrNotFound if there is no such row.
	Update(ctx context.Context, p Post) (Post, error)
	// SoftDelete marks the author's live post deleted. ErrNotFound if none.
	SoftDelete(ctx context.Context, id, authorID int64, at time.Time) (Post, error)
	ListByAuthor(ctx context.Context, authorID int64, privacies []string, limit int32) ([]Post, error)
	ListByAuthorAfter(ctx context.Context, authorID int64, privacies []string, at time.Time, id int64, limit int32) ([]Post, error)
}

// Store is the Postgres implementation of repo.
type Store struct {
	q *sqlc.Queries
}

// NewStore wraps a pgx pool (or tx).
func NewStore(db sqlc.DBTX) *Store {
	return &Store{q: sqlc.New(db)}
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
	row, err := s.q.SoftDeletePost(ctx, sqlc.SoftDeletePostParams{ID: id, AuthorID: authorID, DeletedAt: pgTime(at)})
	if err != nil {
		return Post{}, mapErr("post delete", err)
	}
	return fromRow(row), nil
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
