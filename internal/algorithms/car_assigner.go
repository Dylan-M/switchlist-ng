//
// car_assigner.go - Cargo to car matching and load assignment
//
// Based on original SwitchList-NG algorithm by Robert Bowdidge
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

package algorithms

import (
	"fmt"
	"math/rand"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

// CarAssigner handles matching available cars to cargo loads
// It selects appropriate cars based on type requirements and division preferences
type CarAssigner struct {
	availableCars []*models.Car
	usedCars      map[string]bool
}

// NewCarAssigner creates a new car assigner
func NewCarAssigner(cars []*models.Car) *CarAssigner {
	return &CarAssigner{
		availableCars: cars,
		usedCars:      make(map[string]bool),
	}
}

// AssignedCarForCargo finds the best available car for a cargo
func (ca *CarAssigner) AssignedCarForCargo(cargo *models.Cargo) *models.Car {
	var candidates []*models.Car

	// Filter cars that match cargo requirements
	for _, car := range ca.availableCars {
		if ca.usedCars[car.ID] {
			continue // Already assigned
		}

		if !ca.carSuitableForCargo(car, cargo) {
			continue
		}

		candidates = append(candidates, car)
	}

	if len(candidates) == 0 {
		return nil
	}

	// Prefer cars that want to return home in the cargo's direction
	preferred := ca.preferredCars(candidates, cargo)
	if len(preferred) > 0 {
		candidates = preferred
	}

	// Pick a random car from remaining candidates
	chosen := candidates[rand.Intn(len(candidates))]
	ca.usedCars[chosen.ID] = true

	return chosen
}

// carSuitableForCargo checks if a car meets cargo type requirements
func (ca *CarAssigner) carSuitableForCargo(car *models.Car, cargo *models.Cargo) bool {
	// If cargo specifies car type and car has type, must match
	if cargo.CarTypeRequired != "" && car.Type != "" {
		if cargo.CarTypeRequired != car.Type {
			return false
		}
	}

	// Check division preferences
	// If source division is undefined, car can be used in any case
	// If source division is defined and doesn't match car's home division or destination division,
	// the car would rather go home empty
	sourceDiv := "" // Would come from source industry
	destDiv := ""   // Would come from destination industry

	if sourceDiv == "" {
		return true // No division restriction
	}

	if destDiv == "" {
		return true // No division restriction
	}

	// If car has home division set, check if it matches either source or destination
	if car.HomeDivision != "" {
		if car.HomeDivision == sourceDiv || car.HomeDivision == destDiv {
			return true
		}
		// Car prefers to go home empty, not take this cargo
		return false
	}

	return true
}

// preferredCars returns cars that want to travel in the cargo's direction
func (ca *CarAssigner) preferredCars(candidates []*models.Car, cargo *models.Cargo) []*models.Car {
	var preferred []*models.Car

	for _, car := range candidates {
		// Simplified: prefer cars without a home division (no preferences)
		// or cars whose home division matches the destination
		if car.HomeDivision == "" || car.HomeDivision == cargo.DestinationID {
			preferred = append(preferred, car)
		}
	}

	if len(preferred) > 0 {
		return preferred
	}

	// If no preferred cars, return all candidates
	return candidates
}

// RemainingCars returns count of cars still available
func (ca *CarAssigner) RemainingCars() int {
	count := 0
	for _, car := range ca.availableCars {
		if !ca.usedCars[car.ID] {
			count++
		}
	}
	return count
}

// Reset clears assignments for re-running
func (ca *CarAssigner) Reset() {
	ca.usedCars = make(map[string]bool)
}

// AssignmentSummary returns statistics about assignments
func (ca *CarAssigner) AssignmentSummary() map[string]interface{} {
	return map[string]interface{}{
		"total_cars":     len(ca.availableCars),
		"assigned_cars":  len(ca.usedCars),
		"remaining_cars": ca.RemainingCars(),
	}
}

// CargosPerMonth calculates total cargos per month across all cargos
// This helps determine how many cars to load per session
func CalculateCargosPerMonth(cargos []*models.Cargo) int {
	total := 0
	for _, cargo := range cargos {
		total += cargo.CarsPerMonth
	}
	return total
}

// CalculateLoadsPerDay calculates expected loads per session/day
func CalculateLoadsPerDay(cargos []*models.Cargo, daysPerMonth int) int {
	if daysPerMonth <= 0 {
		daysPerMonth = 30
	}
	totalPerMonth := CalculateCargosPerMonth(cargos)
	return (totalPerMonth + daysPerMonth - 1) / daysPerMonth // Round up
}

// ValidateCargo checks cargo for missing/invalid fields
func ValidateCargo(cargo *models.Cargo) error {
	if cargo.Name == "" {
		return fmt.Errorf("cargo name cannot be empty")
	}
	if cargo.SourceID == "" {
		return fmt.Errorf("cargo '%s' does not have source set", cargo.Name)
	}
	if cargo.DestinationID == "" {
		return fmt.Errorf("cargo '%s' does not have destination set", cargo.Name)
	}
	return nil
}

// ValidateCar checks car for missing/invalid fields
func ValidateCar(car *models.Car) error {
	if car.ReportingMarks == "" {
		return fmt.Errorf("car reporting marks cannot be empty")
	}
	if car.Type == "" {
		return fmt.Errorf("car %s does not have type set", car.ReportingMarks)
	}
	return nil
}
