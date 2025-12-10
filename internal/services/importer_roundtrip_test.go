package services

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

// setupTestDBLocal sets up a temporary DB for services package tests
func setupTestDBLocal(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	t.Cleanup(func() { os.Setenv("HOME", oldHome) })

	if err := db.InitDatabase(); err != nil {
		t.Fatalf("failed to init test db: %v", err)
	}
	t.Cleanup(func() { db.Close(); os.Remove(filepath.Join(tmpDir, "switchlist-ng.db")) })
}

func TestExporterImporter_Roundtrip(t *testing.T) {
	setupTestDBLocal(t)

	// Create source layout and some entities
	src, err := db.CreateLayout("src-layout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	if _, err := db.CreatePlace(src.ID, "P1", "D1"); err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}

	if _, err := db.CreateTrain(src.ID, "T1"); err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}

	if _, err := db.CreateCar(src.ID, "C123", "Box", "O", "HD", ""); err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}

	// Export
	exp := NewExporter()
	data, err := exp.ExportLayout(ExportOptions{LayoutID: src.ID, IncludePlaces: true, IncludeTrains: true, IncludeCars: true})
	if err != nil {
		t.Fatalf("ExportLayout failed: %v", err)
	}

	// Parse
	im := NewImporter()
	parsed, err := im.ParseExportData(data)
	if err != nil {
		t.Fatalf("ParseExportData failed: %v", err)
	}

	// Create target layout
	tgt, err := db.CreateLayout("tgt-layout")
	if err != nil {
		t.Fatalf("CreateLayout target failed: %v", err)
	}

	// Import
	res := im.ImportLayout(parsed, ImportOptions{TargetLayoutID: tgt.ID, ConflictResolution: ConflictMerge, ValidateIntegrity: false})
	if res == nil {
		t.Fatalf("expected non-nil import result")
	}
	if !res.Success {
		t.Fatalf("expected import success, got result: %+v", res)
	}
}
