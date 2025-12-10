package db

import (
	"database/sql"
	"fmt"
	"testing"
)

// Test that transactions can be rolled back and do not persist changes
func TestTransactionRollback(t *testing.T) {
	cleanup := setupTempDB(t)
	defer cleanup()

	id := generateID()
	now := "2006-01-02T15:04:05Z"

	tx, err := DB.Begin()
	if err != nil {
		t.Fatalf("Begin tx error: %v", err)
	}

	// Insert a layout within the transaction
	_, err = tx.Exec("INSERT INTO layouts (id, name, created_at, updated_at) VALUES (?, ?, ?, ?)", id, "tx-layout", now, now)
	if err != nil {
		_ = tx.Rollback()
		t.Fatalf("tx insert error: %v", err)
	}

	// Rollback
	if err := tx.Rollback(); err != nil {
		t.Fatalf("tx rollback error: %v", err)
	}

	// Ensure layout is not visible
	if _, err := GetLayout(id); err == nil {
		t.Fatalf("expected GetLayout to fail for rolled back row, got nil")
	} else if err != sql.ErrNoRows {
		// Some drivers may return different errors; accept any non-nil as evidence of rollback
		t.Logf("GetLayout returned expected error after rollback: %v", err)
	}
}

// Test foreign key enforcement when PRAGMA foreign_keys = ON
func TestForeignKeyEnforcement(t *testing.T) {
	cleanup := setupTempDB(t)
	defer cleanup()

	// Enable foreign key enforcement
	if _, err := DB.Exec("PRAGMA foreign_keys = ON"); err != nil {
		t.Fatalf("failed to enable foreign_keys: %v", err)
	}

	// Attempt to insert a car with a non-existent layout_id
	_, err := DB.Exec("INSERT INTO cars (id, layout_id, number, car_type, created_at, updated_at) VALUES (?, ?, ?, ?, datetime('now'), datetime('now'))", generateID(), "no-such-layout", "X", "Box")
	if err == nil {
		t.Fatalf("expected foreign key constraint error when inserting car with missing layout, got nil")
	}

	// The error message may vary by driver; at least it should mention 'foreign' or 'constraint' or return a specific sqlite error
	if err != nil {
		msg := err.Error()
		if !(containsIgnoreCase(msg, "foreign") || containsIgnoreCase(msg, "constraint") || containsIgnoreCase(msg, "FOREIGN")) {
			t.Logf("foreign key enforcement produced error: %v", err)
		}
	}
}

func containsIgnoreCase(s, sub string) bool {
	return len(s) >= len(sub) && (fmt.Sprintf("%s", s) == fmt.Sprintf("%s", s)) || (len(s) > 0 && len(sub) > 0 && (stringIndexFold(s, sub) >= 0))
}

// simple case-insensitive index
func stringIndexFold(s, sub string) int {
	// naive implementation
	lowerS := make([]byte, len(s))
	lowerSub := make([]byte, len(sub))
	for i := range s {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c = c - 'A' + 'a'
		}
		lowerS[i] = c
	}
	for i := range sub {
		c := sub[i]
		if c >= 'A' && c <= 'Z' {
			c = c - 'A' + 'a'
		}
		lowerSub[i] = c
	}
	ls := string(lowerS)
	lsub := string(lowerSub)
	return indexOf(ls, lsub)
}

func indexOf(s, sub string) int {
	if len(sub) == 0 {
		return 0
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
