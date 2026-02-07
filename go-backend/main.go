package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/Dylan-M/switchlist-ng/internal/config"
	"github.com/Dylan-M/switchlist-ng/internal/db"
	"github.com/Dylan-M/switchlist-ng/internal/logger"
	"github.com/Dylan-M/switchlist-ng/internal/metrics"
	"github.com/Dylan-M/switchlist-ng/internal/services"
	"github.com/Dylan-M/switchlist-ng/internal/telemetry"
)

var port = 7713

var appConfig *config.Config

// Embed the React frontend build output
// In development: dist/ won't exist, fallback to serving ../dist
// In production: dist/ will contain compiled React frontend
var frontendFS embed.FS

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
	// Load configuration (defaults if no config file present)
	cfg, err := config.Load("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}
	appConfig = cfg

	// Initialize logger from config
	if err := logger.Init(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	logger.Info("Starting SwitchList-NG application")

	// Initialize telemetry only if enabled
	var tp *telemetry.TracerProvider
	if cfg != nil && cfg.OTel.Enabled {
		tp, err = telemetry.Init(context.Background(), cfg)
		if err != nil {
			logger.Errorf("failed to initialize telemetry: %v", err)
			tp = nil
		}
	}
	if tp != nil {
		defer func() { _ = tp.Shutdown(context.Background()) }()
	}

	// Initialize database
	if err := db.InitDatabase(); err != nil {
		logger.Error("[go-backend] Failed to initialize database: ", err)
		os.Exit(1)
	}
	defer db.Close()

	logger.Info("Database initialized successfully")

	// go-backend is a standalone HTTP server; it listens unconditionally when started.

	// Setup instrumented HTTP API routes

	var httpRequests *prometheus.CounterVec
	var httpRequestDuration *prometheus.HistogramVec

	if appConfig != nil && appConfig.Server.Metrics {
		httpRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		}, []string{"code", "method", "path"})

		httpRequestDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request durations in seconds",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "path"})

		prometheus.MustRegister(httpRequests, httpRequestDuration)

		// Register domain metrics
		metrics.Register()
	}

	var handler http.Handler

	handler = otelhttp.NewHandler(http.HandlerFunc(handleGetLayouts), "GetLayouts")
	if appConfig != nil && appConfig.Server.Metrics {
		handler = promhttp.InstrumentHandlerCounter(httpRequests, promhttp.InstrumentHandlerDuration(httpRequestDuration, handler))
	}
	http.Handle("/api/layouts", handler)

	handler = otelhttp.NewHandler(http.HandlerFunc(handleCreateLayout), "CreateLayout")
	if appConfig != nil && appConfig.Server.Metrics {
		handler = promhttp.InstrumentHandlerCounter(httpRequests, promhttp.InstrumentHandlerDuration(httpRequestDuration, handler))
	}
	http.Handle("/api/layouts/create", handler)

	handler = otelhttp.NewHandler(http.HandlerFunc(handleGetTrains), "GetTrains")
	if appConfig != nil && appConfig.Server.Metrics {
		handler = promhttp.InstrumentHandlerCounter(httpRequests, promhttp.InstrumentHandlerDuration(httpRequestDuration, handler))
	}
	http.Handle("/api/trains", handler)

	handler = otelhttp.NewHandler(http.HandlerFunc(handleCreateTrain), "CreateTrain")
	if appConfig != nil && appConfig.Server.Metrics {
		handler = promhttp.InstrumentHandlerCounter(httpRequests, promhttp.InstrumentHandlerDuration(httpRequestDuration, handler))
	}
	http.Handle("/api/trains/create", handler)

	handler = otelhttp.NewHandler(http.HandlerFunc(handleGetCars), "GetCars")
	if appConfig != nil && appConfig.Server.Metrics {
		handler = promhttp.InstrumentHandlerCounter(httpRequests, promhttp.InstrumentHandlerDuration(httpRequestDuration, handler))
	}
	http.Handle("/api/cars", handler)

	handler = otelhttp.NewHandler(http.HandlerFunc(handleCreateCar), "CreateCar")
	if appConfig != nil && appConfig.Server.Metrics {
		handler = promhttp.InstrumentHandlerCounter(httpRequests, promhttp.InstrumentHandlerDuration(httpRequestDuration, handler))
	}
	http.Handle("/api/cars/create", handler)

	handler = otelhttp.NewHandler(http.HandlerFunc(handleGetIndustries), "GetIndustries")
	if appConfig != nil && appConfig.Server.Metrics {
		handler = promhttp.InstrumentHandlerCounter(httpRequests, promhttp.InstrumentHandlerDuration(httpRequestDuration, handler))
	}
	http.Handle("/api/industries", handler)

	handler = otelhttp.NewHandler(http.HandlerFunc(handleAssignCars), "AssignCars")
	if appConfig != nil && appConfig.Server.Metrics {
		handler = promhttp.InstrumentHandlerCounter(httpRequests, promhttp.InstrumentHandlerDuration(httpRequestDuration, handler))
	}
	http.Handle("/api/assign-cars", handler)

	handler = otelhttp.NewHandler(http.HandlerFunc(handleGenerateSwitchListNG), "GenerateSwitchList")
	if appConfig != nil && appConfig.Server.Metrics {
		handler = promhttp.InstrumentHandlerCounter(httpRequests, promhttp.InstrumentHandlerDuration(httpRequestDuration, handler))
	}
	http.Handle("/api/generate-switch-list", handler)

	handler = otelhttp.NewHandler(http.HandlerFunc(handleAssignToTrains), "AssignToTrains")
	if appConfig != nil && appConfig.Server.Metrics {
		handler = promhttp.InstrumentHandlerCounter(httpRequests, promhttp.InstrumentHandlerDuration(httpRequestDuration, handler))
	}
	http.Handle("/api/assignment/assign-to-trains", handler)

	handler = otelhttp.NewHandler(http.HandlerFunc(handleGenerateCargos), "GenerateCargos")
	if appConfig != nil && appConfig.Server.Metrics {
		handler = promhttp.InstrumentHandlerCounter(httpRequests, promhttp.InstrumentHandlerDuration(httpRequestDuration, handler))
	}
	http.Handle("/api/assignment/generate-cargos", handler)

	handler = otelhttp.NewHandler(http.HandlerFunc(handleValidateLayout), "ValidateLayout")
	if appConfig != nil && appConfig.Server.Metrics {
		handler = promhttp.InstrumentHandlerCounter(httpRequests, promhttp.InstrumentHandlerDuration(httpRequestDuration, handler))
	}
	http.Handle("/api/assignment/validate-layout", handler)

	handler = otelhttp.NewHandler(http.HandlerFunc(handleExportLayout), "ExportLayout")
	if appConfig != nil && appConfig.Server.Metrics {
		handler = promhttp.InstrumentHandlerCounter(httpRequests, promhttp.InstrumentHandlerDuration(httpRequestDuration, handler))
	}
	http.Handle("/api/export/layout", handler)

	handler = otelhttp.NewHandler(http.HandlerFunc(handleImportLayout), "ImportLayout")
	if appConfig != nil && appConfig.Server.Metrics {
		handler = promhttp.InstrumentHandlerCounter(httpRequests, promhttp.InstrumentHandlerDuration(httpRequestDuration, handler))
	}
	http.Handle("/api/import/layout", handler)

	handler = otelhttp.NewHandler(http.HandlerFunc(handleExportStats), "ExportStats")
	if appConfig != nil && appConfig.Server.Metrics {
		handler = promhttp.InstrumentHandlerCounter(httpRequests, promhttp.InstrumentHandlerDuration(httpRequestDuration, handler))
	}
	http.Handle("/api/export/stats", handler)

	handler = otelhttp.NewHandler(http.HandlerFunc(handleHealth), "Health")
	if appConfig != nil && appConfig.Server.Metrics {
		handler = promhttp.InstrumentHandlerCounter(httpRequests, promhttp.InstrumentHandlerDuration(httpRequestDuration, handler))
	}
	http.Handle("/health", handler)

	handler = otelhttp.NewHandler(http.HandlerFunc(handleReadiness), "Readiness")
	if appConfig != nil && appConfig.Server.Metrics {
		handler = promhttp.InstrumentHandlerCounter(httpRequests, promhttp.InstrumentHandlerDuration(httpRequestDuration, handler))
	}
	http.Handle("/readiness", handler)

	// Serve frontend from ../dist directory (React build output)
	// When embedded in production binary, this will be built in via build script
	logger.Info("Serving frontend from ../dist")
	http.Handle("/", http.FileServer(http.Dir("../dist")))

	// Allow config to override default port
	if appConfig != nil && appConfig.Server.Port != 0 {
		port = appConfig.Server.Port
	}

	// Prometheus metrics endpoint (enabled via config)
	if appConfig != nil && appConfig.Server.Metrics {
		http.Handle("/metrics", otelhttp.NewHandler(promhttp.Handler(), "Metrics"))
	}

	// Start server on all interfaces
	addr := fmt.Sprintf("0.0.0.0:%d", port)
	logger.Info(fmt.Sprintf("Starting HTTP server on %s", addr))

	if err := http.ListenAndServe(addr, nil); err != nil && err != http.ErrServerClosed {
		logger.Error("[go-backend] Server error: ", err)
		os.Exit(1)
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
		LayoutID   string `json:"layout_id"`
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
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err := trainService.AssignCars(req.TrainID, req.CarIDs)
	if err != nil {
		logger.Errorf("%s Error assigning cars: %v", logger.WithTrace(r.Context()), err)
		http.Error(w, fmt.Sprintf("Error assigning cars: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": fmt.Sprintf("Assigned %d cars to train", len(req.CarIDs)),
	})
}

func handleGenerateSwitchListNG(w http.ResponseWriter, r *http.Request) {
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
		logger.Errorf("%s Error generating switch list: %v", logger.WithTrace(r.Context()), err)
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

// Readiness handler for production readiness checks
func handleReadiness(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ready",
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
		logger.Errorf("%s Error assigning cars: %v", logger.WithTrace(r.Context()), err)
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
		logger.Errorf("%s Error generating cargos: %v", logger.WithTrace(r.Context()), err)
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

// Phase 7: Export/Import endpoints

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
		TrainIDs:          req.TrainIDs,
		CarIDs:            req.CarIDs,
		Notes:             req.Notes,
	}

	data, err := exporter.ExportLayout(opts)
	if err != nil {
		logger.Errorf("%s Error exporting layout: %v", logger.WithTrace(r.Context()), err)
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
		logger.Errorf("%s Error parsing export data: %v", logger.WithTrace(r.Context()), err)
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
	if !result.Success {
		logger.Infof("%s Import completed with failures: %v", logger.WithTrace(r.Context()), result)
	}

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

	stats, err := exporter.GetExportStatisticsWithCtx(r.Context(), opts)
	if err != nil {
		logger.Errorf("%s Error getting export statistics: %v", logger.WithTrace(r.Context()), err)
		http.Error(w, fmt.Sprintf("Error getting export statistics: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}
