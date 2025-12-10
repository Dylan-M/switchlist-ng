package services

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

// Test AssignCarsToTrains with multiple trains/cars/cargos to exercise success path
func TestAssignmentServiceAssignCarsToTrains_MultipleEntities(t *testing.T) {
	setupTestDB(t)

	layout, err := db.CreateLayout("AssignManyLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	// create places
	p1, _ := db.CreatePlace(layout.ID, "P1", "D")
	p2, _ := db.CreatePlace(layout.ID, "P2", "D")

	// create two trains
	_, err = db.CreateTrain(layout.ID, "T1")
	if err != nil {
		t.Fatalf("CreateTrain T1 failed: %v", err)
	}
	_, err = db.CreateTrain(layout.ID, "T2")
	if err != nil {
		t.Fatalf("CreateTrain T2 failed: %v", err)
	}

	// create three cars
	_, err = db.CreateCar(layout.ID, "CAR1", "box", "Owner", "home", p1.ID)
	if err != nil {
		t.Fatalf("CreateCar CAR1 failed: %v", err)
	}
	_, err = db.CreateCar(layout.ID, "CAR2", "box", "Owner", "home", p1.ID)
	if err != nil {
		t.Fatalf("CreateCar CAR2 failed: %v", err)
	}
	_, err = db.CreateCar(layout.ID, "CAR3", "tank", "Owner", "home", p2.ID)
	if err != nil {
		t.Fatalf("CreateCar CAR3 failed: %v", err)
	}

	// create cargos: two box cargos and one tank
	_, err = db.CreateCargo(layout.ID, "LoadBoxA", p1.ID, p2.ID, "box", 1)
	if err != nil {
		t.Fatalf("CreateCargo LoadBoxA failed: %v", err)
	}
	_, err = db.CreateCargo(layout.ID, "LoadBoxB", p1.ID, p2.ID, "box", 1)
	if err != nil {
		t.Fatalf("CreateCargo LoadBoxB failed: %v", err)
	}
	_, err = db.CreateCargo(layout.ID, "LoadTank", p2.ID, p1.ID, "tank", 1)
	if err != nil {
		t.Fatalf("CreateCargo LoadTank failed: %v", err)
	}

	asvc := NewAssignmentService()
	out, err := asvc.AssignCarsToTrains(layout.ID, false, false)
	if err != nil {
		t.Fatalf("AssignCarsToTrains returned error: %v", err)
	}

	if _, ok := out["total_cars"]; !ok {
		t.Fatalf("expected total_cars in result, got: %#v", out)
	}
	if _, ok := out["assigned_cars"]; !ok {
		t.Fatalf("expected assigned_cars in result, got: %#v", out)
	}
}

// Test importer ImportLayout with skip/replace conflict modes using same IDs
func TestImporter_ImportLayout_ConflictModes(t *testing.T) {
	setupTestDB(t)

	// Create a base layout with a train and car
	base, err := db.CreateLayout("ImportConflictBase")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	tr, err := db.CreateTrain(base.ID, "BaseTrain")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}
	_, err = db.CreateCar(base.ID, "BaseCar", "box", "Owner", "home", "")
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}

	// Export base layout
	exp := NewExporter()
	data, err := exp.ExportLayout(ExportOptions{LayoutID: base.ID, IncludeTrains: true, IncludeCars: true, IncludePlaces: false, IncludeCargos: false, Compress: false})
	if err != nil {
		t.Fatalf("ExportLayout failed: %v", err)
	}

	// Create target layout
	tgt, err := db.CreateLayout("ImportConflictTarget")
	if err != nil {
		t.Fatalf("CreateLayout target failed: %v", err)
	}

	importer := NewImporter()
	parsed, err := importer.ParseExportData(data)
	if err != nil {
		t.Fatalf("ParseExportData failed: %v", err)
	}

	// Import with skip - should record conflicts and errors
	resSkip := importer.ImportLayout(parsed, ImportOptions{TargetLayoutID: tgt.ID, ConflictResolution: ConflictSkip, ValidateIntegrity: false})
	if resSkip.ConflictsFound == 0 {
		t.Fatalf("expected conflicts found in skip mode, got: %#v", resSkip)
	}

	// Import with merge - should resolve/replace
	resMerge := importer.ImportLayout(parsed, ImportOptions{TargetLayoutID: tgt.ID, ConflictResolution: ConflictMerge, ValidateIntegrity: false})
	if !resMerge.Success {
		t.Fatalf("expected merge import to succeed, got: %#v", resMerge)
	}

	// Ensure trains were created or updated
	if tr2, _ := db.GetTrain(tr.ID); tr2 == nil {
		t.Fatalf("expected train to exist after merge import")
	}
}
