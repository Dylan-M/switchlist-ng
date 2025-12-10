package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

func TestTrainCanAcceptCarAndCalculateTrainLength(t *testing.T) {
	cars := []*models.Car{
		{ID: "C1", Length: 50},
		{ID: "C2", Length: 60},
		{ID: "C3", Length: 200},
	}

	train := &models.Train{ID: "T1", CarIDs: []string{"C1"}, MaxLength: 200}

	ta := NewTrainAssigner(&models.Layout{ID: "L1"}, []*models.Train{train}, []*models.Place{{ID: "S1"}}, cars, []*models.Cargo{}, false, true)

	if !ta.trainCanAcceptCar(train, cars[1]) {
		t.Fatalf("expected train to accept car2")
	}

	if ta.trainCanAcceptCar(train, cars[2]) {
		t.Fatalf("expected train to reject car3 due to length")
	}

	if got := ta.calculateTrainLength(train); got != 50 {
		t.Fatalf("expected calculateTrainLength 50 got %d", got)
	}
}

func TestFindTrainForRoute(t *testing.T) {
	trains := []*models.Train{
		{ID: "T1", Stops: []string{"S1", "S2", "S3"}},
		{ID: "T2", Stops: []string{"S3", "S4"}},
	}
	places := []*models.Place{{ID: "S1"}, {ID: "S2"}, {ID: "S3"}, {ID: "S4"}}
	cars := []*models.Car{{ID: "C1"}}

	ta := NewTrainAssigner(&models.Layout{ID: "L1"}, trains, places, cars, []*models.Cargo{}, false, false)

	train := ta.findTrainForRoute(cars[0], "S1", "S2")
	if train == nil || train.ID != "T1" {
		t.Fatalf("expected T1 got %v", train)
	}
}

func TestRouteForCar_AtSourceAndNotAtSource(t *testing.T) {
	trains := []*models.Train{{ID: "T1", Stops: []string{"S1", "S2", "S3"}}}
	places := []*models.Place{{ID: "S1"}, {ID: "S2"}, {ID: "S3"}}
	cars := []*models.Car{{ID: "C1", CurrentLocationID: "S1"}}

	ta := NewTrainAssigner(&models.Layout{ID: "L1"}, trains, places, cars, []*models.Cargo{}, false, false)

	route, err := ta.routeForCar(cars[0], "S1", "S3")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(route) < 2 || route[0] != "S1" || route[len(route)-1] != "S3" {
		t.Fatalf("unexpected route %v", route)
	}
}
