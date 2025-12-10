package db

import (
	"os"
	"path/filepath"
	"testing"
)

func setupTempDBForDBTests(t *testing.T) func() {
	t.Helper()
	tmp := t.TempDir()
	old := os.Getenv("HOME")
	if err := os.Setenv("HOME", tmp); err != nil {
		t.Fatalf("failed to set HOME: %v", err)
	}
	if err := InitDatabase(); err != nil {
		t.Fatalf("InitDatabase failed: %v", err)
	}
	return func() {
		_ = Close()
		_ = os.Setenv("HOME", old)
		_ = os.Remove(filepath.Join(tmp, ".switchlist-ng", "switchlist-ng.db"))
	}
}

func TestAssignCarsToTrain_InsertsTrainCars(t *testing.T) {
	cleanup := setupTempDBForDBTests(t)
	defer cleanup()

	l, err := CreateLayout("DBAssignLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	tr, err := CreateTrain(l.ID, "TrainDB")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}

	car, err := CreateCar(l.ID, "DB-C1", "Box", "O", "H", "")
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}

	if err := AssignCarsToTrain(tr.ID, []string{car.ID}); err != nil {
		t.Fatalf("AssignCarsToTrain failed: %v", err)
	}

	fetched, err := GetTrain(tr.ID)
	if err != nil {
		t.Fatalf("GetTrain failed: %v", err)
	}
	found := false
	for _, cid := range fetched.CarIDs {
		if cid == car.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected car %s to be in train %s car list, got %v", car.ID, tr.ID, fetched.CarIDs)
	}
}
