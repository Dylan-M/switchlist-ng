package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

func TestAssignCarToTrainForRoute_MultiLeg(t *testing.T) {
	// Setup trains that service A->B and B->C
	trains := []*models.Train{
		{ID: "t1", Stops: []string{"A", "B"}},
		{ID: "t2", Stops: []string{"B", "C"}},
	}
	places := []*models.Place{{ID: "A"}, {ID: "B"}, {ID: "C"}}

	car := &models.Car{ID: "car1", ReportingMarks: "RM1", CurrentLocationID: "A"}
	ta := NewTrainAssigner(&models.Layout{ID: "L"}, trains, places, []*models.Car{car}, []*models.Cargo{}, false, false)

	// route A->B->C
	route := []string{"A", "B", "C"}
	status := ta.assignCarToTrainForRoute(car, route)
	if status != CarAssignmentSuccess {
		t.Fatalf("expected CarAssignmentSuccess, got %v", status)
	}
	if car.CurrentTrainID == "" {
		t.Fatalf("expected car to be assigned to a train")
	}
	if car.IntermediateDestID == "" {
		t.Fatalf("expected intermediate destination to be set for multi-leg route")
	}
}

func TestAssignCarToTrainForRoute_NoTrain(t *testing.T) {
	// Train that doesn't service A->B
	trains := []*models.Train{{ID: "t1", Stops: []string{"X", "Y"}}}
	places := []*models.Place{{ID: "A"}, {ID: "B"}}

	car := &models.Car{ID: "car2", ReportingMarks: "RM2", CurrentLocationID: "A"}
	ta := NewTrainAssigner(&models.Layout{ID: "L2"}, trains, places, []*models.Car{car}, []*models.Cargo{}, false, false)

	route := []string{"A", "B"}
	status := ta.assignCarToTrainForRoute(car, route)
	if status != CarAssignmentNoTrainsWithSpace {
		t.Fatalf("expected CarAssignmentNoTrainsWithSpace, got %v", status)
	}
}
