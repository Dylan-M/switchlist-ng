package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/dylanmyers/switchlist/internal/db"
	"github.com/dylanmyers/switchlist/internal/logger"
	"github.com/dylanmyers/switchlist/internal/services"
)

const port = 7713

var (
	layoutService     *services.LayoutService
	trainService      *services.TrainService
	carService        *services.CarService
	industryService   *services.IndustryService
	assignmentService *services.AssignmentService
)

func init() {
	layoutService = services.NewLayoutService()
	trainService = services.NewTrainService()
	carService = services.NewCarService()
	industryService = services.NewIndustryService()
	assignmentService = services.NewAssignmentService()
}

func main() {
	// Initialize logger
	logger.Info("Starting SwitchList backend server")

	// Initialize database
	if err := db.InitDatabase(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	logger.Info("Database initialized successfully")

	// Setup HTTP routes
	http.HandleFunc("/api/layouts", handleGetLayouts)
	http.HandleFunc("/api/layouts/create", handleCreateLayout)
	http.HandleFunc("/api/trains", handleGetTrains)
	http.HandleFunc("/api/trains/create", handleCreateTrain)
	http.HandleFunc("/api/cars", handleGetCars)
	http.HandleFunc("/api/cars/create", handleCreateCar)
	http.HandleFunc("/api/industries", handleGetIndustries)
	http.HandleFunc("/api/assign-cars", handleAssignCars)
	http.HandleFunc("/api/generate-switch-list", handleGenerateSwitchList)
	// New Phase 6 endpoints
	http.HandleFunc("/api/assignment/assign-to-trains", handleAssignToTrains)
	http.HandleFunc("/api/assignment/generate-cargos", handleGenerateCargos)
	http.HandleFunc("/api/assignment/validate-layout", handleValidateLayout)
	http.HandleFunc("/health", handleHealth)

	// Start server on all interfaces
	addr := fmt.Sprintf("0.0.0.0:%d", port)
	logger.Info(fmt.Sprintf("Starting HTTP server on %s", addr))

	if err := http.ListenAndServe(addr, nil); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}
}

// Handler functions

func handleGetLayouts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	layouts, err := layoutService.GetAllLayouts()
	if err != nil {
		http.Error(w, fmt.Sprintf("Error getting layouts: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(layouts)
}

func handleCreateLayout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	layout, err := layoutService.CreateLayout(req.Name)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error creating layout: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(layout)
}

func handleGetTrains(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	layoutID := r.URL.Query().Get("layout_id")
	if layoutID == "" {
		http.Error(w, "layout_id query parameter required", http.StatusBadRequest)
		return
	}

	trains, err := trainService.GetTrains(layoutID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error getting trains: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trains)
}

func handleCreateTrain(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		LayoutID string `json:"layout_id"`
		Name     string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	train, err := trainService.CreateTrain(req.LayoutID, req.Name)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error creating train: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(train)
}

func handleGetCars(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	layoutID := r.URL.Query().Get("layout_id")
	if layoutID == "" {
		http.Error(w, "layout_id query parameter required", http.StatusBadRequest)
		return
	}

	cars, err := carService.GetCars(layoutID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error getting cars: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cars)
}

func handleCreateCar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Number     string `json:"number"`
		Type       string `json:"type"`
		Owner      string `json:"owner"`
		Home       string `json:"home"`
		IndustryID string `json:"industry_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	car, err := carService.CreateCar(req.Number, req.Type, req.Owner, req.Home, req.IndustryID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error creating car: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(car)
}

func handleGetIndustries(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	layoutID := r.URL.Query().Get("layout_id")
	if layoutID == "" {
		http.Error(w, "layout_id query parameter required", http.StatusBadRequest)
		return
	}

	industries, err := industryService.GetIndustries(layoutID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error getting industries: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(industries)
}

func handleAssignCars(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		TrainID string   `json:"train_id"`
		CarIDs  []string `json:"car_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err := trainService.AssignCars(req.TrainID, req.CarIDs)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error assigning cars: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": fmt.Sprintf("Assigned %d cars to train", len(req.CarIDs)),
	})
}

func handleGenerateSwitchList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		TrainID string `json:"train_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	data, err := trainService.GenerateSwitch(req.TrainID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error generating switch list: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(data)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
	})
}

// Phase 6 Algorithm Endpoints

func handleAssignToTrains(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		LayoutID             string `json:"layout_id"`
		RespectSidingLengths bool   `json:"respect_siding_lengths"`
		AssignDoors          bool   `json:"assign_doors"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	result, err := assignmentService.AssignCarsToTrains(req.LayoutID, req.RespectSidingLengths, req.AssignDoors)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error assigning cars: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

func handleGenerateCargos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		LayoutID   string `json:"layout_id"`
		LoadsToAdd int    `json:"loads_to_add"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	result, err := assignmentService.GenerateCargos(req.LayoutID, req.LoadsToAdd)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error generating cargos: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

func handleValidateLayout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	layoutID := r.URL.Query().Get("layout_id")
	if layoutID == "" && r.Method == http.MethodPost {
		var req struct {
			LayoutID string `json:"layout_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		layoutID = req.LayoutID
	}

	if layoutID == "" {
		http.Error(w, "layout_id query parameter or body field required", http.StatusBadRequest)
		return
	}

	result, err := assignmentService.ValidateLayout(layoutID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error validating layout: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
