// Package session is the Redis-backed server-side session store.
package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	keyPrefix = "session:"
	genPrefix = "session_gen:"
	idBytes   = 32
	// TTL is the idle/absolute lifetime of a session.
	TTL = 30 * 24 * time.Hour
	// TouchMinAge is how long between sliding TTL refreshes.
	TouchMinAge  = time.Hour
	maxUserAgent = 256
)

// ErrNotFound is a missing or expired session.
var ErrNotFound = errors.New("session: not found")

// Record is the JSON value stored at session:{id}. Keep it well under 512 bytes.
type Record struct {
	UserID     int64     `json:"userId"`
	Generation int64     `json:"gen"`
	CreatedAt  time.Time `json:"createdAt"`
	TouchedAt  time.Time `json:"touchedAt"`
	UserAgent  string    `json:"userAgent"`
	IP         string    `json:"ip"`
}

// Store persists sessions in Redis.
type Store struct {
	rdb redis.Cmdable
	now func() time.Time
}

// NewStore returns a session store. rdb must not be nil.
func NewStore(rdb redis.Cmdable) *Store {
	return &Store{rdb: rdb, now: time.Now}
}

// Create writes a new session in the user's current generation and returns the
// opaque id (not logged by callers).
func (s *Store) Create(ctx context.Context, rec Record) (string, error) {
	gen, err := s.Generation(ctx, rec.UserID)
	if err != nil {
		return "", err
	}
	return s.CreateAt(ctx, rec, gen)
}

// CreateAt is Create with a generation the caller read earlier. If the user's
// sessions were revoked since then, the new session is already invalid.
func (s *Store) CreateAt(ctx context.Context, rec Record, gen int64) (string, error) {
	id, err := newID()
	if err != nil {
		return "", err
	}
	now := s.now().UTC()
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = now
	}
	rec.TouchedAt = now
	rec.UserAgent = truncate(rec.UserAgent, maxUserAgent)
	rec.Generation = gen
	body, err := encode(rec)
	if err != nil {
		return "", err
	}
	if err := s.rdb.Set(ctx, keyPrefix+id, body, TTL).Err(); err != nil {
		return "", fmt.Errorf("session set: %w", err)
	}
	return id, nil
}

// Get loads a session. It does not slide the TTL.
func (s *Store) Get(ctx context.Context, id string) (Record, error) {
	if id == "" {
		return Record{}, ErrNotFound
	}
	raw, err := s.rdb.Get(ctx, keyPrefix+id).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return Record{}, ErrNotFound
		}
		return Record{}, fmt.Errorf("session get: %w", err)
	}
	var rec Record
	if err := json.Unmarshal(raw, &rec); err != nil {
		return Record{}, fmt.Errorf("session decode: %w", err)
	}
	gen, err := s.Generation(ctx, rec.UserID)
	if err != nil {
		return Record{}, err
	}
	if rec.Generation != gen {
		_ = s.rdb.Del(ctx, keyPrefix+id).Err()
		return Record{}, ErrNotFound
	}
	return rec, nil
}

// GetAndTouch loads a session and refreshes TTL at most once per TouchMinAge.
func (s *Store) GetAndTouch(ctx context.Context, id string) (Record, error) {
	rec, err := s.Get(ctx, id)
	if err != nil {
		return Record{}, err
	}
	now := s.now().UTC()
	if now.Sub(rec.TouchedAt) < TouchMinAge {
		return rec, nil
	}
	rec.TouchedAt = now
	body, err := encode(rec)
	if err != nil {
		return Record{}, err
	}
	// Only if the key still exists: a logout since the read must stay a logout.
	found, err := s.rdb.SetXX(ctx, keyPrefix+id, body, TTL).Result()
	if err != nil {
		return Record{}, fmt.Errorf("session touch: %w", err)
	}
	if !found {
		return Record{}, ErrNotFound
	}
	return rec, nil
}

// Delete revokes a session. Missing keys are not an error.
func (s *Store) Delete(ctx context.Context, id string) error {
	if id == "" {
		return nil
	}
	if err := s.rdb.Del(ctx, keyPrefix+id).Err(); err != nil {
		return fmt.Errorf("session delete: %w", err)
	}
	return nil
}

// BumpGeneration increments session_gen:{userId}. Existing sessions whose
// stored gen no longer matches are treated as missing on the next Get.
// The generation key has no TTL: it must outlive any pre-bump session.
func (s *Store) BumpGeneration(ctx context.Context, userID int64) (int64, error) {
	n, err := s.rdb.Incr(ctx, genKey(userID)).Result()
	if err != nil {
		return 0, fmt.Errorf("session bump: %w", err)
	}
	return n, nil
}

// Generation returns the user's current session generation, 0 if never revoked.
func (s *Store) Generation(ctx context.Context, userID int64) (int64, error) {
	n, err := s.rdb.Get(ctx, genKey(userID)).Int64()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, nil
		}
		return 0, fmt.Errorf("session gen: %w", err)
	}
	return n, nil
}

func genKey(userID int64) string {
	return genPrefix + strconv.FormatInt(userID, 10)
}

func encode(rec Record) ([]byte, error) {
	body, err := json.Marshal(rec)
	if err != nil {
		return nil, fmt.Errorf("session encode: %w", err)
	}
	return body, nil
}

func newID() (string, error) {
	var b [idBytes]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("session id: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

func truncate(s string, n int) string {
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}
