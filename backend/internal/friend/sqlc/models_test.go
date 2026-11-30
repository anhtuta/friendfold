package sqlc

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestFriendsMigrationHasFeature04Tables(t *testing.T) {
	t.Parallel()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller")
	}
	body, err := os.ReadFile(filepath.Join(filepath.Dir(thisFile), "../../../db/migrations/00005_friends.sql"))
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	sql := string(body)
	needles := []string{
		"CREATE TABLE friend_requests",
		"from_user_id BIGINT NOT NULL",
		"to_user_id BIGINT NOT NULL",
		"status TEXT NOT NULL",
		"'pending', 'accepted', 'declined', 'cancelled'",
		"friend_requests_pending_pair",
		"WHERE status = 'pending'",
		"friend_requests_incoming_pending",
		"friend_requests_outgoing_pending",
		"from_user_id <> to_user_id",
		"CREATE TABLE friendships",
		"PRIMARY KEY (user_id, friend_id)",
		"friendships_user_created_idx",
		"(user_id, created_at DESC, friend_id DESC)",
		"user_id <> friend_id",
		"CREATE TABLE blocks",
		"PRIMARY KEY (blocker_id, blocked_id)",
		"blocks_blocked_idx",
		"blocker_id <> blocked_id",
		"DROP TABLE IF EXISTS blocks",
		"DROP TABLE IF EXISTS friendships",
		"DROP TABLE IF EXISTS friend_requests",
	}
	for _, needle := range needles {
		if !strings.Contains(sql, needle) {
			t.Errorf("migration missing %q", needle)
		}
	}
	if strings.Contains(sql, "ALTER TABLE users") {
		t.Error("friend graph tables are dedicated; do not ALTER users")
	}
	if strings.Contains(sql, "ALTER TABLE profiles") {
		t.Error("friend module must not ALTER profiles")
	}
}
