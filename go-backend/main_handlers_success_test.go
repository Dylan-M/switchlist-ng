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

// setupTestDB is duplicated here to keep tests self-contained for go-backend package
func setupTestDBLocal(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	t.Cleanup(func() { os.Setenv("HOME", oldHome) })

	if err := db.InitDatabase(); err != nil {
		t.Fatalf("failed to init test db: %v", err)
	}
	t.Cleanup(func() { db.Close(); os.Remove(filepath.Join(tmpDir, "switchlist-ng.db")) })
}

func TestHandleGetIndustries_Success(t *testing.T) {
	setupTestDBLocal(t)

	layout, err := db.CreateLayout("L1")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	if _, err := db.CreateIndustry(layout.ID, "Acme", "AC"); err != nil {
		t.Fatalf("CreateIndustry failed: %v", err)
	}

	req := httptest.NewRequest("GET", "/api/industries?layout_id="+layout.ID, nil)
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleGetIndustries).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d, body: %s", rr.Code, rr.Body.String())
	}
	var arr []map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&arr); err != nil {
		t.Fatalf("failed to decode industries: %v", err)
	}
	if len(arr) != 1 {
		t.Fatalf("expected 1 industry, got %d", len(arr))
	}
}

func TestHandleGenerateSwitchList-NG_NotImplemented(t *testing.T) {
	setupTestDBLocal(t)

	// Call with any payload; GenerateSwitch is not implemented and should return 500
	body, _ := json.Marshal(map[string]string{"train_id": "nope"})
	req := httptest.NewRequest("POST", "/api/generate-switch-list", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleGenerateSwitchList-NG).ServeHTTP(rr, req)
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 Internal Server Error, got %d", rr.Code)
	}
}

func TestAssignToTrains_And_GenerateCargos_And_ValidateLayout(t *testing.T) {
	setupTestDBLocal(t)

	layout, err := db.CreateLayout("L2")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	// Assign to trains on empty layout should still return a valid JSON map
	body, _ := json.Marshal(map[string]interface{}{"layout_id": layout.ID, "respect_siding_lengths": false, "assign_doors": false})
	req := httptest.NewRequest("POST", "/api/assignment/assign-to-trains", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleAssignToTrains).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from assign-to-trains, got %d", rr.Code)
	}

	// Generate cargos on empty layout
	body2, _ := json.Marshal(map[string]interface{}{"layout_id": layout.ID, "loads_to_add": 1})
	req2 := httptest.NewRequest("POST", "/api/assignment/generate-cargos", bytes.NewReader(body2))
	rr2 := httptest.NewRecorder()
	http.HandlerFunc(handleGenerateCargos).ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from generate-cargos, got %d", rr2.Code)
	}

	// Validate layout (should return JSON with issues since empty)
	req3 := httptest.NewRequest("GET", "/api/assignment/validate-layout?layout_id="+layout.ID, nil)
	rr3 := httptest.NewRecorder()
	http.HandlerFunc(handleValidateLayout).ServeHTTP(rr3, req3)
	if rr3.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from validate-layout, got %d", rr3.Code)
	}
}

func TestExportLayout_And_ExportStats_Success(t *testing.T) {
	setupTestDBLocal(t)

	layout, err := db.CreateLayout("L3")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	// Export layout
	body, _ := json.Marshal(map[string]interface{}{"layout_id": layout.ID, "include_places": false})
	req := httptest.NewRequest("POST", "/api/export/layout", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleExportLayout).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from export layout, got %d, body: %s", rr.Code, rr.Body.String())
	}

	// Export stats
	body2, _ := json.Marshal(map[string]interface{}{"layout_id": layout.ID, "include_trains": true})
	req2 := httptest.NewRequest("POST", "/api/export/stats", bytes.NewReader(body2))
	rr2 := httptest.NewRecorder()
	http.HandlerFunc(handleExportStats).ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from export stats, got %d, body: %s", rr2.Code, rr2.Body.String())
	}
}
