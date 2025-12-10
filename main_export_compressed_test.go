package main

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
	"github.com/dylanmyers/switchlist-ng/internal/services"
	"gopkg.in/yaml.v3"
)

func TestHandleExportLayout_CompressedPayload(t *testing.T) {
	setupTestDB(t)

	// Create a layout and a place so export has something
	layout, err := db.CreateLayout("compressed-layout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	if _, err := db.CreatePlace(layout.ID, "P1", "D"); err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}

	// Call handler with compress=true
	reqBody := map[string]interface{}{"layout_id": layout.ID, "include_places": true, "compress": true}
	b, _ := yaml.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/export/layout", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleExportLayout).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from export layout, got %d: %s", rr.Code, rr.Body.String())
	}

	if ct := rr.Header().Get("Content-Type"); ct != "text/plain" {
		t.Fatalf("expected Content-Type text/plain for compressed export, got %s", ct)
	}

	// Response body should be base64-encoded gzip payload
	payload := rr.Body.Bytes()
	decoded, err := base64.StdEncoding.DecodeString(string(payload))
	if err != nil {
		t.Fatalf("failed to base64-decode payload: %v", err)
	}

	gr, err := gzip.NewReader(bytes.NewReader(decoded))
	if err != nil {
		t.Fatalf("failed to create gzip reader: %v", err)
	}
	defer gr.Close()
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(gr); err != nil {
		t.Fatalf("failed to read gzip content: %v", err)
	}

	var exp services.ExportFormat
	if err := yaml.Unmarshal(buf.Bytes(), &exp); err != nil {
		t.Fatalf("failed to unmarshal YAML from exported compressed payload: %v", err)
	}

	if exp.LayoutID != layout.ID {
		t.Fatalf("exported layout id mismatch: got %s expected %s", exp.LayoutID, layout.ID)
	}
}
