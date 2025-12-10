package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

// TestLayoutGraphBasic tests basic graph construction
func TestLayoutGraphBasic(t *testing.T) {
	// Create three stations: A, B, C
	stationA := &models.Place{ID: "A", Name: "Station A"}
	stationB := &models.Place{ID: "B", Name: "Station B"}
	stationC := &models.Place{ID: "C", Name: "Station C"}

	// Create a train: A -> B -> C
	train := &models.Train{
		ID:    "train1",
		Name:  "Main Train",
		Stops: []string{"A", "B", "C"},
	}

	graph := NewLayoutGraph([]*models.Train{train}, []*models.Place{stationA, stationB, stationC})

	// Test edges exist
	if !graph.EdgeExists("A", "B") {
		t.Error("Expected edge from A to B")
	}
	if !graph.EdgeExists("B", "C") {
		t.Error("Expected edge from B to C")
	}
	if !graph.EdgeExists("B", "A") {
		t.Error("Expected reverse edge from B to A (bidirectional)")
	}

	// Test non-existent edges
	if graph.EdgeExists("A", "C") {
		t.Error("Should not have direct edge from A to C (not adjacent)")
	}
}

// TestLayoutGraphFindPath tests pathfinding algorithm
func TestLayoutGraphFindPath(t *testing.T) {
	stationA := &models.Place{ID: "A", Name: "Station A"}
	stationB := &models.Place{ID: "B", Name: "Station B"}
	stationC := &models.Place{ID: "C", Name: "Station C"}

	train := &models.Train{
		ID:    "train1",
		Stops: []string{"A", "B", "C"},
	}

	graph := NewLayoutGraph([]*models.Train{train}, []*models.Place{stationA, stationB, stationC})

	// Test path A to C
	path, err := graph.FindPath("A", "C")
	if err != nil {
		t.Fatalf("Expected path from A to C, got error: %v", err)
	}
	if len(path) != 3 || path[0] != "A" || path[2] != "C" {
		t.Errorf("Expected path [A, B, C], got %v", path)
	}

	// Test path C to A (reverse)
	path, err = graph.FindPath("C", "A")
	if err != nil {
		t.Fatalf("Expected reverse path from C to A, got error: %v", err)
	}
	if len(path) != 3 || path[0] != "C" || path[2] != "A" {
		t.Errorf("Expected reverse path [C, B, A], got %v", path)
	}

	// Test same station
	path, err = graph.FindPath("B", "B")
	if err != nil {
		t.Fatalf("Expected path from B to B, got error: %v", err)
	}
	if len(path) != 1 || path[0] != "B" {
		t.Errorf("Expected single station path [B], got %v", path)
	}

	// Test impossible path (no graph to station D)
	_, err = graph.FindPath("A", "D")
	if err == nil {
		t.Error("Expected error for unreachable station D")
	}
}

// TestLayoutGraphBranch tests branch topology
func TestLayoutGraphBranch(t *testing.T) {
	stationA := &models.Place{ID: "A", Name: "Station A"}
	stationB := &models.Place{ID: "B", Name: "Station B"}
	stationC := &models.Place{ID: "C", Name: "Station C"}
	stationD := &models.Place{ID: "D", Name: "Station D"}

	// Main line: A -> B -> C
	train1 := &models.Train{ID: "train1", Stops: []string{"A", "B", "C"}}
	// Branch: B -> D
	train2 := &models.Train{ID: "train2", Stops: []string{"B", "D"}}

	graph := NewLayoutGraph(
		[]*models.Train{train1, train2},
		[]*models.Place{stationA, stationB, stationC, stationD},
	)

	// Test main line exists
	if !graph.EdgeExists("A", "B") {
		t.Error("Expected edge A to B")
	}
	if !graph.EdgeExists("B", "C") {
		t.Error("Expected edge B to C")
	}

	// Test branch exists
	if !graph.EdgeExists("B", "D") {
		t.Error("Expected edge B to D (branch)")
	}

	// Test no direct edge between branch and main
	if graph.EdgeExists("C", "D") {
		t.Error("Should not have direct edge from C to D")
	}

	// Test path with branch
	path, err := graph.FindPath("A", "D")
	if err != nil {
		t.Fatalf("Expected path from A to D, got error: %v", err)
	}
	if len(path) != 3 || path[0] != "A" || path[len(path)-1] != "D" {
		t.Errorf("Expected path to go A->...->D, got %v", path)
	}
}

// TestCarAssignerBasic tests basic car assignment
func TestCarAssignerBasic(t *testing.T) {
	car1 := &models.Car{ID: "car1", ReportingMarks: "SP 100", Type: "BoxCar"}
	car2 := &models.Car{ID: "car2", ReportingMarks: "UP 200", Type: "BoxCar"}

	assigner := NewCarAssigner([]*models.Car{car1, car2})

	cargo := &models.Cargo{
		ID:              "cargo1",
		Name:            "Grain",
		CarTypeRequired: "BoxCar",
		SourceID:        "A",
		DestinationID:   "C",
	}

	// First assignment should pick one car
	assigned := assigner.AssignedCarForCargo(cargo)
	if assigned == nil {
		t.Error("Expected car assignment, got nil")
	}
	if assigned.ID != "car1" && assigned.ID != "car2" {
		t.Errorf("Expected car1 or car2, got %s", assigned.ID)
	}

	// Second assignment should pick the other car
	assigned2 := assigner.AssignedCarForCargo(cargo)
	if assigned2 == nil {
		t.Error("Expected second car assignment, got nil")
	}
	if assigned2.ID == assigned.ID {
		t.Error("Expected different car on second assignment")
	}

	// Third assignment should fail (no more cars)
	assigned3 := assigner.AssignedCarForCargo(cargo)
	if assigned3 != nil {
		t.Error("Expected no car available, got assignment")
	}
}

// TestCarAssignerTypeMatching tests car type requirements
func TestCarAssignerTypeMatching(t *testing.T) {
	boxcar := &models.Car{ID: "box1", ReportingMarks: "SP 100", Type: "BoxCar"}
	tankcar := &models.Car{ID: "tank1", ReportingMarks: "GATX 200", Type: "TankCar"}

	assigner := NewCarAssigner([]*models.Car{boxcar, tankcar})

	// Cargo requires BoxCar
	cargoBox := &models.Cargo{
		ID:              "cargo1",
		Name:            "Grain",
		CarTypeRequired: "BoxCar",
		SourceID:        "A",
		DestinationID:   "C",
	}

	assigned := assigner.AssignedCarForCargo(cargoBox)
	if assigned == nil || assigned.ID != "box1" {
		t.Errorf("Expected BoxCar assignment, got %v", assigned)
	}

	// Cargo requires TankCar
	cargoTank := &models.Cargo{
		ID:              "cargo2",
		Name:            "Oil",
		CarTypeRequired: "TankCar",
		SourceID:        "A",
		DestinationID:   "C",
	}

	assigned2 := assigner.AssignedCarForCargo(cargoTank)
	if assigned2 == nil || assigned2.ID != "tank1" {
		t.Errorf("Expected TankCar assignment, got %v", assigned2)
	}
}

// TestValidateCargo tests cargo validation
func TestValidateCargo(t *testing.T) {
	// Valid cargo
	validCargo := &models.Cargo{
		ID:            "cargo1",
		Name:          "Grain",
		SourceID:      "A",
		DestinationID: "C",
	}
	if err := ValidateCargo(validCargo); err != nil {
		t.Errorf("Valid cargo should not have error: %v", err)
	}

	// Missing name
	noName := &models.Cargo{ID: "cargo2", SourceID: "A", DestinationID: "C"}
	if err := ValidateCargo(noName); err == nil {
		t.Error("Expected error for missing cargo name")
	}

	// Missing source
	noSource := &models.Cargo{ID: "cargo3", Name: "Grain", DestinationID: "C"}
	if err := ValidateCargo(noSource); err == nil {
		t.Error("Expected error for missing source")
	}

	// Missing destination
	noDest := &models.Cargo{ID: "cargo4", Name: "Grain", SourceID: "A"}
	if err := ValidateCargo(noDest); err == nil {
		t.Error("Expected error for missing destination")
	}
}

// TestValidateCar tests car validation
func TestValidateCar(t *testing.T) {
	// Valid car
	validCar := &models.Car{
		ID:             "car1",
		ReportingMarks: "SP 100",
		Type:           "BoxCar",
	}
	if err := ValidateCar(validCar); err != nil {
		t.Errorf("Valid car should not have error: %v", err)
	}

	// Missing reporting marks
	noMarks := &models.Car{ID: "car2", Type: "BoxCar"}
	if err := ValidateCar(noMarks); err == nil {
		t.Error("Expected error for missing reporting marks")
	}

	// Missing type
	noType := &models.Car{ID: "car3", ReportingMarks: "SP 100"}
	if err := ValidateCar(noType); err == nil {
		t.Error("Expected error for missing car type")
	}
}

// TestCalculateLoadsPerDay tests load calculation
func TestCalculateLoadsPerDay(t *testing.T) {
	cargos := []*models.Cargo{
		{ID: "c1", CarsPerMonth: 30}, // 1 car/day
		{ID: "c2", CarsPerMonth: 60}, // 2 cars/day
	}

	loadsPerDay := CalculateLoadsPerDay(cargos, 30)
	expected := 3 // 90 cargos / 30 days = 3 per day
	if loadsPerDay != expected {
		t.Errorf("Expected %d loads per day, got %d", expected, loadsPerDay)
	}
}
