package services

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

func setupTempDB(t *testing.T) func() {
	t.Helper()
	tmp := t.TempDir()
	old := os.Getenv("HOME")
	if err := os.Setenv("HOME", tmp); err != nil {
		t.Fatalf("failed to set HOME: %v", err)
	}
	if err := db.InitDatabase(); err != nil {
		t.Fatalf("InitDatabase failed: %v", err)
	}
	return func() {
		_ = db.Close()
		_ = os.Setenv("HOME", old)
		_ = os.Remove(filepath.Join(tmp, ".switchlist-ng", "switchlist-ng.db"))
	}
}

func TestAssignCarsToTrains_MissingLayout(t *testing.T) {
	cleanup := setupTempDB(t)
	defer cleanup()

	svc := NewAssignmentService()
	_, err := svc.AssignCarsToTrains("non-existent-layout-id", false, false)
	if err == nil {
		t.Fatalf("expected error when layout is missing")
	}
}
