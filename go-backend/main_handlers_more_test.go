package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

func TestBackendHandleHealth_OK(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	handleHealth(w, req)

	res := w.Result()
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", res.StatusCode)
	}
	b, _ := io.ReadAll(res.Body)
	if !strings.Contains(string(b), "healthy") {
		t.Fatalf("expected response to contain 'healthy', got: %s", string(b))
	}
}

func TestBackendHandleCreateLayout_MethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/layouts/create", nil)
	w := httptest.NewRecorder()
	handleCreateLayout(w, req)

	res := w.Result()
	defer res.Body.Close()
	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 Method Not Allowed, got %d", res.StatusCode)
	}
}

func TestBackendHandleAssignCars_InvalidBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/assign-cars", strings.NewReader("nope"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handleAssignCars(w, req)

	res := w.Result()
	defer res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for invalid JSON, got %d", res.StatusCode)
	}
}
func TestHandleExportLayoutAndStats(t *testing.T) {
	setupTestDB(t)

	// Create layout and sample entities
	layout, err := db.CreateLayout("ExportLayoutTest")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	// Create place
	place, err := db.CreatePlace(layout.ID, "Depot", "D")
	if err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}
	// Create train and car and cargo
	train, err := db.CreateTrain(layout.ID, "T1")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}
	_, err = db.CreateCar(layout.ID, "C1", "box", "Owner", "home", place.ID)
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}
	_, err = db.CreateCargo(layout.ID, "Load1", place.ID, place.ID, "box", 1)
	if err != nil {
		t.Fatalf("CreateCargo failed: %v", err)
	}

	// Call export layout handler
	reqBody := map[string]interface{}{
		"layout_id":          layout.ID,
		"include_trains":     true,
		"include_cars":       true,
		"include_industries": false,
		"include_places":     true,
		"include_cargos":     true,
		"compress":           false,
	}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/export/layout", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleExportLayout).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from export layout, got %d: %s", rr.Code, rr.Body.String())
	}
	if len(rr.Body.Bytes()) == 0 {
		t.Fatalf("expected non-empty export payload")
	}
	if cd := rr.Header().Get("Content-Disposition"); cd == "" {
		t.Fatalf("expected Content-Disposition header on export response")
	}

	// Call export stats handler
	statsReq := map[string]interface{}{"layout_id": layout.ID, "include_trains": true, "include_cars": true, "include_places": true, "include_cargos": true}
	sb, _ := json.Marshal(statsReq)
	req = httptest.NewRequest("POST", "/api/export/stats", bytes.NewReader(sb))
	rr = httptest.NewRecorder()
	http.HandlerFunc(handleExportStats).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from export stats, got %d: %s", rr.Code, rr.Body.String())
	}
	var stats map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&stats); err != nil {
		t.Fatalf("failed to decode stats response: %v", err)
	}
	if stats["car_count"] == nil && stats["CarCount"] == nil {
		t.Fatalf("expected car_count or CarCount in stats response: %#v", stats)
	}
	if stats["train_count"] == nil && stats["TrainCount"] == nil {
		t.Fatalf("expected train_count or TrainCount in stats response: %#v", stats)
	}

	// sanity: ensure train exists
	_ = train
}

func TestHandleImportLayout_Succeeds(t *testing.T) {
	setupTestDB(t)

	// Create source layout with entities
	srcLayout, err := db.CreateLayout("SourceLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	_, err = db.CreatePlace(srcLayout.ID, "P1", "D")
	if err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}
	_, err = db.CreateTrain(srcLayout.ID, "SrcTrain")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}

	// Export from source layout using the HTTP handler to get payload
	exportReqBody := map[string]interface{}{"layout_id": srcLayout.ID, "include_trains": true, "include_places": true, "include_cars": false, "include_cargos": false, "compress": false}
	eb, _ := json.Marshal(exportReqBody)
	exportReq := httptest.NewRequest("POST", "/api/export/layout", bytes.NewReader(eb))
	exportRec := httptest.NewRecorder()
	http.HandlerFunc(handleExportLayout).ServeHTTP(exportRec, exportReq)
	if exportRec.Code != http.StatusOK {
		t.Fatalf("Export handler failed: %d %s", exportRec.Code, exportRec.Body.String())
	}
	data := exportRec.Body.Bytes()

	// Create target layout
	tgtLayout, err := db.CreateLayout("TargetLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	// Call import handler
	reqBody := map[string]interface{}{"data": data, "target_layout_id": tgtLayout.ID, "conflict_resolution": "merge", "validate_integrity": false}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/import/layout", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleImportLayout).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from import layout, got %d: %s", rr.Code, rr.Body.String())
	}
	var out map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&out); err != nil {
		t.Fatalf("failed to decode import response: %v", err)
	}
	if success, ok := out["Success"].(bool); ok {
		if !success {
			t.Fatalf("import reported failure: %#v", out)
		}
	}
}
