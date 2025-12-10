package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

func TestGoBackend_HandleGetLayouts_Success(t *testing.T) {
	setupTestDB(t)

	// Create a layout using db helper
	layout, err := db.CreateLayout("GB1")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	req := httptest.NewRequest("GET", "/api/layouts", nil)
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleGetLayouts).ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("expected 200 OK, got %d, body: %s", rr.Code, rr.Body.String())
	}

	var arr []map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&arr); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(arr) == 0 {
		t.Fatalf("expected at least one layout, got 0")
	}
	_ = layout
}
