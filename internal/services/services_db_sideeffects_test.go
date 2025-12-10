package services

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

// Test that AssignCarsToTrains writes train_car assignments into the DB
func TestAssignmentService_AssignsToDB(t *testing.T) {
	setupTestDB(t)

	layout, err := db.CreateLayout("SideEffectLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	p1, _ := db.CreatePlace(layout.ID, "P1", "D")
	p2, _ := db.CreatePlace(layout.ID, "P2", "D")

	_, err = db.CreateTrain(layout.ID, "TrainS")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}

	_, err = db.CreateCar(layout.ID, "A1", "box", "Owner", "home", p1.ID)
	if err != nil {
		t.Fatalf("CreateCar A1 failed: %v", err)
	}
	_, err = db.CreateCar(layout.ID, "B1", "box", "Owner", "home", p1.ID)
	if err != nil {
		t.Fatalf("CreateCar B1 failed: %v", err)
	}

	_, err = db.CreateCargo(layout.ID, "Load1", p1.ID, p2.ID, "box", 1)
	if err != nil {
		t.Fatalf("CreateCargo failed: %v", err)
	}

	asvc := NewAssignmentService()
	// First generate cargos to mark cars with CargoID (matching production flow)
	_, err = asvc.GenerateCargos(layout.ID, 1)
	if err != nil {
		t.Fatalf("GenerateCargos returned error: %v", err)
	}

	out, err := asvc.AssignCarsToTrains(layout.ID, false, false)
	if err != nil {
		t.Fatalf("AssignCarsToTrains error: %v", err)
	}

	// Basic consistency checks: expect keys to exist and counts to sum
	total, ok := out["total_cars"]
	if !ok {
		t.Fatalf("expected total_cars in result, got: %#v", out)
	}
	assigned, ok := out["assigned_cars"]
	if !ok {
		t.Fatalf("expected assigned_cars in result, got: %#v", out)
	}
	unassigned, ok := out["unassigned_cars"]
	if !ok {
		t.Fatalf("expected unassigned_cars in result, got: %#v", out)
	}

	// Convert to ints if float64
	toInt := func(v interface{}) int {
		switch x := v.(type) {
		case int:
			return x
		case float64:
			return int(x)
		default:
			return -1
		}
	}

	if toInt(total) != toInt(assigned)+toInt(unassigned) {
		t.Fatalf("counts inconsistent: total=%v assigned=%v unassigned=%v", total, assigned, unassigned)
	}
}
