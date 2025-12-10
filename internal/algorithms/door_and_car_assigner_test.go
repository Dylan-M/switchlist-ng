package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

func TestDoorAssignmentRecorder_SetGet(t *testing.T) {
	dar := NewDoorAssignmentRecorder()

	car := &models.Car{ID: "car1", ReportingMarks: "TT 1"}
	industry := &models.Industry{ID: "ind1", Name: "Acme"}

	// Initially no door assigned
	if got := dar.GetDoor(car); got != nil {
		t.Fatalf("expected nil door before assignment, got %v", *got)
	}

	// Assign door and verify retrieval
	dar.SetCarDoor(car, industry, 5)
	got := dar.GetDoor(car)
	if got == nil {
		t.Fatalf("expected door pointer after assignment, got nil")
	}
	if *got != 5 {
		t.Fatalf("expected door 5, got %d", *got)
	}
}

func TestCarAssigner_AssignmentSummary(t *testing.T) {
	cars := []*models.Car{
		{ID: "c1"},
		{ID: "c2"},
		{ID: "c3"},
	}

	ca := NewCarAssigner(cars)

	// Simulate one assigned car
	ca.usedCars["c1"] = true

	summary := ca.AssignmentSummary()

	total, ok := summary["total_cars"].(int)
	if !ok || total != 3 {
		t.Fatalf("expected total_cars 3, got %v (ok=%v)", summary["total_cars"], ok)
	}

	assigned, ok := summary["assigned_cars"].(int)
	if !ok || assigned != 1 {
		t.Fatalf("expected assigned_cars 1, got %v (ok=%v)", summary["assigned_cars"], ok)
	}

	remaining, ok := summary["remaining_cars"].(int)
	if !ok || remaining != 2 {
		t.Fatalf("expected remaining_cars 2, got %v (ok=%v)", summary["remaining_cars"], ok)
	}
}
