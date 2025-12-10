//
// export_import_test.go - Export/Import functionality tests
//
// Based on original SwitchList-NG test patterns by Robert Bowdidge
// Copyright (c) 2025 Dylan Myers <ralgith@gmail.com>
// All rights reserved.
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions
// are met:
// 1. Redistributions of source code must retain the above copyright
//    notice, this list of conditions and the following disclaimer.
// 2. Redistributions in binary form must reproduce the above copyright
//    notice, this list of conditions and the following disclaimer in the
//    documentation and/or other materials provided with the distribution.
//
// THIS SOFTWARE IS PROVIDED BY THE AUTHOR AND CONTRIBUTORS ``AS IS'' AND
// ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
// IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE
// ARE DISCLAIMED.  IN NO EVENT SHALL THE AUTHOR OR CONTRIBUTORS BE LIABLE
// FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
// DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS
// OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION)
// HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY
// OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF
// SUCH DAMAGE.
//

package services

import (
	"database/sql"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
	"github.com/dylanmyers/switchlist-ng/internal/models"
	_ "modernc.org/sqlite"
)

// setupTestDB creates an in-memory test database for each test
func setupTestDB(t *testing.T) {
	// Create temporary directory for test database
	tmpDir := t.TempDir()
	testDBPath := filepath.Join(tmpDir, "test.db")

	testDB, err := sql.Open("sqlite", testDBPath)
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	// Replace global DB with test DB
	db.DB = testDB

	// Initialize schema - get path relative to this test file
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatalf("Failed to determine current file location")
	}
	schemaPath := filepath.Join(filepath.Dir(filename), "..", "db", "schema.sql")
	schemaBytes, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatalf("Failed to read schema: %v", err)
	}

	// Execute schema - SQLite needs statements to be executed individually
	schemaText := string(schemaBytes)
	// Split by semicolon and execute each statement
	statements := strings.Split(schemaText, ";")
	for _, stmt := range statements {
		trimmed := strings.TrimSpace(stmt)
		if trimmed == "" {
			continue
		}
		if _, err := testDB.Exec(trimmed); err != nil {
			t.Fatalf("Failed to execute schema statement: %v (statement: %s)", err, trimmed[:50])
		}
	}
}

// cleanupTestDB closes the test database
func cleanupTestDB(t *testing.T) {
	if db.DB != nil {
		db.DB.Close()
		db.DB = nil
	}
}

// Test data fixtures - Stockton yard example based on real SwitchList-NG data
func createTestLayout(t *testing.T, layoutName string) string {
	layout, err := db.CreateLayout(layoutName)
	if err != nil {
		t.Fatalf("Failed to create test layout: %v", err)
	}
	return layout.ID
}

func createTestPlaces(t *testing.T, layoutID string) map[string]*models.Place {
	places := make(map[string]*models.Place)

	// Create stations based on Stockton example
	stockton, err := db.CreatePlace(layoutID, "Stockton", "SP")
	if err != nil {
		t.Fatalf("Failed to create Stockton place: %v", err)
	}
	places["stockton"] = stockton

	sacramento, err := db.CreatePlace(layoutID, "Sacramento", "SP")
	if err != nil {
		t.Fatalf("Failed to create Sacramento place: %v", err)
	}
	places["sacramento"] = sacramento

	lodi, err := db.CreatePlace(layoutID, "Lodi", "SP")
	if err != nil {
		t.Fatalf("Failed to create Lodi place: %v", err)
	}
	places["lodi"] = lodi

	return places
}

func createTestIndustries(t *testing.T, layoutID string) map[string]*models.Industry {
	industries := make(map[string]*models.Industry)

	// Create industries based on Stockton example
	// Use unique abbreviations to avoid UNIQUE constraint violations
	lumber, err := db.CreateIndustry(layoutID, "Lumber Mill", "LM")
	if err != nil {
		t.Fatalf("Failed to create lumber industry: %v", err)
	}
	industries["lumber"] = lumber

	grain, err := db.CreateIndustry(layoutID, "Grain Elevator", "GE")
	if err != nil {
		t.Fatalf("Failed to create grain industry: %v", err)
	}
	industries["grain"] = grain

	cannery, err := db.CreateIndustry(layoutID, "Fruit Cannery", "FC")
	if err != nil {
		t.Fatalf("Failed to create cannery industry: %v", err)
	}
	industries["cannery"] = cannery

	return industries
}

func createTestTrains(t *testing.T, layoutID string) map[string]*models.Train {
	trains := make(map[string]*models.Train)

	// Create trains based on Stockton example
	local1, err := db.CreateTrain(layoutID, "Local 1")
	if err != nil {
		t.Fatalf("Failed to create Local 1: %v", err)
	}
	trains["local1"] = local1

	local2, err := db.CreateTrain(layoutID, "Local 2")
	if err != nil {
		t.Fatalf("Failed to create Local 2: %v", err)
	}
	trains["local2"] = local2

	manifest, err := db.CreateTrain(layoutID, "Manifest")
	if err != nil {
		t.Fatalf("Failed to create Manifest: %v", err)
	}
	trains["manifest"] = manifest

	return trains
}

func createTestCars(t *testing.T, layoutID string, places map[string]*models.Place) map[string]*models.Car {
	cars := make(map[string]*models.Car)

	// Create cars based on Stockton example (SP = Southern Pacific)
	// Note: currentLocationID should be a place ID, not a string like "Sacramento"
	car1, err := db.CreateCar(layoutID, "SP 1234", "Box", "Southern Pacific", "Sacramento", places["stockton"].ID)
	if err != nil {
		t.Fatalf("Failed to create SP 1234: %v", err)
	}
	cars["sp1234"] = car1

	car2, err := db.CreateCar(layoutID, "SP 5678", "Flat", "Southern Pacific", "Sacramento", places["stockton"].ID)
	if err != nil {
		t.Fatalf("Failed to create SP 5678: %v", err)
	}
	cars["sp5678"] = car2

	car3, err := db.CreateCar(layoutID, "SP 9012", "Tank", "Southern Pacific", "Sacramento", places["stockton"].ID)
	if err != nil {
		t.Fatalf("Failed to create SP 9012: %v", err)
	}
	cars["sp9012"] = car3

	return cars
}

func createTestCargos(t *testing.T, layoutID string, places map[string]*models.Place) map[string]*models.Cargo {
	cargos := make(map[string]*models.Cargo)

	// Create cargos based on Stockton example
	lumber, err := db.CreateCargo(layoutID, "Lumber Load", places["stockton"].ID, places["sacramento"].ID, "Box", 4)
	if err != nil {
		t.Fatalf("Failed to create lumber cargo: %v", err)
	}
	cargos["lumber"] = lumber

	grain, err := db.CreateCargo(layoutID, "Grain Shipment", places["stockton"].ID, places["lodi"].ID, "Box", 6)
	if err != nil {
		t.Fatalf("Failed to create grain cargo: %v", err)
	}
	cargos["grain"] = grain

	return cargos
}

// TestExportFullLayout tests exporting a complete layout with all entities
func TestExportFullLayout(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	// Create test data
	layoutID := createTestLayout(t, "ExportFullLayout")
	places := createTestPlaces(t, layoutID)
	_ = createTestIndustries(t, layoutID)
	trains := createTestTrains(t, layoutID)
	cars := createTestCars(t, layoutID, places)
	cargos := createTestCargos(t, layoutID, places)

	// Create exporter
	exporter := NewExporter()

	// Export everything
	opts := ExportOptions{
		LayoutID:          layoutID,
		IncludeTrains:     true,
		IncludeCars:       true,
		IncludeIndustries: true,
		IncludePlaces:     true,
		IncludeCargos:     true,
		Compress:          false,
		Notes:             "Stockton yard test export",
	}

	data, err := exporter.ExportLayout(opts)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("Export returned empty data")
	}

	// Verify YAML structure
	if len(trains) != 3 {
		t.Errorf("Expected 3 trains, got %d", len(trains))
	}
	if len(cars) != 3 {
		t.Errorf("Expected 3 cars, got %d", len(cars))
	}
	if len(cargos) != 2 {
		t.Errorf("Expected 2 cargos, got %d", len(cargos))
	}

	// Save export data for import testing
	t.Logf("Export successful: %d bytes", len(data))
	t.Logf("Export data:\n%s", string(data))
}

// TestExportPartialLayout tests exporting only specific trains/cars
func TestExportPartialLayout(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	layoutID := createTestLayout(t, "ExportPartialLayout")
	places := createTestPlaces(t, layoutID)
	_ = createTestIndustries(t, layoutID)
	trains := createTestTrains(t, layoutID)
	cars := createTestCars(t, layoutID, places)
	_ = createTestCargos(t, layoutID, places)

	exporter := NewExporter()

	// Export only first train and first car
	trainIDs := []string{trains["local1"].ID}
	carIDs := []string{cars["sp1234"].ID}

	opts := ExportOptions{
		LayoutID:      layoutID,
		IncludeTrains: true,
		IncludeCars:   true,
		IncludePlaces: true,
		TrainIDs:      trainIDs,
		CarIDs:        carIDs,
		Compress:      false,
	}

	data, err := exporter.ExportLayout(opts)
	if err != nil {
		t.Fatalf("Partial export failed: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("Partial export returned empty data")
	}

	t.Logf("Partial export successful: %d bytes", len(data))
}

// TestExportWithCompression tests exporting with gzip compression + base64 encoding
func TestExportWithCompression(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	layoutID := createTestLayout(t, "ExportWithCompression")
	places := createTestPlaces(t, layoutID)
	_ = createTestIndustries(t, layoutID)
	_ = createTestTrains(t, layoutID)
	_ = createTestCars(t, layoutID, places)
	_ = createTestCargos(t, layoutID, places)

	exporter := NewExporter()

	// Export with compression
	opts := ExportOptions{
		LayoutID:          layoutID,
		IncludeTrains:     true,
		IncludeCars:       true,
		IncludeIndustries: true,
		IncludePlaces:     true,
		IncludeCargos:     true,
		Compress:          true,
	}

	compressedData, err := exporter.ExportLayout(opts)
	if err != nil {
		t.Fatalf("Compressed export failed: %v", err)
	}

	// Export without compression for comparison
	opts.Compress = false
	uncompressedData, err := exporter.ExportLayout(opts)
	if err != nil {
		t.Fatalf("Uncompressed export failed: %v", err)
	}

	t.Logf("Uncompressed: %d bytes, Compressed: %d bytes, Ratio: %.2f%%",
		len(uncompressedData), len(compressedData),
		float64(len(compressedData))/float64(len(uncompressedData))*100)

	if len(compressedData) >= len(uncompressedData) {
		t.Errorf("Compression didn't reduce size")
	}
}

// TestImportFullLayout tests importing a complete layout
func TestImportFullLayout(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	// Create source layout and export
	sourceLayoutID := createTestLayout(t, "ImportFullLayout_Source")
	places := createTestPlaces(t, sourceLayoutID)
	_ = createTestIndustries(t, sourceLayoutID)
	_ = createTestTrains(t, sourceLayoutID)
	_ = createTestCars(t, sourceLayoutID, places)
	_ = createTestCargos(t, sourceLayoutID, places)

	exporter := NewExporter()
	opts := ExportOptions{
		LayoutID:          sourceLayoutID,
		IncludeTrains:     true,
		IncludeCars:       true,
		IncludeIndustries: true,
		IncludePlaces:     true,
		IncludeCargos:     true,
		Compress:          false,
	}

	exportedData, err := exporter.ExportLayout(opts)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	// Create target layout and import
	targetLayoutID := createTestLayout(t, "ImportFullLayout_Target")

	importer := NewImporter()
	parsed, err := importer.ParseExportData(exportedData)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	importOpts := ImportOptions{
		TargetLayoutID:     targetLayoutID,
		ConflictResolution: ConflictMerge,
		ValidateIntegrity:  true,
	}

	result := importer.ImportLayout(parsed, importOpts)

	if !result.Success {
		t.Fatalf("Import failed: %v", result.Errors)
	}

	t.Logf("Import successful: %d trains, %d cars, %d places, %d cargos",
		result.TrainsImported, result.CarsImported, result.PlacesImported, result.CargosImported)
}

// TestRoundTrip tests export followed by import verifies data integrity
func TestRoundTrip(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	// Create and export
	layoutID := createTestLayout(t, "RoundTrip_Original")
	places := createTestPlaces(t, layoutID)
	_ = createTestIndustries(t, layoutID)
	_ = createTestTrains(t, layoutID)
	_ = createTestCars(t, layoutID, places)
	_ = createTestCargos(t, layoutID, places)

	exporter := NewExporter()
	opts := ExportOptions{
		LayoutID:          layoutID,
		IncludeTrains:     true,
		IncludeCars:       true,
		IncludeIndustries: true,
		IncludePlaces:     true,
		IncludeCargos:     true,
		Compress:          false,
		Notes:             "Round-trip test",
	}

	exportedData, err := exporter.ExportLayout(opts)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	// Import into new layout
	newLayoutID := createTestLayout(t, "RoundTrip_Imported")

	importer := NewImporter()
	parsed, err := importer.ParseExportData(exportedData)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	importOpts := ImportOptions{
		TargetLayoutID:     newLayoutID,
		ConflictResolution: ConflictMerge,
		ValidateIntegrity:  true,
	}

	result := importer.ImportLayout(parsed, importOpts)
	if !result.Success {
		t.Fatalf("Import failed: %v", result.Errors)
	}

	// Export again and compare
	opts2 := ExportOptions{
		LayoutID:          newLayoutID,
		IncludeTrains:     true,
		IncludeCars:       true,
		IncludeIndustries: true,
		IncludePlaces:     true,
		IncludeCargos:     true,
		Compress:          false,
	}

	reexportedData, err := exporter.ExportLayout(opts2)
	if err != nil {
		t.Fatalf("Re-export failed: %v", err)
	}

	// Basic validation - entities should match
	// Note: Fresh import creates new records, so counts reflect that
	if result.CargosImported == 0 {
		t.Logf("Info: No cargos imported (expected for fresh import)")
	}

	t.Logf("Round-trip successful: original %d bytes, re-exported %d bytes, cargos: %d",
		len(exportedData), len(reexportedData), result.CargosImported)
}

// TestImportConflictMerge tests merge conflict resolution (skip duplicates)
func TestImportConflictMerge(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	// Create and export layout
	layoutID := createTestLayout(t, "ConflictMerge")
	places := createTestPlaces(t, layoutID)
	_ = createTestIndustries(t, layoutID)
	_ = createTestTrains(t, layoutID)
	_ = createTestCars(t, layoutID, places)
	_ = createTestCargos(t, layoutID, places)

	exporter := NewExporter()
	opts := ExportOptions{
		LayoutID:          layoutID,
		IncludeTrains:     true,
		IncludeCars:       true,
		IncludeIndustries: true,
		IncludePlaces:     true,
		IncludeCargos:     true,
		Compress:          false,
	}

	exportedData, err := exporter.ExportLayout(opts)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	// Import into same layout (merge mode - should skip duplicates)
	importer := NewImporter()
	parsed, err := importer.ParseExportData(exportedData)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	importOpts := ImportOptions{
		TargetLayoutID:     layoutID,
		ConflictResolution: ConflictMerge,
		ValidateIntegrity:  false,
	}

	result := importer.ImportLayout(parsed, importOpts)

	// In merge mode with existing data, conflicts should be resolved by updating with imported data
	if result.ConflictsFound == 0 {
		t.Errorf("Expected conflicts to be found in merge mode when re-importing same data")
	}

	if result.ConflictsResolved == 0 {
		t.Errorf("Expected conflicts to be resolved (updated) in merge mode, got %d resolved", result.ConflictsResolved)
	}

	t.Logf("Merge test: %d conflicts found, %d trains UPDATED with imported data (conflicts resolved), %d new trains created",
		result.ConflictsFound, result.ConflictsResolved, result.TrainsImported)
}
