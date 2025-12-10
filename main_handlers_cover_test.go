package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
	"github.com/dylanmyers/switchlist-ng/internal/services"
)

// setupTestDB uses the existing helper in main_test.go for DB initialization
func setupLocalDB(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	t.Cleanup(func() { os.Setenv("HOME", oldHome) })

	if err := db.InitDatabase(); err != nil {
		t.Fatalf("InitDatabase failed: %v", err)
	}
	t.Cleanup(func() { db.Close(); os.Remove(filepath.Join(tmpDir, ".switchlist-ng", "switchlist-ng.db")) })
}

func TestHandleGenerateSwitchList-NG_Main_NotImplemented(t *testing.T) {
	setupLocalDB(t)

	body, _ := json.Marshal(map[string]string{"train_id": "nope"})
	req := httptest.NewRequest("POST", "/api/generate-switch-list", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleGenerateSwitchList-NG).ServeHTTP(rr, req)
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 Internal Server Error, got %d", rr.Code)
	}
}

func TestHandleValidateLayout_Main_POST(t *testing.T) {
	setupLocalDB(t)

	layout, err := db.CreateLayout("VL1")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	body, _ := json.Marshal(map[string]string{"layout_id": layout.ID})
	req := httptest.NewRequest("POST", "/api/assignment/validate-layout", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleValidateLayout).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from validate-layout POST, got %d", rr.Code)
	}
}

func TestHandleExportAndImportLayout_Main_CompressedRoundtrip(t *testing.T) {
	setupLocalDB(t)

	layout, err := db.CreateLayout("EIR1")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	// Create a place to include some content
	place, err := db.CreatePlace(layout.ID, "Depot", "D1")
	if err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}
	// Add a car and cargo to make export richer
	if _, err := db.CreateCar(layout.ID, "C-1", "box", "O", "home", place.ID); err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}
	if _, err := db.CreateCargo(layout.ID, "Load1", place.ID, place.ID, "box", 1); err != nil {
		t.Fatalf("CreateCargo failed: %v", err)
	}

	exporter := services.NewExporter()
	data, err := exporter.ExportLayout(services.ExportOptions{LayoutID: layout.ID, IncludePlaces: true, IncludeCars: true, IncludeCargos: true, Compress: true})
	if err != nil {
		t.Fatalf("ExportLayout failed: %v", err)
	}

	// Use handler to import into the same layout
	payload := map[string]interface{}{
		"data":                data,
		"target_layout_id":    layout.ID,
		"conflict_resolution": "merge",
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/api/import/layout", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleImportLayout).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from import layout, got %d, body: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleExportStats_Main(t *testing.T) {
	setupLocalDB(t)

	layout, err := db.CreateLayout("S1")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	body, _ := json.Marshal(map[string]interface{}{"layout_id": layout.ID, "include_trains": true})
	req := httptest.NewRequest("POST", "/api/export/stats", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleExportStats).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from export stats, got %d", rr.Code)
	}
}

func TestHandleAssignToTrains_Main_Succeeds(t *testing.T) {
	setupLocalDB(t)

	layout, err := db.CreateLayout("AT1")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	body, _ := json.Marshal(map[string]interface{}{"layout_id": layout.ID, "respect_siding_lengths": false, "assign_doors": false})
	req := httptest.NewRequest("POST", "/api/assignment/assign-to-trains", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleAssignToTrains).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from assign-to-trains, got %d", rr.Code)
	}
}

func TestHandleGenerateCargos_Main_Succeeds(t *testing.T) {
	setupLocalDB(t)

	layout, err := db.CreateLayout("GC1")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	body, _ := json.Marshal(map[string]interface{}{"layout_id": layout.ID, "loads_to_add": 1})
	req := httptest.NewRequest("POST", "/api/assignment/generate-cargos", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleGenerateCargos).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from generate-cargos, got %d", rr.Code)
	}
}
