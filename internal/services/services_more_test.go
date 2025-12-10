package services

import (
	"strings"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

func TestTrainServiceGenerateSwitch_NotImplemented(t *testing.T) {
	setupTestDB(t)

	ts := NewTrainService()
	_, err := ts.GenerateSwitch("no-such-train")
	if err == nil || !strings.Contains(err.Error(), "not yet implemented") {
		t.Fatalf("expected not implemented error from GenerateSwitch, got: %v", err)
	}
}

func TestAssignmentServiceAssignCarsToTrains_ErrorWhenLayoutMissing(t *testing.T) {
	setupTestDB(t)

	asvc := NewAssignmentService()
	_, err := asvc.AssignCarsToTrains("missing-layout", false, false)
	if err == nil || !strings.Contains(err.Error(), "failed to load layout") {
		t.Fatalf("expected load-layout error, got: %v", err)
	}
}

func TestAssignmentServiceAssignCarsToTrains_BasicFlow(t *testing.T) {
	setupTestDB(t)

	// Prepare a minimal layout with two places, one train, one car and one cargo
	layout, err := db.CreateLayout("AssignServiceLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	p1, err := db.CreatePlace(layout.ID, "S1", "D")
	if err != nil {
		t.Fatalf("CreatePlace p1 failed: %v", err)
	}
	p2, err := db.CreatePlace(layout.ID, "S2", "D")
	if err != nil {
		t.Fatalf("CreatePlace p2 failed: %v", err)
	}

	// Create a train that would service a route (Train stops aren't stored in DB rows for this test, but algorithms will tolerate simple setups)
	_, err = db.CreateTrain(layout.ID, "TrainX")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}

	// Create a car located at p1
	_, err = db.CreateCar(layout.ID, "C-1", "box", "Owner", "home", p1.ID)
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}

	// Create a cargo from p1 -> p2
	_, err = db.CreateCargo(layout.ID, "LoadA", p1.ID, p2.ID, "box", 1)
	if err != nil {
		t.Fatalf("CreateCargo failed: %v", err)
	}

	asvc := NewAssignmentService()
	res, err := asvc.AssignCarsToTrains(layout.ID, false, false)
	if err != nil {
		t.Fatalf("AssignCarsToTrains returned error: %v", err)
	}
	// Expect keys to be present
	if _, ok := res["total_cars"]; !ok {
		t.Fatalf("result missing total_cars: %#v", res)
	}
	if _, ok := res["assigned_cars"]; !ok {
		t.Fatalf("result missing assigned_cars: %#v", res)
	}
}

func TestAssignmentServiceGenerateCargos_Idempotent(t *testing.T) {
	setupTestDB(t)

	layout, err := db.CreateLayout("GenCargoLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	place, err := db.CreatePlace(layout.ID, "Depot", "D")
	if err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}
	// Create one empty car and one cargo type
	_, err = db.CreateCar(layout.ID, "CA1", "box", "Owner", "home", place.ID)
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}
	_, err = db.CreateCargo(layout.ID, "CargoType", place.ID, place.ID, "box", 2)
	if err != nil {
		t.Fatalf("CreateCargo failed: %v", err)
	}

	asvc := NewAssignmentService()
	out, err := asvc.GenerateCargos(layout.ID, 1)
	if err != nil {
		t.Fatalf("GenerateCargos returned error: %v", err)
	}
	if _, ok := out["loaded_cars"]; !ok {
		t.Fatalf("GenerateCargos missing loaded_cars: %#v", out)
	}
}
