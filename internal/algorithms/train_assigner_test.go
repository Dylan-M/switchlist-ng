package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

// TestTrainAssigner_EndToEnd constructs a small layout and ensures cars are assigned
func TestTrainAssigner_EndToEnd(t *testing.T) {
	// Places
	a := &models.Place{ID: "A", Name: "A"}
	b := &models.Place{ID: "B", Name: "B"}
	c := &models.Place{ID: "C", Name: "C"}

	// Train A->B->C
	tr := &models.Train{ID: "tr1", Name: "Main", Stops: []string{"A", "B", "C"}}

	// Cars: one at A (and loaded for cargo)
	car := &models.Car{ID: "car1", ReportingMarks: "SP 1", Type: "Box", CurrentLocationID: "A"}

	// Cargo from A->C
	cargo := &models.Cargo{ID: "cargo1", Name: "Load", SourceID: "A", DestinationID: "C", CarTypeRequired: "Box"}
	// Mark the car as carrying this cargo so the assigner routes it
	car.CargoID = cargo.ID

	layout := &models.Layout{ID: "L1", Name: "Layout"}

	ta := NewTrainAssigner(layout, []*models.Train{tr}, []*models.Place{a, b, c}, []*models.Car{car}, []*models.Cargo{cargo}, false, false)
	errs := ta.AssignCarsToTrains()
	if len(errs) != 0 {
		t.Fatalf("expected no errors from TrainAssigner, got: %#v", errs)
	}

	if car.CurrentTrainID == "" {
		t.Fatalf("expected car to be assigned to a train, still empty CurrentTrainID")
	}
}
