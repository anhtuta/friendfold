package post

import (
	"encoding/base64"
	"strconv"
	"strings"
	"time"
)

// EncodeCursor makes an opaque cursor that continues after one row of a list
// ordered by time and ID.
func EncodeCursor(at time.Time, id int64) string {
	raw := at.UTC().Format(time.RFC3339Nano) + " " + strconv.FormatInt(id, 10)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// DecodeCursor returns a ValidationError for anything EncodeCursor did not make.
func DecodeCursor(s string) (time.Time, int64, error) {
	invalid := ValidationError{Msg: "cursor is invalid"}
	if s == "" || len(s) > 256 {
		return time.Time{}, 0, invalid
	}
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return time.Time{}, 0, invalid
	}
	atStr, idStr, ok := strings.Cut(string(raw), " ")
	if !ok {
		return time.Time{}, 0, invalid
	}
	at, err := time.Parse(time.RFC3339Nano, atStr)
	if err != nil {
		return time.Time{}, 0, invalid
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		return time.Time{}, 0, invalid
	}
	return at.UTC(), id, nil
}

// ParseLimit reads the limit query parameter; empty means DefaultLimit.
func ParseLimit(raw string) (int32, error) {
	if raw == "" {
		return DefaultLimit, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > MaxLimit {
		return 0, ValidationError{Msg: "limit must be between 1 and 50"}
	}
	return int32(n), nil
}

// ParseID maps anything that is not a positive decimal int64 to 404,
// so malformed ids look the same as missing ones.
func ParseID(raw string) (int64, error) {
	if raw == "" || len(raw) > 20 {
		return 0, ErrNotFound
	}
	for _, r := range raw {
		if r < '0' || r > '9' {
			return 0, ErrNotFound
		}
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n <= 0 {
		return 0, ErrNotFound
	}
	return n, nil
}
