package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleExportLayout_MissingLayoutID(t *testing.T) {
	setupTestDB(t)

	reqBody := map[string]interface{}{"include_trains": true}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/export/layout", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleExportLayout).ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for missing layout_id, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestHandleExportLayout_MethodNotAllowed(t *testing.T) {
	setupTestDB(t)

	req := httptest.NewRequest("GET", "/api/export/layout", nil)
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleExportLayout).ServeHTTP(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 Method Not Allowed for GET, got %d", rr.Code)
	}
}
