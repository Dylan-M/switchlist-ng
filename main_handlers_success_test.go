package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

func TestCreateCar_Success(t *testing.T) {
	setupTestDB(t)

	// Create layout first
	layoutData := map[string]string{"name": "Test Layout"}
	body, _ := json.Marshal(layoutData)
	req, _ := http.NewRequest("POST", "/api/layouts/create", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleCreateLayout).ServeHTTP(rr, req)

	var layout map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&layout)
	layoutID := layout["id"].(string)

	// Create a car
	carData := map[string]string{
		"layout_id":   layoutID,
		"number":      "C100",
		"type":        "Box",
		"owner":       "O",
		"home":        "H",
		"industry_id": "",
	}
	body, _ = json.Marshal(carData)
	req, _ = http.NewRequest("POST", "/api/cars/create", bytes.NewBuffer(body))
	rr = httptest.NewRecorder()
	http.HandlerFunc(handleCreateCar).ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Fatalf("expected status 201 Created, got %d", status)
	}

	var car map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&car); err != nil {
		t.Fatalf("failed to decode car response: %v", err)
	}
	if car["number"] != "C100" {
		t.Fatalf("unexpected car number: %v", car["number"])
	}

	// Verify car exists in DB via service
	_, err := db.GetCar(car["id"].(string))
	if err != nil {
		t.Fatalf("expected created car in DB, got error: %v", err)
	}
}

func TestHandleAssignToTrains_BasicResponse(t *testing.T) {
	setupTestDB(t)

	// Create layout and minimal entities
	l, err := db.CreateLayout("assign-layout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	// Create two places (stations)
	p1, _ := db.CreatePlace(l.ID, "S1", "D")
	p2, _ := db.CreatePlace(l.ID, "S2", "D")

	// Create a train (stops are not stored in DB rows; algorithms use trains passed in memory)
	_, _ = db.CreateTrain(l.ID, "T1")

	// Create a car and cargo; these will be loaded by assignment service
	_, _ = db.CreateCar(l.ID, "C1", "Box", "O", "H", p1.ID)
	_, _ = db.CreateCargo(l.ID, "Cargo1", p1.ID, p2.ID, "Box", 1)

	// Call handler
	reqBody := map[string]interface{}{"layout_id": l.ID, "respect_siding_lengths": false, "assign_doors": false}
	b, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest("POST", "/api/assignment/assign-to-trains", bytes.NewBuffer(b))
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleAssignToTrains).ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", status)
	}

	var res map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&res); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if _, ok := res["total_cars"]; !ok {
		t.Fatalf("expected total_cars in response, got: %v", res)
	}
}
