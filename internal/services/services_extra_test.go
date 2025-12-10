package services

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

func TestExporterAndImporter_RoundTrip_ParseValidate(t *testing.T) {
	setupTestDB(t)

	layout, err := db.CreateLayout("SvcExportLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	place, err := db.CreatePlace(layout.ID, "Depot", "D")
	if err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}
	_, err = db.CreateCar(layout.ID, "SC1", "box", "Owner", "home", place.ID)
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}
	_, err = db.CreateCargo(layout.ID, "Load1", place.ID, place.ID, "box", 1)
	if err != nil {
		t.Fatalf("CreateCargo failed: %v", err)
	}

	exporter := NewExporter()
	data, err := exporter.ExportLayout(ExportOptions{LayoutID: layout.ID, IncludeTrains: true, IncludeCars: true, IncludePlaces: true, IncludeCargos: true, Compress: false})
	if err != nil {
		t.Fatalf("ExportLayout failed: %v", err)
	}

	importer := NewImporter()
	parsed, err := importer.ParseExportData(data)
	if err != nil {
		t.Fatalf("ParseExportData failed: %v", err)
	}
	errs := importer.ValidateImportData(parsed)
	if len(errs) != 0 {
		t.Fatalf("expected no validation errors for exporter output, got: %#v", errs)
	}
}

func TestImporter_ValidateImportData_Errors(t *testing.T) {
	setupTestDB(t)

	importer := NewImporter()
	bad := &ExportFormat{Version: "0.1", LayoutID: "", LayoutName: ""}
	errs := importer.ValidateImportData(bad)
	if len(errs) == 0 {
		t.Fatalf("expected validation errors for bad export data, got none")
	}
}
