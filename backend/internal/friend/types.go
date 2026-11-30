package friend

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrValidation      = errors.New("friend: validation")
	ErrNotFound        = errors.New("friend: not found")
	ErrUnauthenticated = errors.New("friend: unauthenticated")
	ErrAlreadyFriends  = errors.New("friend: already friends")
	ErrFriendLimit     = errors.New("friend: friend limit")
	ErrPendingLimit    = errors.New("friend: pending limit")
	ErrRateLimited     = errors.New("friend: rate limited")
)

const (
	StatusPending   = "pending"
	StatusAccepted  = "accepted"
	StatusDeclined  = "declined"
	StatusCancelled = "cancelled"

	RelSelf     = "self"
	RelNone     = "none"
	RelOutgoing = "outgoing"
	RelIncoming = "incoming"
	RelFriends  = "friends"
	RelBlocked  = "blocked"

	BoxIncoming = "incoming"
	BoxOutgoing = "outgoing"

	FriendCap    = 5000
	PendingCap   = 20
	DefaultLimit = 20
	MaxLimit     = 50
)

// ValidationError is a 400 validation_error.
type ValidationError struct {
	Msg string
}

func (e ValidationError) Error() string { return e.Msg }
func (e ValidationError) Unwrap() error { return ErrValidation }

// RateLimitError is a 429 with Retry-After.
type RateLimitError struct {
	RetryAfter time.Duration
}

func (e RateLimitError) Error() string {
	return fmt.Sprintf("friend: rate limited, retry after %s", e.RetryAfter)
}
func (e RateLimitError) Unwrap() error { return ErrRateLimited }

// Person is a public card used on lists and requests (no email).
type Person struct {
	ID          int64
	Username    string
	DisplayName string
	AvatarURL   string
}

// Request is a friend_requests row plus hydrated endpoints.
type Request struct {
	ID           int64
	From         Person
	To           Person
	FromUserID   int64
	ToUserID     int64
	Status       string
	CreatedAt    time.Time
	RespondedAt  time.Time
	HasResponded bool
}

// Edge is one friendships row.
type Edge struct {
	UserID    int64
	FriendID  int64
	CreatedAt time.Time
}

// Block is one blocks row.
type Block struct {
	BlockerID int64
	BlockedID int64
	CreatedAt time.Time
}

// RequestPage is a cursor page of requests.
type RequestPage struct {
	Items      []Request
	NextCursor string
}

// FriendPage is a cursor page of friends.
type FriendPage struct {
	Items       []FriendItem
	NextCursor  string
	FriendCount int
}

// FriendItem is a friend list card.
type FriendItem struct {
	Person
	FriendsSince time.Time
}

// BlockPage is a cursor page of blocked users.
type BlockPage struct {
	Items      []BlockItem
	NextCursor string
}

// BlockItem is a blocked-user card.
type BlockItem struct {
	Person
	BlockedAt time.Time
}

// Relationship is GET /v1/users/{username}/relationship.
type Relationship struct {
	Status      string
	FriendCount int
	RequestID   int64
	HasRequest  bool
}
