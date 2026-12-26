// Package plaintext holds the rules for text people write: posts and comments.
package plaintext

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	// ErrControl means the text has a control character other than a line break
	// or tab.
	ErrControl = errors.New("plaintext: control character")
	// ErrTooLong means the text has more code points than allowed.
	ErrTooLong = errors.New("plaintext: too long")
)

// Normalize stores CRLF and lone CR as LF, trims, and checks the result.
// maxRunes counts Unicode code points. Empty text is fine here; callers decide.
func Normalize(raw string, maxRunes int) (string, error) {
	s := strings.ReplaceAll(raw, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.TrimSpace(s)
	for _, r := range s {
		if r == '\n' || r == '\t' {
			continue
		}
		if unicode.IsControl(r) {
			return "", ErrControl
		}
	}
	if utf8.RuneCountInString(s) > maxRunes {
		return "", ErrTooLong
	}
	return s, nil
}
