package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

func TestHandleImportLayout_Success(t *testing.T) {
	setupTestDB(t)

	src, err := db.CreateLayout("src")
	if err != nil {
		t.Fatalf("CreateLayout src failed: %v", err)
	}
	if _, err := db.CreatePlace(src.ID, "P1", "D1"); err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}

	// Construct minimal valid export YAML payload
	yaml := []byte("version: \"1.0\"\nlayout_id: \"src\"\nlayout_name: \"src\"\n")
	data := yaml

	tgt, err := db.CreateLayout("tgt")
	if err != nil {
		t.Fatalf("CreateLayout tgt failed: %v", err)
	}

	payload := map[string]interface{}{
		"data":                data,
		"target_layout_id":    tgt.ID,
		"conflict_resolution": "merge",
		"validate_integrity":  false,
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/api/import/layout", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleImportLayout).ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("expected 200 OK from import handler, got %d, body: %s", rr.Code, rr.Body.String())
	}
}
