package main

import (
	"bytes"
	"net/http/httptest"
	"testing"
)

// Test method validation for assign-to-trains endpoint
func TestAssignToTrains_MethodValidation(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/assignment/assign-to-trains", nil)
	rr := httptest.NewRecorder()
	handleAssignToTrains(rr, req)
	if rr.Result().StatusCode != 405 {
		t.Fatalf("expected 405 Method Not Allowed for GET, got %d", rr.Result().StatusCode)
	}
}

// Test invalid request body handling (malformed JSON/YAML)
func TestAssignToTrains_InvalidBody(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/assignment/assign-to-trains", bytes.NewReader([]byte("{not: valid: json")))
	rr := httptest.NewRecorder()
	handleAssignToTrains(rr, req)
	if rr.Result().StatusCode != 400 {
		t.Fatalf("expected 400 Bad Request for malformed body, got %d", rr.Result().StatusCode)
	}
}

// Test behavior when layout_id is missing or empty — should return non-200 because assignment cannot run
func TestAssignToTrains_MissingLayoutID(t *testing.T) {
	// Ensure DB is isolated so the assignment service has no data
	cleanup := setupTempDBForMain(t)
	defer cleanup()

	// Send empty layout_id (use raw string literal to avoid escaping)
	body := []byte(`{"layout_id": ""}`)
	req := httptest.NewRequest("POST", "/api/assignment/assign-to-trains", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	handleAssignToTrains(rr, req)

	if rr.Result().StatusCode == 200 {
		t.Fatalf("expected non-200 response for missing layout_id, got 200 OK")
	}
}
