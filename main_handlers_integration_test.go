package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

// setupTempDBForMain creates a temporary HOME and initializes the DB there for handlers tests.
func setupTempDBForMain(t *testing.T) func() {
	t.Helper()
	tmp := t.TempDir()
	origHome := os.Getenv("HOME")
	if err := os.Setenv("HOME", tmp); err != nil {
		t.Fatalf("failed to set HOME: %v", err)
	}

	if err := db.InitDatabase(); err != nil {
		t.Fatalf("InitDatabase failed: %v", err)
	}

	return func() {
		_ = db.Close()
		_ = os.Setenv("HOME", origHome)
		_ = os.Remove(filepath.Join(tmp, ".switchlist-ng", "switchlist-ng.db"))
	}
}

func TestCreateLayoutCreateTrainCreateCarAndAssignHandlers(t *testing.T) {
	cleanup := setupTempDBForMain(t)
	defer cleanup()

	// Create layout
	body := map[string]string{"name": "Integration Layout"}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/api/layouts/create", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	handleCreateLayout(rr, req)
	if rr.Result().StatusCode != 201 {
		t.Fatalf("expected 201 Created from create layout, got %d: %s", rr.Result().StatusCode, rr.Body.String())
	}
	var layoutResp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &layoutResp); err != nil {
		t.Fatalf("failed to decode layout response: %v", err)
	}
	layoutID, _ := layoutResp["id"].(string)
	if layoutID == "" {
		t.Fatalf("layout id empty in response")
	}

	// Create train
	trainReq := map[string]string{"layout_id": layoutID, "name": "Local 1"}
	tb, _ := json.Marshal(trainReq)
	tr := httptest.NewRequest("POST", "/api/trains/create", bytes.NewReader(tb))
	trr := httptest.NewRecorder()
	handleCreateTrain(trr, tr)
	if trr.Result().StatusCode != 201 {
		t.Fatalf("expected 201 Created from create train, got %d: %s", trr.Result().StatusCode, trr.Body.String())
	}
	var trainResp map[string]interface{}
	if err := json.Unmarshal(trr.Body.Bytes(), &trainResp); err != nil {
		t.Fatalf("failed to decode train response: %v", err)
	}
	trainID, _ := trainResp["id"].(string)
	if trainID == "" {
		t.Fatalf("train id empty in response")
	}

	// Create car
	carReq := map[string]interface{}{"layout_id": layoutID, "number": "SP 1000", "type": "Box", "owner": "SP", "home": "SP", "industry_id": ""}
	cb, _ := json.Marshal(carReq)
	cr := httptest.NewRequest("POST", "/api/cars/create", bytes.NewReader(cb))
	crr := httptest.NewRecorder()
	handleCreateCar(crr, cr)
	if crr.Result().StatusCode != 201 {
		t.Fatalf("expected 201 Created from create car, got %d: %s", crr.Result().StatusCode, crr.Body.String())
	}
	var carResp map[string]interface{}
	if err := json.Unmarshal(crr.Body.Bytes(), &carResp); err != nil {
		t.Fatalf("failed to decode car response: %v", err)
	}
	carID, _ := carResp["id"].(string)
	if carID == "" {
		t.Fatalf("car id empty in response")
	}

	// Assign car to train via handler
	assignReq := map[string]interface{}{"train_id": trainID, "car_ids": []string{carID}}
	ab, _ := json.Marshal(assignReq)
	ar := httptest.NewRequest("POST", "/api/assign-cars", bytes.NewReader(ab))
	arr := httptest.NewRecorder()
	handleAssignCars(arr, ar)
	if arr.Result().StatusCode != 200 {
		t.Fatalf("expected 200 OK from assign cars, got %d: %s", arr.Result().StatusCode, arr.Body.String())
	}

	// Verify train has the car via GetTrains handler
	getReq := httptest.NewRequest("GET", "/api/trains?layout_id="+layoutID, nil)
	getRec := httptest.NewRecorder()
	handleGetTrains(getRec, getReq)
	if getRec.Result().StatusCode != 200 {
		t.Fatalf("expected 200 OK from get trains, got %d: %s", getRec.Result().StatusCode, getRec.Body.String())
	}
	var trains []map[string]interface{}
	if err := json.Unmarshal(getRec.Body.Bytes(), &trains); err != nil {
		t.Fatalf("failed to decode trains list: %v", err)
	}
	found := false
	for _, trn := range trains {
		if id, _ := trn["id"].(string); id == trainID {
			if carIDs, ok := trn["car_ids"].([]interface{}); ok && len(carIDs) > 0 {
				if cid, _ := carIDs[0].(string); cid == carID {
					found = true
				}
			}
		}
	}
	if !found {
		t.Fatalf("assigned car not present on train in GetTrains output")
	}
}

func TestHealthHandler(t *testing.T) {
	cleanup := setupTempDBForMain(t)
	defer cleanup()

	req := httptest.NewRequest("GET", "/health", nil)
	rr := httptest.NewRecorder()
	handleHealth(rr, req)
	if rr.Result().StatusCode != 200 {
		t.Fatalf("expected 200 OK from health, got %d", rr.Result().StatusCode)
	}
	// Body should contain JSON with status: healthy
	data, _ := io.ReadAll(rr.Body)
	if !bytes.Contains(data, []byte("healthy")) {
		t.Fatalf("health response missing 'healthy': %s", string(data))
	}
}
