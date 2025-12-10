package services

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
	"github.com/dylanmyers/switchlist-ng/internal/models"
)

// Test ImportLayout conflict resolution modes: skip and merge/replace
func TestImporter_ImportLayout_ConflictModes_Batch(t *testing.T) {
	setupTestDB(t)

	// Create target layout and existing entities
	target, err := db.CreateLayout("Target")
	if err != nil {
		t.Fatalf("CreateLayout target failed: %v", err)
	}

	existingTrain, err := db.CreateTrain(target.ID, "ExistingTrain")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}

	existingCar, err := db.CreateCar(target.ID, "200", "box", "Owner", "", "")
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}

	// Build export that contains conflicts with same IDs
	export := &ExportFormat{
		Version:    "1.0",
		LayoutID:   "src",
		LayoutName: "Src",
		Trains:     []*models.Train{{ID: existingTrain.ID, Name: "NewName"}},
		Cars:       []*models.Car{{ID: existingCar.ID, Number: "200", Type: "box", Owner: "NewOwner"}},
	}

	importer := NewImporter()

	// Skip mode should report conflicts and not resolve
	res := importer.ImportLayout(export, ImportOptions{TargetLayoutID: target.ID, ConflictResolution: ConflictSkip})
	if res.ConflictsFound == 0 {
		t.Fatalf("expected conflicts found in skip mode")
	}
	if res.ConflictsResolved != 0 {
		t.Fatalf("expected 0 conflicts resolved in skip mode")
	}

	// Merge mode should resolve conflicts by updating
	res2 := importer.ImportLayout(export, ImportOptions{TargetLayoutID: target.ID, ConflictResolution: ConflictMerge})
	if res2.ConflictsFound == 0 {
		t.Fatalf("expected conflicts found in merge mode")
	}
	if res2.ConflictsResolved == 0 {
		t.Fatalf("expected conflicts resolved in merge mode")
	}

	// Replace (alias for merge) should behave similarly
	res3 := importer.ImportLayout(export, ImportOptions{TargetLayoutID: target.ID, ConflictResolution: ConflictReplace})
	if res3.ConflictsFound == 0 {
		t.Fatalf("expected conflicts found in replace mode")
	}
}
