package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleGetIndustries_Validation(t *testing.T) {
	setupTestDB(t)

	req, _ := http.NewRequest("GET", "/api/industries", nil)
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleGetIndustries).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing layout_id, got %d", rr.Code)
	}
}

func TestHandleExportLayout_Validation(t *testing.T) {
	setupTestDB(t)

	// Missing layout_id
	body, _ := json.Marshal(map[string]interface{}{"compress": false})
	req, _ := http.NewRequest("POST", "/api/export/layout", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleExportLayout).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing layout_id, got %d", rr.Code)
	}
}

func TestHandleImportLayout_Validation(t *testing.T) {
	setupTestDB(t)

	// Missing target_layout_id
	body, _ := json.Marshal(map[string]interface{}{"data": []byte{}})
	req, _ := http.NewRequest("POST", "/api/import/layout", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleImportLayout).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing target_layout_id, got %d", rr.Code)
	}
}

func TestHandleExportStats_Validation(t *testing.T) {
	setupTestDB(t)

	body, _ := json.Marshal(map[string]interface{}{"include_trains": true})
	req, _ := http.NewRequest("POST", "/api/export/stats", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleExportStats).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing layout_id, got %d", rr.Code)
	}
}

func TestAssignToTrains_InvalidJSON(t *testing.T) {
	setupTestDB(t)

	req, _ := http.NewRequest("POST", "/api/assignment/assign-to-trains", bytes.NewBuffer([]byte("not json")))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleAssignToTrains).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid json, got %d", rr.Code)
	}
}

func TestGenerateCargos_InvalidJSON(t *testing.T) {
	setupTestDB(t)

	req, _ := http.NewRequest("POST", "/api/assignment/generate-cargos", bytes.NewBuffer([]byte("not json")))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleGenerateCargos).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid json, got %d", rr.Code)
	}
}
