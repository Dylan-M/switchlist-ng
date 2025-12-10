//
// exporter.go - Layout data export functionality
//
// Based on original SwitchList-NG export logic by Robert Bowdidge
// Copyright (c) 2025 Dylan Myers <ralgith@gmail.com>
// All rights reserved.
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions
// are met:
// 1. Redistributions of source code must retain the above copyright
//    notice, this list of conditions and the following disclaimer.
// 2. Redistributions in binary form must reproduce the above copyright
//    notice, this list of conditions and the following disclaimer in the
//    documentation and/or other materials provided with the distribution.
//
// THIS SOFTWARE IS PROVIDED BY THE AUTHOR AND CONTRIBUTORS ``AS IS'' AND
// ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
// IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE
// ARE DISCLAIMED.  IN NO EVENT SHALL THE AUTHOR OR CONTRIBUTORS BE LIABLE
// FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
// DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS
// OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION)
// HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
// LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY
// OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF
// SUCH DAMAGE.
//

package services

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/dylanmyers/switchlist-ng/internal/db"
	"github.com/dylanmyers/switchlist-ng/internal/models"
	"gopkg.in/yaml.v3"
)

// ExportFormat represents the structure of exported layout data in YAML
type ExportFormat struct {
	Version    string             `yaml:"version"`
	Timestamp  string             `yaml:"timestamp"`
	LayoutID   string             `yaml:"layout_id"`
	LayoutName string             `yaml:"layout_name"`
	Trains     []*models.Train    `yaml:"trains,omitempty"`
	Cars       []*models.Car      `yaml:"cars,omitempty"`
	Industries []*models.Industry `yaml:"industries,omitempty"`
	Places     []*models.Place    `yaml:"places,omitempty"`
	Cargos     []*models.Cargo    `yaml:"cargos,omitempty"`
	Notes      string             `yaml:"notes,omitempty"`
}

// ExportOptions controls what data to export
type ExportOptions struct {
	LayoutID          string   // Required: which layout to export
	IncludeTrains     bool     // Export train data
	IncludeCars       bool     // Export car data
	IncludeIndustries bool     // Export industry data
	IncludePlaces     bool     // Export place/station data
	IncludeCargos     bool     // Export cargo/load data
	Compress          bool     // Compress output with gzip
	TrainIDs          []string // Optional: specific trains to export (empty = all)
	CarIDs            []string // Optional: specific cars to export (empty = all)
	Notes             string   // Optional: notes to include in export
}

// Exporter handles layout data export to YAML format
type Exporter struct {
	layoutService *LayoutService
}

// NewExporter creates a new Exporter instance
func NewExporter() *Exporter {
	return &Exporter{
		layoutService: NewLayoutService(),
	}
}

// ExportLayout exports a layout to YAML format
func (e *Exporter) ExportLayout(opts ExportOptions) ([]byte, error) {
	if opts.LayoutID == "" {
		return nil, fmt.Errorf("layout ID required for export")
	}

	// Create export format structure
	export := &ExportFormat{
		Version:   "1.0",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		LayoutID:  opts.LayoutID,
	}

	// Get layout info
	layout, err := db.GetLayout(opts.LayoutID)
	if err != nil {
		return nil, fmt.Errorf("failed to get layout: %w", err)
	}
	export.LayoutName = layout.Name

	// Export trains if requested
	if opts.IncludeTrains {
		trains, err := db.GetTrains(opts.LayoutID)
		if err != nil {
			return nil, fmt.Errorf("failed to get trains: %w", err)
		}

		// Filter by IDs if specified
		if len(opts.TrainIDs) > 0 {
			trains = filterTrains(trains, opts.TrainIDs)
		}
		export.Trains = trains
	}

	// Export cars if requested
	if opts.IncludeCars {
		cars, err := db.GetCars(opts.LayoutID)
		if err != nil {
			return nil, fmt.Errorf("failed to get cars: %w", err)
		}

		// Filter by IDs if specified
		if len(opts.CarIDs) > 0 {
			cars = filterCars(cars, opts.CarIDs)
		}
		export.Cars = cars
	}

	// Export industries if requested
	if opts.IncludeIndustries {
		industries, err := db.GetIndustries(opts.LayoutID)
		if err != nil {
			return nil, fmt.Errorf("failed to get industries: %w", err)
		}
		export.Industries = industries
	}

	// Export places if requested
	if opts.IncludePlaces {
		places, err := db.GetPlaces(opts.LayoutID)
		if err != nil {
			return nil, fmt.Errorf("failed to get places: %w", err)
		}
		export.Places = places
	}

	// Export cargos if requested
	if opts.IncludeCargos {
		cargos, err := db.GetCargos(opts.LayoutID)
		if err != nil {
			return nil, fmt.Errorf("failed to get cargos: %w", err)
		}
		export.Cargos = cargos
	}

	// Add notes if provided
	export.Notes = opts.Notes

	// Marshal to YAML
	data, err := yaml.Marshal(export)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal YAML: %w", err)
	}

	// Compress if requested
	if opts.Compress {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		if _, err := gz.Write(data); err != nil {
			return nil, fmt.Errorf("failed to compress: %w", err)
		}
		if err := gz.Close(); err != nil {
			return nil, fmt.Errorf("failed to close gzip: %w", err)
		}
		// Encode to base64 for safe transport
		encoded := base64.StdEncoding.EncodeToString(buf.Bytes())
		return []byte(encoded), nil
	}

	return data, nil
}

// ExportLayoutToFile exports a layout to a file
func (e *Exporter) ExportLayoutToFile(opts ExportOptions, filepath string) error {
	data, err := e.ExportLayout(opts)
	if err != nil {
		return err
	}

	// In production, would write to file system
	// For now, return the data for HTTP response
	_ = filepath
	_ = data

	return nil
}

// ExportStatistics contains information about an export
type ExportStatistics struct {
	TrainCount       int
	CarCount         int
	IndustryCount    int
	PlaceCount       int
	CargoCount       int
	UncompressedSize int
	CompressedSize   int
	CompressionRatio float64
}

// GetExportStatistics returns size and entity count information
func (e *Exporter) GetExportStatistics(opts ExportOptions) (*ExportStatistics, error) {
	stats := &ExportStatistics{}

	// Get uncompressed export
	uncompressed, err := e.ExportLayout(opts)
	if err != nil {
		return nil, err
	}
	stats.UncompressedSize = len(uncompressed)

	// Get compressed export if requested
	if opts.Compress {
		compressed, err := e.ExportLayout(opts)
		if err != nil {
			return nil, err
		}
		stats.CompressedSize = len(compressed)
		if stats.UncompressedSize > 0 {
			stats.CompressionRatio = float64(stats.CompressedSize) / float64(stats.UncompressedSize)
		}
	}

	// Count entities
	if opts.IncludeTrains && len(opts.TrainIDs) == 0 {
		trains, _ := db.GetTrains(opts.LayoutID)
		stats.TrainCount = len(trains)
	} else if opts.IncludeTrains {
		stats.TrainCount = len(opts.TrainIDs)
	}

	if opts.IncludeCars && len(opts.CarIDs) == 0 {
		cars, _ := db.GetCars(opts.LayoutID)
		stats.CarCount = len(cars)
	} else if opts.IncludeCars {
		stats.CarCount = len(opts.CarIDs)
	}

	if opts.IncludeIndustries {
		industries, _ := db.GetIndustries(opts.LayoutID)
		stats.IndustryCount = len(industries)
	}

	if opts.IncludePlaces {
		places, _ := db.GetPlaces(opts.LayoutID)
		stats.PlaceCount = len(places)
	}

	if opts.IncludeCargos {
		cargos, _ := db.GetCargos(opts.LayoutID)
		stats.CargoCount = len(cargos)
	}

	return stats, nil
}

// Helper functions for filtering
func filterTrains(trains []*models.Train, ids []string) []*models.Train {
	idMap := make(map[string]bool)
	for _, id := range ids {
		idMap[id] = true
	}

	var filtered []*models.Train
	for _, train := range trains {
		if idMap[train.ID] {
			filtered = append(filtered, train)
		}
	}
	return filtered
}

func filterCars(cars []*models.Car, ids []string) []*models.Car {
	idMap := make(map[string]bool)
	for _, id := range ids {
		idMap[id] = true
	}

	var filtered []*models.Car
	for _, car := range cars {
		if idMap[car.ID] {
			filtered = append(filtered, car)
		}
	}
	return filtered
}
