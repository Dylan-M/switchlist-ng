package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

// Test routeForCar when the car is already at the source station
func TestRouteForCar_AtSource(t *testing.T) {
	// Places A and B
	pA := &models.Place{ID: "A", Name: "A"}
	pB := &models.Place{ID: "B", Name: "B"}

	// Single train that goes A -> B
	tr := &models.Train{ID: "T1", Name: "T1", Stops: []string{"A", "B"}}

	// Cargo from A to B
	cargo := &models.Cargo{ID: "C1", SourceID: "A", DestinationID: "B"}

	// Car is already at source A and carries cargo C1
	car := &models.Car{ID: "CAR1", CurrentLocationID: "A", CargoID: cargo.ID}

	layout := &models.Layout{ID: "L1", Name: "L1"}

	ta := NewTrainAssigner(layout, []*models.Train{tr}, []*models.Place{pA, pB}, []*models.Car{car}, []*models.Cargo{cargo}, false, false)

	route, err := ta.routeForCar(car, cargo.SourceID, cargo.DestinationID)
	if err != nil {
		t.Fatalf("expected route, got error: %v", err)
	}
	if len(route) < 2 || route[0] != "A" || route[len(route)-1] != "B" {
		t.Fatalf("unexpected route returned: %v", route)
	}
}

// Test routeForCar when the car is not at source and requires routing to source then destination
func TestRouteForCar_NotAtSource(t *testing.T) {
	// Places C, A, B
	pC := &models.Place{ID: "C", Name: "C"}
	pA := &models.Place{ID: "A", Name: "A"}
	pB := &models.Place{ID: "B", Name: "B"}

	// Train route C -> A -> B
	tr := &models.Train{ID: "T1", Name: "T1", Stops: []string{"C", "A", "B"}}

	cargo := &models.Cargo{ID: "C1", SourceID: "A", DestinationID: "B"}

	car := &models.Car{ID: "CAR2", CurrentLocationID: "C", CargoID: cargo.ID}

	layout := &models.Layout{ID: "L1", Name: "L1"}

	ta := NewTrainAssigner(layout, []*models.Train{tr}, []*models.Place{pC, pA, pB}, []*models.Car{car}, []*models.Cargo{cargo}, false, false)

	route, err := ta.routeForCar(car, cargo.SourceID, cargo.DestinationID)
	if err != nil {
		t.Fatalf("expected route, got error: %v", err)
	}
	// Expect route to begin at C and then include A and B
	if len(route) < 3 || route[0] != "C" || route[1] != "A" || route[2] != "B" {
		t.Fatalf("unexpected route returned: %v", route)
	}
}

// Test routeForCar returns an error when no path exists
func TestRouteForCar_NoPath(t *testing.T) {
	// Places X and Y not connected
	pX := &models.Place{ID: "X", Name: "X"}
	pY := &models.Place{ID: "Y", Name: "Y"}

	// No trains defined (graph will have nodes but no edges)
	cargo := &models.Cargo{ID: "C1", SourceID: "X", DestinationID: "Y"}
	car := &models.Car{ID: "CAR3", CurrentLocationID: "X", CargoID: cargo.ID}
	layout := &models.Layout{ID: "L1", Name: "L1"}

	ta := NewTrainAssigner(layout, []*models.Train{}, []*models.Place{pX, pY}, []*models.Car{car}, []*models.Cargo{cargo}, false, false)

	_, err := ta.routeForCar(car, cargo.SourceID, cargo.DestinationID)
	if err == nil {
		t.Fatalf("expected error when no path exists, got nil")
	}
}
