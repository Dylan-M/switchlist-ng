package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

// Step describes a single HTTP handler call within a scenario.
type Step struct {
	Name         string
	Method       string
	Path         string
	PayloadFunc  func(ctx map[string]string) interface{}
	Handler      func(http.ResponseWriter, *http.Request)
	ExpectStatus int
	// SaveField extracts a top-level JSON field from the response and stores it into ctx
	SaveField string
}

// Scenario is a series of steps to run in order.
type Scenario struct {
	Name  string
	Steps []Step
}

// runScenarios initializes a fresh DB (in a temp HOME) and runs each scenario.
func runScenarios(t *testing.T, scenarios []Scenario) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	if err := db.InitDatabase(); err != nil {
		t.Fatalf("InitDatabase failed: %v", err)
	}
	defer db.Close()

	// helper to perform a request against a handler
	doRequest := func(method, path string, payload interface{}, handler func(http.ResponseWriter, *http.Request)) (int, []byte) {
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

	for _, sc := range scenarios {
		t.Run(sc.Name, func(t *testing.T) {
			ctx := map[string]string{}
			for i, step := range sc.Steps {
				var payload interface{}
				if step.PayloadFunc != nil {
					payload = step.PayloadFunc(ctx)
				}
				status, body := doRequest(step.Method, step.Path, payload, step.Handler)
				if status != step.ExpectStatus {
					t.Fatalf("step %d (%s) expected status %d, got %d, body: %s", i, step.Name, step.ExpectStatus, status, string(body))
				}
				if step.SaveField != "" {
					var parsed map[string]interface{}
					if err := json.Unmarshal(body, &parsed); err != nil {
						t.Fatalf("step %d (%s) failed to parse json: %v, body: %s", i, step.Name, err, string(body))
					}
					// Try to save under the explicit SaveField; if server returns "id", use that as fallback.
					if v, ok := parsed[step.SaveField]; ok {
						switch vv := v.(type) {
						case string:
							ctx[step.SaveField] = vv
						default:
							ctx[step.SaveField] = fmt.Sprintf("%v", vv)
						}
					} else if v, ok := parsed["id"]; ok {
						// common case: server returns {"id": "..."}
						switch vv := v.(type) {
						case string:
							ctx[step.SaveField] = vv
						default:
							ctx[step.SaveField] = fmt.Sprintf("%v", vv)
						}
					} else {
						t.Fatalf("step %d (%s) did not contain field %s or id; body: %s", i, step.Name, step.SaveField, string(body))
					}
				}
			}
		})
	}
}

// TestIntegration_Scenarios runs a variety of realistic and edge-case scenarios
// using a table-driven approach. This produces compact, maintainable tests
// and makes it easy to add new flows.
func TestIntegration_Scenarios(t *testing.T) {
	scenarios := []Scenario{
		{
			Name: "CreateAndAssign",
			Steps: []Step{
				{
					Name:         "CreateLayout",
					Method:       http.MethodPost,
					Path:         "/api/layouts/create",
					PayloadFunc:  func(ctx map[string]string) interface{} { return map[string]string{"name": "TestLayout"} },
					Handler:      handleCreateLayout,
					ExpectStatus: http.StatusCreated,
					SaveField:    "layout_id",
				},
				{
					Name:   "CreateTrain",
					Method: http.MethodPost,
					Path:   "/api/trains/create",
					PayloadFunc: func(ctx map[string]string) interface{} {
						return map[string]string{"layout_id": ctx["layout_id"], "name": "T1"}
					},
					Handler:      handleCreateTrain,
					ExpectStatus: http.StatusCreated,
					SaveField:    "train_id",
				},
				{
					Name:   "CreateCar",
					Method: http.MethodPost,
					Path:   "/api/cars/create",
					PayloadFunc: func(ctx map[string]string) interface{} {
						return map[string]string{"layout_id": ctx["layout_id"], "number": "C100", "type": "boxcar", "owner": "ACME"}
					},
					Handler:      handleCreateCar,
					ExpectStatus: http.StatusCreated,
					SaveField:    "car_id",
				},
				{
					Name:   "AssignCar",
					Method: http.MethodPost,
					Path:   "/api/assign-cars",
					PayloadFunc: func(ctx map[string]string) interface{} {
						return map[string]interface{}{"train_id": ctx["train_id"], "car_ids": []string{ctx["car_id"]}}
					},
					Handler:      handleAssignCars,
					ExpectStatus: http.StatusOK,
				},
			},
		},
		{
			Name: "HealthAndValidation",
			Steps: []Step{
				{
					Name:         "HealthCheck",
					Method:       http.MethodGet,
					Path:         "/health",
					PayloadFunc:  nil,
					Handler:      handleHealth,
					ExpectStatus: http.StatusOK,
					SaveField:    "status",
				},
				{
					Name:         "GetTrainsMissingLayoutID",
					Method:       http.MethodGet,
					Path:         "/api/trains",
					PayloadFunc:  nil,
					Handler:      handleGetTrains,
					ExpectStatus: http.StatusBadRequest,
				},
			},
		},
		{
			Name: "AssignNonExistentCar",
			Steps: []Step{
				{
					Name:         "CreateLayout",
					Method:       http.MethodPost,
					Path:         "/api/layouts/create",
					PayloadFunc:  func(ctx map[string]string) interface{} { return map[string]string{"name": "Layout2"} },
					Handler:      handleCreateLayout,
					ExpectStatus: http.StatusCreated,
					SaveField:    "layout_id",
				},
				{
					Name:   "CreateTrain",
					Method: http.MethodPost,
					Path:   "/api/trains/create",
					PayloadFunc: func(ctx map[string]string) interface{} {
						return map[string]string{"layout_id": ctx["layout_id"], "name": "T2"}
					},
					Handler:      handleCreateTrain,
					ExpectStatus: http.StatusCreated,
					SaveField:    "train_id",
				},
				{
					Name:   "AssignNonexistentCar",
					Method: http.MethodPost,
					Path:   "/api/assign-cars",
					PayloadFunc: func(ctx map[string]string) interface{} {
						return map[string]interface{}{"train_id": ctx["train_id"], "car_ids": []string{"no-such-car"}}
					},
					Handler: handleAssignCars,
					// service should return an error for unknown car -> 500
					ExpectStatus: http.StatusInternalServerError,
				},
			},
		},
		{
			Name: "MethodNotAllowed",
			Steps: []Step{
				{
					Name:         "PostToGetOnlyEndpoint",
					Method:       http.MethodPost,
					Path:         "/api/layouts",
					PayloadFunc:  func(ctx map[string]string) interface{} { return nil },
					Handler:      handleGetLayouts,
					ExpectStatus: http.StatusMethodNotAllowed,
				},
			},
		},
	}

	runScenarios(t, scenarios)
}
