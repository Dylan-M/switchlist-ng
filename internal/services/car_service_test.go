package services

import (
	"testing"
)

func TestCarService_CRUD(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	layout := createTestLayout(t, "car-layout")

	cs := NewCarService()

	// Create car
	car, err := cs.CreateCar(layout, "1234", "box", "OwnerX", "DIV", "")
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}
	if car.ID == "" {
		t.Fatalf("expected car ID set")
	}

	// GetCars
	cars, err := cs.GetCars(layout)
	if err != nil {
		t.Fatalf("GetCars failed: %v", err)
	}
	if len(cars) == 0 {
		t.Fatalf("expected at least one car")
	}

	// GetCar
	got, err := cs.GetCar(car.ID)
	if err != nil {
		t.Fatalf("GetCar failed: %v", err)
	}
	if got.ID != car.ID {
		t.Fatalf("GetCar returned wrong car: %v", got)
	}

	// Update
	up, err := cs.UpdateCar(car.ID, "1234", "flat", "OwnerY", "DIV2", "")
	if err != nil {
		t.Fatalf("UpdateCar failed: %v", err)
	}
	if up.Type != "flat" {
		t.Fatalf("UpdateCar did not change type: %v", up.Type)
	}

	// Delete
	if err := cs.DeleteCar(car.ID); err != nil {
		t.Fatalf("DeleteCar failed: %v", err)
	}
}
