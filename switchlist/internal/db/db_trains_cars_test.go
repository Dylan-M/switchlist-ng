package db

import (
	"testing"
)

// Tests GetTrains, GetCars and AssignCarsToTrain validation
func TestGetTrainsAndGetCarsAndAssignValidation(t *testing.T) {
	setupTestDB(t)

	// Create layout
	layout, err := CreateLayout("DB Layout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	// Create train and car
	train, err := CreateTrain(layout.ID, "T-Alpha")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}

	car, err := CreateCar(layout.ID, "100", "box", "Owner", "", "")
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}

	// GetTrains should include created train
	trains, err := GetTrains(layout.ID)
	if err != nil {
		t.Fatalf("GetTrains failed: %v", err)
	}
	found := false
	for _, tr := range trains {
		if tr.ID == train.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("created train not found in GetTrains result")
	}

	// GetCars should include created car
	cars, err := GetCars(layout.ID)
	if err != nil {
		t.Fatalf("GetCars failed: %v", err)
	}
	found = false
	for _, c := range cars {
		if c.ID == car.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("created car not found in GetCars result")
	}

	// AssignCarsToTrain should accept valid car id
	if err := AssignCarsToTrain(train.ID, []string{car.ID}); err != nil {
		t.Fatalf("AssignCarsToTrain failed for valid car: %v", err)
	}

	// AssignCarsToTrain should error for non-existent car
	if err := AssignCarsToTrain(train.ID, []string{"non-existent"}); err == nil {
		t.Fatalf("AssignCarsToTrain expected to fail for non-existent car id")
	}
}
