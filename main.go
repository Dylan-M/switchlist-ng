package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/dylanmyers/switchlist-ng/internal/db"
	"github.com/dylanmyers/switchlist-ng/internal/logger"
	"github.com/dylanmyers/switchlist-ng/internal/services"
	"gopkg.in/yaml.v3"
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
	logger.Info("Starting SwitchList-NG application")

	// Test mode shortcut: when running tests we may not want to start servers.
	// Setting SWITCHLIST_TEST_MODE=true will initialize DB and exit quickly
	// which allows tests to exercise main() without blocking.
	if os.Getenv("SWITCHLIST_TEST_MODE") == "true" {
		if err := db.InitDatabase(); err != nil {
			log.Fatalf("Failed to initialize database: %v", err)
		}
		db.Close()
		logger.Info("Exiting early due to SWITCHLIST_TEST_MODE")
		return
	}

	// Initialize database
	if err := db.InitDatabase(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	logger.Info("Database initialized successfully")

	// Start HTTP API server in a goroutine
	go startAPIServer()

	// Start Fyne GUI (blocks until window is closed)
	startFyneUI()
}

// startFyneUI is declared in either ui.go (production) or ui_stub.go (testing)
// depending on the build tag

// startAPIServer runs the REST API on port 7713
func startAPIServer() {
	// Setup HTTP API routes
	http.HandleFunc("/api/layouts", handleGetLayouts)
	http.HandleFunc("/api/layouts/create", handleCreateLayout)
	http.HandleFunc("/api/trains", handleGetTrains)
	http.HandleFunc("/api/trains/create", handleCreateTrain)
	http.HandleFunc("/api/cars", handleGetCars)
	http.HandleFunc("/api/cars/create", handleCreateCar)
	http.HandleFunc("/api/industries", handleGetIndustries)
	http.HandleFunc("/api/assign-cars", handleAssignCars)
	http.HandleFunc("/api/generate-switch-list", handleGenerateSwitchList-NG)
	http.HandleFunc("/api/assignment/assign-to-trains", handleAssignToTrains)
	http.HandleFunc("/api/assignment/generate-cargos", handleGenerateCargos)
	http.HandleFunc("/api/assignment/validate-layout", handleValidateLayout)
	http.HandleFunc("/api/export/layout", handleExportLayout)
	http.HandleFunc("/api/import/layout", handleImportLayout)
	http.HandleFunc("/api/export/stats", handleExportStats)
	http.HandleFunc("/health", handleHealth)

	// Serve React frontend from ./dist directory if it exists
	// This allows access to the web UI from http://localhost:7713
	logger.Info("Attempting to serve React frontend from ./dist")
	http.Handle("/", http.FileServer(http.Dir("./dist")))

	// Start server on all interfaces
	addr := fmt.Sprintf("0.0.0.0:%d", port)
	logger.Info(fmt.Sprintf("Starting HTTP API server on %s", addr))
	logger.Info(fmt.Sprintf("Access the web UI at http://localhost:%d", port))

	// In tests we may want to register handlers but not actually listen.
	if os.Getenv("SWITCHLIST_NO_LISTEN") == "true" {
		logger.Info("SWITCHLIST_NO_LISTEN set; skipping ListenAndServe")
		return
	}

	if err := http.ListenAndServe(addr, nil); err != nil && err != http.ErrServerClosed {
		log.Fatalf("HTTP Server error: %v", err)
	}
}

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
	// Accept either JSON or YAML request bodies. Read the body and try JSON first,
	// then fall back to YAML if JSON decoding fails.
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// First try JSON into the typed request struct.
	if err := json.Unmarshal(body, &req); err == nil {
		// ok
	} else {
		// Try YAML into a generic map, then marshal to JSON and decode into the struct.
		var m map[string]interface{}
		if err2 := yaml.Unmarshal(body, &m); err2 != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		// Convert map to JSON then into struct to respect json tags
		if mb, err3 := json.Marshal(m); err3 != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		} else if err4 := json.Unmarshal(mb, &req); err4 != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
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
	// Accept either JSON or YAML request bodies. Read the body and try JSON first,
	// then fall back to YAML if JSON decoding fails.
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := json.Unmarshal(body, &req); err != nil {
		// Try YAML
		if err2 := yaml.Unmarshal(body, &req); err2 != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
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
		LayoutID   string `json:"layout_id"`
		Number     string `json:"number"`
		Type       string `json:"type"`
		Owner      string `json:"owner"`
		Home       string `json:"home"`
		IndustryID string `json:"industry_id"`
	}
	// Accept either JSON or YAML request bodies. Read the body and try JSON first,
	// then fall back to YAML into the same struct.
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := json.Unmarshal(body, &req); err != nil {
		if err2 := yaml.Unmarshal(body, &req); err2 != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
	}

	car, err := carService.CreateCar(req.LayoutID, req.Number, req.Type, req.Owner, req.Home, req.IndustryID)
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
	// Accept either JSON or YAML request bodies. Read the body and try JSON first,
	// then fall back to YAML->map->JSON to populate the struct using json tags.
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := json.Unmarshal(body, &req); err == nil {
		// ok
	} else {
		var m map[string]interface{}
		if err2 := yaml.Unmarshal(body, &m); err2 != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		mb, err3 := json.Marshal(m)
		if err3 != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		if err4 := json.Unmarshal(mb, &req); err4 != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
	}

	if err := trainService.AssignCars(req.TrainID, req.CarIDs); err != nil {
		http.Error(w, fmt.Sprintf("Error assigning cars: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": fmt.Sprintf("Assigned %d cars to train", len(req.CarIDs)),
	})
}

func handleGenerateSwitchList-NG(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		TrainID string `json:"train_id"`
	}
	// Accept either JSON or YAML request bodies. Read the body and try JSON first,
	// then fall back to YAML->map->JSON to populate the struct using json tags.
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := json.Unmarshal(body, &req); err == nil {
		// ok
	} else {
		var m map[string]interface{}
		if err2 := yaml.Unmarshal(body, &m); err2 != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		mb, err3 := json.Marshal(m)
		if err3 != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		if err4 := json.Unmarshal(mb, &req); err4 != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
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
	// Accept either JSON or YAML request bodies for export. Read body and try JSON first,
	// then YAML->map->JSON to populate struct using json tags.
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := json.Unmarshal(body, &req); err == nil {
		// ok
	} else {
		var m map[string]interface{}
		if err2 := yaml.Unmarshal(body, &m); err2 != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		mb, err3 := json.Marshal(m)
		if err3 != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		if err4 := json.Unmarshal(mb, &req); err4 != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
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

func handleExportLayout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		LayoutID          string   `json:"layout_id"`
		IncludeTrains     bool     `json:"include_trains"`
		IncludeCars       bool     `json:"include_cars"`
		IncludeIndustries bool     `json:"include_industries"`
		IncludePlaces     bool     `json:"include_places"`
		IncludeCargos     bool     `json:"include_cargos"`
		Compress          bool     `json:"compress"`
		TrainIDs          []string `json:"train_ids"`
		CarIDs            []string `json:"car_ids"`
		Notes             string   `json:"notes"`
	}

	// Accept either JSON or YAML request bodies for export. Read body and try JSON first,
	// then YAML->map->JSON to populate struct using json tags.
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := json.Unmarshal(body, &req); err == nil {
		// ok
	} else {
		var m map[string]interface{}
		if err2 := yaml.Unmarshal(body, &m); err2 != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		mb, err3 := json.Marshal(m)
		if err3 != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		if err4 := json.Unmarshal(mb, &req); err4 != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
	}

	if req.LayoutID == "" {
		http.Error(w, "layout_id required", http.StatusBadRequest)
		return
	}

	exporter := services.NewExporter()
	opts := services.ExportOptions{
		LayoutID:          req.LayoutID,
		IncludeTrains:     req.IncludeTrains,
		IncludeCars:       req.IncludeCars,
		IncludeIndustries: req.IncludeIndustries,
		IncludePlaces:     req.IncludePlaces,
		IncludeCargos:     req.IncludeCargos,
		Compress:          req.Compress,
		TrainIDs:          req.TrainIDs,
		CarIDs:            req.CarIDs,
		Notes:             req.Notes,
	}

	data, err := exporter.ExportLayout(opts)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error exporting layout: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/yaml")
	if req.Compress {
		w.Header().Set("Content-Type", "text/plain")
	}
	w.Header().Set("Content-Disposition", "attachment; filename=layout-export.yaml")
	w.Write(data)
}

func handleImportLayout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Data               []byte `json:"data"`
		TargetLayoutID     string `json:"target_layout_id"`
		ConflictResolution string `json:"conflict_resolution"`
		ValidateIntegrity  bool   `json:"validate_integrity"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.TargetLayoutID == "" {
		http.Error(w, "target_layout_id required", http.StatusBadRequest)
		return
	}

	if len(req.Data) == 0 {
		http.Error(w, "data required", http.StatusBadRequest)
		return
	}

	importer := services.NewImporter()

	// Parse export data
	export, err := importer.ParseExportData(req.Data)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error parsing export data: %v", err), http.StatusBadRequest)
		return
	}

	// Validate before import
	validationErrors := importer.ValidateImportData(export)
	if len(validationErrors) > 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"errors": validationErrors,
		})
		return
	}

	// Convert conflict resolution string
	conflictRes := services.ConflictMerge
	if req.ConflictResolution == "replace" {
		conflictRes = services.ConflictReplace
	} else if req.ConflictResolution == "skip" {
		conflictRes = services.ConflictSkip
	}

	// Import layout
	opts := services.ImportOptions{
		TargetLayoutID:     req.TargetLayoutID,
		ConflictResolution: conflictRes,
		ValidateIntegrity:  req.ValidateIntegrity,
	}

	result := importer.ImportLayout(export, opts)

	w.Header().Set("Content-Type", "application/json")
	if result.Success {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusBadRequest)
	}
	json.NewEncoder(w).Encode(result)
}

func handleExportStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		LayoutID          string `json:"layout_id"`
		IncludeTrains     bool   `json:"include_trains"`
		IncludeCars       bool   `json:"include_cars"`
		IncludeIndustries bool   `json:"include_industries"`
		IncludePlaces     bool   `json:"include_places"`
		IncludeCargos     bool   `json:"include_cargos"`
		Compress          bool   `json:"compress"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.LayoutID == "" {
		http.Error(w, "layout_id required", http.StatusBadRequest)
		return
	}

	exporter := services.NewExporter()
	opts := services.ExportOptions{
		LayoutID:          req.LayoutID,
		IncludeTrains:     req.IncludeTrains,
		IncludeCars:       req.IncludeCars,
		IncludeIndustries: req.IncludeIndustries,
		IncludePlaces:     req.IncludePlaces,
		IncludeCargos:     req.IncludeCargos,
		Compress:          req.Compress,
	}

	stats, err := exporter.GetExportStatistics(opts)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error getting export statistics: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}
