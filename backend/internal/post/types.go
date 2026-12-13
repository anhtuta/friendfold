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
}

// PatchInput is PATCH /v1/posts/{id}. A nil field is left unchanged.
type PatchInput struct {
	Body    *string
	Privacy *string
}
