package friend

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/anhtuta/friendfold/backend/internal/platform/ratelimit"
)

const (
	sendLimit     = 50
	respondLimit  = 60
	unfriendLimit = 30
	blockLimit    = 30
	listLimit     = 120
	limitWindow   = 15 * time.Minute
)

type idGen interface {
	Next(ctx context.Context) (int64, error)
}

// People hydrates public cards. Implemented by profile in cmd/api.
type People interface {
	ByUsername(ctx context.Context, username string) (Person, error)
	ByIDs(ctx context.Context, ids []int64) (map[int64]Person, error)
}

// Outbox events, saved with the change they describe. The payload is a
// RequestEvent, or a BlockEvent for EventBlocked.
const (
	EventRequestSent     = "friend.request_sent"
	EventRequestAccepted = "friend.request_accepted"
	// EventRequestClosed is a request that is no longer pending, whatever the
	// answer. A block closes requests too, but saves only EventBlocked.
	EventRequestClosed = "friend.request_closed"
	EventBlocked       = "friend.blocked"
)

// RequestEvent is one friend request, from its sender to its recipient.
type RequestEvent struct {
	RequestID  int64 `json:"requestId,string"`
	FromUserID int64 `json:"fromUserId,string"`
	ToUserID   int64 `json:"toUserId,string"`
}

// BlockEvent is one person blocking another.
type BlockEvent struct {
	BlockerID int64 `json:"blockerId,string"`
	BlockedID int64 `json:"blockedId,string"`
}

func requestEvent(r Request) RequestEvent {
	return RequestEvent{RequestID: r.ID, FromUserID: r.FromUserID, ToUserID: r.ToUserID}
}

type limiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (ratelimit.Result, error)
}

// Service is the friend use-case layer.
type Service struct {
	repo    repo
	people  People
	ids     idGen
	limiter limiter
	logger  *slog.Logger
	now     func() time.Time
}

// NewService wires dependencies. limiter and logger may be nil.
func NewService(repo repo, people People, ids idGen, limiter limiter, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		repo:    repo,
		people:  people,
		ids:     ids,
		limiter: limiter,
		logger:  logger,
		now:     time.Now,
	}
}

// SendResult is POST /v1/friend-requests.
type SendResult struct {
	Request Request
	Created bool
}

// Send creates a pending request, returns an existing pending one, or auto-accepts.
func (s *Service) Send(ctx context.Context, fromID int64, username, ip string) (SendResult, error) {
	_ = ip
	if err := s.hit(ctx, "send", fromID, sendLimit); err != nil {
		return SendResult{}, err
	}
	name, err := normalizeUsername(username)
	if err != nil {
		return SendResult{}, err
	}
	target, err := s.people.ByUsername(ctx, name)
	if err != nil {
		return SendResult{}, mapPeopleErr(err)
	}
	if target.ID == fromID {
		return SendResult{}, ValidationError{Msg: "cannot friend yourself"}
	}
	if err := s.denyIfBlocked(ctx, fromID, target.ID); err != nil {
		return SendResult{}, err
	}
	friends, err := s.repo.AreFriends(ctx, fromID, target.ID)
	if err != nil {
		return SendResult{}, err
	}
	if friends {
		return SendResult{}, ErrAlreadyFriends
	}
	if existing, err := s.repo.PendingByPair(ctx, fromID, target.ID); err == nil {
		out, hydErr := s.hydrateRequest(ctx, existing)
		if hydErr != nil {
			return SendResult{}, hydErr
		}
		return SendResult{Request: out, Created: false}, nil
	} else if !errors.Is(err, ErrNotFound) {
		return SendResult{}, err
	}
	if incoming, err := s.repo.PendingByPair(ctx, target.ID, fromID); err == nil {
		accepted, accErr := s.accept(ctx, fromID, incoming.ID)
		if accErr != nil {
			return SendResult{}, accErr
		}
		return SendResult{Request: accepted, Created: false}, nil
	} else if !errors.Is(err, ErrNotFound) {
		return SendResult{}, err
	}
	pending, err := s.repo.CountPendingOutgoing(ctx, fromID)
	if err != nil {
		return SendResult{}, err
	}
	if pending >= PendingCap {
		return SendResult{}, ErrPendingLimit
	}
	if err := s.denyIfCapped(ctx, fromID, target.ID); err != nil {
		return SendResult{}, err
	}
	id, err := s.ids.Next(ctx)
	if err != nil {
		return SendResult{}, fmt.Errorf("friend id: %w", err)
	}
	now := s.now().UTC()
	var row Request
	err = s.repo.InTx(ctx, func(tx repo) error {
		var txErr error
		row, txErr = tx.InsertRequest(ctx, Request{
			ID:         id,
			FromUserID: fromID,
			ToUserID:   target.ID,
			Status:     StatusPending,
			CreatedAt:  now,
		})
		// Another ID means the same request was sent twice at once. The other one
		// saved the event.
		if txErr != nil || row.ID != id {
			return txErr
		}
		return tx.SaveEvent(ctx, EventRequestSent, requestEvent(row))
	})
	if err != nil {
		return SendResult{}, err
	}
	out, err := s.hydrateRequest(ctx, row)
	if err != nil {
		return SendResult{}, err
	}
	return SendResult{Request: out, Created: row.ID == id}, nil
}

// Accept marks a pending request accepted and writes both friendship rows.
func (s *Service) Accept(ctx context.Context, viewerID, requestID int64) (Request, error) {
	if err := s.hit(ctx, "respond", viewerID, respondLimit); err != nil {
		return Request{}, err
	}
	return s.accept(ctx, viewerID, requestID)
}

func (s *Service) accept(ctx context.Context, viewerID, requestID int64) (Request, error) {
	req, err := s.repo.RequestByID(ctx, requestID)
	if err != nil {
		return Request{}, err
	}
	if req.ToUserID != viewerID {
		return Request{}, ErrNotFound
	}
	if req.Status == StatusAccepted {
		return s.hydrateRequest(ctx, req)
	}
	if req.Status != StatusPending {
		return Request{}, ErrNotFound
	}
	if err := s.denyIfBlocked(ctx, req.FromUserID, req.ToUserID); err != nil {
		return Request{}, err
	}
	if err := s.denyIfCapped(ctx, req.FromUserID, req.ToUserID); err != nil {
		return Request{}, err
	}
	now := s.now().UTC()
	var accepted Request
	err = s.repo.InTx(ctx, func(tx repo) error {
		var txErr error
		accepted, txErr = tx.RespondToPending(ctx, req.ID, StatusAccepted, now)
		if txErr != nil {
			return txErr
		}
		// A request in the other direction ends too.
		cancelled, txErr := tx.CancelPendingBetween(ctx, req.FromUserID, req.ToUserID, now)
		if txErr != nil {
			return txErr
		}
		for _, closed := range append(cancelled, accepted) {
			if txErr = tx.SaveEvent(ctx, EventRequestClosed, requestEvent(closed)); txErr != nil {
				return txErr
			}
		}
		if txErr = tx.InsertFriendship(ctx, req.ToUserID, req.FromUserID, now); txErr != nil {
			return txErr
		}
		if txErr = tx.InsertFriendship(ctx, req.FromUserID, req.ToUserID, now); txErr != nil {
			return txErr
		}
		return tx.SaveEvent(ctx, EventRequestAccepted, requestEvent(accepted))
	})
	if errors.Is(err, ErrNotFound) {
		// Answered since the check above. Losing to another accept still succeeds;
		// losing to a block, cancel, or decline does not.
		latest, getErr := s.repo.RequestByID(ctx, req.ID)
		if getErr != nil {
			return Request{}, getErr
		}
		if latest.Status == StatusAccepted {
			return s.hydrateRequest(ctx, latest)
		}
	}
	if err != nil {
		return Request{}, err
	}
	return s.hydrateRequest(ctx, accepted)
}

// Decline marks a pending request declined. Recipient only.
func (s *Service) Decline(ctx context.Context, viewerID, requestID int64) (Request, error) {
	if err := s.hit(ctx, "respond", viewerID, respondLimit); err != nil {
		return Request{}, err
	}
	return s.respond(ctx, viewerID, requestID, true, StatusDeclined)
}

// Cancel marks a pending request cancelled. Sender only.
func (s *Service) Cancel(ctx context.Context, viewerID, requestID int64) (Request, error) {
	if err := s.hit(ctx, "respond", viewerID, respondLimit); err != nil {
		return Request{}, err
	}
	return s.respond(ctx, viewerID, requestID, false, StatusCancelled)
}

func (s *Service) respond(ctx context.Context, viewerID, requestID int64, asRecipient bool, status string) (Request, error) {
	req, err := s.repo.RequestByID(ctx, requestID)
	if err != nil {
		return Request{}, err
	}
	if asRecipient && req.ToUserID != viewerID {
		return Request{}, ErrNotFound
	}
	if !asRecipient && req.FromUserID != viewerID {
		return Request{}, ErrNotFound
	}
	if req.Status != StatusPending {
		return Request{}, ErrNotFound
	}
	now := s.now().UTC()
	var updated Request
	err = s.repo.InTx(ctx, func(tx repo) error {
		var txErr error
		if updated, txErr = tx.RespondToPending(ctx, req.ID, status, now); txErr != nil {
			return txErr
		}
		return tx.SaveEvent(ctx, EventRequestClosed, requestEvent(updated))
	})
	if err != nil {
		return Request{}, err
	}
	return s.hydrateRequest(ctx, updated)
}

// ListRequests returns the caller's incoming or outgoing pending requests.
func (s *Service) ListRequests(ctx context.Context, viewerID int64, box, cursor string, limit int32) (RequestPage, error) {
	if err := s.hit(ctx, "list", viewerID, listLimit); err != nil {
		return RequestPage{}, err
	}
	if box != BoxIncoming && box != BoxOutgoing {
		return RequestPage{}, ValidationError{Msg: "box must be incoming or outgoing"}
	}
	fetch := limit + 1
	var (
		rows []Request
		err  error
	)
	if cursor == "" {
		if box == BoxIncoming {
			rows, err = s.repo.ListIncoming(ctx, viewerID, fetch)
		} else {
			rows, err = s.repo.ListOutgoing(ctx, viewerID, fetch)
		}
	} else {
		at, id, decErr := decodeCursor(cursor)
		if decErr != nil {
			return RequestPage{}, decErr
		}
		if box == BoxIncoming {
			rows, err = s.repo.ListIncomingAfter(ctx, viewerID, at, id, fetch)
		} else {
			rows, err = s.repo.ListOutgoingAfter(ctx, viewerID, at, id, fetch)
		}
	}
	if err != nil {
		return RequestPage{}, err
	}
	var next string
	if int32(len(rows)) > limit {
		last := rows[limit-1]
		next = encodeCursor(last.CreatedAt, last.ID)
		rows = rows[:limit]
	}
	out, err := s.hydrateRequests(ctx, rows)
	if err != nil {
		return RequestPage{}, err
	}
	return RequestPage{Items: out, NextCursor: next}, nil
}

// ListMine is GET /v1/friends.
func (s *Service) ListMine(ctx context.Context, viewerID int64, cursor string, limit int32) (FriendPage, error) {
	return s.listFriendsOf(ctx, viewerID, viewerID, cursor, limit)
}

// ListOfUser is GET /v1/users/{username}/friends.
func (s *Service) ListOfUser(ctx context.Context, viewerID int64, username, cursor string, limit int32) (FriendPage, error) {
	owner, err := s.lookupUser(ctx, username)
	if err != nil {
		return FriendPage{}, err
	}
	if err := s.denyIfBlocked(ctx, viewerID, owner.ID); err != nil {
		return FriendPage{}, err
	}
	return s.listFriendsOf(ctx, viewerID, owner.ID, cursor, limit)
}

func (s *Service) listFriendsOf(ctx context.Context, viewerID, ownerID int64, cursor string, limit int32) (FriendPage, error) {
	if err := s.hit(ctx, "list", viewerID, listLimit); err != nil {
		return FriendPage{}, err
	}
	fetch := limit + 1
	var (
		rows []Edge
		err  error
	)
	if cursor == "" {
		rows, err = s.repo.ListFriends(ctx, ownerID, fetch)
	} else {
		at, id, decErr := decodeCursor(cursor)
		if decErr != nil {
			return FriendPage{}, decErr
		}
		rows, err = s.repo.ListFriendsAfter(ctx, ownerID, at, id, fetch)
	}
	if err != nil {
		return FriendPage{}, err
	}
	count, err := s.repo.CountFriends(ctx, ownerID)
	if err != nil {
		return FriendPage{}, err
	}
	var next string
	if int32(len(rows)) > limit {
		last := rows[limit-1]
		next = encodeCursor(last.CreatedAt, last.FriendID)
		rows = rows[:limit]
	}
	ids := make([]int64, 0, len(rows))
	for _, e := range rows {
		ids = append(ids, e.FriendID)
	}
	people, err := s.people.ByIDs(ctx, ids)
	if err != nil {
		return FriendPage{}, err
	}
	items := make([]FriendItem, 0, len(rows))
	for _, e := range rows {
		person, ok := people[e.FriendID]
		if !ok {
			continue
		}
		items = append(items, FriendItem{Person: person, FriendsSince: e.CreatedAt})
	}
	return FriendPage{Items: items, NextCursor: next, FriendCount: count}, nil
}

// Unfriend deletes both friendship rows.
func (s *Service) Unfriend(ctx context.Context, viewerID, peerID int64) error {
	if err := s.hit(ctx, "unfriend", viewerID, unfriendLimit); err != nil {
		return err
	}
	if peerID == 0 || peerID == viewerID {
		return ErrNotFound
	}
	ok, err := s.repo.AreFriends(ctx, viewerID, peerID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	return s.repo.DeleteFriendshipPair(ctx, viewerID, peerID)
}

// Relationship is GET /v1/users/{username}/relationship.
func (s *Service) Relationship(ctx context.Context, viewerID int64, username string) (Relationship, error) {
	if err := s.hit(ctx, "list", viewerID, listLimit); err != nil {
		return Relationship{}, err
	}
	owner, err := s.lookupUser(ctx, username)
	if err != nil {
		return Relationship{}, err
	}
	count, err := s.repo.CountFriends(ctx, owner.ID)
	if err != nil {
		return Relationship{}, err
	}
	if owner.ID == viewerID {
		return Relationship{Status: RelSelf, FriendCount: count}, nil
	}
	theyBlocked, err := s.repo.Blocked(ctx, owner.ID, viewerID)
	if err != nil {
		return Relationship{}, err
	}
	if theyBlocked {
		return Relationship{}, ErrNotFound
	}
	iBlocked, err := s.repo.Blocked(ctx, viewerID, owner.ID)
	if err != nil {
		return Relationship{}, err
	}
	if iBlocked {
		return Relationship{Status: RelBlocked, FriendCount: count}, nil
	}
	friends, err := s.repo.AreFriends(ctx, viewerID, owner.ID)
	if err != nil {
		return Relationship{}, err
	}
	if friends {
		return Relationship{Status: RelFriends, FriendCount: count}, nil
	}
	if outgoing, err := s.repo.PendingByPair(ctx, viewerID, owner.ID); err == nil {
		return Relationship{Status: RelOutgoing, FriendCount: count, RequestID: outgoing.ID, HasRequest: true}, nil
	} else if !errors.Is(err, ErrNotFound) {
		return Relationship{}, err
	}
	if incoming, err := s.repo.PendingByPair(ctx, owner.ID, viewerID); err == nil {
		return Relationship{Status: RelIncoming, FriendCount: count, RequestID: incoming.ID, HasRequest: true}, nil
	} else if !errors.Is(err, ErrNotFound) {
		return Relationship{}, err
	}
	return Relationship{Status: RelNone, FriendCount: count}, nil
}

// Block inserts a one-way block, removes friendship, and cancels pending requests.
func (s *Service) Block(ctx context.Context, viewerID int64, username string) (BlockItem, error) {
	if err := s.hit(ctx, "block", viewerID, blockLimit); err != nil {
		return BlockItem{}, err
	}
	target, err := s.lookupUser(ctx, username)
	if err != nil {
		return BlockItem{}, err
	}
	if target.ID == viewerID {
		return BlockItem{}, ValidationError{Msg: "cannot block yourself"}
	}
	theyBlocked, err := s.repo.Blocked(ctx, target.ID, viewerID)
	if err != nil {
		return BlockItem{}, err
	}
	if theyBlocked {
		return BlockItem{}, ErrNotFound
	}
	now := s.now().UTC()
	var row Block
	err = s.repo.InTx(ctx, func(tx repo) error {
		var txErr error
		row, txErr = tx.InsertBlock(ctx, viewerID, target.ID, now)
		if txErr != nil {
			return txErr
		}
		// Cancel first: it waits on the row lock of an accept in progress, so the
		// delete below then sees the friendship that accept committed.
		if _, txErr = tx.CancelPendingBetween(ctx, viewerID, target.ID, now); txErr != nil {
			return txErr
		}
		if txErr = tx.DeleteFriendshipPair(ctx, viewerID, target.ID); txErr != nil {
			return txErr
		}
		return tx.SaveEvent(ctx, EventBlocked, BlockEvent{BlockerID: viewerID, BlockedID: target.ID})
	})
	if err != nil {
		return BlockItem{}, err
	}
	return BlockItem{Person: target, BlockedAt: row.CreatedAt}, nil
}

// Unblock deletes the block row. Friendship is not restored.
func (s *Service) Unblock(ctx context.Context, viewerID, peerID int64) error {
	if err := s.hit(ctx, "block", viewerID, blockLimit); err != nil {
		return err
	}
	if peerID == 0 || peerID == viewerID {
		return ErrNotFound
	}
	return s.repo.DeleteBlock(ctx, viewerID, peerID)
}

// ListBlocks is GET /v1/blocks.
func (s *Service) ListBlocks(ctx context.Context, viewerID int64, cursor string, limit int32) (BlockPage, error) {
	if err := s.hit(ctx, "list", viewerID, listLimit); err != nil {
		return BlockPage{}, err
	}
	fetch := limit + 1
	var (
		rows []Block
		err  error
	)
	if cursor == "" {
		rows, err = s.repo.ListBlocks(ctx, viewerID, fetch)
	} else {
		at, id, decErr := decodeCursor(cursor)
		if decErr != nil {
			return BlockPage{}, decErr
		}
		rows, err = s.repo.ListBlocksAfter(ctx, viewerID, at, id, fetch)
	}
	if err != nil {
		return BlockPage{}, err
	}
	var next string
	if int32(len(rows)) > limit {
		last := rows[limit-1]
		next = encodeCursor(last.CreatedAt, last.BlockedID)
		rows = rows[:limit]
	}
	ids := make([]int64, 0, len(rows))
	for _, b := range rows {
		ids = append(ids, b.BlockedID)
	}
	people, err := s.people.ByIDs(ctx, ids)
	if err != nil {
		return BlockPage{}, err
	}
	items := make([]BlockItem, 0, len(rows))
	for _, b := range rows {
		person, ok := people[b.BlockedID]
		if !ok {
			continue
		}
		items = append(items, BlockItem{Person: person, BlockedAt: b.CreatedAt})
	}
	return BlockPage{Items: items, NextCursor: next}, nil
}

func (s *Service) lookupUser(ctx context.Context, username string) (Person, error) {
	name, err := normalizeUsername(username)
	if err != nil {
		return Person{}, err
	}
	person, err := s.people.ByUsername(ctx, name)
	if err != nil {
		return Person{}, mapPeopleErr(err)
	}
	return person, nil
}

// AreFriends is the exported graph read for later features.
func (s *Service) AreFriends(ctx context.Context, a, b int64) (bool, error) {
	if a == 0 || b == 0 || a == b {
		return false, nil
	}
	return s.repo.AreFriends(ctx, a, b)
}

// PendingRequest returns the ID of the pending request from one user to
// another, or 0 when there is none.
func (s *Service) PendingRequest(ctx context.Context, fromID, toID int64) (int64, error) {
	r, err := s.repo.PendingByPair(ctx, fromID, toID)
	if errors.Is(err, ErrNotFound) {
		return 0, nil
	}
	return r.ID, err
}

// FriendIDs lists everyone userID is friends with, at most FriendCap, without
// blocked pairs. The feed (06) uses it to choose whose posts to show.
func (s *Service) FriendIDs(ctx context.Context, userID int64) ([]int64, error) {
	return s.repo.FriendIDs(ctx, userID, FriendCap)
}

// Blocked is a one-direction PK get (blocker → blocked).
func (s *Service) Blocked(ctx context.Context, blockerID, blockedID int64) (bool, error) {
	if blockerID == 0 || blockedID == 0 || blockerID == blockedID {
		return false, nil
	}
	return s.repo.Blocked(ctx, blockerID, blockedID)
}

// BlockedAmong returns which of otherIDs are in a block with userID, in either
// direction, with one query.
func (s *Service) BlockedAmong(ctx context.Context, userID int64, otherIDs []int64) (map[int64]bool, error) {
	if userID == 0 || len(otherIDs) == 0 {
		return nil, nil
	}
	ids, err := s.repo.BlockedAmong(ctx, userID, otherIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

func (s *Service) denyIfBlocked(ctx context.Context, a, b int64) error {
	blocked, err := s.repo.Blocked(ctx, a, b)
	if err != nil {
		return err
	}
	if blocked {
		return ErrNotFound
	}
	blocked, err = s.repo.Blocked(ctx, b, a)
	if err != nil {
		return err
	}
	if blocked {
		return ErrNotFound
	}
	return nil
}

func (s *Service) denyIfCapped(ctx context.Context, a, b int64) error {
	na, err := s.repo.CountFriends(ctx, a)
	if err != nil {
		return err
	}
	nb, err := s.repo.CountFriends(ctx, b)
	if err != nil {
		return err
	}
	if na >= FriendCap || nb >= FriendCap {
		return ErrFriendLimit
	}
	return nil
}

func (s *Service) hydrateRequest(ctx context.Context, r Request) (Request, error) {
	out, err := s.hydrateRequests(ctx, []Request{r})
	if err != nil {
		return Request{}, err
	}
	if len(out) == 0 {
		return Request{}, ErrNotFound
	}
	return out[0], nil
}

func (s *Service) hydrateRequests(ctx context.Context, rows []Request) ([]Request, error) {
	ids := make([]int64, 0, len(rows)*2)
	seen := map[int64]struct{}{}
	for _, r := range rows {
		for _, id := range []int64{r.FromUserID, r.ToUserID} {
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	people, err := s.people.ByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]Request, 0, len(rows))
	for _, r := range rows {
		from, okFrom := people[r.FromUserID]
		to, okTo := people[r.ToUserID]
		if !okFrom || !okTo {
			continue
		}
		r.From = from
		r.To = to
		out = append(out, r)
	}
	return out, nil
}

func (s *Service) hit(ctx context.Context, action string, userID int64, limit int) error {
	if s.limiter == nil {
		return nil
	}
	key := "rate:friend:" + action + ":" + strconv.FormatInt(userID, 10)
	res, err := s.limiter.Allow(ctx, key, limit, limitWindow)
	if err != nil {
		s.logger.Error("friend rate limit", slog.String("error", err.Error()), slog.String("key", key))
		return nil
	}
	if !res.Allowed {
		return RateLimitError{RetryAfter: res.RetryAfter}
	}
	return nil
}

func mapPeopleErr(err error) error {
	if errors.Is(err, ErrNotFound) {
		return ErrNotFound
	}
	return err
}

func normalizeUsername(raw string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if n := utf8.RuneCountInString(s); n < 3 || n > 20 {
		return "", ValidationError{Msg: "username is invalid"}
	}
	for _, r := range s {
		if r != '_' && (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return "", ValidationError{Msg: "username is invalid"}
		}
	}
	return s, nil
}
