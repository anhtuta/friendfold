package friend

import (
	"encoding/base64"
	"strconv"
	"strings"
	"time"
)

func encodeCursor(at time.Time, id int64) string {
	raw := at.UTC().Format(time.RFC3339Nano) + " " + strconv.FormatInt(id, 10)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeCursor(s string) (time.Time, int64, error) {
	if s == "" {
		return time.Time{}, 0, ValidationError{Msg: "cursor is invalid"}
	}
	if len(s) > 256 {
		return time.Time{}, 0, ValidationError{Msg: "cursor is invalid"}
	}
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return time.Time{}, 0, ValidationError{Msg: "cursor is invalid"}
	}
	atStr, idStr, ok := strings.Cut(string(raw), " ")
	if !ok {
		return time.Time{}, 0, ValidationError{Msg: "cursor is invalid"}
	}
	at, err := time.Parse(time.RFC3339Nano, atStr)
	if err != nil {
		return time.Time{}, 0, ValidationError{Msg: "cursor is invalid"}
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return time.Time{}, 0, ValidationError{Msg: "cursor is invalid"}
	}
	return at.UTC(), id, nil
}

func parseLimit(raw string) (int32, error) {
	if raw == "" {
		return DefaultLimit, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > MaxLimit {
		return 0, ValidationError{Msg: "limit must be between 1 and 50"}
	}
	return int32(n), nil
}

func parseSnowflake(raw string) (int64, error) {
	if raw == "" {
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
