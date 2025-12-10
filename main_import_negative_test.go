package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

// TestImportLayout_MissingTarget ensures the handler rejects requests without target_layout_id
func TestImportLayout_MissingTarget(t *testing.T) {
	setupTestDB(t)

	// Provide some data but omit target_layout_id
	payload := map[string]interface{}{
		"data": []byte("version: 1\n"),
	}
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "/api/import/layout", bytes.NewBuffer(b))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleImportLayout).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for missing target_layout_id, got %d, body: %s", rr.Code, rr.Body.String())
	}
}

// TestImportLayout_InvalidData ensures handler returns 400 when parsing export data fails
func TestImportLayout_InvalidData(t *testing.T) {
	setupTestDB(t)

	// Create a target layout to import into
	layout, err := db.CreateLayout("ImportTarget")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	// Send invalid YAML bytes so ParseExportData should error
	payload := map[string]interface{}{
		"data":             []byte("not: [unbalanced"),
		"target_layout_id": layout.ID,
	}
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "/api/import/layout", bytes.NewBuffer(b))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleImportLayout).ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for invalid data parse, got %d, body: %s", rr.Code, rr.Body.String())
	}
}
