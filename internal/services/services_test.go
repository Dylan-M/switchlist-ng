package services

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

func TestTrainServiceAssignCars_NonExistentTrain(t *testing.T) {
	setupTestDB(t)

	// Create layout and a car, but do not create a train.
	layout, err := db.CreateLayout("Svc Layout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	car, err := db.CreateCar(layout.ID, "9000", "box", "Owner", "home", "")
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}

	svc := NewTrainService()
	// Attempt to assign to a non-existent train ID
	err = svc.AssignCars("nonexistent-train", []string{car.ID})
	if err == nil {
		t.Fatalf("expected error when assigning cars to nonexistent train, got nil")
	}
}

func TestAssignmentService_ValidateLayout_NoEntities(t *testing.T) {
	setupTestDB(t)

	layout, err := db.CreateLayout("Empty Layout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	asvc := NewAssignmentService()
	res, err := asvc.ValidateLayout(layout.ID)
	if err != nil {
		t.Fatalf("ValidateLayout returned error: %v", err)
	}
	if isValid, ok := res["is_valid"].(bool); !ok || isValid {
		t.Fatalf("expected layout to be invalid and is_valid=false, got: %#v", res)
	}
	if ic, ok := res["issue_count"].(int); ok {
		if ic == 0 {
			t.Fatalf("expected at least one issue for empty layout, got 0")
		}
	}
}

func TestAssignmentService_GenerateCargos_Basic(t *testing.T) {
	setupTestDB(t)

	layout, err := db.CreateLayout("Cargo Layout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	// Create a place to use as source/destination
	place, err := db.CreatePlace(layout.ID, "Depot", "west")
	if err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}

	// Create a car matching cargo type
	car, err := db.CreateCar(layout.ID, "C1", "box", "Owner", "home", place.ID)
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}
	if car == nil {
		t.Fatalf("CreateCar returned nil car")
	}

	// Create a cargo that can use the car
	_, err = db.CreateCargo(layout.ID, "Grain", place.ID, place.ID, "box", 1)
	if err != nil {
		t.Fatalf("CreateCargo failed: %v", err)
	}

	asvc := NewAssignmentService()
	out, err := asvc.GenerateCargos(layout.ID, 1)
	if err != nil {
		t.Fatalf("GenerateCargos returned error: %v", err)
	}
	if _, ok := out["total_cars"]; !ok {
		t.Fatalf("GenerateCargos missing total_cars in output: %#v", out)
	}
	if _, ok := out["loaded_cars"]; !ok {
		t.Fatalf("GenerateCargos missing loaded_cars in output: %#v", out)
	}
}
