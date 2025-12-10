package db

import (
	"os"
	"path/filepath"
	"testing"
)

// setupTempDB creates a temporary HOME and initializes the DB there.
// Returns a cleanup function to call at the end of the test.
func setupTempDB(t *testing.T) func() {
	t.Helper()
	tmpDir := t.TempDir()
	// Save original HOME
	origHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)

	if err := InitDatabase(); err != nil {
		t.Fatalf("InitDatabase failed: %v", err)
	}

	return func() {
		// Close DB and restore HOME
		_ = Close()
		os.Setenv("HOME", origHome)
		// remove created file if any
		dbPath := filepath.Join(tmpDir, ".switchlist-ng", "switchlist-ng.db")
		_ = os.Remove(dbPath)
	}
}

func TestLayoutCRUDAndPersistence(t *testing.T) {
	cleanup := setupTempDB(t)
	defer cleanup()

	// Create
	l, err := CreateLayout("My Layout")
	if err != nil {
		t.Fatalf("CreateLayout error: %v", err)
	}
	if l.ID == "" {
		t.Fatalf("expected layout ID")
	}

	// Read
	got, err := GetLayout(l.ID)
	if err != nil {
		t.Fatalf("GetLayout error: %v", err)
	}
	if got.Name != "My Layout" {
		t.Fatalf("unexpected layout name: %s", got.Name)
	}

	// Update
	ul, err := UpdateLayout(l.ID, "New Name")
	if err != nil {
		t.Fatalf("UpdateLayout error: %v", err)
	}
	if ul.Name != "New Name" {
		t.Fatalf("UpdateLayout didn't update name")
	}

	// Delete
	if err := DeleteLayout(l.ID); err != nil {
		t.Fatalf("DeleteLayout error: %v", err)
	}

	// After delete, GetLayout should return an error (no row)
	if _, err := GetLayout(l.ID); err == nil {
		t.Fatalf("expected error getting deleted layout, got nil")
	}

	// Persist across Close + Init
	// Create another layout, close DB, re-init and verify it still exists
	l2, err := CreateLayout("Persist Layout")
	if err != nil {
		t.Fatalf("CreateLayout2 error: %v", err)
	}
	if err := Close(); err != nil {
		t.Fatalf("Close error: %v", err)
	}
	if err := InitDatabase(); err != nil {
		t.Fatalf("re-InitDatabase error: %v", err)
	}
	defer Close()
	all, err := GetAllLayouts()
	if err != nil {
		t.Fatalf("GetAllLayouts error: %v", err)
	}
	found := false
	for _, it := range all {
		if it.ID == l2.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("persisted layout not found after re-init")
	}
}

func TestTrainCarCreateAndAssign(t *testing.T) {
	cleanup := setupTempDB(t)
	defer cleanup()

	layout, err := CreateLayout("Assign Layout")
	if err != nil {
		t.Fatalf("CreateLayout error: %v", err)
	}

	train, err := CreateTrain(layout.ID, "Local 1")
	if err != nil {
		t.Fatalf("CreateTrain error: %v", err)
	}

	car, err := CreateCar(layout.ID, "SP 1234", "Box", "SP", "SP", "")
	if err != nil {
		t.Fatalf("CreateCar error: %v", err)
	}

	// Assign car to train
	if err := AssignCarsToTrain(train.ID, []string{car.ID}); err != nil {
		t.Fatalf("AssignCarsToTrain error: %v", err)
	}

	// Verify association
	gotTrain, err := GetTrain(train.ID)
	if err != nil {
		t.Fatalf("GetTrain error: %v", err)
	}
	if len(gotTrain.CarIDs) == 0 || gotTrain.CarIDs[0] != car.ID {
		t.Fatalf("expected train to have car id %s, got %v", car.ID, gotTrain.CarIDs)
	}
}

func TestAssignCarsToTrainErrorsForMissingCarOrTrain(t *testing.T) {
	cleanup := setupTempDB(t)
	defer cleanup()

	layout, err := CreateLayout("Err Layout")
	if err != nil {
		t.Fatalf("CreateLayout error: %v", err)
	}

	// Create a train
	train, err := CreateTrain(layout.ID, "Local Err")
	if err != nil {
		t.Fatalf("CreateTrain error: %v", err)
	}

	// Assign a non-existent car
	err = AssignCarsToTrain(train.ID, []string{"nonexistent-car"})
	if err == nil {
		t.Fatalf("expected error assigning nonexistent car, got nil")
	}
	if err.Error() == "" {
		t.Fatalf("expected non-empty error message for missing car")
	}

	// Assign to a non-existent train
	car, err := CreateCar(layout.ID, "SP 9999", "Box", "SP", "SP", "")
	if err != nil {
		t.Fatalf("CreateCar error: %v", err)
	}
	err = AssignCarsToTrain("nonexistent-train", []string{car.ID})
	if err == nil {
		t.Fatalf("expected error assigning to nonexistent train, got nil")
	}
	if err.Error() == "" {
		t.Fatalf("expected non-empty error message for missing train")
	}
}
