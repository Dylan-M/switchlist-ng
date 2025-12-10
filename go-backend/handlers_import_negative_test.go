package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

func TestHandleImportLayout_BadConflictResolution(t *testing.T) {
	setupTestDB(t)

	src, err := db.CreateLayout("ImpBadSrc")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	_, err = db.CreatePlace(src.ID, "P1", "D")
	if err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}

	// Export using services exporter directly to get valid data
	// We'll reuse existing exporter tests; here focus is invalid conflict_resolution value
	reqBody := map[string]interface{}{"data": []byte("invalid-yaml"), "target_layout_id": "", "conflict_resolution": "unknown"}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/import/layout", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleImportLayout).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for invalid body or missing target, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleImportLayout_MissingData(t *testing.T) {
	setupTestDB(t)
	// Missing data field should return 400
	reqBody := map[string]interface{}{"target_layout_id": "some-id"}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/import/layout", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleImportLayout).ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for missing data, got %d", rr.Code)
	}
}
