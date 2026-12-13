package post

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// normalizeBody stores CRLF and lone CR as LF, trims, and rejects control
// characters other than line breaks and tabs.
func normalizeBody(raw string) (string, error) {
	s := strings.ReplaceAll(raw, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.TrimSpace(s)
	for _, r := range s {
		if r == '\n' || r == '\t' {
			continue
		}
		if unicode.IsControl(r) {
			return "", ValidationError{Msg: "body must not contain control characters"}
		}
	}
	if utf8.RuneCountInString(s) > MaxBodyRunes {
		return "", ValidationError{Msg: "body must be at most 5000 characters"}
	}
	return s, nil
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
