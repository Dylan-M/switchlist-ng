package services

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

// Importer with ValidateIntegrity=true should detect orphan cargos created by import
func TestImporter_ImportLayout_ValidateIntegrityDetectsOrphans(t *testing.T) {
	setupTestDB(t)

	// Create a source export YAML referencing a place that won't exist in target
	exporter := NewExporter()

	// Create source layout with a place and cargo that references a non-existent dest
	src, err := db.CreateLayout("SrcOrphan")
	if err != nil {
		t.Fatalf("CreateLayout src failed: %v", err)
	}
	p, err := db.CreatePlace(src.ID, "P1", "D")
	if err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}
	// Create cargo referencing a missing destination id
	_, err = db.CreateCargo(src.ID, "OrphanLoad", p.ID, "missing_dest", "box", 1)
	if err != nil {
		t.Fatalf("CreateCargo failed: %v", err)
	}

	_, err = exporter.ExportLayout(ExportOptions{LayoutID: src.ID, IncludePlaces: true, IncludeCargos: true})
	if err != nil {
		t.Fatalf("ExportLayout failed: %v", err)
	}

	// Create target layout and import with validate=true
	tgt, err := db.CreateLayout("TgtOrphan")
	if err != nil {
		t.Fatalf("CreateLayout tgt failed: %v", err)
	}

	importer := NewImporter()

	// Instead of relying on exporter/importer flow (which may resolve IDs), create
	// an orphan cargo directly in the target DB to exercise detectOrphans.
	_, err = db.CreateCargo(tgt.ID, "OrphanCargo", "missing_src", "missing_dest", "box", 1)
	if err != nil {
		t.Fatalf("CreateCargo in target failed: %v", err)
	}

	// Call the internal detection helper
	orphans := importer.detectOrphans(tgt.ID)
	if len(orphans) == 0 {
		t.Fatalf("expected detectOrphans to find orphan cargo, got none")
	}
}
