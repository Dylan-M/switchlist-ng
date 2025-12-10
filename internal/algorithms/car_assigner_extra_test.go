package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

func TestCarAssigner_SuitabilityAndHelpers(t *testing.T) {
	car1 := &models.Car{ID: "c1", Type: "boxcar", HomeDivision: "D1"}
	car2 := &models.Car{ID: "c2", Type: "tank", HomeDivision: ""}
	ca := NewCarAssigner([]*models.Car{car1, car2})

	// cargo requires tank cars -> only car2 suitable
	cargo := &models.Cargo{ID: "cg1", Name: "Fuel", CarTypeRequired: "tank"}
	chosen := ca.AssignedCarForCargo(cargo)
	if chosen == nil || chosen.ID != "c2" {
		t.Fatalf("expected tank car to be chosen, got %#v", chosen)
	}

	// Test CalculateCargosPerMonth and CalculateLoadsPerDay
	cargos := []*models.Cargo{{CarsPerMonth: 10}, {CarsPerMonth: 20}}
	if CalculateCargosPerMonth(cargos) != 30 {
		t.Fatalf("unexpected cargos per month")
	}
	if CalculateLoadsPerDay(cargos, 0) != 1 { // 30/30 -> 1
		t.Fatalf("unexpected loads per day")
	}

	// Validate cargo and car error cases
	if err := ValidateCargo(&models.Cargo{Name: ""}); err == nil {
		t.Fatalf("expected ValidateCargo to fail for empty name")
	}
	if err := ValidateCar(&models.Car{ReportingMarks: "", Type: ""}); err == nil {
		t.Fatalf("expected ValidateCar to fail for missing fields")
	}
}
