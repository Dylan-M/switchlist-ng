package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

// TestHandleAssignCars_Success creates a layout, train and car, then assigns the car to the train
func TestHandleAssignCars_Success(t *testing.T) {
	setupTestDB(t)

	// create layout
	layoutBody := map[string]string{"name": "Assign Layout"}
	lb, _ := json.Marshal(layoutBody)
	r1, _ := http.NewRequest("POST", "/api/layouts/create", bytes.NewBuffer(lb))
	rr1 := httptest.NewRecorder()
	http.HandlerFunc(handleCreateLayout).ServeHTTP(rr1, r1)
	if rr1.Code != http.StatusCreated {
		t.Fatalf("create layout failed: code=%d body=%s", rr1.Code, rr1.Body.String())
	}
	var layout map[string]interface{}
	if err := json.NewDecoder(rr1.Body).Decode(&layout); err != nil {
		t.Fatalf("decode layout failed: %v", err)
	}
	layoutID := layout["id"].(string)

	// create train
	trainBody := map[string]string{"layout_id": layoutID, "name": "Assign Train"}
	tb, _ := json.Marshal(trainBody)
	r2, _ := http.NewRequest("POST", "/api/trains/create", bytes.NewBuffer(tb))
	rr2 := httptest.NewRecorder()
	http.HandlerFunc(handleCreateTrain).ServeHTTP(rr2, r2)
	if rr2.Code != http.StatusCreated {
		t.Fatalf("create train failed: code=%d body=%s", rr2.Code, rr2.Body.String())
	}
	var train map[string]interface{}
	if err := json.NewDecoder(rr2.Body).Decode(&train); err != nil {
		t.Fatalf("decode train failed: %v", err)
	}
	trainID := train["id"].(string)

	// create car
	carBody := map[string]string{"layout_id": layoutID, "number": "C1", "type": "Boxcar", "owner": "ACME", "home": "Yard"}
	cb, _ := json.Marshal(carBody)
	r3, _ := http.NewRequest("POST", "/api/cars/create", bytes.NewBuffer(cb))
	rr3 := httptest.NewRecorder()
	http.HandlerFunc(handleCreateCar).ServeHTTP(rr3, r3)
	if rr3.Code != http.StatusCreated {
		t.Fatalf("create car failed: code=%d body=%s", rr3.Code, rr3.Body.String())
	}
	var car map[string]interface{}
	if err := json.NewDecoder(rr3.Body).Decode(&car); err != nil {
		t.Fatalf("decode car failed: %v", err)
	}
	carID := car["id"].(string)

	// assign car to train
	assignReq := map[string]interface{}{"train_id": trainID, "car_ids": []string{carID}}
	ab, _ := json.Marshal(assignReq)
	r4, _ := http.NewRequest("POST", "/api/assign-cars", bytes.NewBuffer(ab))
	rr4 := httptest.NewRecorder()
	http.HandlerFunc(handleAssignCars).ServeHTTP(rr4, r4)
	if rr4.Code != http.StatusOK {
		t.Fatalf("assign cars failed: code=%d body=%s", rr4.Code, rr4.Body.String())
	}

	// verify via DB that the car was associated with the train via train_cars
	tr, err := db.GetTrain(trainID)
	if err != nil {
		t.Fatalf("db.GetTrain failed: %v", err)
	}
	var found bool
	for _, id := range tr.CarIDs {
		if id == carID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected car %s to be associated with train %s, train car list: %v", carID, trainID, tr.CarIDs)
	}
}
