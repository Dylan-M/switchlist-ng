package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

func TestCalculateLoadsPerDay_RoundUp(t *testing.T) {
	cargos := []*models.Cargo{
		{ID: "c1", CarsPerMonth: 5},
		{ID: "c2", CarsPerMonth: 1},
	}
	// total = 6, daysPerMonth = 4 -> (6+4-1)/4 = 2
	loads := CalculateLoadsPerDay(cargos, 4)
	if loads != 2 {
		t.Fatalf("expected 2 loads per day, got %d", loads)
	}
}

func TestCarAssigner_ResetAndRemaining(t *testing.T) {
	car1 := &models.Car{ID: "car1", ReportingMarks: "SP 1", Type: "BoxCar"}
	car2 := &models.Car{ID: "car2", ReportingMarks: "SP 2", Type: "BoxCar"}
	assigner := NewCarAssigner([]*models.Car{car1, car2})

	cargo := &models.Cargo{ID: "cargo1", CarTypeRequired: "BoxCar", DestinationID: "D"}

	// assign until exhausted
	_ = assigner.AssignedCarForCargo(cargo)
	_ = assigner.AssignedCarForCargo(cargo)

	if rem := assigner.RemainingCars(); rem != 0 {
		t.Fatalf("expected 0 remaining cars after assignments, got %d", rem)
	}

	assigner.Reset()
	if rem := assigner.RemainingCars(); rem != 2 {
		t.Fatalf("expected 2 remaining cars after reset, got %d", rem)
	}
}
