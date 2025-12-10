package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// helper to perform a request against a handler
func doRequest(method, path string, payload interface{}, handler func(http.ResponseWriter, *http.Request)) (int, []byte) {
	var bodyReader io.Reader
	if payload != nil {
		b, _ := json.Marshal(payload)
		bodyReader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, bodyReader)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rr := httptest.NewRecorder()
	handler(rr, req)
	res := rr.Result()
	b, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return res.StatusCode, b
}

// reuse setupTestDB from main_test.go which configures HOME and initializes the DB

func TestHandleCreateLayout_GetLayouts_Health(t *testing.T) {
	setupTestDB(t)

	// create layout
	status, body := doRequest(http.MethodPost, "/api/layouts/create", map[string]string{"name": "HT1"}, handleCreateLayout)
	if status != http.StatusCreated {
		t.Fatalf("expected 201 creating layout, got %d, body: %s", status, string(body))
	}

	// get layouts
	status, body = doRequest(http.MethodGet, "/api/layouts", nil, handleGetLayouts)
	if status != http.StatusOK {
		t.Fatalf("expected 200 getting layouts, got %d, body: %s", status, string(body))
	}

	// health
	status, body = doRequest(http.MethodGet, "/health", nil, handleHealth)
	if status != http.StatusOK {
		t.Fatalf("expected 200 health, got %d, body: %s", status, string(body))
	}
}

func TestHandleCreateTrain_CreateCar_GetTrains_GetCars(t *testing.T) {
	setupTestDB(t)

	// create layout
	status, body := doRequest(http.MethodPost, "/api/layouts/create", map[string]string{"name": "L2"}, handleCreateLayout)
	if status != http.StatusCreated {
		t.Fatalf("create layout failed: %d %s", status, string(body))
	}
	var layoutResp struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &layoutResp); err != nil {
		t.Fatalf("unmarshal layout: %v", err)
	}

	// create train
	status, body = doRequest(http.MethodPost, "/api/trains/create", map[string]string{"layout_id": layoutResp.ID, "name": "TrainA"}, handleCreateTrain)
	if status != http.StatusCreated {
		t.Fatalf("create train failed: %d %s", status, string(body))
	}

	// create car
	status, body = doRequest(http.MethodPost, "/api/cars/create", map[string]string{"layout_id": layoutResp.ID, "number": "C1", "type": "boxcar", "owner": "ACME"}, handleCreateCar)
	if status != http.StatusCreated {
		t.Fatalf("create car failed: %d %s", status, string(body))
	}

	// get trains
	status, body = doRequest(http.MethodGet, "/api/trains?layout_id="+layoutResp.ID, nil, handleGetTrains)
	if status != http.StatusOK {
		t.Fatalf("get trains failed: %d %s", status, string(body))
	}

	// get cars
	status, body = doRequest(http.MethodGet, "/api/cars?layout_id="+layoutResp.ID, nil, handleGetCars)
	if status != http.StatusOK {
		t.Fatalf("get cars failed: %d %s", status, string(body))
	}
}

func TestMethodNotAllowedAndValidation(t *testing.T) {
	setupTestDB(t)

	// POST to GET-only endpoint
	status, _ := doRequest(http.MethodPost, "/api/layouts", nil, handleGetLayouts)
	if status != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for POST /api/layouts, got %d", status)
	}

	// missing layout_id on get trains
	status, _ = doRequest(http.MethodGet, "/api/trains", nil, handleGetTrains)
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing layout_id, got %d", status)
	}
}
