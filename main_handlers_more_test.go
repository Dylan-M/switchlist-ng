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

func TestHandleHealth_OK(t *testing.T) {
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

func TestHandleCreateLayout_MethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/layouts/create", nil)
	w := httptest.NewRecorder()
	handleCreateLayout(w, req)

	res := w.Result()
	defer res.Body.Close()
	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 Method Not Allowed, got %d", res.StatusCode)
	}
}

func TestHandleAssignCars_InvalidBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/assign-cars", strings.NewReader("not-json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handleAssignCars(w, req)

	res := w.Result()
	defer res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for invalid JSON, got %d", res.StatusCode)
	}
}

func TestHandleGetTrains_Success(t *testing.T) {
	setupTestDB(t)

	// Create layout and a train
	layoutData := map[string]string{"name": "Layout For Trains"}
	body, _ := json.Marshal(layoutData)
	req, _ := http.NewRequest("POST", "/api/layouts/create", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleCreateLayout).ServeHTTP(rr, req)

	var layout map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&layout)
	layoutID := layout["id"].(string)

	// Create a train
	trainData := map[string]string{"layout_id": layoutID, "name": "Train1"}
	tb, _ := json.Marshal(trainData)
	req, _ = http.NewRequest("POST", "/api/trains/create", bytes.NewBuffer(tb))
	rr = httptest.NewRecorder()
	http.HandlerFunc(handleCreateTrain).ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("failed to create train: %d %s", rr.Code, rr.Body.String())
	}

	// Call get trains
	req, _ = http.NewRequest("GET", "/api/trains?layout_id="+layoutID, nil)
	rr = httptest.NewRecorder()
	http.HandlerFunc(handleGetTrains).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from get trains, got %d", rr.Code)
	}
}

func TestHandleGetIndustries_Success(t *testing.T) {
	setupTestDB(t)

	// Create layout and an industry
	layoutData := map[string]string{"name": "Layout For Industries"}
	body, _ := json.Marshal(layoutData)
	req, _ := http.NewRequest("POST", "/api/layouts/create", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleCreateLayout).ServeHTTP(rr, req)

	var layout map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&layout)
	layoutID := layout["id"].(string)

	// Create an industry via DB directly
	if _, err := db.CreateIndustry(layoutID, "Ind1", "I1"); err != nil {
		t.Fatalf("CreateIndustry failed: %v", err)
	}

	req, _ = http.NewRequest("GET", "/api/industries?layout_id="+layoutID, nil)
	rr = httptest.NewRecorder()
	http.HandlerFunc(handleGetIndustries).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from get industries, got %d", rr.Code)
	}
}
