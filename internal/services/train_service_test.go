package services

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

func TestTrainService_CRUD(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	layout := createTestLayout(t, "train-layout")

	ts := NewTrainService()

	// Create
	tr, err := ts.CreateTrain(layout, "Morning")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}
	if tr.ID == "" {
		t.Fatalf("expected train ID set")
	}

	// GetTrains
	trains, err := ts.GetTrains(layout)
	if err != nil {
		t.Fatalf("GetTrains failed: %v", err)
	}
	if len(trains) == 0 {
		t.Fatalf("expected GetTrains to return at least one train")
	}

	// GetTrain
	got, err := ts.GetTrain(tr.ID)
	if err != nil {
		t.Fatalf("GetTrain failed: %v", err)
	}
	if got.ID != tr.ID {
		t.Fatalf("GetTrain returned unexpected train: %v", got)
	}

	// Update
	up, err := ts.UpdateTrain(tr.ID, "Evening")
	if err != nil {
		t.Fatalf("UpdateTrain failed: %v", err)
	}
	if up.Name != "Evening" {
		t.Fatalf("UpdateTrain did not change name: %v", up.Name)
	}

	// Delete
	if err := ts.DeleteTrain(tr.ID); err != nil {
		t.Fatalf("DeleteTrain failed: %v", err)
	}
	// After delete, GetTrain should error
	if _, err := ts.GetTrain(tr.ID); err == nil {
		t.Fatalf("expected GetTrain to fail after delete")
	}

	// ensure DB helper still works for cleanup
	_ = db.DB
}
