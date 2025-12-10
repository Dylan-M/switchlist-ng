package db_test

import (
	"os"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

// Test successful assignment: create layout, train, car, then assign
func TestAssignCarsToTrain_Success(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	if err := db.InitDatabase(); err != nil {
		t.Fatalf("InitDatabase failed: %v", err)
	}
	defer db.Close()

	layout, err := db.CreateLayout("L1")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	train, err := db.CreateTrain(layout.ID, "T1")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}

	car, err := db.CreateCar(layout.ID, "C100", "boxcar", "ACME", "", "")
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}

	if err := db.AssignCarsToTrain(train.ID, []string{car.ID}); err != nil {
		t.Fatalf("AssignCarsToTrain failed: %v", err)
	}

	// verify an entry exists in train_cars
	var count int
	row := db.DB.QueryRow("SELECT COUNT(*) FROM train_cars WHERE train_id = ? AND car_id = ?", train.ID, car.ID)
	if err := row.Scan(&count); err != nil {
		t.Fatalf("query train_cars failed: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 train_cars row, got %d", count)
	}
}

func TestAssignCarsToTrain_TrainNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	if err := db.InitDatabase(); err != nil {
		t.Fatalf("InitDatabase failed: %v", err)
	}
	defer db.Close()

	err := db.AssignCarsToTrain("no-such-train", []string{"some-car"})
	if err == nil {
		t.Fatalf("expected error when assigning to non-existent train")
	}
}

func TestAssignCarsToTrain_CarNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	if err := db.InitDatabase(); err != nil {
		t.Fatalf("InitDatabase failed: %v", err)
	}
	defer db.Close()

	layout, err := db.CreateLayout("Lx")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	train, err := db.CreateTrain(layout.ID, "T-x")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}

	err = db.AssignCarsToTrain(train.ID, []string{"no-such-car"})
	if err == nil {
		t.Fatalf("expected error when assigning non-existent car")
	}
}
