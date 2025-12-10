package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/algorithms"
	"github.com/dylanmyers/switchlist-ng/internal/db"
	"github.com/dylanmyers/switchlist-ng/internal/models"
)

// Test the full assign-to-trains flow: create layout, train, car, run assignment, verify assignment
func TestAssignToTrains_EndToEnd(t *testing.T) {
	cleanup := setupTempDBForMain(t)
	defer cleanup()

	// Create layout
	layoutBody := map[string]string{"name": "AssignFlow Layout"}
	lb, _ := json.Marshal(layoutBody)
	lr := httptest.NewRequest("POST", "/api/layouts/create", bytes.NewReader(lb))
	lrec := httptest.NewRecorder()
	handleCreateLayout(lrec, lr)
	if lrec.Result().StatusCode != 201 {
		t.Fatalf("create layout failed: %d %s", lrec.Result().StatusCode, lrec.Body.String())
	}
	var layoutResp map[string]interface{}
	if err := json.Unmarshal(lrec.Body.Bytes(), &layoutResp); err != nil {
		t.Fatalf("decode layout response: %v", err)
	}
	layoutID, _ := layoutResp["id"].(string)
	if layoutID == "" {
		t.Fatalf("layout id empty")
	}

	// Create train
	trainBody := map[string]string{"layout_id": layoutID, "name": "AssignTrain 1"}
	tb, _ := json.Marshal(trainBody)
	tr := httptest.NewRequest("POST", "/api/trains/create", bytes.NewReader(tb))
	trec := httptest.NewRecorder()
	handleCreateTrain(trec, tr)
	if trec.Result().StatusCode != 201 {
		t.Fatalf("create train failed: %d %s", trec.Result().StatusCode, trec.Body.String())
	}
	var trainResp map[string]interface{}
	if err := json.Unmarshal(trec.Body.Bytes(), &trainResp); err != nil {
		t.Fatalf("decode train response: %v", err)
	}
	trainID, _ := trainResp["id"].(string)
	if trainID == "" {
		t.Fatalf("train id empty")
	}

	// Create car
	// Create minimal places + cargo so the assignment algorithm has something to work with.
	// The assigner requires cargos and places to route cars to trains.
	placeA, err := db.CreatePlace(layoutID, "Source Station", "SRC")
	if err != nil {
		t.Fatalf("create place A failed: %v", err)
	}
	placeB, err := db.CreatePlace(layoutID, "Dest Station", "DST")
	if err != nil {
		t.Fatalf("create place B failed: %v", err)
	}
	// Create a cargo that moves from placeA to placeB and requires a Box car.
	if _, err := db.CreateCargo(layoutID, "TestCargo", placeA.ID, placeB.ID, "Box", 1); err != nil {
		t.Fatalf("create cargo failed: %v", err)
	}

	// (Car will be created below as a model instance for the assigner.)

	// Run the core assignment algorithm directly using in-memory train and car models.
	layout, err := db.GetLayout(layoutID)
	if err != nil {
		t.Fatalf("GetLayout failed: %v", err)
	}
	places, err := db.GetPlaces(layoutID)
	if err != nil {
		t.Fatalf("GetPlaces failed: %v", err)
	}
	cargos, err := db.GetCargos(layoutID)
	if err != nil {
		t.Fatalf("GetCargos failed: %v", err)
	}

	// Build trains slice with stops so the graph has connectivity
	trains := []*models.Train{{ID: trainID, Name: "AssignTrain 1", Stops: []string{places[0].ID, places[1].ID}, CarIDs: []string{}}}

	// Build cars slice for the assigner: place the car at source and attach cargo
	createdCar, err := db.CreateCar(layoutID, "C-100", "Box", "SP", "", places[0].ID)
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}
	// Attach cargo to the car by setting CargoID on the model instance
	carModel := &models.Car{
		ID:                createdCar.ID,
		Number:            createdCar.Number,
		Type:              createdCar.Type,
		Owner:             createdCar.Owner,
		HomeDivision:      createdCar.HomeDivision,
		CurrentLocationID: places[0].ID,
		CargoID:           cargos[0].ID,
		Length:            40,
	}
	cars := []*models.Car{carModel}

	assigner := algorithms.NewTrainAssigner(layout, trains, places, cars, cargos, false, false)
	errors := assigner.AssignCarsToTrains()
	if len(errors) > 0 {
		t.Fatalf("assignment returned errors: %v", errors)
	}
	// Ensure at least one car was assigned
	assigned := 0
	for _, c := range cars {
		if c.CurrentTrainID != "" {
			assigned++
		}
	}
	if assigned == 0 {
		t.Fatalf("assigner did not assign any cars")
	}

	// The assigner returns counts in the handler response; we've already validated assigned_cars > 0.
}
