//
// importer.go - Layout data import functionality
//
// Based on original SwitchList-NG import logic by Robert Bowdidge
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
	"context"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/Dylan-M/switchlist-ng/internal/db"
	"github.com/Dylan-M/switchlist-ng/internal/metrics"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"gopkg.in/yaml.v3"
)

// ConflictResolution defines how to handle conflicts during import
type ConflictResolution string

const (
	// ConflictMerge - Merge: use imported data, update existing records (default preferred)
	ConflictMerge ConflictResolution = "merge"
	// ConflictReplace - Replace: alias for merge, use imported data to update existing
	ConflictReplace ConflictResolution = "replace"
	// ConflictSkip - Skip import if any conflicts found
	ConflictSkip ConflictResolution = "skip"
)

// ImportOptions configures import behavior
type ImportOptions struct {
	TargetLayoutID     string             // Required: which layout to import into
	ConflictResolution ConflictResolution // How to handle conflicts (default: merge)
	ValidateIntegrity  bool               // Validate orphan records after import
}

// ImportResult contains import operation results
type ImportResult struct {
	Success            bool     // Import completed successfully
	TrainsImported     int      // Number of new trains created from import
	CarsImported       int      // Number of new cars created from import
	IndustriesImported int      // Number of new industries created from import
	PlacesImported     int      // Number of new places created from import
	CargosImported     int      // Number of new cargos created from import
	ConflictsFound     int      // Number of conflicts encountered (existing entities with same ID)
	ConflictsResolved  int      // Number of conflicts resolved by updating with imported data (merge/replace mode)
	OrphansDetected    int      // Number of orphan records found (validation only)
	Errors             []string // Error messages from import
}

// Importer handles layout data import from YAML format
type Importer struct {
	layoutService *LayoutService
}

// NewImporter creates a new Importer instance
func NewImporter() *Importer {
	return &Importer{
		layoutService: NewLayoutService(),
	}
}

// ParseExportData parses YAML export data, handling compression
func (im *Importer) ParseExportData(data []byte) (*ExportFormat, error) {
	return im.ParseExportDataWithCtx(context.Background(), data)
}

// ParseExportDataWithCtx parses YAML export data, handling compression and recording a trace span.
func (im *Importer) ParseExportDataWithCtx(ctx context.Context, data []byte) (*ExportFormat, error) {
	tracer := otel.Tracer("services.importer")
	ctx, span := tracer.Start(ctx, "ParseExportData")
	defer span.End()

	// First, try to parse YAML directly (handles uncompressed exports)
	export := &ExportFormat{}
	if err := yaml.Unmarshal(data, export); err == nil {
		span.SetAttributes(attribute.Int("raw_size", len(data)))
		if metrics.ImportRequests != nil {
			metrics.ImportRequests.Inc()
		}
		return export, nil
	} else {
		// Preserve YAML error for clearer messages if other attempts fail
		yamlErr := err

		// If data is raw gzipped bytes (starts with gzip magic), decompress and try again
		if len(data) >= 2 && data[0] == 0x1f && data[1] == 0x8b {
			reader, err := gzip.NewReader(bytes.NewReader(data))
			if err != nil {
				span.RecordError(err)
				return nil, fmt.Errorf("failed to read gzip data: %w", err)
			}
			defer reader.Close()

			buf := new(bytes.Buffer)
			if _, err := buf.ReadFrom(reader); err != nil {
				span.RecordError(err)
				return nil, fmt.Errorf("failed to decompress data: %w", err)
			}
			decoded := buf.Bytes()

			export = &ExportFormat{}
			if err := yaml.Unmarshal(decoded, export); err != nil {
				span.RecordError(err)
				if metrics.ImportErrors != nil {
					metrics.ImportErrors.Inc()
				}
				return nil, fmt.Errorf("failed to parse YAML after gzip decompress: %w", err)
			}
			span.SetAttributes(attribute.Int("decompressed_size", len(decoded)))
			return export, nil
		}

		// Otherwise, data may be base64-encoded. Try decoding it.
		decoded, err := base64.StdEncoding.DecodeString(string(data))
		if err != nil {
			// Neither YAML, raw gzip, nor base64 — return original YAML error
			span.RecordError(yamlErr)
			return nil, fmt.Errorf("failed to parse YAML: %w", yamlErr)
		}

		// If decoded data is gzip-compressed, decompress it
		if len(decoded) >= 2 && decoded[0] == 0x1f && decoded[1] == 0x8b {
			reader, err := gzip.NewReader(bytes.NewReader(decoded))
			if err != nil {
				span.RecordError(err)
				return nil, fmt.Errorf("failed to read gzip data: %w", err)
			}
			defer reader.Close()

			buf := new(bytes.Buffer)
			if _, err := buf.ReadFrom(reader); err != nil {
				span.RecordError(err)
				return nil, fmt.Errorf("failed to decompress data: %w", err)
			}
			decoded = buf.Bytes()
			span.SetAttributes(attribute.Int("decoded_decompressed_size", len(decoded)))
		}

		// Try to unmarshal the decoded (and possibly decompressed) bytes as YAML
		export = &ExportFormat{}
		if err := yaml.Unmarshal(decoded, export); err != nil {
			span.RecordError(err)
			if metrics.ImportErrors != nil {
				metrics.ImportErrors.Inc()
			}
			return nil, fmt.Errorf("failed to parse YAML after base64/gzip decode: %w", err)
		}

		if metrics.ImportRequests != nil {
			metrics.ImportRequests.Inc()
		}
		return export, nil
	}
}

// ImportLayout imports data from an ExportFormat into target layout
// In merge/replace mode: existing entities are updated with imported data (ConflictsResolved counter)
// In skip mode: conflicting entities are skipped (Errors list)
// New entities are always created if they don't exist (TrainsImported, CarsImported, etc.)
func (im *Importer) ImportLayout(export *ExportFormat, opts ImportOptions) *ImportResult {
	// Keep original behavior while delegating to context-aware implementation
	return im.ImportLayoutWithCtx(context.Background(), export, opts)
}

// ImportLayoutWithCtx imports data from an ExportFormat into target layout and records spans.
func (im *Importer) ImportLayoutWithCtx(ctx context.Context, export *ExportFormat, opts ImportOptions) *ImportResult {
	tracer := otel.Tracer("services.importer")
	ctx, span := tracer.Start(ctx, "ImportLayout")
	defer span.End()
	span.SetAttributes(attribute.String("target_layout_id", opts.TargetLayoutID), attribute.String("conflict_resolution", string(opts.ConflictResolution)))

	result := &ImportResult{}

	if metrics.ImportRequests != nil {
		metrics.ImportRequests.Inc()
	}
	start := time.Now()

	// Validate target layout exists
	_, err := db.GetLayout(opts.TargetLayoutID)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("target layout not found: %s", opts.TargetLayoutID))
		span.RecordError(err)
		return result
	}

	// Handle conflict resolution for trains
	if len(export.Trains) > 0 {
		for _, train := range export.Trains {
			// Check if train exists
			existing, _ := db.GetTrain(train.ID)
			if existing != nil {
				result.ConflictsFound++
				switch opts.ConflictResolution {
				case ConflictSkip:
					result.Errors = append(result.Errors, fmt.Sprintf("train conflict: %s", train.ID))
					continue
				case ConflictReplace, ConflictMerge:
					// Update existing train with imported data
					db.UpdateTrain(train.ID, train.Name)
					result.ConflictsResolved++
				}
			} else {
				// Create new train
				db.CreateTrain(opts.TargetLayoutID, train.Name)
				result.TrainsImported++
			}
		}
	}

	// Handle conflict resolution for cars
	if len(export.Cars) > 0 {
		for _, car := range export.Cars {
			// Check if car exists
			existing, _ := db.GetCar(car.ID)
			if existing != nil {
				result.ConflictsFound++
				switch opts.ConflictResolution {
				case ConflictSkip:
					result.Errors = append(result.Errors, fmt.Sprintf("car conflict: %s", car.ID))
					continue
				case ConflictReplace, ConflictMerge:
					// Update existing car with imported data
					db.UpdateCar(car.ID, car.Number, car.Type, car.Owner, car.HomeDivision, car.CurrentLocationID)
					result.ConflictsResolved++
				}
			} else {
				// Create new car
				db.CreateCar(opts.TargetLayoutID, car.Number, car.Type, car.Owner, car.HomeDivision, car.CurrentLocationID)
				result.CarsImported++
			}
		}
	}

	// Handle conflict resolution for industries
	if len(export.Industries) > 0 {
		for _, industry := range export.Industries {
			// Check if industry exists
			existing, _ := db.GetIndustry(industry.ID)
			if existing != nil {
				result.ConflictsFound++
				switch opts.ConflictResolution {
				case ConflictSkip:
					result.Errors = append(result.Errors, fmt.Sprintf("industry conflict: %s", industry.ID))
					continue
				case ConflictReplace, ConflictMerge:
					// Update existing industry with imported data
					db.UpdateIndustry(industry.ID, industry.Name, industry.Abbr)
					result.ConflictsResolved++
				}
			} else {
				// Create new industry
				db.CreateIndustry(opts.TargetLayoutID, industry.Name, industry.Abbr)
				result.IndustriesImported++
			}
		}
	}

	// Handle conflict resolution for places
	if len(export.Places) > 0 {
		for _, place := range export.Places {
			// Check if place exists
			existing, _ := db.GetPlace(place.ID)
			if existing != nil {
				result.ConflictsFound++
				switch opts.ConflictResolution {
				case ConflictSkip:
					result.Errors = append(result.Errors, fmt.Sprintf("place conflict: %s", place.ID))
					continue
				case ConflictReplace, ConflictMerge:
					// Update existing place with imported data
					db.UpdatePlace(place.ID, place.Name, place.Division)
					result.ConflictsResolved++
				}
			} else {
				// Create new place
				db.CreatePlace(opts.TargetLayoutID, place.Name, place.Division)
				result.PlacesImported++
			}
		}
	}

	// Handle conflict resolution for cargos
	if len(export.Cargos) > 0 {
		for _, cargo := range export.Cargos {
			// Check if cargo exists
			existing, _ := db.GetCargo(cargo.ID)
			if existing != nil {
				result.ConflictsFound++
				switch opts.ConflictResolution {
				case ConflictSkip:
					result.Errors = append(result.Errors, fmt.Sprintf("cargo conflict: %s", cargo.ID))
					continue
				case ConflictReplace, ConflictMerge:
					// Update existing cargo with imported data
					db.UpdateCargo(cargo.ID, cargo.Name, cargo.SourceID, cargo.DestinationID, cargo.CarTypeRequired, cargo.CarsPerMonth)
					result.ConflictsResolved++
				}
			} else {
				// Create new cargo
				db.CreateCargo(opts.TargetLayoutID, cargo.Name, cargo.SourceID, cargo.DestinationID, cargo.CarTypeRequired, cargo.CarsPerMonth)
				result.CargosImported++
			}
		}
	}

	// Post-import validation
	if opts.ValidateIntegrity {
		orphans := im.detectOrphans(opts.TargetLayoutID)
		result.OrphansDetected = len(orphans)
		if len(orphans) > 0 {
			for _, orphan := range orphans {
				result.Errors = append(result.Errors, fmt.Sprintf("orphan record: %s", orphan))
			}
		}
	}

	// Mark as successful if no critical errors
	result.Success = len(result.Errors) == 0 || opts.ConflictResolution == ConflictMerge

	span.SetAttributes(attribute.Int("trains_imported", result.TrainsImported), attribute.Int("cars_imported", result.CarsImported), attribute.Int("conflicts_found", result.ConflictsFound))
	if metrics.ImportConflicts != nil {
		metrics.ImportConflicts.Add(float64(result.ConflictsFound))
	}
	if metrics.ImportDuration != nil {
		metrics.ImportDuration.Observe(time.Since(start).Seconds())
	}
	if len(result.Errors) > 0 && metrics.ImportErrors != nil {
		metrics.ImportErrors.Add(float64(len(result.Errors)))
	}

	return result
}

// ValidateImportData validates exported data before import
func (im *Importer) ValidateImportData(export *ExportFormat) []string {
	var errors []string

	// Check version
	if export.Version != "1.0" {
		errors = append(errors, fmt.Sprintf("unsupported export version: %s", export.Version))
	}

	// Check required fields
	if export.LayoutID == "" {
		errors = append(errors, "layout_id required in export")
	}

	if export.LayoutName == "" {
		errors = append(errors, "layout_name required in export")
	}

	// Validate trains
	for _, train := range export.Trains {
		if train.ID == "" {
			errors = append(errors, "train missing ID")
		}
		if train.Name == "" {
			errors = append(errors, "train missing Name")
		}
	}

	// Validate cars
	for _, car := range export.Cars {
		if car.ID == "" {
			errors = append(errors, "car missing ID")
		}
		if car.Number == "" {
			errors = append(errors, "car missing Number")
		}
	}

	// Validate places
	for _, place := range export.Places {
		if place.ID == "" {
			errors = append(errors, "place missing ID")
		}
		if place.Name == "" {
			errors = append(errors, "place missing Name")
		}
	}

	// Validate cargos - check referential integrity
	placeIDs := make(map[string]bool)
	for _, place := range export.Places {
		placeIDs[place.ID] = true
	}

	for _, cargo := range export.Cargos {
		if cargo.ID == "" {
			errors = append(errors, "cargo missing ID")
		}
		if cargo.SourceID != "" && !placeIDs[cargo.SourceID] {
			errors = append(errors, fmt.Sprintf("cargo %s references non-existent source place %s", cargo.ID, cargo.SourceID))
		}
		if cargo.DestinationID != "" && !placeIDs[cargo.DestinationID] {
			errors = append(errors, fmt.Sprintf("cargo %s references non-existent destination place %s", cargo.ID, cargo.DestinationID))
		}
	}

	return errors
}

// detectOrphans finds records that reference non-existent entities
func (im *Importer) detectOrphans(layoutID string) []string {
	var orphans []string

	// Get all places
	places, err := db.GetPlaces(layoutID)
	if err != nil {
		return orphans
	}

	placeIDs := make(map[string]bool)
	for _, p := range places {
		placeIDs[p.ID] = true
	}

	// Check cargos for orphan references
	cargos, err := db.GetCargos(layoutID)
	if err != nil {
		return orphans
	}

	for _, cargo := range cargos {
		if cargo.SourceID != "" && !placeIDs[cargo.SourceID] {
			orphans = append(orphans, fmt.Sprintf("cargo %s has invalid source %s", cargo.ID, cargo.SourceID))
		}
		if cargo.DestinationID != "" && !placeIDs[cargo.DestinationID] {
			orphans = append(orphans, fmt.Sprintf("cargo %s has invalid destination %s", cargo.ID, cargo.DestinationID))
		}
	}

	return orphans
}
