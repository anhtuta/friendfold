package friend

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type memRepo struct {
	mu       sync.Mutex
	requests map[int64]Request
	pending  map[[2]int64]int64
	friends  map[[2]int64]Edge
	blocks   map[[2]int64]Block
	events   []string // "type from→to"
}

func newMemRepo() *memRepo {
	return &memRepo{
		requests: map[int64]Request{},
		pending:  map[[2]int64]int64{},
		friends:  map[[2]int64]Edge{},
		blocks:   map[[2]int64]Block{},
	}
}

func (m *memRepo) InTx(_ context.Context, fn func(repo) error) error {
	return fn(m)
}

func (m *memRepo) SaveEvent(_ context.Context, eventType string, payload any) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch e := payload.(type) {
	case RequestEvent:
		m.events = append(m.events, fmt.Sprintf("%s %d→%d", eventType, e.FromUserID, e.ToUserID))
	case BlockEvent:
		m.events = append(m.events, fmt.Sprintf("%s %d→%d", eventType, e.BlockerID, e.BlockedID))
	}
	return nil
}

func (m *memRepo) InsertRequest(_ context.Context, r Request) (Request, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := [2]int64{r.FromUserID, r.ToUserID}
	if id, ok := m.pending[key]; ok {
		return m.requests[id], nil
	}
	m.requests[r.ID] = r
	if r.Status == StatusPending {
		m.pending[key] = r.ID
	}
	return r, nil
}

func (m *memRepo) RequestByID(_ context.Context, id int64) (Request, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.requests[id]
	if !ok {
		return Request{}, ErrNotFound
	}
	return r, nil
}

func (m *memRepo) PendingByPair(_ context.Context, fromID, toID int64) (Request, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.pending[[2]int64{fromID, toID}]
	if !ok {
		return Request{}, ErrNotFound
	}
	return m.requests[id], nil
}

func (m *memRepo) RespondToPending(_ context.Context, id int64, status string, at time.Time) (Request, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.requests[id]
	if !ok || r.Status != StatusPending {
		return Request{}, ErrNotFound
	}
	delete(m.pending, [2]int64{r.FromUserID, r.ToUserID})
	r.Status = status
	r.RespondedAt = at
	r.HasResponded = true
	m.requests[id] = r
	return r, nil
}

func (m *memRepo) CancelPendingBetween(_ context.Context, a, b int64, at time.Time) ([]Request, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Request
	for _, pair := range [][2]int64{{a, b}, {b, a}} {
		id, ok := m.pending[pair]
		if !ok {
			continue
		}
		r := m.requests[id]
		r.Status = StatusCancelled
		r.RespondedAt = at
		r.HasResponded = true
		m.requests[id] = r
		delete(m.pending, pair)
		out = append(out, r)
	}
	return out, nil
}

func (m *memRepo) CountPendingOutgoing(_ context.Context, fromID int64) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for pair := range m.pending {
		if pair[0] == fromID {
			n++
		}
	}
	return n, nil
}

func (m *memRepo) ListIncoming(ctx context.Context, toID int64, limit int32) ([]Request, error) {
	return m.listPending(ctx, toID, true, time.Time{}, 0, limit, false)
}

func (m *memRepo) ListIncomingAfter(ctx context.Context, toID int64, at time.Time, id int64, limit int32) ([]Request, error) {
	return m.listPending(ctx, toID, true, at, id, limit, true)
}

func (m *memRepo) ListOutgoing(ctx context.Context, fromID int64, limit int32) ([]Request, error) {
	return m.listPending(ctx, fromID, false, time.Time{}, 0, limit, false)
}

func (m *memRepo) ListOutgoingAfter(ctx context.Context, fromID int64, at time.Time, id int64, limit int32) ([]Request, error) {
	return m.listPending(ctx, fromID, false, at, id, limit, true)
}

func (m *memRepo) listPending(_ context.Context, userID int64, incoming bool, at time.Time, cursorID int64, limit int32, after bool) ([]Request, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var all []Request
	for _, r := range m.requests {
		if r.Status != StatusPending {
			continue
		}
		if incoming && r.ToUserID != userID {
			continue
		}
		if !incoming && r.FromUserID != userID {
			continue
		}
		if after {
			if r.CreatedAt.After(at) || (r.CreatedAt.Equal(at) && r.ID >= cursorID) {
				continue
			}
		}
		all = append(all, r)
	}
	sortRequests(all)
	if int32(len(all)) > limit {
		all = all[:limit]
	}
	return all, nil
}

func (m *memRepo) InsertFriendship(_ context.Context, userID, friendID int64, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.friends[[2]int64{userID, friendID}] = Edge{UserID: userID, FriendID: friendID, CreatedAt: at}
	return nil
}

func (m *memRepo) AreFriends(_ context.Context, userID, friendID int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.friends[[2]int64{userID, friendID}]
	return ok, nil
}

func (m *memRepo) CountFriends(_ context.Context, userID int64) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for k := range m.friends {
		if k[0] == userID {
			n++
		}
	}
	return n, nil
}

func (m *memRepo) ListFriends(ctx context.Context, userID int64, limit int32) ([]Edge, error) {
	return m.listFriends(ctx, userID, time.Time{}, 0, limit, false)
}

func (m *memRepo) ListFriendsAfter(ctx context.Context, userID int64, at time.Time, friendID int64, limit int32) ([]Edge, error) {
	return m.listFriends(ctx, userID, at, friendID, limit, true)
}

func (m *memRepo) listFriends(_ context.Context, userID int64, at time.Time, friendID int64, limit int32, after bool) ([]Edge, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var all []Edge
	for k, e := range m.friends {
		if k[0] != userID {
			continue
		}
		if after {
			if e.CreatedAt.After(at) || (e.CreatedAt.Equal(at) && e.FriendID >= friendID) {
				continue
			}
		}
		all = append(all, e)
	}
	sortEdges(all)
	if int32(len(all)) > limit {
		all = all[:limit]
	}
	return all, nil
}

func (m *memRepo) DeleteFriendshipPair(_ context.Context, a, b int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.friends, [2]int64{a, b})
	delete(m.friends, [2]int64{b, a})
	return nil
}

func sortEdges(all []Edge) {
	for i := 1; i < len(all); i++ {
		j := i
		for j > 0 {
			a, b := all[j-1], all[j]
			if a.CreatedAt.After(b.CreatedAt) || (a.CreatedAt.Equal(b.CreatedAt) && a.FriendID > b.FriendID) {
				break
			}
			all[j-1], all[j] = b, a
			j--
		}
	}
}

func (m *memRepo) Blocked(_ context.Context, blockerID, blockedID int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.blocks[[2]int64{blockerID, blockedID}]
	return ok, nil
}

func (m *memRepo) BlockedAmong(_ context.Context, userID int64, otherIDs []int64) ([]int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []int64
	for _, id := range otherIDs {
		_, a := m.blocks[[2]int64{userID, id}]
		_, b := m.blocks[[2]int64{id, userID}]
		if a || b {
			out = append(out, id)
		}
	}
	return out, nil
}

func (m *memRepo) putBlock(blockerID, blockedID int64, at time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.blocks[[2]int64{blockerID, blockedID}] = Block{BlockerID: blockerID, BlockedID: blockedID, CreatedAt: at}
}

func (m *memRepo) InsertBlock(_ context.Context, blockerID, blockedID int64, at time.Time) (Block, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := [2]int64{blockerID, blockedID}
	if existing, ok := m.blocks[key]; ok {
		return existing, nil
	}
	b := Block{BlockerID: blockerID, BlockedID: blockedID, CreatedAt: at}
	m.blocks[key] = b
	return b, nil
}

func (m *memRepo) DeleteBlock(_ context.Context, blockerID, blockedID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := [2]int64{blockerID, blockedID}
	if _, ok := m.blocks[key]; !ok {
		return ErrNotFound
	}
	delete(m.blocks, key)
	return nil
}

func (m *memRepo) ListBlocks(ctx context.Context, blockerID int64, limit int32) ([]Block, error) {
	return m.listBlocks(ctx, blockerID, time.Time{}, 0, limit, false)
}

func (m *memRepo) FriendIDs(_ context.Context, userID int64, limit int32) ([]int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var ids []int64
	for k := range m.friends {
		_, blocked := m.blocks[k]
		_, blockedBy := m.blocks[[2]int64{k[1], k[0]}]
		if k[0] == userID && !blocked && !blockedBy && int32(len(ids)) < limit {
			ids = append(ids, k[1])
		}
	}
	return ids, nil
}

func (m *memRepo) ListBlocksAfter(ctx context.Context, blockerID int64, at time.Time, blockedID int64, limit int32) ([]Block, error) {
	return m.listBlocks(ctx, blockerID, at, blockedID, limit, true)
}

func (m *memRepo) listBlocks(_ context.Context, blockerID int64, at time.Time, blockedID int64, limit int32, after bool) ([]Block, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var all []Block
	for k, b := range m.blocks {
		if k[0] != blockerID {
			continue
		}
		if after {
			if b.CreatedAt.After(at) || (b.CreatedAt.Equal(at) && b.BlockedID >= blockedID) {
				continue
			}
		}
		all = append(all, b)
	}
	sortBlocks(all)
	if int32(len(all)) > limit {
		all = all[:limit]
	}
	return all, nil
}

func sortBlocks(all []Block) {
	for i := 1; i < len(all); i++ {
		j := i
		for j > 0 {
			a, b := all[j-1], all[j]
			if a.CreatedAt.After(b.CreatedAt) || (a.CreatedAt.Equal(b.CreatedAt) && a.BlockedID > b.BlockedID) {
				break
			}
			all[j-1], all[j] = b, a
			j--
		}
	}
}

func sortRequests(all []Request) {
	for i := 1; i < len(all); i++ {
		j := i
		for j > 0 {
			a, b := all[j-1], all[j]
			if a.CreatedAt.After(b.CreatedAt) || (a.CreatedAt.Equal(b.CreatedAt) && a.ID > b.ID) {
				break
			}
			all[j-1], all[j] = b, a
			j--
		}
	}
}

type memPeople struct {
	mu     sync.Mutex
	byID   map[int64]Person
	byName map[string]int64
}

func newMemPeople() *memPeople {
	return &memPeople{byID: map[int64]Person{}, byName: map[string]int64{}}
}

func (p *memPeople) put(person Person) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.byID[person.ID] = person
	p.byName[person.Username] = person.ID
}

func (p *memPeople) ByUsername(_ context.Context, username string) (Person, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	id, ok := p.byName[username]
	if !ok {
		return Person{}, ErrNotFound
	}
	return p.byID[id], nil
}

func (p *memPeople) ByIDs(_ context.Context, ids []int64) (map[int64]Person, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := map[int64]Person{}
	for _, id := range ids {
		if person, ok := p.byID[id]; ok {
			out[id] = person
		}
	}
	return out, nil
}

type seqGen struct{ n int64 }

func (s *seqGen) Next(context.Context) (int64, error) {
	s.n++
	return s.n, nil
}
