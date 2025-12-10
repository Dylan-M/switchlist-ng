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
)

// setupTestDB initializes a test database for these handler tests
func setupTestDB(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	t.Cleanup(func() { os.Setenv("HOME", oldHome) })

	if err := db.InitDatabase(); err != nil {
		t.Fatalf("failed to init test db: %v", err)
	}
	t.Cleanup(func() { db.Close(); os.Remove(filepath.Join(tmpDir, "switchlist-ng.db")) })
}

func TestHandleHealth_GetAndMethodNotAllowed(t *testing.T) {
	setupTestDB(t)

	// GET should return healthy
	req := httptest.NewRequest("GET", "/health", nil)
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleHealth).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rr.Code)
	}

	// POST should be method not allowed
	req = httptest.NewRequest("POST", "/health", nil)
	rr = httptest.NewRecorder()
	http.HandlerFunc(handleHealth).ServeHTTP(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 Method Not Allowed, got %d", rr.Code)
	}
}

func TestHandleCreateLayout_Succeeds(t *testing.T) {
	setupTestDB(t)

	body, _ := json.Marshal(map[string]string{"name": "HB Layout"})
	req := httptest.NewRequest("POST", "/api/layouts/create", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleCreateLayout).ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d, body: %s", rr.Code, rr.Body.String())
	}
	var resp map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["name"] != "HB Layout" {
		t.Fatalf("unexpected layout name in response: %#v", resp)
	}
}

func TestHandleGetTrains_MissingLayoutID(t *testing.T) {
	setupTestDB(t)

	req := httptest.NewRequest("GET", "/api/trains", nil)
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleGetTrains).ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request when layout_id missing, got %d", rr.Code)
	}
}

func TestHandleAssignCars_InvalidBody(t *testing.T) {
	setupTestDB(t)

	req := httptest.NewRequest("POST", "/api/assign-cars", bytes.NewReader([]byte("not-json")))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleAssignCars).ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for invalid JSON body, got %d", rr.Code)
	}
}
