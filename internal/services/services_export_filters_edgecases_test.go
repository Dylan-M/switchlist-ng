package services

import (
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

// Test exporter behavior for nil vs empty TrainIDs/CarIDs and GetExportStatistics counts
func TestExporter_FilterEdgeCases_NilVsEmptyIDs(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	layout, err := db.CreateLayout("EdgeFilterLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	tr1, err := db.CreateTrain(layout.ID, "One")
	if err != nil {
		t.Fatalf("CreateTrain tr1 failed: %v", err)
	}
	_, err = db.CreateTrain(layout.ID, "Two")
	if err != nil {
		t.Fatalf("CreateTrain tr2 failed: %v", err)
	}

	place, err := db.CreatePlace(layout.ID, "Depot", "D")
	if err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}

	_, err = db.CreateCar(layout.ID, "C-100", "box", "Owner", "home", place.ID)
	if err != nil {
		t.Fatalf("CreateCar car1 failed: %v", err)
	}
	_, err = db.CreateCar(layout.ID, "C-200", "flat", "Owner", "home", place.ID)
	if err != nil {
		t.Fatalf("CreateCar car2 failed: %v", err)
	}

	exporter := NewExporter()

	// Nil TrainIDs should export all trains
	data, err := exporter.ExportLayout(ExportOptions{LayoutID: layout.ID, IncludeTrains: true})
	if err != nil {
		t.Fatalf("ExportLayout failed: %v", err)
	}
	var out ExportFormat
	if err := yaml.Unmarshal(data, &out); err != nil {
		t.Fatalf("yaml unmarshal failed: %v", err)
	}
	if len(out.Trains) != 2 {
		t.Fatalf("expected 2 trains when TrainIDs=nil, got %d", len(out.Trains))
	}

	// Explicit empty slice should also result in all trains (code treats len==0 as all)
	data, err = exporter.ExportLayout(ExportOptions{LayoutID: layout.ID, IncludeTrains: true, TrainIDs: []string{}})
	if err != nil {
		t.Fatalf("ExportLayout failed: %v", err)
	}
	if err := yaml.Unmarshal(data, &out); err != nil {
		t.Fatalf("yaml unmarshal failed: %v", err)
	}
	if len(out.Trains) != 2 {
		t.Fatalf("expected 2 trains when TrainIDs empty slice, got %d", len(out.Trains))
	}

	// GetExportStatistics should reflect explicit TrainIDs length
	stats, err := exporter.GetExportStatistics(ExportOptions{LayoutID: layout.ID, IncludeTrains: true, TrainIDs: []string{tr1.ID}})
	if err != nil {
		t.Fatalf("GetExportStatistics failed: %v", err)
	}
	if stats.TrainCount != 1 {
		t.Fatalf("expected TrainCount 1 for explicit TrainIDs, got %d", stats.TrainCount)
	}

	// Explicit empty CarIDs slice should be treated as all cars
	stats2, err := exporter.GetExportStatistics(ExportOptions{LayoutID: layout.ID, IncludeCars: true, CarIDs: []string{}})
	if err != nil {
		t.Fatalf("GetExportStatistics failed: %v", err)
	}
	if stats2.CarCount != 2 {
		t.Fatalf("expected CarCount 2 for empty CarIDs slice, got %d", stats2.CarCount)
	}
}
