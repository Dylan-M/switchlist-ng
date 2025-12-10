package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

func TestCarAssigner_AssignedCarForCargo_PrefersMatchingType(t *testing.T) {
	cars := []*models.Car{
		{ID: "c1", Type: "box", HomeDivision: "A"},
		{ID: "c2", Type: "tank", HomeDivision: "B"},
		{ID: "c3", Type: "box", HomeDivision: ""},
	}

	ca := NewCarAssigner(cars)
	cargo := &models.Cargo{ID: "cg1", Name: "Fuel", CarTypeRequired: "tank", SourceID: "p1", DestinationID: "p2"}

	chosen := ca.AssignedCarForCargo(cargo)
	if chosen == nil {
		t.Fatalf("expected a car to be chosen for cargo, got nil")
	}
	if chosen.Type != "tank" {
		t.Fatalf("expected chosen car type 'tank', got %q", chosen.Type)
	}
	if ca.RemainingCars() != 2 {
		t.Fatalf("expected RemainingCars to be 2 after one assignment, got %d", ca.RemainingCars())
	}
}

func TestCarAssigner_RemainingAndReset(t *testing.T) {
	cars := []*models.Car{{ID: "c1"}, {ID: "c2"}}
	ca := NewCarAssigner(cars)
	if ca.RemainingCars() != 2 {
		t.Fatalf("expected 2 remaining, got %d", ca.RemainingCars())
	}
	// simulate assignment by calling AssignedCarForCargo with a general cargo
	cargo := &models.Cargo{ID: "cg1"}
	_ = ca.AssignedCarForCargo(cargo)
	if ca.RemainingCars() != 1 {
		t.Fatalf("expected 1 remaining after assignment, got %d", ca.RemainingCars())
	}
	ca.Reset()
	if ca.RemainingCars() != 2 {
		t.Fatalf("expected 2 remaining after reset, got %d", ca.RemainingCars())
	}
}

func TestCalculateCargosPerMonth(t *testing.T) {
	cargos := []*models.Cargo{
		{CarsPerMonth: 3},
		{CarsPerMonth: 5},
		{CarsPerMonth: 0},
	}
	got := CalculateCargosPerMonth(cargos)
	if got != 8 {
		t.Fatalf("expected 8 cargos per month, got %d", got)
	}
}

func TestValidateCargoAndCar(t *testing.T) {
	// Cargo validation
	badCargo := &models.Cargo{Name: "", SourceID: "", DestinationID: ""}
	if err := ValidateCargo(badCargo); err == nil {
		t.Fatalf("expected error validating bad cargo, got nil")
	}

	goodCargo := &models.Cargo{Name: "Load", SourceID: "s1", DestinationID: "d1"}
	if err := ValidateCargo(goodCargo); err != nil {
		t.Fatalf("unexpected error validating good cargo: %v", err)
	}

	// Car validation
	badCar := &models.Car{ReportingMarks: "", Type: ""}
	if err := ValidateCar(badCar); err == nil {
		t.Fatalf("expected error validating bad car, got nil")
	}
	goodCar := &models.Car{ReportingMarks: "SP 1234", Type: "box"}
	if err := ValidateCar(goodCar); err != nil {
		t.Fatalf("unexpected error validating good car: %v", err)
	}
}
