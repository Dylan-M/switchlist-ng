package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/dylanmyers/switchlist/src/internal/db"
	"github.com/dylanmyers/switchlist/src/internal/logger"
	"github.com/dylanmyers/switchlist/src/internal/models"
	"github.com/dylanmyers/switchlist/src/internal/services"
)

const PORT = 7713

func main() {
	logger.Info(fmt.Sprintf("Starting SwitchList backend server on port %d", PORT))

	// Initialize database
	if err := db.InitDatabase(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	logger.Info("Database initialized successfully")

	// Initialize services
	trainService := services.NewTrainService()
	industryService := services.NewIndustryService()

	// Register HTTP endpoints
	mux := http.NewServeMux()

	// Layout endpoints
	mux.HandleFunc("/api/layouts", handleGetLayouts)
	mux.HandleFunc("/api/layouts/create", handleCreateLayout)

	// Train endpoints
	mux.HandleFunc("/api/trains", handleGetTrains)
	mux.HandleFunc("/api/trains/create", handleCreateTrain)

	// Car endpoints
	mux.HandleFunc("/api/cars", handleGetCars)
	mux.HandleFunc("/api/cars/create", handleCreateCar)

	// Industry endpoints
	mux.HandleFunc("/api/industries", handleGetIndustries)

	// Algorithm endpoints
	mux.HandleFunc("/api/assign-cars", handleAssignCars(trainService))
	mux.HandleFunc("/api/generate-switch-list", handleGenerateSwitchList(trainService))

	// Health check
	mux.HandleFunc("/health", handleHealth)

	logger.Info(fmt.Sprintf("Server listening on http://localhost:%d", PORT))
	if err := http.ListenAndServe(fmt.Sprintf(":%d", PORT), mux); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

// Handlers
func handleGetLayouts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// TODO: Query database for layouts
	layouts := []models.Layout{}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(layouts)
}

func handleCreateLayout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	// TODO: Create layout in database
	layout := models.Layout{
		ID:          generateID(),
		Name:        req.Name,
		Description: req.Description,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(layout)
}

func handleGetTrains(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	layoutID := r.URL.Query().Get("layout_id")
	if layoutID == "" {
		http.Error(w, "layout_id required", http.StatusBadRequest)
		return
	}
	// TODO: Query database for trains
	trains := []models.Train{}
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
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	train := models.Train{
		ID:       generateID(),
		Name:     req.Name,
		LayoutID: req.LayoutID,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(train)
}

func handleGetCars(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	layoutID := r.URL.Query().Get("layout_id")
	if layoutID == "" {
		http.Error(w, "layout_id required", http.StatusBadRequest)
		return
	}
	// TODO: Query database for cars
	cars := []models.Car{}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cars)
}

func handleCreateCar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		LayoutID      string `json:"layout_id"`
		ReportingMark string `json:"reporting_mark"`
		CarNumber     string `json:"car_number"`
		CarType       string `json:"car_type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	car := models.Car{
		ID:            generateID(),
		ReportingMark: req.ReportingMark,
		CarNumber:     req.CarNumber,
		CarType:       req.CarType,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(car)
}

func handleGetIndustries(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	layoutID := r.URL.Query().Get("layout_id")
	if layoutID == "" {
		http.Error(w, "layout_id required", http.StatusBadRequest)
		return
	}
	// TODO: Query database for industries
	industries := []models.Industry{}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(industries)
}

func handleAssignCars(trainService *services.TrainService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			TrainID string   `json:"train_id"`
			CarIDs  []string `json:"car_ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		// TODO: Call trainService.AssignCars
		result := fmt.Sprintf("Assigned %d cars to train", len(req.CarIDs))
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"result": result})
	}
}

func handleGenerateSwitchList(trainService *services.TrainService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			TrainID string `json:"train_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		// TODO: Call trainService.GenerateSwitch and return base64-encoded result
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"data": ""})
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func generateID() string {
	return fmt.Sprintf("id_%d", db.NextID())
}
