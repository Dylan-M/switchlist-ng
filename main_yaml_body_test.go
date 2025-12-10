package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
	"github.com/dylanmyers/switchlist-ng/internal/services"
)

// setupTestDBYaml mirrors setupTestDB but reinitializes package services
func setupTestDBYaml(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := getAndSetHome(tmpDir)
	t.Cleanup(func() { restoreHome(oldHome) })

	if err := db.InitDatabase(); err != nil {
		t.Fatalf("failed to init db: %v", err)
	}

	// Recreate package-level services to ensure they use test DB environment
	layoutService = services.NewLayoutService()
	trainService = services.NewTrainService()
	carService = services.NewCarService()
	industryService = services.NewIndustryService()
	assignmentService = services.NewAssignmentService()

	t.Cleanup(func() { db.Close() })
}

func getAndSetHome(tmp string) string {
	old := os.Getenv("HOME")
	os.Setenv("HOME", tmp)
	return old
}

func restoreHome(old string) {
	if old == "" {
		os.Unsetenv("HOME")
	} else {
		os.Setenv("HOME", old)
	}
}

// TestCreateLayout_YAML ensures handler accepts YAML body for creating layouts
func TestCreateLayout_YAML(t *testing.T) {
	setupTestDBYaml(t)

	// YAML body (simple key: value)
	yamlBody := []byte("name: YAML Layout\n")

	req, err := http.NewRequest("POST", "/api/layouts/create", bytes.NewBuffer(yamlBody))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	http.HandlerFunc(handleCreateLayout).ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d, body: %s", rr.Code, rr.Body.String())
	}

	var layout map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&layout); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if layout["name"] != "YAML Layout" {
		t.Fatalf("expected layout name YAML Layout, got %v", layout["name"])
	}
}

// TestCreateTrain_YAML ensures handler accepts YAML body for creating trains
func TestCreateTrain_YAML(t *testing.T) {
	setupTestDBYaml(t)

	// Create layout first via JSON (reuse existing tested path)
	layoutReq := map[string]string{"name": "For Train"}
	b, _ := json.Marshal(layoutReq)
	r1, _ := http.NewRequest("POST", "/api/layouts/create", bytes.NewBuffer(b))
	rr1 := httptest.NewRecorder()
	http.HandlerFunc(handleCreateLayout).ServeHTTP(rr1, r1)
	var layout map[string]interface{}
	if err := json.NewDecoder(rr1.Body).Decode(&layout); err != nil {
		t.Fatalf("failed to decode created layout: %v", err)
	}
	layoutID := layout["id"]

	// Now create train using YAML body
	yamlTrain := []byte("layout_id: " + toStr(layoutID) + "\nname: YAML Train\n")
	r2, _ := http.NewRequest("POST", "/api/trains/create", bytes.NewBuffer(yamlTrain))
	rr2 := httptest.NewRecorder()
	http.HandlerFunc(handleCreateTrain).ServeHTTP(rr2, r2)
	if rr2.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for train, got %d, body: %s", rr2.Code, rr2.Body.String())
	}
}

// minimal helpers
func toStr(v interface{}) string { return fmt.Sprintf("%v", v) }
