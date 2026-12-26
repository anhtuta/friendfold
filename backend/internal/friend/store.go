package friend

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/anhtuta/friendfold/backend/internal/friend/sqlc"
	"github.com/anhtuta/friendfold/backend/internal/platform/outbox"
)

type repo interface {
	InTx(ctx context.Context, fn func(repo) error) error
	// SaveEvent adds an outbox event. It works only inside InTx.
	SaveEvent(ctx context.Context, eventType string, payload any) error
	// InsertRequest returns the existing request if the pair already has a
	// pending one in the same direction.
	InsertRequest(ctx context.Context, r Request) (Request, error)
	RequestByID(ctx context.Context, id int64) (Request, error)
	PendingByPair(ctx context.Context, fromID, toID int64) (Request, error)
	// RespondToPending moves a request out of pending. ErrNotFound means it is
	// missing or another request already answered it.
	RespondToPending(ctx context.Context, id int64, status string, at time.Time) (Request, error)
	// CancelPendingBetween returns the requests it cancelled, at most one in
	// each direction.
	CancelPendingBetween(ctx context.Context, a, b int64, at time.Time) ([]Request, error)
	CountPendingOutgoing(ctx context.Context, fromID int64) (int, error)
	ListIncoming(ctx context.Context, toID int64, limit int32) ([]Request, error)
	ListIncomingAfter(ctx context.Context, toID int64, at time.Time, id int64, limit int32) ([]Request, error)
	ListOutgoing(ctx context.Context, fromID int64, limit int32) ([]Request, error)
	ListOutgoingAfter(ctx context.Context, fromID int64, at time.Time, id int64, limit int32) ([]Request, error)
	InsertFriendship(ctx context.Context, userID, friendID int64, at time.Time) error
	AreFriends(ctx context.Context, userID, friendID int64) (bool, error)
	CountFriends(ctx context.Context, userID int64) (int, error)
	ListFriends(ctx context.Context, userID int64, limit int32) ([]Edge, error)
	ListFriendsAfter(ctx context.Context, userID int64, at time.Time, friendID int64, limit int32) ([]Edge, error)
	// FriendIDs lists at most limit friends, newest first, without blocked
	// pairs in either direction.
	FriendIDs(ctx context.Context, userID int64, limit int32) ([]int64, error)
	DeleteFriendshipPair(ctx context.Context, a, b int64) error
	Blocked(ctx context.Context, blockerID, blockedID int64) (bool, error)
	// BlockedAmong lists which of otherIDs are in a block with userID, in
	// either direction.
	BlockedAmong(ctx context.Context, userID int64, otherIDs []int64) ([]int64, error)
	InsertBlock(ctx context.Context, blockerID, blockedID int64, at time.Time) (Block, error)
	DeleteBlock(ctx context.Context, blockerID, blockedID int64) error
	ListBlocks(ctx context.Context, blockerID int64, limit int32) ([]Block, error)
	ListBlocksAfter(ctx context.Context, blockerID int64, at time.Time, blockedID int64, limit int32) ([]Block, error)
}

// DB is a pool that can also start transactions (a *pgxpool.Pool).
type DB interface {
	sqlc.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Store is the Postgres implementation of repo.
type Store struct {
	db     DB
	tx     pgx.Tx // nil outside InTx
	q      *sqlc.Queries
	events *outbox.Writer
}

// NewStore wraps a pgx pool. Events are saved through events.
func NewStore(db DB, events *outbox.Writer) *Store {
	return &Store{db: db, q: sqlc.New(db), events: events}
}

func (s *Store) InTx(ctx context.Context, fn func(repo) error) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("friend begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	inner := &Store{db: tx, tx: tx, q: sqlc.New(tx), events: s.events}
	if err := fn(inner); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("friend commit: %w", err)
	}
	return nil
}

func (s *Store) SaveEvent(ctx context.Context, eventType string, payload any) error {
	if s.tx == nil {
		return errors.New("friend: event saved outside a transaction")
	}
	return s.events.Save(ctx, s.tx, eventType, payload)
}

func (s *Store) InsertRequest(ctx context.Context, r Request) (Request, error) {
	row, err := s.q.InsertFriendRequest(ctx, sqlc.InsertFriendRequestParams{
		ID:          r.ID,
		FromUserID:  r.FromUserID,
		ToUserID:    r.ToUserID,
		Status:      r.Status,
		CreatedAt:   pgTime(r.CreatedAt),
		RespondedAt: pgTimePtr(r.RespondedAt, r.HasResponded),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return s.PendingByPair(ctx, r.FromUserID, r.ToUserID)
	}
	if err != nil {
		return Request{}, fmt.Errorf("friend insert request: %w", err)
	}
	return requestFromRow(row), nil
}

func (s *Store) RequestByID(ctx context.Context, id int64) (Request, error) {
	row, err := s.q.GetFriendRequestByID(ctx, id)
	if err != nil {
		return Request{}, mapNotFound(err, "friend get request")
	}
	return requestFromRow(row), nil
}

func (s *Store) PendingByPair(ctx context.Context, fromID, toID int64) (Request, error) {
	row, err := s.q.GetPendingByPair(ctx, sqlc.GetPendingByPairParams{
		FromUserID: fromID,
		ToUserID:   toID,
	})
	if err != nil {
		return Request{}, mapNotFound(err, "friend pending by pair")
	}
	return requestFromRow(row), nil
}

func (s *Store) RespondToPending(ctx context.Context, id int64, status string, at time.Time) (Request, error) {
	row, err := s.q.RespondToPendingRequest(ctx, sqlc.RespondToPendingRequestParams{
		ID:          id,
		Status:      status,
		RespondedAt: pgTime(at),
	})
	if err != nil {
		return Request{}, mapNotFound(err, "friend respond to request")
	}
	return requestFromRow(row), nil
}

func (s *Store) CancelPendingBetween(ctx context.Context, a, b int64, at time.Time) ([]Request, error) {
	rows, err := s.q.CancelPendingBetween(ctx, sqlc.CancelPendingBetweenParams{
		FromUserID:  a,
		ToUserID:    b,
		RespondedAt: pgTime(at),
	})
	if err != nil {
		return nil, fmt.Errorf("friend cancel pending: %w", err)
	}
	return requestsFromRows(rows), nil
}

func (s *Store) CountPendingOutgoing(ctx context.Context, fromID int64) (int, error) {
	n, err := s.q.CountPendingOutgoing(ctx, fromID)
	if err != nil {
		return 0, fmt.Errorf("friend count pending: %w", err)
	}
	return int(n), nil
}

func (s *Store) ListIncoming(ctx context.Context, toID int64, limit int32) ([]Request, error) {
	rows, err := s.q.ListIncomingPending(ctx, sqlc.ListIncomingPendingParams{
		ToUserID: toID,
		Limit:    limit,
	})
	if err != nil {
		return nil, fmt.Errorf("friend list incoming: %w", err)
	}
	return requestsFromRows(rows), nil
}

func (s *Store) ListIncomingAfter(ctx context.Context, toID int64, at time.Time, id int64, limit int32) ([]Request, error) {
	rows, err := s.q.ListIncomingPendingAfter(ctx, sqlc.ListIncomingPendingAfterParams{
		ToUserID:   toID,
		CreatedAt:  pgTime(at),
		ID:         id,
		FetchLimit: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("friend list incoming after: %w", err)
	}
	return requestsFromRows(rows), nil
}

func (s *Store) ListOutgoing(ctx context.Context, fromID int64, limit int32) ([]Request, error) {
	rows, err := s.q.ListOutgoingPending(ctx, sqlc.ListOutgoingPendingParams{
		FromUserID: fromID,
		Limit:      limit,
	})
	if err != nil {
		return nil, fmt.Errorf("friend list outgoing: %w", err)
	}
	return requestsFromRows(rows), nil
}

func (s *Store) ListOutgoingAfter(ctx context.Context, fromID int64, at time.Time, id int64, limit int32) ([]Request, error) {
	rows, err := s.q.ListOutgoingPendingAfter(ctx, sqlc.ListOutgoingPendingAfterParams{
		FromUserID: fromID,
		CreatedAt:  pgTime(at),
		ID:         id,
		FetchLimit: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("friend list outgoing after: %w", err)
	}
	return requestsFromRows(rows), nil
}

func (s *Store) InsertFriendship(ctx context.Context, userID, friendID int64, at time.Time) error {
	_, err := s.q.InsertFriendship(ctx, sqlc.InsertFriendshipParams{
		UserID:    userID,
		FriendID:  friendID,
		CreatedAt: pgTime(at),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("friend insert edge: %w", err)
	}
	return nil
}

func (s *Store) AreFriends(ctx context.Context, userID, friendID int64) (bool, error) {
	_, err := s.q.GetFriendship(ctx, sqlc.GetFriendshipParams{
		UserID:   userID,
		FriendID: friendID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("friend get edge: %w", err)
	}
	return true, nil
}

func (s *Store) CountFriends(ctx context.Context, userID int64) (int, error) {
	n, err := s.q.CountFriends(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("friend count: %w", err)
	}
	return int(n), nil
}

func (s *Store) ListFriends(ctx context.Context, userID int64, limit int32) ([]Edge, error) {
	rows, err := s.q.ListFriends(ctx, sqlc.ListFriendsParams{UserID: userID, Limit: limit})
	if err != nil {
		return nil, fmt.Errorf("friend list: %w", err)
	}
	return edgesFromRows(rows), nil
}

func (s *Store) ListFriendsAfter(ctx context.Context, userID int64, at time.Time, friendID int64, limit int32) ([]Edge, error) {
	rows, err := s.q.ListFriendsAfter(ctx, sqlc.ListFriendsAfterParams{
		UserID:     userID,
		CreatedAt:  pgTime(at),
		FriendID:   friendID,
		FetchLimit: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("friend list after: %w", err)
	}
	return edgesFromRows(rows), nil
}

func (s *Store) FriendIDs(ctx context.Context, userID int64, limit int32) ([]int64, error) {
	ids, err := s.q.ListFriendIDs(ctx, sqlc.ListFriendIDsParams{UserID: userID, FetchLimit: limit})
	if err != nil {
		return nil, fmt.Errorf("friend list ids: %w", err)
	}
	return ids, nil
}

func (s *Store) DeleteFriendshipPair(ctx context.Context, a, b int64) error {
	if err := s.q.DeleteFriendshipPair(ctx, sqlc.DeleteFriendshipPairParams{UserID: a, FriendID: b}); err != nil {
		return fmt.Errorf("friend delete pair: %w", err)
	}
	return nil
}

func (s *Store) Blocked(ctx context.Context, blockerID, blockedID int64) (bool, error) {
	_, err := s.q.GetBlock(ctx, sqlc.GetBlockParams{
		BlockerID: blockerID,
		BlockedID: blockedID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("friend get block: %w", err)
	}
	return true, nil
}

func (s *Store) BlockedAmong(ctx context.Context, userID int64, otherIDs []int64) ([]int64, error) {
	ids, err := s.q.ListBlockedAmong(ctx, sqlc.ListBlockedAmongParams{UserID: userID, OtherIds: otherIDs})
	if err != nil {
		return nil, fmt.Errorf("friend blocked among: %w", err)
	}
	return ids, nil
}

func (s *Store) InsertBlock(ctx context.Context, blockerID, blockedID int64, at time.Time) (Block, error) {
	row, err := s.q.InsertBlock(ctx, sqlc.InsertBlockParams{
		BlockerID: blockerID,
		BlockedID: blockedID,
		CreatedAt: pgTime(at),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			existing, getErr := s.q.GetBlock(ctx, sqlc.GetBlockParams{BlockerID: blockerID, BlockedID: blockedID})
			if getErr != nil {
				return Block{}, fmt.Errorf("friend get block after conflict: %w", getErr)
			}
			return Block{BlockerID: existing.BlockerID, BlockedID: existing.BlockedID, CreatedAt: existing.CreatedAt.Time}, nil
		}
		return Block{}, fmt.Errorf("friend insert block: %w", err)
	}
	return Block{BlockerID: row.BlockerID, BlockedID: row.BlockedID, CreatedAt: row.CreatedAt.Time}, nil
}

func (s *Store) DeleteBlock(ctx context.Context, blockerID, blockedID int64) error {
	_, err := s.q.DeleteBlock(ctx, sqlc.DeleteBlockParams{BlockerID: blockerID, BlockedID: blockedID})
	if err != nil {
		return mapNotFound(err, "friend delete block")
	}
	return nil
}

func (s *Store) ListBlocks(ctx context.Context, blockerID int64, limit int32) ([]Block, error) {
	rows, err := s.q.ListBlocks(ctx, sqlc.ListBlocksParams{BlockerID: blockerID, Limit: limit})
	if err != nil {
		return nil, fmt.Errorf("friend list blocks: %w", err)
	}
	return blocksFromRows(rows), nil
}

func (s *Store) ListBlocksAfter(ctx context.Context, blockerID int64, at time.Time, blockedID int64, limit int32) ([]Block, error) {
	rows, err := s.q.ListBlocksAfter(ctx, sqlc.ListBlocksAfterParams{
		BlockerID:  blockerID,
		CreatedAt:  pgTime(at),
		BlockedID:  blockedID,
		FetchLimit: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("friend list blocks after: %w", err)
	}
	return blocksFromRows(rows), nil
}

func blocksFromRows(rows []sqlc.Block) []Block {
	out := make([]Block, 0, len(rows))
	for _, row := range rows {
		out = append(out, Block{BlockerID: row.BlockerID, BlockedID: row.BlockedID, CreatedAt: row.CreatedAt.Time})
	}
	return out
}

func mapNotFound(err error, op string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return fmt.Errorf("%s: %w", op, err)
}

func requestFromRow(row sqlc.FriendRequest) Request {
	r := Request{
		ID:         row.ID,
		FromUserID: row.FromUserID,
		ToUserID:   row.ToUserID,
		Status:     row.Status,
		CreatedAt:  row.CreatedAt.Time,
	}
	if row.RespondedAt.Valid {
		r.RespondedAt = row.RespondedAt.Time
		r.HasResponded = true
	}
	return r
}

func requestsFromRows(rows []sqlc.FriendRequest) []Request {
	out := make([]Request, 0, len(rows))
	for _, row := range rows {
		out = append(out, requestFromRow(row))
	}
	return out
}

func edgesFromRows(rows []sqlc.Friendship) []Edge {
	out := make([]Edge, 0, len(rows))
	for _, row := range rows {
		out = append(out, Edge{UserID: row.UserID, FriendID: row.FriendID, CreatedAt: row.CreatedAt.Time})
	}
	return out
}

func pgTime(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}

func pgTimePtr(t time.Time, ok bool) pgtype.Timestamptz {
	if !ok {
		return pgtype.Timestamptz{}
	}
	return pgTime(t)
}
