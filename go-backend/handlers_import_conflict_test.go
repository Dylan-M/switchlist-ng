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

func TestHandleImportLayout_ConflictModes_ResponseCodes(t *testing.T) {
	setupTestDB(t)

	// Source layout
	src, err := db.CreateLayout("ImpConflictSrc")
	if err != nil {
		t.Fatalf("CreateLayout src failed: %v", err)
	}
	_, err = db.CreateTrain(src.ID, "SrcTrain")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}

	exporter := services.NewExporter()
	data, err := exporter.ExportLayout(services.ExportOptions{LayoutID: src.ID, IncludeTrains: true})
	if err != nil {
		t.Fatalf("ExportLayout failed: %v", err)
	}

	// Target layout
	tgt, err := db.CreateLayout("ImpConflictTgt")
	if err != nil {
		t.Fatalf("CreateLayout tgt failed: %v", err)
	}

	// First import with skip -> should return 400 (conflicts cause errors)
	reqBody := map[string]interface{}{"data": data, "target_layout_id": tgt.ID, "conflict_resolution": "skip", "validate_integrity": false}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/import/layout", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleImportLayout).ServeHTTP(rr, req)
	if rr.Code == http.StatusOK {
		t.Fatalf("expected non-200 (error) for skip import when conflicts exist, got 200")
	}

	// Second import with merge -> should return 200
	reqBody = map[string]interface{}{"data": data, "target_layout_id": tgt.ID, "conflict_resolution": "merge", "validate_integrity": false}
	b, _ = json.Marshal(reqBody)
	req = httptest.NewRequest("POST", "/api/import/layout", bytes.NewReader(b))
	rr = httptest.NewRecorder()
	http.HandlerFunc(handleImportLayout).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 for merge import, got %d: %s", rr.Code, rr.Body.String())
	}

	// Finally, test replace alias behaves the same as merge
	reqBody = map[string]interface{}{"data": data, "target_layout_id": tgt.ID, "conflict_resolution": "replace", "validate_integrity": false}
	b, _ = json.Marshal(reqBody)
	req = httptest.NewRequest("POST", "/api/import/layout", bytes.NewReader(b))
	rr = httptest.NewRecorder()
	http.HandlerFunc(handleImportLayout).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 for replace import, got %d: %s", rr.Code, rr.Body.String())
	}
}
