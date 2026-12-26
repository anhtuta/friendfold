package post

import (
	"errors"
	"fmt"
	"strings"

	"github.com/anhtuta/friendfold/backend/internal/platform/plaintext"
)

// normalizeBody applies the shared text rules with a post's length limit.
func normalizeBody(raw string) (string, error) {
	s, err := plaintext.Normalize(raw, MaxBodyRunes)
	switch {
	case errors.Is(err, plaintext.ErrControl):
		return "", ValidationError{Msg: "body must not contain control characters"}
	case errors.Is(err, plaintext.ErrTooLong):
		return "", ValidationError{Msg: fmt.Sprintf("body must be at most %d characters", MaxBodyRunes)}
	}
	return s, err
}

// parsePrivacy maps the API spelling to the stored value.
func parsePrivacy(api string) (string, error) {
	switch api {
	case "public":
		return PrivacyPublic, nil
	case "friends":
		return PrivacyFriends, nil
	case "onlyMe":
		return PrivacyOnlyMe, nil
	default:
		return "", ValidationError{Msg: "privacy must be public, friends, or onlyMe"}
	}
}

// APIPrivacy maps a stored privacy value to the API spelling.
func APIPrivacy(stored string) string {
	if stored == PrivacyOnlyMe {
		return "onlyMe"
	}
	return stored
}

// normalizeUsername lowercases a path username. Anything that cannot be a
// username is reported as not found, like a missing user.
func normalizeUsername(raw string) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if n := len(s); n < 3 || n > 20 {
		return "", false
	}
	for _, r := range s {
		if r != '_' && (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return "", false
		}
	}
	return s, true
}
