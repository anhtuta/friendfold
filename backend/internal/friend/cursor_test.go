package friend

import (
	"testing"
	"time"
)

func TestCursorRoundTrip(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 11, 30, 8, 0, 0, 123, time.UTC)
	enc := encodeCursor(at, 193848201234567891)
	gotAt, gotID, err := decodeCursor(enc)
	if err != nil {
		t.Fatal(err)
	}
	if !gotAt.Equal(at) || gotID != 193848201234567891 {
		t.Fatalf("got %s %d", gotAt, gotID)
	}
}

func TestCursorRejectsJunk(t *testing.T) {
	t.Parallel()
	if _, _, err := decodeCursor("not-a-cursor"); err == nil {
		t.Fatal("expected error")
	}
	if _, err := parseLimit("0"); err == nil {
		t.Fatal("expected error")
	}
	if _, err := parseLimit("51"); err == nil {
		t.Fatal("expected error")
	}
	n, err := parseLimit("")
	if err != nil || n != 20 {
		t.Fatalf("default limit %d %v", n, err)
	}
	if _, err := parseSnowflake("abc"); err == nil {
		t.Fatal("expected error")
	}
}
