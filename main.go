package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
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
	"gopkg.in/yaml.v3"
)

var port = 7713

// appConfig holds the loaded runtime configuration for handlers and server behavior
var appConfig *config.Config

var (
	// Build metadata - set at build time with -ldflags
	// Exported build variables used by GoReleaser/ldflags
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"

	layoutService     *services.LayoutService
	trainService      *services.TrainService
	carService        *services.CarService
	industryService   *services.IndustryService
	assignmentService *services.AssignmentService
	// CLI flags controlling server/WebUI startup
	enableAPI   bool
	enableWebUI bool
)

func init() {
	layoutService = services.NewLayoutService()
	trainService = services.NewTrainService()
	carService = services.NewCarService()
	industryService = services.NewIndustryService()
	assignmentService = services.NewAssignmentService()
}

func main() {
	// Parse CLI flags early so startup behavior can be controlled
	// By default the REST API and Web UI are disabled; enable with --api and/or --webui
	flag.BoolVar(&enableAPI, "api", false, "Enable REST API server (disabled by default)")
	flag.BoolVar(&enableWebUI, "webui", false, "Serve the Web UI frontend (disabled by default). Implies --api")
	versionFlag := flag.Bool("version", false, "Print version and exit")
	flag.Parse()

	// If user only wants the version, print it and exit immediately.
	if versionFlag != nil && *versionFlag {
		fmt.Printf("SwitchList-NG %s (commit: %s, built: %s)\n", Version, Commit, Date)
		return
	}

	// If user requested the Web UI, ensure API server is enabled to serve it
	if enableWebUI && !enableAPI {
		enableAPI = true
	}

	// Load configuration (defaults if no config file present)
	cfg, err := config.Load("")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}
	appConfig = cfg

	// Initialize logger from config
	if err := logger.Init(cfg); err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
	logger.Info("Starting SwitchList-NG application")

	// Initialize telemetry only if enabled in config. Keep provider for shutdown.
	var tp *telemetry.TracerProvider
	if cfg != nil && cfg.OTel.Enabled {
		tp, err = telemetry.Init(context.Background(), cfg)
		if err != nil {
			logger.Errorf("failed to initialize telemetry: %v", err)
			// continue without telemetry
			tp = nil
		}
	}
	if tp != nil {
		defer func() {
			_ = tp.Shutdown(context.Background())
		}()
	}

	// Test mode shortcut: when running tests we may not want to start servers.
	// Setting SWITCHLIST_TEST_MODE=true will initialize DB and exit quickly
	// which allows tests to exercise main() without blocking.
	if os.Getenv("SWITCHLIST_TEST_MODE") == "true" {
		if err := db.InitDatabase(); err != nil {
			logger.Error("[main] Failed to initialize database in test mode: ", err)
			os.Exit(1)
		}
		db.Close()
		logger.Info("Exiting early due to SWITCHLIST_TEST_MODE")
		return
	}

	// Initialize database
	if err := db.InitDatabase(); err != nil {
		logger.Error("[main] Failed to initialize database: ", err)
		os.Exit(1)
	}
	defer db.Close()

	logger.Info("Database initialized successfully")

	// Allow config to override default port
	if appConfig != nil && appConfig.Server.Port != 0 {
		port = appConfig.Server.Port
	}

	// Start HTTP API server if explicitly enabled via CLI flag (or implied by --webui)
	if enableAPI {
		go startAPIServer()
	} else {
		logger.Debug("REST API disabled by default; use --api to enable")
	}

	// Start Fyne GUI (blocks until window is closed)
	startFyneUI()
}

// startFyneUI is declared in either ui.go (production) or ui_stub.go (testing)
// depending on the build tag

// startAPIServer runs the REST API on port 7713
func startAPIServer() {
	// Setup HTTP API routes
	// Provide a simple API root and a minimal OpenAPI JSON for basic browsing/Swagger UI.
	http.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
  "message": "SwitchList-NG API",
  "swagger": "/api/swagger.json",
  "endpoints": [
	{"path": "/api/layouts", "method": "GET"},
	{"path": "/api/layouts/create", "method": "POST"},
	{"path": "/api/trains", "method": "GET"},
	{"path": "/api/trains/create", "method": "POST"},
	{"path": "/api/cars", "method": "GET"},
	{"path": "/api/cars/create", "method": "POST"}
  ]
}`))
	})

	http.HandleFunc("/api/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		// Minimal OpenAPI 3.0 JSON describing a subset of the API for browser discovery
		w.Write([]byte(`{"openapi":"3.0.0","info":{"title":"SwitchList-NG API","version":"1.0.0"},"paths":{
  "/api/layouts":{"get":{"summary":"List layouts","responses":{"200":{"description":"OK"}}}},
  "/api/layouts/create":{"post":{"summary":"Create layout","responses":{"201":{"description":"Created"}}}},
  "/api/trains":{"get":{"summary":"List trains","parameters":[{"name":"layout_id","in":"query","required":true,"schema":{"type":"string"}}],"responses":{"200":{"description":"OK"}}}},
  "/api/trains/create":{"post":{"summary":"Create train","responses":{"201":{"description":"Created"}}}},
  "/api/cars":{"get":{"summary":"List cars","parameters":[{"name":"layout_id","in":"query","required":true,"schema":{"type":"string"}}],"responses":{"200":{"description":"OK"}}}},
  "/api/cars/create":{"post":{"summary":"Create car","responses":{"201":{"description":"Created"}}}}
}}`))
	})

	// Instrumented handlers (wrap with otelhttp to emit spans and propagate context)

	var httpRequests *prometheus.CounterVec
	var httpRequestDuration *prometheus.HistogramVec

	if appConfig != nil && appConfig.Server.Metrics {
		httpRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "sl_http_requests_total",
			Help: "Total number of HTTP requests",
		}, []string{"method", "path", "status"})

		httpRequestDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "sl_http_request_duration_seconds",
			Help:    "HTTP request durations in seconds",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "path"})

		prometheus.MustRegister(httpRequests, httpRequestDuration)

		// Register domain metrics
		metrics.Register()

		// Expose Prometheus metrics; keep otelhttp wrapper for tracing
		http.Handle("/metrics", otelhttp.NewHandler(promhttp.Handler(), "Metrics"))
	}

	// Helper to create a handler wrapped with otel and (optionally) Prometheus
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

	// Serve React frontend from ./frontend_dist (preferred) or ./dist fallback, unless disabled
	if !enableWebUI {
		logger.Info("Web UI disabled (default); set --webui to enable and serve frontend")
	} else {
		logger.Info("Attempting to serve React frontend from ./frontend_dist or ./dist")
		if _, err := os.Stat("./frontend_dist"); err == nil {
			logger.Info("Serving frontend from ./frontend_dist")
			http.Handle("/", http.FileServer(http.Dir("./frontend_dist")))
		} else {
			logger.Info("Serving frontend from ./dist (fallback)")
			http.Handle("/", http.FileServer(http.Dir("./dist")))
		}
	}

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

func handleGenerateSwitchListNG(w http.ResponseWriter, r *http.Request) {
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

	result, err := assignmentService.AssignCarsToTrainsWithCtx(r.Context(), req.LayoutID, req.RespectSidingLengths, req.AssignDoors)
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

	result, err := assignmentService.GenerateCargosWithCtx(r.Context(), req.LayoutID, req.LoadsToAdd)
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

	result, err := assignmentService.ValidateLayoutWithCtx(r.Context(), layoutID)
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

	data, err := exporter.ExportLayoutWithCtx(r.Context(), opts)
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
	export, err := importer.ParseExportDataWithCtx(r.Context(), req.Data)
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

	result := importer.ImportLayoutWithCtx(r.Context(), export, opts)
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
