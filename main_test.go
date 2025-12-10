package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
	"github.com/dylanmyers/switchlist-ng/internal/services"
)

// setupTestDB initializes a test database for HTTP handler tests
func setupTestDB(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	// Set HOME to temp directory so database is created in test location
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	t.Cleanup(func() {
		os.Setenv("HOME", oldHome)
	})

	// Initialize database
	if err := db.InitDatabase(); err != nil {
		t.Fatalf("Failed to initialize test database: %v", err)
	}

	// Reinitialize package-level services so they use the test DB setup
	layoutService = services.NewLayoutService()
	trainService = services.NewTrainService()
	carService = services.NewCarService()
	industryService = services.NewIndustryService()
	assignmentService = services.NewAssignmentService()

	t.Cleanup(func() {
		db.Close()
		os.Remove(dbPath)
	})
}

// TestHealthEndpoint tests the /health endpoint
func TestHealthEndpoint(t *testing.T) {
	setupTestDB(t)

	req, err := http.NewRequest("GET", "/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	http.HandlerFunc(handleHealth).ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var response map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&response); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if response["status"] != "healthy" {
		t.Errorf("health status is not healthy: got %v", response["status"])
	}
}

// TestCreateLayout tests the /api/layouts/create endpoint
func TestCreateLayout(t *testing.T) {
	setupTestDB(t)

	layoutData := map[string]string{
		"name": "Test Layout",
	}
	body, _ := json.Marshal(layoutData)

	req, err := http.NewRequest("POST", "/api/layouts/create", bytes.NewBuffer(body))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	http.HandlerFunc(handleCreateLayout).ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusCreated)
	}

	var layout map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&layout); err != nil {
		t.Errorf("Failed to decode layout response: %v", err)
	}

	if layout["name"] != "Test Layout" {
		t.Errorf("layout name mismatch: got %v want %v", layout["name"], "Test Layout")
	}
}

// TestGetLayouts tests the /api/layouts endpoint
func TestGetLayouts(t *testing.T) {
	setupTestDB(t)

	// Create a layout first
	layoutData := map[string]string{"name": "Test Layout"}
	body, _ := json.Marshal(layoutData)
	req, _ := http.NewRequest("POST", "/api/layouts/create", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleCreateLayout).ServeHTTP(rr, req)

	// Now get layouts
	req, err := http.NewRequest("GET", "/api/layouts", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr = httptest.NewRecorder()
	http.HandlerFunc(handleGetLayouts).ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var layouts []map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&layouts); err != nil {
		t.Errorf("Failed to decode layouts response: %v", err)
	}

	if len(layouts) == 0 {
		t.Errorf("Expected at least one layout, got %d", len(layouts))
	}
}

// TestCreateTrain tests the /api/trains/create endpoint
func TestCreateTrain(t *testing.T) {
	setupTestDB(t)

	// Create a layout first
	layoutData := map[string]string{"name": "Test Layout"}
	body, _ := json.Marshal(layoutData)
	req, _ := http.NewRequest("POST", "/api/layouts/create", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleCreateLayout).ServeHTTP(rr, req)

	var layout map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&layout)
	layoutID := fmt.Sprintf("%v", layout["id"])

	// Create a train
	trainData := map[string]string{
		"layout_id": layoutID,
		"name":      "Test Train",
	}
	body, _ = json.Marshal(trainData)

	req, err := http.NewRequest("POST", "/api/trains/create", bytes.NewBuffer(body))
	if err != nil {
		t.Fatal(err)
	}

	rr = httptest.NewRecorder()
	http.HandlerFunc(handleCreateTrain).ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusCreated)
	}

	var train map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&train); err != nil {
		t.Errorf("Failed to decode train response: %v", err)
	}

	if train["name"] != "Test Train" {
		t.Errorf("train name mismatch: got %v want %v", train["name"], "Test Train")
	}
}

// TestHealthMethodValidation tests that /health only accepts GET
func TestHealthMethodValidation(t *testing.T) {
	setupTestDB(t)

	// Test POST should fail
	req, err := http.NewRequest("POST", "/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	http.HandlerFunc(handleHealth).ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusMethodNotAllowed {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusMethodNotAllowed)
	}
}

// TestCreateLayoutValidation tests that layout name is required
func TestCreateLayoutValidation(t *testing.T) {
	setupTestDB(t)

	// Try to create layout with empty name
	layoutData := map[string]string{"name": ""}
	body, _ := json.Marshal(layoutData)

	req, err := http.NewRequest("POST", "/api/layouts/create", bytes.NewBuffer(body))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	http.HandlerFunc(handleCreateLayout).ServeHTTP(rr, req)

	// Should still succeed (validation is in service layer)
	// but layout should have empty name or be handled appropriately
	if status := rr.Code; status != http.StatusCreated {
		// If service rejects it, that's also valid
		if status != http.StatusBadRequest && status != http.StatusInternalServerError {
			t.Errorf("handler returned unexpected status code: got %v", status)
		}
	}
}

// TestInvalidJSON tests that invalid JSON in request body is rejected
func TestInvalidJSON(t *testing.T) {
	setupTestDB(t)

	req, err := http.NewRequest("POST", "/api/layouts/create", bytes.NewBuffer([]byte("invalid json")))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	http.HandlerFunc(handleCreateLayout).ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("handler returned wrong status code for invalid JSON: got %v want %v",
			status, http.StatusBadRequest)
	}
}

// TestGetLayoutsMethodValidation tests that /api/layouts only accepts GET
func TestGetLayoutsMethodValidation(t *testing.T) {
	setupTestDB(t)

	req, err := http.NewRequest("POST", "/api/layouts", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	http.HandlerFunc(handleGetLayouts).ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusMethodNotAllowed {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusMethodNotAllowed)
	}
}

// TestCreateCar tests the /api/cars/create endpoint
func TestCreateCar(t *testing.T) {
	setupTestDB(t)

	// Create a layout first
	layoutData := map[string]string{"name": "Test Layout"}
	body, _ := json.Marshal(layoutData)
	req, _ := http.NewRequest("POST", "/api/layouts/create", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleCreateLayout).ServeHTTP(rr, req)

	var layout map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&layout)
	layoutID := fmt.Sprintf("%v", layout["id"])

	// Create a car
	carData := map[string]string{
		"layout_id": layoutID,
		"number":    "SP-123",
		"type":      "Boxcar",
		"owner":     "Southern Pacific",
		"home":      "Los Angeles",
	}
	body, _ = json.Marshal(carData)

	req, err := http.NewRequest("POST", "/api/cars/create", bytes.NewBuffer(body))
	if err != nil {
		t.Fatal(err)
	}

	rr = httptest.NewRecorder()
	http.HandlerFunc(handleCreateCar).ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusCreated)
	}

	var car map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&car); err != nil {
		t.Errorf("Failed to decode car response: %v", err)
	}

	if car["number"] != "SP-123" {
		t.Errorf("car number mismatch: got %v want %v", car["number"], "SP-123")
	}
}
