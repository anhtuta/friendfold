package comment

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/anhtuta/friendfold/backend/internal/comment/sqlc"
	"github.com/anhtuta/friendfold/backend/internal/platform/outbox"
	"github.com/anhtuta/friendfold/backend/internal/post"
)

type repo interface {
	// Get returns deleted comments too, or post.ErrNotFound.
	Get(ctx context.Context, id int64) (Comment, error)
	// Insert saves EventCreated with the comment. It returns post.ErrNotFound if
	// the parent was deleted meanwhile.
	Insert(ctx context.Context, c Comment, event Created) (Comment, error)
	UpdateBody(ctx context.Context, id, authorID int64, body string, at time.Time) (Comment, error)
	// Delete saves EventDeleted too. It returns post.ErrNotFound if c was already
	// deleted.
	Delete(ctx context.Context, c Comment, at time.Time) error
	// ListTop is a post's top-level comments, newest first: live ones, and
	// deleted ones that still have replies.
	ListTop(ctx context.Context, postID int64, after position, limit int32) ([]Comment, error)
	// ListReplies is the live replies to one comment, oldest first.
	ListReplies(ctx context.Context, parentID int64, after position, limit int32) ([]Comment, error)
	// FirstReplies is the first live replies to each of parentIDs, oldest
	// first, with one query.
	FirstReplies(ctx context.Context, parentIDs []int64, perParent int32) ([]Comment, error)
}

// position is a place in a list; the zero value is the start.
type position struct {
	at time.Time
	id int64
}

// Store is the Postgres implementation of repo. It also gives the post module
// its comment counts.
type Store struct {
	db     post.TxDB
	q      *sqlc.Queries
	events *outbox.Writer
}

// NewStore wraps a pgx pool. Events are saved through events.
func NewStore(db post.TxDB, events *outbox.Writer) *Store {
	return &Store{db: db, q: sqlc.New(db), events: events}
}

func (s *Store) Get(ctx context.Context, id int64) (Comment, error) {
	row, err := s.q.GetComment(ctx, id)
	if err != nil {
		return Comment{}, mapErr(err, "get comment")
	}
	return fromRow(row), nil
}

// IsLive reports whether a comment exists and is not deleted.
func (s *Store) IsLive(ctx context.Context, id int64) (bool, error) {
	live, err := s.q.IsLiveComment(ctx, id)
	if err != nil {
		return false, fmt.Errorf("comment is live: %w", err)
	}
	return live, nil
}

func (s *Store) Insert(ctx context.Context, c Comment, event Created) (Comment, error) {
	var out Comment
	err := s.inTx(ctx, func(tx pgx.Tx, q *sqlc.Queries) error {
		// Lock order everywhere: parent comment, then the post's count.
		if c.ParentID != 0 {
			if _, err := q.LockLiveTopComment(ctx, c.ParentID); err != nil {
				return mapErr(err, "lock parent comment")
			}
		}
		row, err := q.InsertComment(ctx, sqlc.InsertCommentParams{
			ID:        c.ID,
			PostID:    c.PostID,
			AuthorID:  c.AuthorID,
			ParentID:  pgtype.Int8{Int64: c.ParentID, Valid: c.ParentID != 0},
			Body:      c.Body,
			CreatedAt: pgTime(c.CreatedAt),
		})
		if err != nil {
			return fmt.Errorf("insert comment: %w", err)
		}
		out = fromRow(row)
		if c.ParentID != 0 {
			if err := q.AddToReplyCount(ctx, sqlc.AddToReplyCountParams{ID: c.ParentID, Delta: 1}); err != nil {
				return fmt.Errorf("count reply: %w", err)
			}
		}
		if err := q.CountNewComment(ctx, c.PostID); err != nil {
			return fmt.Errorf("count comment: %w", err)
		}
		return s.events.Save(ctx, tx, EventCreated, event)
	})
	return out, err
}

func (s *Store) UpdateBody(ctx context.Context, id, authorID int64, body string, at time.Time) (Comment, error) {
	row, err := s.q.UpdateCommentBody(ctx, sqlc.UpdateCommentBodyParams{
		ID: id, AuthorID: authorID, Body: body, EditedAt: pgTime(at),
	})
	if err != nil {
		return Comment{}, mapErr(err, "update comment")
	}
	return fromRow(row), nil
}

func (s *Store) Delete(ctx context.Context, c Comment, at time.Time) error {
	return s.inTx(ctx, func(tx pgx.Tx, q *sqlc.Queries) error {
		if c.ParentID != 0 {
			if _, err := q.LockComment(ctx, c.ParentID); err != nil {
				return mapErr(err, "lock parent comment")
			}
		}
		n, err := q.SoftDeleteComment(ctx, sqlc.SoftDeleteCommentParams{ID: c.ID, DeletedAt: pgTime(at)})
		if err != nil {
			return fmt.Errorf("delete comment: %w", err)
		}
		if n == 0 {
			return post.ErrNotFound
		}
		if c.ParentID != 0 {
			if err := q.AddToReplyCount(ctx, sqlc.AddToReplyCountParams{ID: c.ParentID, Delta: -1}); err != nil {
				return fmt.Errorf("uncount reply: %w", err)
			}
		}
		if err := q.UncountComment(ctx, c.PostID); err != nil {
			return fmt.Errorf("uncount comment: %w", err)
		}
		return s.events.Save(ctx, tx, EventDeleted, Deleted{CommentID: c.ID})
	})
}

func (s *Store) ListTop(ctx context.Context, postID int64, after position, limit int32) ([]Comment, error) {
	var rows []sqlc.Comment
	var err error
	if after.id == 0 {
		rows, err = s.q.ListTopComments(ctx, sqlc.ListTopCommentsParams{PostID: postID, FetchLimit: limit})
	} else {
		rows, err = s.q.ListTopCommentsAfter(ctx, sqlc.ListTopCommentsAfterParams{
			PostID: postID, CreatedAt: pgTime(after.at), ID: after.id, FetchLimit: limit,
		})
	}
	return fromRows(rows, err, "list comments")
}

func (s *Store) ListReplies(ctx context.Context, parentID int64, after position, limit int32) ([]Comment, error) {
	var rows []sqlc.Comment
	var err error
	if after.id == 0 {
		rows, err = s.q.ListReplies(ctx, sqlc.ListRepliesParams{ParentID: parentID, FetchLimit: limit})
	} else {
		rows, err = s.q.ListRepliesAfter(ctx, sqlc.ListRepliesAfterParams{
			ParentID: parentID, CreatedAt: pgTime(after.at), ID: after.id, FetchLimit: limit,
		})
	}
	return fromRows(rows, err, "list replies")
}

func (s *Store) FirstReplies(ctx context.Context, parentIDs []int64, perParent int32) ([]Comment, error) {
	rows, err := s.q.FirstReplies(ctx, sqlc.FirstRepliesParams{ParentIds: parentIDs, PerParent: perParent})
	return fromRows(rows, err, "first replies")
}

// CommentCountsForPosts makes one query. Posts that never had a comment are
// left out.
func (s *Store) CommentCountsForPosts(ctx context.Context, postIDs []int64) (map[int64]int, error) {
	rows, err := s.q.CommentCountsForPosts(ctx, postIDs)
	if err != nil {
		return nil, fmt.Errorf("comment counts: %w", err)
	}
	out := make(map[int64]int, len(rows))
	for _, row := range rows {
		out[row.PostID] = int(row.CommentCount)
	}
	return out, nil
}

func (s *Store) inTx(ctx context.Context, fn func(tx pgx.Tx, q *sqlc.Queries) error) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("comment begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx, sqlc.New(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("comment commit: %w", err)
	}
	return nil
}

func mapErr(err error, op string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return post.ErrNotFound
	}
	return fmt.Errorf("%s: %w", op, err)
}

func fromRows(rows []sqlc.Comment, err error, op string) ([]Comment, error) {
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	out := make([]Comment, 0, len(rows))
	for _, row := range rows {
		out = append(out, fromRow(row))
	}
	return out, nil
}

func fromRow(row sqlc.Comment) Comment {
	return Comment{
		ID:         row.ID,
		PostID:     row.PostID,
		AuthorID:   row.AuthorID,
		ParentID:   row.ParentID.Int64,
		Body:       row.Body,
		ReplyCount: int(row.ReplyCount),
		CreatedAt:  row.CreatedAt.Time,
		EditedAt:   row.EditedAt.Time,
		DeletedAt:  row.DeletedAt.Time,
	}
}

func pgTime(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}
