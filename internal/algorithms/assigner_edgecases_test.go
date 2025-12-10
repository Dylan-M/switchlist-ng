package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

func TestAssignCar_RouteEmptyCar_NoHomeDivision(t *testing.T) {
	car := &models.Car{ID: "c1", ReportingMarks: "C1", CargoID: "", HomeDivision: ""}
	ta := NewTrainAssigner(&models.Layout{ID: "L1"}, []*models.Train{}, []*models.Place{}, []*models.Car{car}, []*models.Cargo{}, false, false)

	status := ta.assignCarToTrain(car)
	if status != CarAssignmentNoMoveNeeded {
		t.Fatalf("expected CarAssignmentNoMoveNeeded for empty car with no home division, got %v", status)
	}
}

func TestAssignCar_RouteEmptyCar_NoHomeYardAddsError(t *testing.T) {
	car := &models.Car{ID: "c2", ReportingMarks: "C2", CargoID: "", HomeDivision: "DIV1"}
	ta := NewTrainAssigner(&models.Layout{ID: "L1"}, []*models.Train{}, []*models.Place{}, []*models.Car{car}, []*models.Cargo{}, false, false)

	status := ta.assignCarToTrain(car)
	if status != CarAssignmentRoutingProblem {
		t.Fatalf("expected CarAssignmentRoutingProblem when no home yard exists, got %v", status)
	}
	if len(ta.errors) == 0 {
		t.Fatalf("expected errors to be recorded when routing empty car without home yard")
	}
}

func TestLeaveBehindOverflowingCars_UnassignsWhenOverLimit(t *testing.T) {
	// Create three cars arriving at same siding that exceed maxSidingLength
	cars := []*models.Car{
		{ID: "c1", ReportingMarks: "C1", Length: 300, CurrentTrainID: "t1", NextStopID: "S1", CreatedAt: "2025-01-01"},
		{ID: "c2", ReportingMarks: "C2", Length: 300, CurrentTrainID: "t1", NextStopID: "S1", CreatedAt: "2025-02-01"},
		{ID: "c3", ReportingMarks: "C3", Length: 100, CurrentTrainID: "t1", NextStopID: "S1", CreatedAt: "2025-03-01"},
	}
	ta := NewTrainAssigner(&models.Layout{ID: "L1"}, []*models.Train{{ID: "t1"}}, []*models.Place{{ID: "S1"}}, cars, []*models.Cargo{}, false, false)

	ta.leaveBehindOverflowingCars()

	// At least one car should be unassigned due to overflow
	unassigned := 0
	for _, c := range cars {
		if c.CurrentTrainID == "" {
			unassigned++
		}
	}
	if unassigned == 0 {
		t.Fatalf("expected at least one car to be left behind due to siding overflow")
	}
}

func TestAssignCarDoors_NoPanicAndRecorderInitialized(t *testing.T) {
	car := &models.Car{ID: "c1", ReportingMarks: "C1", NextStopID: "S1"}
	ta := NewTrainAssigner(&models.Layout{ID: "L1"}, []*models.Train{}, []*models.Place{{ID: "S1"}}, []*models.Car{car}, []*models.Cargo{}, true, false)

	// Should not panic and should initialize recorder
	ta.assignCarDoors([]*models.Car{car})
	if _, ok := ta.doorAssignments[ta.layout.ID]; !ok {
		t.Fatalf("expected doorAssignments recorder to be initialized for layout")
	}
}
