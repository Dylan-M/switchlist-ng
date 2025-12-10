package services

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dylanmyers/switchlist/internal/db"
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
		_ = os.Remove(filepath.Join(tmp, ".switchlist", "switchlist.db"))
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
