// Package post owns posts: create, read, edit, delete, and profile timelines.
package post

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrValidation       = errors.New("post: validation")
	ErrNotFound         = errors.New("post: not found")
	ErrUnauthenticated  = errors.New("post: unauthenticated")
	ErrUsernameRequired = errors.New("post: username required")
	ErrRateLimited      = errors.New("post: rate limited")
	// ErrInvalidMedia is a mediaId that is unknown, someone else's, already
	// attached, or too old. The client is not told which.
	ErrInvalidMedia  = errors.New("post: invalid media")
	ErrMediaLimit    = errors.New("post: too many unattached photos")
	ErrInvalidImage  = errors.New("post: invalid image")
	ErrTooLarge      = errors.New("post: file too large")
	ErrMediaBusy     = errors.New("post: image processing busy")
	errMediaDisabled = errors.New("post: photo storage is not configured")
)

// Privacy values as stored. The API spells PrivacyOnlyMe as "onlyMe".
const (
	PrivacyPublic  = "public"
	PrivacyFriends = "friends"
	PrivacyOnlyMe  = "only_me"
)

const (
	MaxBodyRunes = 5000
	DefaultLimit = 20
	MaxLimit     = 50

	// MaxPhotos is the most photos one post can have.
	MaxPhotos = 10
	// MaxPhotoBytes caps one upload before it is decoded.
	MaxPhotoBytes = 10 << 20
	// FeedLongEdge and FullLongEdge are the two stored sizes (never enlarged).
	FeedLongEdge = 1080
	FullLongEdge = 2048
	// MaxUnattached photos from the last UnattachedTTL may wait for a post.
	MaxUnattached = 20
	UnattachedTTL = 24 * time.Hour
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
	return fmt.Sprintf("post: rate limited, retry after %s", e.RetryAfter)
}
func (e RateLimitError) Unwrap() error { return ErrRateLimited }

// Person is the author card (no email).
type Person struct {
	ID          int64
	Username    string
	DisplayName string
	AvatarURL   string
}

// Post is one posts row, plus its author once hydrated.
type Post struct {
	ID        int64
	AuthorID  int64
	Author    Person
	Body      string
	Privacy   string
	CreatedAt time.Time
	UpdatedAt time.Time
	// EditedAt is zero when the body never changed.
	EditedAt time.Time
	// Photos are in display order. Empty for a text post.
	Photos []Media
	Likes  Likes
	// Comments counts comments and replies, for every viewer alike.
	Comments int
}

// Likes is a post's like count, and whether the viewer is one of them.
type Likes struct {
	Count int
	ByMe  bool
}

// Media is one post_media row: a photo stored in two sizes. PostID is 0
// until the photo is attached.
type Media struct {
	ID         int64
	AuthorID   int64
	PostID     int64
	SortOrder  int
	FeedKey    string
	FeedWidth  int
	FeedHeight int
	FullKey    string
	FullWidth  int
	FullHeight int
	Bytes      int
	CreatedAt  time.Time
}

// Page is a cursor page of posts.
type Page struct {
	Items      []Post
	NextCursor string
}

// CreateInput is POST /v1/posts. Privacy uses API spelling; empty means friends.
type CreateInput struct {
	Body    string
	Privacy string
	// MediaIDs are uploaded photos to attach, in display order.
	MediaIDs []int64
}

// PatchInput is PATCH /v1/posts/{id}. A nil field is left unchanged.
type PatchInput struct {
	Body    *string
	Privacy *string
}
