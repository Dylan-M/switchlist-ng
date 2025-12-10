package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

// setupTestDB creates a temporary SQLite DB and applies schema for tests.
func setupTestDB(t *testing.T) {
	t.Helper()
	tmpDir := t.TempDir()
	testDBPath := filepath.Join(tmpDir, "test.db")

	testDB, err := sql.Open("sqlite", testDBPath)
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}

	// Replace package-global DB with test DB
	DB = testDB

	// Load and execute schema (split by semicolon like other tests)
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatalf("failed to determine caller location")
	}
	schemaPath := filepath.Join(filepath.Dir(filename), "schema.sql")
	// If schema not found adjacent to this file, fall back to ../db/schema.sql
	if _, err := os.Stat(schemaPath); os.IsNotExist(err) {
		schemaPath = filepath.Join(filepath.Dir(filename), "..", "db", "schema.sql")
	}
	schemaBytes, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatalf("failed to read schema: %v", err)
	}
	statements := strings.Split(string(schemaBytes), ";")
	for _, stmt := range statements {
		s := strings.TrimSpace(stmt)
		if s == "" {
			continue
		}
		if _, err := testDB.Exec(s); err != nil {
			t.Fatalf("failed to exec schema stmt: %v (stmt: %.80s)", err, s)
		}
	}
	t.Cleanup(func() { testDB.Close(); DB = nil })
}

func TestLayoutTrainCarCRUD(t *testing.T) {
	setupTestDB(t)

	// Layout CRUD
	layout, err := CreateLayout("Test Layout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	if layout.ID == "" {
		t.Fatalf("CreateLayout returned empty ID")
	}

	gotLayout, err := GetLayout(layout.ID)
	if err != nil {
		t.Fatalf("GetLayout failed: %v", err)
	}
	if gotLayout.Name != "Test Layout" {
		t.Fatalf("GetLayout name mismatch: want %q got %q", "Test Layout", gotLayout.Name)
	}

	_, err = UpdateLayout(layout.ID, "New Name")
	if err != nil {
		t.Fatalf("UpdateLayout failed: %v", err)
	}
	gotLayout, err = GetLayout(layout.ID)
	if err != nil {
		t.Fatalf("GetLayout after update failed: %v", err)
	}
	if gotLayout.Name != "New Name" {
		t.Fatalf("UpdateLayout did not change name: want %q got %q", "New Name", gotLayout.Name)
	}

	if err := DeleteLayout(layout.ID); err != nil {
		t.Fatalf("DeleteLayout failed: %v", err)
	}
	if _, err := GetLayout(layout.ID); err == nil {
		t.Fatalf("expected GetLayout to fail after delete, but it succeeded")
	}

	// Train CRUD (needs a fresh layout)
	layout2, err := CreateLayout("Layout 2")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	train, err := CreateTrain(layout2.ID, "Test Train")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}
	if train.ID == "" {
		t.Fatalf("CreateTrain returned empty ID")
	}
	gotTrain, err := GetTrain(train.ID)
	if err != nil {
		t.Fatalf("GetTrain failed: %v", err)
	}
	if gotTrain.Name != "Test Train" {
		t.Fatalf("GetTrain name mismatch: want %q got %q", "Test Train", gotTrain.Name)
	}
	_, err = UpdateTrain(train.ID, "Train 2")
	if err != nil {
		t.Fatalf("UpdateTrain failed: %v", err)
	}
	gotTrain, err = GetTrain(train.ID)
	if err != nil {
		t.Fatalf("GetTrain after update failed: %v", err)
	}
	if gotTrain.Name != "Train 2" {
		t.Fatalf("UpdateTrain did not change name: want %q got %q", "Train 2", gotTrain.Name)
	}
	if err := DeleteTrain(train.ID); err != nil {
		t.Fatalf("DeleteTrain failed: %v", err)
	}
	if _, err := GetTrain(train.ID); err == nil {
		t.Fatalf("expected GetTrain to fail after delete, but it succeeded")
	}

	// Car CRUD (needs a layout)
	layout3, err := CreateLayout("Layout 3")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	car, err := CreateCar(layout3.ID, "1000", "box", "Owner", "west", "loc-1")
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}
	if car.ID == "" {
		t.Fatalf("CreateCar returned empty ID")
	}
	gotCar, err := GetCar(car.ID)
	if err != nil {
		t.Fatalf("GetCar failed: %v", err)
	}
	if gotCar.Number != "1000" || gotCar.Type != "box" {
		t.Fatalf("GetCar returned unexpected values: %#v", gotCar)
	}
	_, err = UpdateCar(car.ID, "2000", "tank", "NewOwner", "east", "loc-2")
	if err != nil {
		t.Fatalf("UpdateCar failed: %v", err)
	}
	gotCar, err = GetCar(car.ID)
	if err != nil {
		t.Fatalf("GetCar after update failed: %v", err)
	}
	if gotCar.Number != "2000" || gotCar.Type != "tank" || gotCar.Owner != "NewOwner" {
		t.Fatalf("UpdateCar did not apply changes: %#v", gotCar)
	}
	if err := DeleteCar(car.ID); err != nil {
		t.Fatalf("DeleteCar failed: %v", err)
	}
	if _, err := GetCar(car.ID); err == nil {
		t.Fatalf("expected GetCar to fail after delete, but it succeeded")
	}
}

func TestIndustryPlaceCargoCRUD(t *testing.T) {
	setupTestDB(t)

	// Create layout
	layout, err := CreateLayout("DB More Layout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	// Industry CRUD
	ind, err := CreateIndustry(layout.ID, "ACME", "ACM")
	if err != nil {
		t.Fatalf("CreateIndustry failed: %v", err)
	}
	if ind.ID == "" {
		t.Fatalf("CreateIndustry returned empty ID")
	}
	gotInd, err := GetIndustry(ind.ID)
	if err != nil {
		t.Fatalf("GetIndustry failed: %v", err)
	}
	if gotInd.Name != "ACME" || gotInd.Abbr != "ACM" {
		t.Fatalf("GetIndustry returned unexpected values: %#v", gotInd)
	}
	inds, err := GetIndustries(layout.ID)
	if err != nil {
		t.Fatalf("GetIndustries failed: %v", err)
	}
	if len(inds) == 0 {
		t.Fatalf("expected at least one industry, got 0")
	}

	// Place CRUD
	place, err := CreatePlace(layout.ID, "Townsville", "west")
	if err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}
	if place.ID == "" {
		t.Fatalf("CreatePlace returned empty ID")
	}
	gotPlace, err := GetPlace(place.ID)
	if err != nil {
		t.Fatalf("GetPlace failed: %v", err)
	}
	if gotPlace.Name != "Townsville" || gotPlace.Division != "west" {
		t.Fatalf("GetPlace returned unexpected values: %#v", gotPlace)
	}
	places, err := GetPlaces(layout.ID)
	if err != nil {
		t.Fatalf("GetPlaces failed: %v", err)
	}
	if len(places) == 0 {
		t.Fatalf("expected at least one place, got 0")
	}
	// Update place
	_, err = UpdatePlace(place.ID, "NewTown", "east")
	if err != nil {
		t.Fatalf("UpdatePlace failed: %v", err)
	}
	gotPlace, err = GetPlace(place.ID)
	if err != nil {
		t.Fatalf("GetPlace after update failed: %v", err)
	}
	if gotPlace.Name != "NewTown" || gotPlace.Division != "east" {
		t.Fatalf("UpdatePlace did not apply: %#v", gotPlace)
	}

	// Cargo CRUD
	cargo, err := CreateCargo(layout.ID, "Coal", place.ID, place.ID, "hopper", 5)
	if err != nil {
		t.Fatalf("CreateCargo failed: %v", err)
	}
	if cargo.ID == "" {
		t.Fatalf("CreateCargo returned empty ID")
	}
	gotCargo, err := GetCargo(cargo.ID)
	if err != nil {
		t.Fatalf("GetCargo failed: %v", err)
	}
	if gotCargo.Name != "Coal" || gotCargo.CarTypeRequired != "hopper" {
		t.Fatalf("GetCargo returned unexpected values: %#v", gotCargo)
	}
	cargos, err := GetCargos(layout.ID)
	if err != nil {
		t.Fatalf("GetCargos failed: %v", err)
	}
	if len(cargos) == 0 {
		t.Fatalf("expected at least one cargo, got 0")
	}
	// Update cargo
	_, err = UpdateCargo(cargo.ID, "Grain", cargo.SourceID, cargo.DestinationID, "box", 10)
	if err != nil {
		t.Fatalf("UpdateCargo failed: %v", err)
	}
	gotCargo, err = GetCargo(cargo.ID)
	if err != nil {
		t.Fatalf("GetCargo after update failed: %v", err)
	}
	if gotCargo.Name != "Grain" || gotCargo.CarTypeRequired != "box" || gotCargo.CarsPerMonth != 10 {
		t.Fatalf("UpdateCargo did not apply: %#v", gotCargo)
	}
}
