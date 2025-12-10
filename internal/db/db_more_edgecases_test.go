package db

import (
	"os"
	"path/filepath"
	"testing"
)

func setupTestDBLocal(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	t.Cleanup(func() { os.Setenv("HOME", oldHome) })

	if err := InitDatabase(); err != nil {
		t.Fatalf("failed to init test db: %v", err)
	}
	t.Cleanup(func() { Close(); os.Remove(filepath.Join(tmpDir, "switchlist-ng.db")) })
}

func TestAssignCarsToTrain_MissingCar(t *testing.T) {
	setupTestDBLocal(t)

	// Create layout and train
	l, err := CreateLayout("l1")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	tr, err := CreateTrain(l.ID, "t1")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}

	// Try to assign a non-existent car
	err = AssignCarsToTrain(tr.ID, []string{"car-not-exist"})
	if err == nil {
		t.Fatalf("expected error assigning non-existent car, got nil")
	}
}

func TestAssignCarsToTrain_MissingTrain(t *testing.T) {
	setupTestDBLocal(t)

	// Try to assign to a non-existent train
	err := AssignCarsToTrain("train-does-not-exist", []string{"any"})
	if err == nil {
		t.Fatalf("expected error assigning to non-existent train, got nil")
	}
}
