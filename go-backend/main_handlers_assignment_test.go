package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

func TestHandleAssignToTrains_Succeeds(t *testing.T) {
	setupTestDB(t)

	// Create layout, places, trains, cars, cargos
	layout, err := db.CreateLayout("AssignLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	p1, err := db.CreatePlace(layout.ID, "A", "D")
	if err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}
	p2, err := db.CreatePlace(layout.ID, "B", "D")
	if err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}
	tr, err := db.CreateTrain(layout.ID, "Tr1")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}
	_, err = db.CreateCar(layout.ID, "100", "box", "Owner", "home", p1.ID)
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}
	_, err = db.CreateCargo(layout.ID, "LoadX", p1.ID, p2.ID, "box", 1)
	if err != nil {
		t.Fatalf("CreateCargo failed: %v", err)
	}

	// Call handler
	reqBody := map[string]interface{}{"layout_id": layout.ID, "respect_siding_lengths": false, "assign_doors": false}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/assignment/assign-to-trains", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleAssignToTrains).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from assign-to-trains, got %d: %s", rr.Code, rr.Body.String())
	}
	var out map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&out); err != nil {
		t.Fatalf("failed to decode assign result: %v", err)
	}
	if _, ok := out["total_cars"]; !ok {
		t.Fatalf("assign result missing total_cars: %#v", out)
	}
	_ = tr
}

func TestHandleGenerateCargos_Succeeds(t *testing.T) {
	setupTestDB(t)

	layout, err := db.CreateLayout("GenerateCargoLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	place, err := db.CreatePlace(layout.ID, "Depot", "D")
	if err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}
	_, err = db.CreateCar(layout.ID, "C100", "box", "Owner", "home", place.ID)
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}
	_, err = db.CreateCargo(layout.ID, "Cargo1", place.ID, place.ID, "box", 2)
	if err != nil {
		t.Fatalf("CreateCargo failed: %v", err)
	}

	reqBody := map[string]interface{}{"layout_id": layout.ID, "loads_to_add": 1}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/assignment/generate-cargos", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleGenerateCargos).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from generate-cargos, got %d: %s", rr.Code, rr.Body.String())
	}
	var out map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&out); err != nil {
		t.Fatalf("failed to decode generate-cargos response: %v", err)
	}
	if _, ok := out["loaded_cars"]; !ok {
		t.Fatalf("generate-cargos response missing loaded_cars: %#v", out)
	}
}

func TestHandleValidateLayout_POST(t *testing.T) {
	setupTestDB(t)

	// Create an empty layout to trigger validation issues
	layout, err := db.CreateLayout("ValidateLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	reqBody := map[string]interface{}{"layout_id": layout.ID}
	b, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/assignment/validate-layout", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleValidateLayout).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from validate-layout, got %d: %s", rr.Code, rr.Body.String())
	}
	var out map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&out); err != nil {
		t.Fatalf("failed to decode validate-layout response: %v", err)
	}
	if isValid, ok := out["is_valid"].(bool); !ok {
		t.Fatalf("validate-layout response missing is_valid: %#v", out)
	} else if isValid {
		t.Fatalf("expected layout to be invalid for empty layout, got is_valid=true")
	}
}
