package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
	"github.com/dylanmyers/switchlist-ng/internal/services"
)

// Basic compressed export round-trip sanity check (handler returns base64 when compressed)
func TestHandleExportLayout_Compressed(t *testing.T) {
	setupTestDB(t)

	layout, err := db.CreateLayout("CompExportLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	place, err := db.CreatePlace(layout.ID, "Depot", "D")
	if err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}
	_, err = db.CreateCar(layout.ID, "C-1", "box", "Owner", "home", place.ID)
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}
	_, err = db.CreateCargo(layout.ID, "Cargo1", place.ID, place.ID, "box", 1)
	if err != nil {
		t.Fatalf("CreateCargo failed: %v", err)
	}

	reqBody := map[string]interface{}{
		"layout_id":      layout.ID,
		"include_trains": true,
		"include_cars":   true,
		"include_places": true,
		"include_cargos": true,
		"compress":       true,
	}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/export/layout", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleExportLayout).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from compressed export, got %d: %s", rr.Code, rr.Body.String())
	}
	if cd := rr.Header().Get("Content-Disposition"); cd == "" {
		t.Fatalf("expected Content-Disposition header on compressed export")
	}

	raw := rr.Body.Bytes()
	if len(raw) == 0 {
		t.Fatalf("expected non-empty compressed export body")
	}
	// Exporter writes base64 of gzip bytes when Compress=true
	decoded, err := base64.StdEncoding.DecodeString(string(raw))
	if err != nil {
		t.Fatalf("expected base64 payload from compressed export, decode failed: %v", err)
	}

	importer := services.NewImporter()
	_, err = importer.ParseExportData(decoded)
	if err != nil {
		t.Fatalf("importer failed to parse decoded compressed export: %v", err)
	}
}
