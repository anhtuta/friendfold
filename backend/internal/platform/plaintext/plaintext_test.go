package plaintext

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		raw  string
		want string
		err  error
	}{
		{"trims", " \n hi \t", "hi", nil},
		{"line endings", "a\r\nb\rc\nd", "a\nb\nc\nd", nil},
		{"keeps tabs", "a\tb", "a\tb", nil},
		{"only spaces", " \r\n ", "", nil},
		{"null byte", "a\x00b", "", ErrControl},
		{"escape", "a\x1bb", "", ErrControl},
		{"at the limit, multi-byte", strings.Repeat("ế", 10), strings.Repeat("ế", 10), nil},
		{"over the limit", strings.Repeat("a", 11), "", ErrTooLong},
		{"limit counts after trimming", " " + strings.Repeat("a", 10) + " ", strings.Repeat("a", 10), nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := Normalize(tc.raw, 10)
			if got != tc.want || !errors.Is(err, tc.err) {
				t.Errorf("Normalize(%q) = %q, %v, want %q, %v", tc.raw, got, err, tc.want, tc.err)
			}
		})
	}
}
