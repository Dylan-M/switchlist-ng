package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

// setupTestDBForYAML tests keeps tests self-contained
func setupTestDBForYAML(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	t.Cleanup(func() { os.Setenv("HOME", oldHome) })

	if err := db.InitDatabase(); err != nil {
		t.Fatalf("failed to init test db: %v", err)
	}
	t.Cleanup(func() { db.Close(); os.Remove(filepath.Join(tmpDir, "switchlist-ng.db")) })
}

func TestHandleCreateTrain_YAML(t *testing.T) {
	setupTestDBForYAML(t)

	layout, err := db.CreateLayout("YAMLTrainLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	// go-backend handlers expect JSON bodies; send JSON here
	reqBody := map[string]string{"layout_id": layout.ID, "name": "YAML Train"}
	jb, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/trains/create", bytes.NewReader(jb))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleCreateTrain).ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d, body: %s", rr.Code, rr.Body.String())
	}

	var resp map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["name"] != "YAML Train" {
		t.Fatalf("unexpected train name: %#v", resp)
	}
}

func TestHandleCreateCar_YAML(t *testing.T) {
	setupTestDBForYAML(t)

	layout, err := db.CreateLayout("YAMLCarLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	carReq := map[string]string{"layout_id": layout.ID, "number": "C-01", "type": "Boxcar", "owner": "ACME", "home": "Depot"}
	cb, _ := json.Marshal(carReq)
	req := httptest.NewRequest("POST", "/api/cars/create", bytes.NewReader(cb))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleCreateCar).ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for car, got %d, body: %s", rr.Code, rr.Body.String())
	}
}
