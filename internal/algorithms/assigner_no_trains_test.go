package algorithms

import (
	"strings"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

func TestAssign_NoTrains_ReturnsError(t *testing.T) {
	p1 := &models.Place{ID: "P1", Name: "A"}
	p2 := &models.Place{ID: "P2", Name: "B"}
	places := []*models.Place{p1, p2}

	trains := []*models.Train{} // no trains

	cargo := &models.Cargo{ID: "C1", Name: "cargo", SourceID: "P1", DestinationID: "P2", CarTypeRequired: "Box"}
	cargos := []*models.Cargo{cargo}

	car := &models.Car{ID: "CAR1", Number: "C1", Type: "Box", CurrentLocationID: "P1", CargoID: "C1"}
	cars := []*models.Car{car}

	layout := &models.Layout{ID: "L1", Name: "L1"}
	assigner := NewTrainAssigner(layout, trains, places, cars, cargos, false, false)
	errs := assigner.AssignCarsToTrains()
	if len(errs) == 0 {
		t.Fatalf("expected error when no trains available, got none")
	}
	found := false
	for _, e := range errs {
		if strings.Contains(e, "No train") || strings.Contains(e, "No train available") || strings.Contains(e, "no path exists") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected 'No train' or path error, got: %v", errs)
	}
}
