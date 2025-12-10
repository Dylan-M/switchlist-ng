package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
	"github.com/dylanmyers/switchlist-ng/internal/services"
)

// TestHandleExportStats_Compressed ensures /api/export/stats returns JSON with compressed size when requested
func TestHandleExportStats_Compressed(t *testing.T) {
	setupTestDB(t)

	// create layout and some entities
	layout, err := db.CreateLayout("StatsLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	// create a place and a train so exporter has something to count
	if _, err := db.CreatePlace(layout.ID, "PlaceA", "D"); err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}
	if _, err := db.CreateTrain(layout.ID, "T1"); err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}
	if _, err := db.CreateCar(layout.ID, "C100", "Boxcar", "Owner", "Home", ""); err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}

	// request export stats with compression; handler expects snake_case keys (layout_id)
	reqBody := map[string]interface{}{
		"layout_id":      layout.ID,
		"include_places": true,
		"include_trains": true,
		"include_cars":   true,
		"compress":       true,
	}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/export/stats", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleExportStats).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from export stats, got %d, body: %s", rr.Code, rr.Body.String())
	}

	var stats services.ExportStatistics
	if err := json.NewDecoder(rr.Body).Decode(&stats); err != nil {
		t.Fatalf("failed to decode export stats response: %v", err)
	}

	if stats.UncompressedSize == 0 {
		t.Fatalf("expected non-zero uncompressed size, got 0")
	}
	if stats.CompressedSize == 0 {
		t.Fatalf("expected non-zero compressed size when Compress=true, got 0")
	}
}
