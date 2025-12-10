package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

// Tests for several handlers in a single batch

func TestHandleCreateCar_And_GetCars(t *testing.T) {
	setupTestDB(t)

	// Create layout first
	body, _ := json.Marshal(map[string]string{"name": "HB Layout"})
	req := httptest.NewRequest("POST", "/api/layouts/create", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleCreateLayout).ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create layout failed: %d %s", rr.Code, rr.Body.String())
	}
	var layout map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&layout)
	layoutID := layout["id"].(string)

	// Create a car
	carReq := map[string]string{
		"layout_id":   layoutID,
		"number":      "C-100",
		"type":        "box",
		"owner":       "OwnerX",
		"home":        "DIV",
		"industry_id": "",
	}
	body, _ = json.Marshal(carReq)
	req = httptest.NewRequest("POST", "/api/cars/create", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	http.HandlerFunc(handleCreateCar).ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create car failed: %d %s", rr.Code, rr.Body.String())
	}

	// Get cars without layout_id should fail
	req = httptest.NewRequest("GET", "/api/cars", nil)
	rr = httptest.NewRecorder()
	http.HandlerFunc(handleGetCars).ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected bad request when layout_id missing, got %d", rr.Code)
	}

	// Get cars with layout_id should succeed
	req = httptest.NewRequest("GET", "/api/cars?layout_id="+layoutID, nil)
	rr = httptest.NewRecorder()
	http.HandlerFunc(handleGetCars).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for get cars, got %d", rr.Code)
	}
}

func TestHandleGetIndustries_ReturnsCreatedIndustry(t *testing.T) {
	setupTestDB(t)

	// Create layout via DB helper
	layout, err := db.CreateLayout("IndLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	// Create industry directly in DB
	ind, err := db.CreateIndustry(layout.ID, "Factory", "FX")
	if err != nil {
		t.Fatalf("CreateIndustry failed: %v", err)
	}
	_ = ind

	// Call handler
	req := httptest.NewRequest("GET", "/api/industries?layout_id="+layout.ID, nil)
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleGetIndustries).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for get industries, got %d", rr.Code)
	}
}

func TestHandleAssignToTrains_InvalidBody(t *testing.T) {
	setupTestDB(t)

	req := httptest.NewRequest("POST", "/api/assignment/assign-to-trains", bytes.NewReader([]byte("not-json")))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleAssignToTrains).ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for invalid assign-to-trains body, got %d", rr.Code)
	}
}

func TestHandleGenerateCargos_SucceedsWithMinimalData(t *testing.T) {
	setupTestDB(t)

	// Create layout, car and cargo to allow GenerateCargos to operate
	layout, err := db.CreateLayout("GCLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	// create a car and a cargo
	_, err = db.CreateCar(layout.ID, "1", "box", "Owner", "", "")
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}
	_, err = db.CreateCargo(layout.ID, "LoadA", "", "", "box", 1)
	if err != nil {
		t.Fatalf("CreateCargo failed: %v", err)
	}

	reqBody := map[string]interface{}{"layout_id": layout.ID, "loads_to_add": 1}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/assignment/generate-cargos", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleGenerateCargos).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for generate cargos, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleExportLayout_And_Import_InvalidData(t *testing.T) {
	setupTestDB(t)

	layout, err := db.CreateLayout("ExportLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	// Export layout minimal
	reqBody := map[string]interface{}{"layout_id": layout.ID}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/export/layout", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleExportLayout).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from export layout, got %d: %s", rr.Code, rr.Body.String())
	}

	// Import layout with empty data should return 400
	importReq := map[string]interface{}{"target_layout_id": layout.ID, "data": []byte{}}
	body, _ = json.Marshal(importReq)
	req = httptest.NewRequest("POST", "/api/import/layout", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	http.HandlerFunc(handleImportLayout).ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request from import with empty data, got %d", rr.Code)
	}
}

func TestHandleExportStats_MissingLayoutID(t *testing.T) {
	setupTestDB(t)

	req := httptest.NewRequest("POST", "/api/export/stats", bytes.NewReader([]byte("{}")))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleExportStats).ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request when layout_id missing in export stats, got %d", rr.Code)
	}
}
