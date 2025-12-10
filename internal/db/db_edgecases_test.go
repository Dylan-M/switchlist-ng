package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInitDatabaseAndClose(t *testing.T) {
	tmp := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmp)
	t.Cleanup(func() { os.Setenv("HOME", oldHome) })

	if err := InitDatabase(); err != nil {
		t.Fatalf("InitDatabase failed: %v", err)
	}
	if DB == nil {
		t.Fatalf("expected DB to be non-nil after InitDatabase")
	}
	if err := Close(); err != nil {
		t.Fatalf("Close() returned error: %v", err)
	}
	// Ensure DB file exists
	if _, err := os.Stat(filepath.Join(tmp, ".switchlist-ng", "switchlist-ng.db")); err != nil {
		t.Fatalf("expected database file to exist: %v", err)
	}
}

func TestGetLayout_NotFound(t *testing.T) {
	tmp := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmp)
	t.Cleanup(func() { os.Setenv("HOME", oldHome) })

	if err := InitDatabase(); err != nil {
		t.Fatalf("InitDatabase failed: %v", err)
	}
	defer Close()

	if _, err := GetLayout("no-such"); err == nil {
		t.Fatalf("expected error for missing layout")
	}
}

func TestAssignCarsToTrain_Errors(t *testing.T) {
	tmp := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmp)
	t.Cleanup(func() { os.Setenv("HOME", oldHome) })

	if err := InitDatabase(); err != nil {
		t.Fatalf("InitDatabase failed: %v", err)
	}
	defer Close()

	layout, err := CreateLayout("DB1")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	train, err := CreateTrain(layout.ID, "T-1")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}

	// Assign a non-existent car should return an error
	if err := AssignCarsToTrain(train.ID, []string{"nope"}); err == nil {
		t.Fatalf("expected error when assigning non-existent car")
	}
}
