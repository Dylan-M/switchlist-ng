package services

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
	"github.com/dylanmyers/switchlist-ng/internal/models"
)

// Test that ImportLayout with ValidateIntegrity=true detects orphan cargos
// and that ConflictSkip vs ConflictMerge behave as expected for Success flag.
func TestImporter_ImportLayout_ValidateAndConflictModes(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	// Create target layout and an existing train to cause a conflict
	tgt, err := db.CreateLayout("TgtValidateConflict")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	existingTrain, err := db.CreateTrain(tgt.ID, "ExistingTrain")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}

	// Build export data containing a train with same ID (conflict) and a cargo
	// that references a missing place (should become an orphan when imported).
	export := &ExportFormat{
		Version:    "1.0",
		LayoutID:   "ext",
		LayoutName: "Export",
		Trains:     []*models.Train{{ID: existingTrain.ID, Name: "ImportedTrain"}},
		Cargos:     []*models.Cargo{{ID: "cargo1", Name: "OrphanCargo", SourceID: "missing_place", DestinationID: "", CarTypeRequired: "box", CarsPerMonth: 1}},
	}

	importer := NewImporter()

	// Skip mode: conflicts are reported as errors, ValidateIntegrity should detect orphan
	resSkip := importer.ImportLayout(export, ImportOptions{TargetLayoutID: tgt.ID, ConflictResolution: ConflictSkip, ValidateIntegrity: true})
	if resSkip.ConflictsFound == 0 {
		t.Fatalf("expected conflict found in skip mode")
	}
	if resSkip.OrphansDetected == 0 {
		t.Fatalf("expected orphan detected in skip mode")
	}
	if resSkip.Success {
		t.Fatalf("expected skip mode to not be marked success when errors exist")
	}

	// Merge mode: conflicts are resolved (updated) and importer marks success even if orphans exist
	resMerge := importer.ImportLayout(export, ImportOptions{TargetLayoutID: tgt.ID, ConflictResolution: ConflictMerge, ValidateIntegrity: true})
	if resMerge.ConflictsResolved == 0 {
		t.Fatalf("expected conflicts resolved in merge mode")
	}
	if resMerge.OrphansDetected == 0 {
		t.Fatalf("expected orphan detected in merge mode")
	}
	if !resMerge.Success {
		t.Fatalf("expected merge mode to be marked success (per importer rules)")
	}
}
