//
// services.go - Core service layer for layout operations and algorithms
//
// Based on original SwitchList-NG services by Robert Bowdidge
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
	"context"
	"fmt"
	"time"

	"github.com/Dylan-M/switchlist-ng/internal/algorithms"
	"github.com/Dylan-M/switchlist-ng/internal/db"
	"github.com/Dylan-M/switchlist-ng/internal/metrics"
	"github.com/Dylan-M/switchlist-ng/internal/models"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

// LayoutService handles layout operations
type LayoutService struct{}

// NewLayoutService creates a new layout service
func NewLayoutService() *LayoutService {
	return &LayoutService{}
}

// GetAllLayouts retrieves all layouts
func (s *LayoutService) GetAllLayouts() ([]*models.Layout, error) {
	return db.GetAllLayouts()
}

// GetLayout retrieves a specific layout by ID
func (s *LayoutService) GetLayout(id string) (*models.Layout, error) {
	return db.GetLayout(id)
}

// CreateLayout creates a new layout
func (s *LayoutService) CreateLayout(name string) (*models.Layout, error) {
	return db.CreateLayout(name)
}

// UpdateLayout updates a layout
func (s *LayoutService) UpdateLayout(id, name string) (*models.Layout, error) {
	return db.UpdateLayout(id, name)
}

// DeleteLayout deletes a layout
func (s *LayoutService) DeleteLayout(id string) error {
	return db.DeleteLayout(id)
}

// TrainService handles train operations
type TrainService struct{}

// NewTrainService creates a new train service
func NewTrainService() *TrainService {
	return &TrainService{}
}

// GetTrains retrieves all trains for a layout
func (s *TrainService) GetTrains(layoutID string) ([]*models.Train, error) {
	return db.GetTrains(layoutID)
}

// GetTrain retrieves a specific train by ID
func (s *TrainService) GetTrain(id string) (*models.Train, error) {
	return db.GetTrain(id)
}

// CreateTrain creates a new train
func (s *TrainService) CreateTrain(layoutID, name string) (*models.Train, error) {
	return db.CreateTrain(layoutID, name)
}

// UpdateTrain updates a train
func (s *TrainService) UpdateTrain(id, name string) (*models.Train, error) {
	return db.UpdateTrain(id, name)
}

// DeleteTrain deletes a train
func (s *TrainService) DeleteTrain(id string) error {
	return db.DeleteTrain(id)
}

// AssignCars assigns cars to a train
func (s *TrainService) AssignCars(trainID string, carIDs []string) error {
	// TODO: Implement car assignment algorithm in Phase 6
	return db.AssignCarsToTrain(trainID, carIDs)
}

// GenerateSwitch generates a switch list for a train
func (s *TrainService) GenerateSwitch(trainID string) ([]byte, error) {
	// Load train
	train, err := db.GetTrain(trainID)
	if err != nil {
		return nil, fmt.Errorf("failed to load train: %v", err)
	}

	// Build a nicer plain-text switch list: header with timestamp, table of cars, footer
	var buf bytes.Buffer
	now := time.Now().Format("2006-01-02 15:04:05")
	buf.WriteString(fmt.Sprintf("Switch List for Train: %s (%s)\n", train.Name, train.ID))
	buf.WriteString(fmt.Sprintf("Generated: %s\n", now))
	buf.WriteString("============================================================\n")
	buf.WriteString(fmt.Sprintf("Total cars: %d\n\n", len(train.CarIDs)))

	// Column header
	buf.WriteString(fmt.Sprintf("%-4s  %-14s  %-10s  %-12s  %-20s\n", "Pos", "Number", "Type", "Owner", "Current Location"))
	buf.WriteString("------------------------------------------------------------\n")

	for i, cid := range train.CarIDs {
		car, cerr := db.GetCar(cid)
		if cerr != nil {
			buf.WriteString(fmt.Sprintf("%02d   [error loading car %s: %v]\n", i+1, cid, cerr))
			continue
		}
		loc := ""
		if car.CurrentLocationID != "" {
			if p, perr := db.GetPlace(car.CurrentLocationID); perr == nil {
				loc = p.Name
			} else {
				loc = car.CurrentLocationID
			}
		}
		num := car.Number
		if num == "" {
			num = car.ReportingMarks
		}
		buf.WriteString(fmt.Sprintf("%02d    %-14s  %-10s  %-12s  %-20s\n", i+1, num, car.Type, car.Owner, loc))
	}

	buf.WriteString("\n")
	buf.WriteString("Notes: Review door/track assignments before operations.\n")

	return buf.Bytes(), nil
}

// CarService handles car operations
type CarService struct{}

// NewCarService creates a new car service
func NewCarService() *CarService {
	return &CarService{}
}

// GetCars retrieves all cars for a layout
func (s *CarService) GetCars(layoutID string) ([]*models.Car, error) {
	return db.GetCars(layoutID)
}

// GetCar retrieves a specific car by ID
func (s *CarService) GetCar(id string) (*models.Car, error) {
	return db.GetCar(id)
}

// CreateCar creates a new car
func (s *CarService) CreateCar(layoutID, number, carType, owner, home, industryID string) (*models.Car, error) {
	return db.CreateCar(layoutID, number, carType, owner, home, industryID)
}

// UpdateCar updates a car
func (s *CarService) UpdateCar(id, number, carType, owner, home, industryID string) (*models.Car, error) {
	return db.UpdateCar(id, number, carType, owner, home, industryID)
}

// DeleteCar deletes a car
func (s *CarService) DeleteCar(id string) error {
	return db.DeleteCar(id)
}

// IndustryService handles industry operations
type IndustryService struct{}

// NewIndustryService creates a new industry service
func NewIndustryService() *IndustryService {
	return &IndustryService{}
}

// GetIndustries retrieves all industries for a layout
func (s *IndustryService) GetIndustries(layoutID string) ([]*models.Industry, error) {
	return db.GetIndustries(layoutID)
}

// GetIndustry retrieves a specific industry by ID
func (s *IndustryService) GetIndustry(id string) (*models.Industry, error) {
	return db.GetIndustry(id)
}

// CreateIndustry creates a new industry
func (s *IndustryService) CreateIndustry(layoutID, name, abbr string) (*models.Industry, error) {
	return db.CreateIndustry(layoutID, name, abbr)
}

// UpdateIndustry updates an industry
func (s *IndustryService) UpdateIndustry(id, name, abbr string) (*models.Industry, error) {
	return db.UpdateIndustry(id, name, abbr)
}

// DeleteIndustry deletes an industry
func (s *IndustryService) DeleteIndustry(id string) error {
	return db.DeleteIndustry(id)
}

// AssignmentService handles car assignment operations
type AssignmentService struct{}

// NewAssignmentService creates a new assignment service
func NewAssignmentService() *AssignmentService {
	return &AssignmentService{}
}

// AssignCarsToTrains runs the core assignment algorithm
func (s *AssignmentService) AssignCarsToTrains(layoutID string, respectSidingLengths, assignDoors bool) (map[string]interface{}, error) {
	return s.AssignCarsToTrainsWithCtx(context.Background(), layoutID, respectSidingLengths, assignDoors)
}

// AssignCarsToTrainsWithCtx runs the core assignment algorithm with a context for tracing.
func (s *AssignmentService) AssignCarsToTrainsWithCtx(ctx context.Context, layoutID string, respectSidingLengths, assignDoors bool) (map[string]interface{}, error) {
	tracer := otel.Tracer("services")
	ctx, span := tracer.Start(ctx, "AssignCarsToTrains")
	defer span.End()
	span.SetAttributes(attribute.String("layout_id", layoutID), attribute.Bool("assign_doors", assignDoors), attribute.Bool("respect_siding_lengths", respectSidingLengths))

	// Domain metrics
	if metrics.AssignmentAttempts != nil {
		metrics.AssignmentAttempts.Inc()
	}
	start := time.Now()

	// Load all required data from database
	layout, err := db.GetLayout(layoutID)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to load layout: %v", err)
	}

	trains, err := db.GetTrains(layoutID)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to load trains: %v", err)
	}

	places, err := db.GetPlaces(layoutID)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to load places: %v", err)
	}

	cars, err := db.GetCars(layoutID)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to load cars: %v", err)
	}

	cargos, err := db.GetCargos(layoutID)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to load cargos: %v", err)
	}

	// Run the assignment algorithm
	assigner := algorithms.NewTrainAssigner(
		layout,
		trains,
		places,
		cars,
		cargos,
		assignDoors,
		respectSidingLengths,
	)

	errors := assigner.AssignCarsToTrains()

	// Count successful assignments
	assignedCount := 0
	for _, car := range cars {
		if car.CurrentTrainID != "" {
			assignedCount++
		}
	}

	// Save updated car assignments back to database
	for _, car := range cars {
		if car.CurrentTrainID != "" {
			_, err := db.UpdateCar(car.ID, car.Number, car.Type, car.Owner, car.HomeDivision, car.CurrentLocationID)
			if err != nil {
				errors = append(errors, fmt.Sprintf("Failed to save car %s: %v", car.ReportingMarks, err))
			}
		}
	}

	// Record results as span attributes and metrics
	span.SetAttributes(attribute.Int("total_cars", len(cars)), attribute.Int("assigned_cars", assignedCount), attribute.Int("error_count", len(errors)))
	if metrics.AssignmentDuration != nil {
		metrics.AssignmentDuration.Observe(time.Since(start).Seconds())
	}
	if len(errors) > 0 && metrics.AssignmentErrors != nil {
		metrics.AssignmentErrors.Add(float64(len(errors)))
	}

	return map[string]interface{}{
		"total_cars":      len(cars),
		"assigned_cars":   assignedCount,
		"unassigned_cars": len(cars) - assignedCount,
		"errors":          errors,
		"error_count":     len(errors),
	}, nil
}

// GenerateCargos creates and assigns new cargos for a session
func (s *AssignmentService) GenerateCargos(layoutID string, loadsToAdd int) (map[string]interface{}, error) {
	return s.GenerateCargosWithCtx(context.Background(), layoutID, loadsToAdd)
}

// GenerateCargosWithCtx creates and assigns new cargos for a session with tracing context.
func (s *AssignmentService) GenerateCargosWithCtx(ctx context.Context, layoutID string, loadsToAdd int) (map[string]interface{}, error) {
	tracer := otel.Tracer("services")
	ctx, span := tracer.Start(ctx, "GenerateCargos")
	defer span.End()
	span.SetAttributes(attribute.String("layout_id", layoutID), attribute.Int("loads_to_add", loadsToAdd))

	if metrics.AssignmentAttempts != nil {
		metrics.AssignmentAttempts.Inc()
	}
	start := time.Now()

	// Load layout and cars
	layout, err := db.GetLayout(layoutID)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to load layout: %v", err)
	}

	places, err := db.GetPlaces(layoutID)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to load places: %v", err)
	}

	cars, err := db.GetCars(layoutID)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to load cars: %v", err)
	}

	cargos, err := db.GetCargos(layoutID)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to load cargos: %v", err)
	}

	// Use CarAssigner to match cargos to cars
	carAssigner := algorithms.NewCarAssigner(cars)

	loadedCount := 0
	unloadableByType := make(map[string]int)

	for _, cargo := range cargos {
		for i := 0; i < loadsToAdd; i++ {
			if carAssigner.RemainingCars() == 0 {
				break
			}

			car := carAssigner.AssignedCarForCargo(cargo)
			if car == nil {
				if _, exists := unloadableByType[cargo.CarTypeRequired]; !exists {
					unloadableByType[cargo.CarTypeRequired] = 0
				}
				unloadableByType[cargo.CarTypeRequired]++
			} else {
				loadedCount++
				// Mark car as loaded and store cargo reference
				car.IsLoaded = true
				car.CargoID = cargo.ID
			}
		}
	}

	_ = layout
	_ = places

	span.SetAttributes(attribute.Int("total_cars", len(cars)), attribute.Int("loaded_cars", loadedCount))
	if metrics.AssignmentDuration != nil {
		metrics.AssignmentDuration.Observe(time.Since(start).Seconds())
	}

	return map[string]interface{}{
		"total_cars":           len(cars),
		"loaded_cars":          loadedCount,
		"unloadable_by_type":   unloadableByType,
		"remaining_empty_cars": carAssigner.RemainingCars(),
	}, nil
}

// ValidateLayout checks a layout for potential issues
func (s *AssignmentService) ValidateLayout(layoutID string) (map[string]interface{}, error) {
	return s.ValidateLayoutWithCtx(context.Background(), layoutID)
}

// ValidateLayoutWithCtx checks a layout for potential issues with tracing.
func (s *AssignmentService) ValidateLayoutWithCtx(ctx context.Context, layoutID string) (map[string]interface{}, error) {
	tracer := otel.Tracer("services")
	ctx, span := tracer.Start(ctx, "ValidateLayout")
	defer span.End()

	layout, err := db.GetLayout(layoutID)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to load layout: %v", err)
	}

	trains, err := db.GetTrains(layoutID)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to load trains: %v", err)
	}

	cars, err := db.GetCars(layoutID)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to load cars: %v", err)
	}

	cargos, err := db.GetCargos(layoutID)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to load cargos: %v", err)
	}

	places, err := db.GetPlaces(layoutID)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to load places: %v", err)
	}

	// Validate basic structure
	issues := []string{}

	if len(trains) == 0 {
		issues = append(issues, "No trains defined in layout")
	}

	if len(cars) == 0 {
		issues = append(issues, "No cars defined in layout")
	}

	if len(cargos) == 0 {
		issues = append(issues, "No cargos defined in layout")
	}

	if len(places) == 0 {
		issues = append(issues, "No stations defined in layout")
	}

	// Validate cargos
	for _, cargo := range cargos {
		if err := algorithms.ValidateCargo(cargo); err != nil {
			issues = append(issues, fmt.Sprintf("Cargo issue: %v", err))
		}
	}

	// Validate cars
	for _, car := range cars {
		if err := algorithms.ValidateCar(car); err != nil {
			issues = append(issues, fmt.Sprintf("Car issue: %v", err))
		}
	}

	// Check graph connectivity
	graph := algorithms.NewLayoutGraph(trains, places)
	for i, place1 := range places {
		canReach := 0
		for j, place2 := range places {
			if i != j {
				_, err := graph.FindPath(place1.ID, place2.ID)
				if err == nil {
					canReach++
				}
			}
		}
		if canReach == 0 && len(places) > 1 {
			issues = append(issues, fmt.Sprintf("Station %s is isolated (unreachable)", place1.Name))
		}
	}

	span.SetAttributes(attribute.Int("issue_count", len(issues)))

	return map[string]interface{}{
		"is_valid":      len(issues) == 0,
		"issue_count":   len(issues),
		"layout_name":   layout.Name,
		"train_count":   len(trains),
		"car_count":     len(cars),
		"cargo_count":   len(cargos),
		"station_count": len(places),
	}, nil
}
