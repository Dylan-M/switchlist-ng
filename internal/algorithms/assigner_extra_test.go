package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

func TestRouteForCar_AssignCarToTrainAndLengthChecks(t *testing.T) {
	layout := &models.Layout{ID: "L1"}

	train := &models.Train{ID: "T1", Stops: []string{"A", "B", "C"}, MaxLength: 100}
	trains := []*models.Train{train}

	places := []*models.Place{{ID: "A"}, {ID: "B"}, {ID: "C"}}

	car := &models.Car{ID: "car1", ReportingMarks: "R1", CurrentLocationID: "A", Length: 10}
	cars := []*models.Car{car}
	cargos := []*models.Cargo{}

	ta := NewTrainAssigner(layout, trains, places, cars, cargos, false, false)

	// routeForCar when car is at source should produce direct path
	route, err := ta.routeForCar(car, "A", "C")
	if err != nil {
		t.Fatalf("unexpected error from routeForCar: %v", err)
	}
	if len(route) != 3 || route[0] != "A" || route[2] != "C" {
		t.Fatalf("unexpected route: %#v", route)
	}

	// assignCarToTrainForRoute should find the train and assign car
	car2 := &models.Car{ID: "car2", ReportingMarks: "R2", Length: 10}
	status := ta.assignCarToTrainForRoute(car2, []string{"A", "B", "C"})
	if status != CarAssignmentSuccess {
		t.Fatalf("expected assign success, got %v", status)
	}
	if car2.CurrentTrainID == "" {
		t.Fatalf("expected car to be assigned to a train")
	}

	// Test trainCanAcceptCar when siding lengths are respected
	// Build assigner with respectSidingLengths enabled and a train near capacity
	carOnTrain := &models.Car{ID: "on1", Length: 60}
	trains[0].CarIDs = []string{"on1"}
	ta2 := NewTrainAssigner(layout, trains, places, []*models.Car{carOnTrain}, cargos, false, true)
	// This new car would exceed MaxLength (60 + 50 > 100)
	testCar := &models.Car{ID: "cX", Length: 50}
	if ta2.trainCanAcceptCar(trains[0], testCar) {
		t.Fatalf("expected train to reject car due to length limit")
	}

	// Test leaveBehindOverflowingCars: create many cars with same NextStopID and large length
	longCars := []*models.Car{
		{ID: "l1", CurrentTrainID: "T1", NextStopID: "B", Length: 300, CreatedAt: "1"},
		{ID: "l2", CurrentTrainID: "T1", NextStopID: "B", Length: 300, CreatedAt: "2"},
	}
	ta3 := NewTrainAssigner(layout, trains, places, longCars, cargos, false, true)
	ta3.leaveBehindOverflowingCars()
	// At least one car should have been unassigned due to overflow
	unassigned := 0
	for _, c := range longCars {
		if c.CurrentTrainID == "" {
			unassigned++
		}
	}
	if unassigned == 0 {
		t.Fatalf("expected at least one car to be left behind due to overflow")
	}
}
