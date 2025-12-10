package services

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
	"github.com/dylanmyers/switchlist-ng/internal/models"
)

func TestImportLayout_ConflictModes_Simple(t *testing.T) {
	tmp := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmp)
	t.Cleanup(func() { os.Setenv("HOME", oldHome) })

	if err := db.InitDatabase(); err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	t.Cleanup(func() { db.Close(); os.Remove(filepath.Join(tmp, "switchlist-ng.db")) })

	// Create target layout and an existing train to cause a conflict
	tgt, err := db.CreateLayout("Target")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	existingTrain, err := db.CreateTrain(tgt.ID, "Existing")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}

	// Build export data that contains a train with same ID
	export := &ExportFormat{
		Version:    "1.0",
		LayoutID:   "ext",
		LayoutName: "Export",
		Trains:     []*models.Train{{ID: existingTrain.ID, Name: "NewNameForExisting"}},
	}

	importer := NewImporter()

	// Skip mode should add an error for the conflict
	resSkip := importer.ImportLayout(export, ImportOptions{TargetLayoutID: tgt.ID, ConflictResolution: ConflictSkip})
	if resSkip.ConflictsFound == 0 {
		t.Fatalf("expected conflict found in skip mode")
	}

	// Merge mode should resolve conflict (updates train)
	resMerge := importer.ImportLayout(export, ImportOptions{TargetLayoutID: tgt.ID, ConflictResolution: ConflictMerge})
	if resMerge.ConflictsResolved == 0 {
		t.Fatalf("expected conflicts resolved in merge mode")
	}
}
