package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

// TestAssignCarsInMemory builds a small layout (places, trains, cargos, cars)
// entirely in-memory and runs the TrainAssigner to verify a car is assigned
// to a train servicing the source->destination route.
func TestAssignCarsInMemory(t *testing.T) {
	// Places (stations)
	p1 := &models.Place{ID: "P1", Name: "Source"}
	p2 := &models.Place{ID: "P2", Name: "Dest"}
	places := []*models.Place{p1, p2}

	// Train that goes from P1 -> P2
	tr := &models.Train{ID: "T1", Name: "Train1", Stops: []string{"P1", "P2"}, CarIDs: []string{}}
	trains := []*models.Train{tr}

	// Cargo moving from P1 to P2 requiring a Box car
	c := &models.Cargo{ID: "CARGO1", Name: "Cargo1", SourceID: "P1", DestinationID: "P2", CarTypeRequired: "Box"}
	cargos := []*models.Cargo{c}

	// Car located at P1 with cargo attached
	car := &models.Car{ID: "CAR1", Number: "C1", Type: "Box", CurrentLocationID: "P1", CargoID: "CARGO1", Length: 40}
	cars := []*models.Car{car}

	layout := &models.Layout{ID: "L1", Name: "Layout1"}

	assigner := NewTrainAssigner(layout, trains, places, cars, cargos, false, false)
	errs := assigner.AssignCarsToTrains()
	if len(errs) != 0 {
		t.Fatalf("expected no assignment errors, got: %v", errs)
	}

	if cars[0].CurrentTrainID == "" {
		t.Fatalf("expected car to be assigned to a train, but CurrentTrainID is empty")
	}
}
