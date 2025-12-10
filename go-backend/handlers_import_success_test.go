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

func TestHandleImportLayout_SuccessWithRealExport(t *testing.T) {
	setupTestDB(t)

	// Create source layout and entities
	src, err := db.CreateLayout("ImpSrcReal")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	_, err = db.CreatePlace(src.ID, "P1", "D")
	if err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}
	_, err = db.CreateTrain(src.ID, "SrcTrain")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}

	// Export via services exporter
	exporter := services.NewExporter()
	data, err := exporter.ExportLayout(services.ExportOptions{LayoutID: src.ID, IncludeTrains: true, IncludePlaces: true, Compress: false})
	if err != nil {
		t.Fatalf("ExportLayout failed: %v", err)
	}

	// Create target layout
	tgt, err := db.CreateLayout("ImpTgtReal")
	if err != nil {
		t.Fatalf("CreateLayout target failed: %v", err)
	}

	reqBody := map[string]interface{}{"data": data, "target_layout_id": tgt.ID, "conflict_resolution": "merge", "validate_integrity": false}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/import/layout", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleImportLayout).ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("expected 200 OK from import layout, got %d: %s", rr.Code, rr.Body.String())
	}

	// Parse result and assert success
	var out map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&out); err != nil {
		t.Fatalf("failed to decode import response: %v", err)
	}
	if s, ok := out["Success"].(bool); !ok || !s {
		t.Fatalf("expected Success=true in import result, got: %#v", out)
	}
}
