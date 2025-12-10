package services

import (
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

// Test Exporter filtering by TrainIDs and CarIDs
func TestExporter_FilterTrainAndCarIDs(t *testing.T) {
	setupTestDB(t)

	layout, err := db.CreateLayout("FilterLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	tr1, err := db.CreateTrain(layout.ID, "Alpha")
	if err != nil {
		t.Fatalf("CreateTrain tr1 failed: %v", err)
	}
	_, err = db.CreateTrain(layout.ID, "Beta")
	if err != nil {
		t.Fatalf("CreateTrain tr2 failed: %v", err)
	}

	place, err := db.CreatePlace(layout.ID, "Depot", "D")
	if err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}

	_, err = db.CreateCar(layout.ID, "C-A", "box", "Owner", "home", place.ID)
	if err != nil {
		t.Fatalf("CreateCar car1 failed: %v", err)
	}
	car2, err := db.CreateCar(layout.ID, "C-B", "tank", "Owner", "home", place.ID)
	if err != nil {
		t.Fatalf("CreateCar car2 failed: %v", err)
	}

	exporter := NewExporter()

	// Filter down to only tr1
	data, err := exporter.ExportLayout(ExportOptions{LayoutID: layout.ID, IncludeTrains: true, TrainIDs: []string{tr1.ID}})
	if err != nil {
		t.Fatalf("ExportLayout failed: %v", err)
	}
	var out ExportFormat
	if err := yaml.Unmarshal(data, &out); err != nil {
		t.Fatalf("yaml unmarshal failed: %v", err)
	}
	if len(out.Trains) != 1 || out.Trains[0].ID != tr1.ID {
		t.Fatalf("expected only tr1 in exported trains, got: %#v", out.Trains)
	}

	// Filter down to only car2
	data, err = exporter.ExportLayout(ExportOptions{LayoutID: layout.ID, IncludeCars: true, CarIDs: []string{car2.ID}})
	if err != nil {
		t.Fatalf("ExportLayout failed: %v", err)
	}
	if err := yaml.Unmarshal(data, &out); err != nil {
		t.Fatalf("yaml unmarshal failed: %v", err)
	}
	if len(out.Cars) != 1 || out.Cars[0].ID != car2.ID {
		t.Fatalf("expected only car2 in exported cars, got: %#v", out.Cars)
	}
}
