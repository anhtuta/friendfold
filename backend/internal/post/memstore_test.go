package post

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"
)

type memRepo struct {
	mu      sync.Mutex
	posts   map[int64]Post
	deleted map[int64]bool
}

func newMemRepo() *memRepo {
	return &memRepo{posts: map[int64]Post{}, deleted: map[int64]bool{}}
}

func (m *memRepo) Insert(_ context.Context, p Post) (Post, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p.UpdatedAt = p.CreatedAt
	m.posts[p.ID] = p
	return p, nil
}

func (m *memRepo) Live(_ context.Context, id int64) (Post, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.posts[id]
	if !ok || m.deleted[id] {
		return Post{}, ErrNotFound
	}
	return p, nil
}

func (m *memRepo) Update(_ context.Context, p Post) (Post, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	old, ok := m.posts[p.ID]
	if !ok || m.deleted[p.ID] || old.AuthorID != p.AuthorID {
		return Post{}, ErrNotFound
	}
	old.Body, old.Privacy, old.UpdatedAt, old.EditedAt = p.Body, p.Privacy, p.UpdatedAt, p.EditedAt
	m.posts[p.ID] = old
	return old, nil
}

func (m *memRepo) SoftDelete(_ context.Context, id, authorID int64, at time.Time) (Post, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.posts[id]
	if !ok || m.deleted[id] || p.AuthorID != authorID {
		return Post{}, ErrNotFound
	}
	m.deleted[id] = true
	p.UpdatedAt = at
	return p, nil
}

func (m *memRepo) ListByAuthor(ctx context.Context, authorID int64, privacies []string, limit int32) ([]Post, error) {
	return m.list(authorID, privacies, time.Time{}, 0, limit), nil
}

func (m *memRepo) ListByAuthorAfter(_ context.Context, authorID int64, privacies []string, at time.Time, id int64, limit int32) ([]Post, error) {
	return m.list(authorID, privacies, at, id, limit), nil
}

func (m *memRepo) list(authorID int64, privacies []string, at time.Time, id int64, limit int32) []Post {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Post
	for _, p := range m.posts {
		if p.AuthorID != authorID || m.deleted[p.ID] || !contains(privacies, p.Privacy) {
			continue
		}
		if id != 0 && !p.CreatedAt.Before(at) && (!p.CreatedAt.Equal(at) || p.ID >= id) {
			continue
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID > out[j].ID
	})
	if int32(len(out)) > limit {
		out = out[:limit]
	}
	return out
}

// memFriends is a friend graph. err, when set, fails every lookup.
type memFriends struct {
	mu      sync.Mutex
	friends map[[2]int64]bool
	blocks  map[[2]int64]bool
	err     error
}

func newMemFriends() *memFriends {
	return &memFriends{friends: map[[2]int64]bool{}, blocks: map[[2]int64]bool{}}
}

func (f *memFriends) befriend(a, b int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.friends[[2]int64{a, b}] = true
	f.friends[[2]int64{b, a}] = true
}

func (f *memFriends) block(blocker, blocked int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.blocks[[2]int64{blocker, blocked}] = true
}

func (f *memFriends) AreFriends(_ context.Context, a, b int64) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.friends[[2]int64{a, b}], f.err
}

func (f *memFriends) Blocked(_ context.Context, blocker, blocked int64) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.blocks[[2]int64{blocker, blocked}], f.err
}

type memPeople struct {
	mu   sync.Mutex
	byID map[int64]Person
}

func newMemPeople() *memPeople { return &memPeople{byID: map[int64]Person{}} }

func (p *memPeople) put(person Person) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.byID[person.ID] = person
}

func (p *memPeople) ByUsername(_ context.Context, username string) (Person, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, person := range p.byID {
		if person.Username != "" && person.Username == username {
			return person, nil
		}
	}
	return Person{}, ErrNotFound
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

type recordedEvent struct {
	name   string
	postID int64
}

type memEvents struct {
	mu     sync.Mutex
	events []recordedEvent
	err    error
}

func (e *memEvents) record(name string, p Post) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.events = append(e.events, recordedEvent{name, p.ID})
	return e.err
}

func (e *memEvents) PostCreated(_ context.Context, p Post) error { return e.record("created", p) }
func (e *memEvents) PostPrivacyChanged(_ context.Context, p Post) error {
	return e.record("privacy", p)
}
func (e *memEvents) PostDeleted(_ context.Context, p Post) error { return e.record("deleted", p) }

func (e *memEvents) names() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]string, 0, len(e.events))
	for _, ev := range e.events {
		out = append(out, ev.name)
	}
	return out
}

type seqGen struct {
	mu sync.Mutex
	n  int64
}

func (g *seqGen) Next(context.Context) (int64, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.n++
	return 1000 + g.n, nil
}

var errGraphDown = errors.New("graph down")
