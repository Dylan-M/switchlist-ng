package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

// Test door assignment mirrors ObjC: existing car occupies a door, new car gets a different door.
func TestDoorAssignmentMimic(t *testing.T) {
	// Place A with one industry that has 2 doors.
	industry := &models.Industry{ID: "I1", Name: "Ind1", HasDoors: true, NumberOfDoors: 2, PlaceID: "A"}
	placeA := &models.Place{ID: "A", Name: "A", Industries: []*models.Industry{industry}}

	// Train (not directly used for door logic here).
	trains := []*models.Train{{ID: "T1", Stops: []string{"A"}}}

	// Existing car at A, already assigned to door 1 via recorder.
	existing := &models.Car{ID: "c_exist", CurrentLocationID: "A"}
	newCar := &models.Car{ID: "c_new", NextStopID: "A"}

	assigner := NewTrainAssigner(&models.Layout{ID: "L"}, trains, []*models.Place{placeA}, []*models.Car{existing, newCar}, []*models.Cargo{}, true, false)
	// Pre-populate recorder to simulate existing occupancy.
	rec := NewDoorAssignmentRecorder()
	rec.SetCarDoor(existing, industry, 1)
	assigner.doorAssignments[assigner.layout.ID] = rec

	assigner.SetRandomSeed(42)
	assigner.assignCarDoors([]*models.Car{newCar})

	if got := rec.GetDoor(newCar); got == nil {
		t.Fatalf("expected new car to be assigned a door")
	} else if *got == 1 {
		t.Fatalf("expected new car to NOT be assigned door 1, but got %d", *got)
	}
}

// Test that station ordering prefers higher-occurrence edges (so common paths appear first).
func TestStationsOrderingPrefersCommonPaths(t *testing.T) {
	// Places A,B,C. C will be more common (two trains) so should appear before B.
	pA := &models.Place{ID: "A", Name: "A"}
	pB := &models.Place{ID: "B", Name: "B"}
	pC := &models.Place{ID: "C", Name: "C"}

	// Trains: two trains A->C, one train A->B
	trains := []*models.Train{
		{ID: "t1", Stops: []string{"A", "C"}},
		{ID: "t2", Stops: []string{"A", "C"}},
		{ID: "t3", Stops: []string{"A", "B"}},
	}

	g := NewLayoutGraph(trains, []*models.Place{pA, pB, pC})
	order := g.StationsInReasonableOrder()

	// Find indices of B and C
	idxB, idxC := -1, -1
	for i, n := range order {
		if n.StationID == "B" {
			idxB = i
		}
		if n.StationID == "C" {
			idxC = i
		}
	}
	if idxC == -1 || idxB == -1 {
		t.Fatalf("unexpected station ordering, got %+v", order)
	}
	if idxC >= idxB {
		t.Fatalf("expected C to appear before B (C idx %d, B idx %d)", idxC, idxB)
	}
}

// Test offline destination routing: destination with no industries/yards routes to a staging yard.
func TestOfflineDestinationRoutesToStaging(t *testing.T) {
	// Places: A (origin), D (offline target with no industries/yards), Y (staging yard)
	pA := &models.Place{ID: "A", Name: "A"}
	pD := &models.Place{ID: "D", Name: "D", IsOffline: true} // offline: no industries, no yards
	pY := &models.Place{ID: "Y", Name: "Y", Yards: []*models.Yard{{ID: "Y1", Name: "Yard1"}}}

	// Train A -> Y
	trains := []*models.Train{{ID: "t1", Stops: []string{"A", "Y"}}}

	car := &models.Car{ID: "car1", CurrentLocationID: "A", CargoID: "c1"}
	cargo := &models.Cargo{ID: "c1", SourceID: "A", DestinationID: "D"}

	ta := NewTrainAssigner(&models.Layout{ID: "L"}, trains, []*models.Place{pA, pD, pY}, []*models.Car{car}, []*models.Cargo{cargo}, false, false)
	route, err := ta.routeForCar(car, cargo.SourceID, cargo.DestinationID)
	if err != nil {
		t.Fatalf("expected route to staging yard, got error: %v", err)
	}
	// Last stop should be Y
	if len(route) == 0 {
		t.Fatalf("expected non-empty route")
	}
	last := route[len(route)-1]
	if last != "Y" {
		t.Fatalf("expected route to end at staging yard Y, got %v", route)
	}
}
