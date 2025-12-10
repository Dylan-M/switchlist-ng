package services

import (
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

func TestImporter_ValidateImportData_AndDetectOrphans(t *testing.T) {
	setupTestDB(t)

	// Create YAML export data that references non-existent places
	y := `version: "1.0"
layout_id: ext-layout
layout_name: External
cargos:
  - id: c1
    name: MissingCargo
    sourceid: missing_src
    destinationid: missing_dest
`

	var parsed ExportFormat
	if err := yaml.Unmarshal([]byte(y), &parsed); err != nil {
		t.Fatalf("yaml unmarshal failed: %v", err)
	}

	importer := NewImporter()
	errs := importer.ValidateImportData(&parsed)
	if len(errs) == 0 {
		t.Fatalf("expected validation errors for cargo referencing missing places, got none")
	}

	// Now verify detectOrphans behavior via DB flows
	tgt, err := db.CreateLayout("OrphanTarget")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	// create a place
	_, err = db.CreatePlace(tgt.ID, "P1", "D")
	if err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}
	// create a cargo that references a missing source
	_, err = db.CreateCargo(tgt.ID, "OrphanCargo", "missing_src", "P1", "box", 1)
	if err != nil {
		t.Fatalf("CreateCargo failed: %v", err)
	}

	imp := NewImporter()
	orphans := imp.detectOrphans(tgt.ID)
	if len(orphans) == 0 {
		t.Fatalf("expected detectOrphans to find orphan cargo, got none")
	}
}
