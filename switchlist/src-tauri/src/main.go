package main

import (
	"log"

	"github.com/dylanmyers/switchlist/src/internal/db"
	"github.com/dylanmyers/switchlist/src/internal/logger"
)

func main() {
	// Initialize logger
	logger.Info("Starting SwitchList backend server")

	// Initialize database
	if err := db.InitDatabase(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	logger.Info("Database initialized successfully")

	// TODO: Start HTTP server for IPC communication in Phase 2
	logger.Info("Backend server ready")

	// Keep server running
	select {}
}
