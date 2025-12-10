//
// assigner.go - Train assignment and door spotting algorithms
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
	"sort"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

// TrainAssigner handles the core car-to-train assignment algorithm
// It assigns freight cars to trains, respecting car types, train routes,
// divisions, and optionally siding lengths and door spotting.
type TrainAssigner struct {
	layout                *models.Layout
	trains                []*models.Train
	graph                 *LayoutGraph
	cars                  []*models.Car
	cargos                []*models.Cargo
	errors                []string
	assignDoors           bool
	respectSidingLengths  bool
	stationReachability   map[string]map[string]bool // Car type -> station reachability
	doorAssignments       map[string]*DoorAssignmentRecorder
	carsPerIndustrySiding map[string]int // Industry ID -> current length used
	rng                   *rand.Rand
}

// NewTrainAssigner creates a new train assigner
func NewTrainAssigner(
	layout *models.Layout,
	trains []*models.Train,
	places []*models.Place,
	cars []*models.Car,
	cargos []*models.Cargo,
	assignDoors bool,
	respectSidingLengths bool,
) *TrainAssigner {
	return &TrainAssigner{
		layout:                layout,
		trains:                trains,
		graph:                 NewLayoutGraph(trains, places),
		cars:                  cars,
		cargos:                cargos,
		errors:                []string{},
		assignDoors:           assignDoors,
		respectSidingLengths:  respectSidingLengths,
		stationReachability:   make(map[string]map[string]bool),
		doorAssignments:       make(map[string]*DoorAssignmentRecorder),
		carsPerIndustrySiding: make(map[string]int),
		rng:                   rand.New(rand.NewSource(1)),
	}
}

// SetRandomSeed sets deterministic RNG seed for repeatable tests.
func (ta *TrainAssigner) SetRandomSeed(seed int64) {
	ta.rng = rand.New(rand.NewSource(seed))
}

// GetDoorAssignments returns the list of door assignments recorded for this assigner's layout.
func (ta *TrainAssigner) GetDoorAssignments() []models.DoorAssignment {
	if rec, ok := ta.doorAssignments[ta.layout.ID]; ok && rec != nil {
		return rec.ExportAssignments()
	}
	return nil
}

// GetTrainSizeCounts builds a TrainSizeVector for given cars and stops and returns counts (export helper).
func GetTrainSizeCounts(cars []*models.Car, stops []string) []int {
	v := NewTrainSizeVector(cars, stops)
	return v.counts
}

// AssignCarsToTrains assigns all unassigned cars to appropriate trains
func (ta *TrainAssigner) AssignCarsToTrains() []string {
	// Build reachability graph for each car type
	ta.buildStationReachability()

	// Get all unassigned cars (those not currently on a train)
	var unassignedCars []*models.Car
	for _, car := range ta.cars {
		if car.CurrentTrainID == "" {
			unassignedCars = append(unassignedCars, car)
		}
	}

	// Randomize car order for fairness using deterministic RNG (unless seed changed)
	ta.rng.Shuffle(len(unassignedCars), func(i, j int) {
		unassignedCars[i], unassignedCars[j] = unassignedCars[j], unassignedCars[i]
	})

	// Assign each car
	var carsMoved []*models.Car
	for _, car := range unassignedCars {
		if ta.assignCarToTrain(car) == CarAssignmentSuccess {
			carsMoved = append(carsMoved, car)
		}
	}

	// If respecting siding lengths, remove cars that overflow
	if ta.respectSidingLengths {
		ta.leaveBehindOverflowingCars()
	}

	// Assign doors if enabled
	if ta.assignDoors {
		ta.assignCarDoors(carsMoved)
	}

	return ta.errors
}

// assignCarToTrain attempts to assign a car to an appropriate train
func (ta *TrainAssigner) assignCarToTrain(car *models.Car) CarAssignmentStatus {
	// Validate car has a destination
	if car.CargoID == "" {
		// Empty car - find home division routing
		return ta.routeEmptyCar(car)
	}

	// Find cargo for this car
	var cargo *models.Cargo
	for _, c := range ta.cargos {
		if c.ID == car.CargoID {
			cargo = c
			break
		}
	}
	if cargo == nil {
		ta.addError(fmt.Sprintf("Cargo not found for car %s", car.ReportingMarks))
		return CarAssignmentRoutingProblem
	}

	// Validate cargo has source and destination
	if cargo.SourceID == "" {
		ta.addError(fmt.Sprintf("Cargo '%s' does not have source set", cargo.Name))
		return CarAssignmentRoutingProblem
	}
	if cargo.DestinationID == "" {
		ta.addError(fmt.Sprintf("Cargo '%s' does not have destination set", cargo.Name))
		return CarAssignmentRoutingProblem
	}

	// Find route from current location to destination
	route, err := ta.routeForCar(car, cargo.SourceID, cargo.DestinationID)
	if err != nil {
		ta.addError(err.Error())
		return CarAssignmentRoutingProblem
	}

	if len(route) == 0 {
		ta.addError(fmt.Sprintf("No route for car %s from %s to %s",
			car.ReportingMarks, cargo.SourceID, cargo.DestinationID))
		return CarAssignmentRoutingProblem
	}

	// Find train and assign car
	return ta.assignCarToTrainForRoute(car, route)
}

// routeEmptyCar handles routing for empty cars back to their home division
func (ta *TrainAssigner) routeEmptyCar(car *models.Car) CarAssignmentStatus {
	if car.HomeDivision == "" {
		// No home division - car stays put
		return CarAssignmentNoMoveNeeded
	}

	// Find a yard in the home division
	var homeYard *models.Yard
	for _, node := range ta.graph.stationNodes {
		if node.Station != nil && node.Station.Division == car.HomeDivision && len(node.Station.Yards) > 0 {
			homeYard = node.Station.Yards[0]
			break
		}
	}

	if homeYard == nil {
		ta.addError(fmt.Sprintf("No home yard found for car %s in division %s",
			car.ReportingMarks, car.HomeDivision))
		return CarAssignmentRoutingProblem
	}

	car.NextStopID = homeYard.ID
	return CarAssignmentSuccess
}

// routeForCar calculates a route from source to destination
func (ta *TrainAssigner) routeForCar(car *models.Car, sourceID, destID string) ([]string, error) {
	// If destination is an "offline" place (no industries and no yards),
	// treat destination as any staging yard on the layout (places with yards).
	destNode := ta.graph.GetNode(destID)
	isOffline := false
	if destNode != nil && destNode.Station != nil && destNode.Station.IsOffline {
		isOffline = true
	}

	// If already at source, next move is from source to destination (or to staging if offline)
	if car.CurrentLocationID == sourceID {
		if !isOffline {
			return ta.graph.FindPath(sourceID, destID)
		}
		// Try to find a staging yard path from source
		for _, node := range ta.graph.stationNodes {
			if node.Station != nil && len(node.Station.Yards) > 0 {
				p, err := ta.graph.FindPath(sourceID, node.Station.ID)
				if err == nil {
					return p, nil
				}
			}
		}
		return nil, fmt.Errorf("no path to staging for offline destination %s", destID)
	}

	// If not at source yet, route to source first
	pathToSource, err := ta.graph.FindPath(car.CurrentLocationID, sourceID)
	if err != nil {
		return nil, err
	}

	// Then route from source to destination (or to staging yards if offline)
	if !isOffline {
		pathToDestination, err := ta.graph.FindPath(sourceID, destID)
		if err != nil {
			return nil, err
		}
		// Combine paths, removing duplicate source
		route := append(pathToSource, pathToDestination[1:]...)
		return route, nil
	}

	// Destination is offline: try any yard as end station
	for _, node := range ta.graph.stationNodes {
		if node.Station != nil && len(node.Station.Yards) > 0 {
			pathToYard, err := ta.graph.FindPath(sourceID, node.Station.ID)
			if err == nil {
				route := append(pathToSource, pathToYard[1:]...)
				return route, nil
			}
		}
	}
	return nil, fmt.Errorf("no route to any staging yard for offline destination %s", destID)
}

// assignCarToTrainForRoute assigns a car to a train for a given route
func (ta *TrainAssigner) assignCarToTrainForRoute(car *models.Car, route []string) CarAssignmentStatus {
	if len(route) == 0 {
		return CarAssignmentNoMoveNeeded
	}

	// For single-station routes, find a local train
	if len(route) == 1 {
		// Stay local but transfer
		return CarAssignmentNoMoveNeeded
	}

	// Find a train that services this route
	nextStation := route[1]
	train := ta.findTrainForRoute(car, route[0], nextStation)
	if train == nil {
		ta.addError(fmt.Sprintf("No train available for car %s from %s to %s",
			car.ReportingMarks, route[0], nextStation))
		return CarAssignmentNoTrainsWithSpace
	}

	// Assign car to train
	car.CurrentTrainID = train.ID
	car.NextStopID = nextStation

	// If multi-step route, set intermediate destination
	if len(route) > 2 {
		car.IntermediateDestID = route[1] // First yard to stop at
	}

	return CarAssignmentSuccess
}

// findTrainForRoute finds a train that can handle the car for the next route step
func (ta *TrainAssigner) findTrainForRoute(car *models.Car, fromStationID, toStationID string) *models.Train {
	for _, train := range ta.trains {
		if ta.trainServicesRoute(train, fromStationID, toStationID) {
			if ta.trainCanAcceptCar(train, car) {
				return train
			}
		}
	}
	return nil
}

// trainServicesRoute checks if a train goes from one station to another
func (ta *TrainAssigner) trainServicesRoute(train *models.Train, from, to string) bool {
	fromIdx := -1
	toIdx := -1

	for i, stop := range train.Stops {
		if stop == from {
			fromIdx = i
		}
		if stop == to {
			toIdx = i
		}
	}

	return fromIdx != -1 && toIdx != -1 && toIdx > fromIdx
}

// trainCanAcceptCar checks if a train can accept this car
func (ta *TrainAssigner) trainCanAcceptCar(train *models.Train, car *models.Car) bool {
	// Check train length if limiting. Use TrainSizeVector semantics matching ObjC:
	if ta.respectSidingLengths && train.MaxLength > 0 {
		// Build car objects for cars currently on the train in visit order.
		var currentCars []*models.Car
		for _, cid := range train.CarIDs {
			for _, c := range ta.cars {
				if c.ID == cid {
					currentCars = append(currentCars, c)
					break
				}
			}
		}

		// Build stop list for the train.
		stops := train.Stops
		// If train stops are not set, fallback to simple sum-based check.
		if len(stops) == 0 {
			currentLength := ta.calculateTrainLength(train)
			if currentLength+car.Length > train.MaxLength {
				return false
			}
			return true
		}

		currVec := NewTrainSizeVector(currentCars, stops)
		addedVec := NewTrainSizeVector([]*models.Car{car}, stops)
		currVec.AddVector(addedVec)
		if currVec.ExceedsLength(train.MaxLength) {
			return false
		}
	}
	return true
}

// calculateTrainLength sums the length of all cars on a train
func (ta *TrainAssigner) calculateTrainLength(train *models.Train) int {
	length := 0
	for _, carID := range train.CarIDs {
		for _, car := range ta.cars {
			if car.ID == carID {
				length += car.Length
				break
			}
		}
	}
	return length
}

// leaveBehindOverflowingCars removes cars from trains if sidings overflow
func (ta *TrainAssigner) leaveBehindOverflowingCars() {
	// Build map of arriving cars at each siding
	arrivingCars := make(map[string][]*models.Car)
	for _, car := range ta.cars {
		if car.CurrentTrainID != "" && car.NextStopID != "" {
			arrivingCars[car.NextStopID] = append(arrivingCars[car.NextStopID], car)
		}
	}

	// Find industries with siding length limits
	var overflowingIndustries []*models.Car
	for industryID, cars := range arrivingCars {
		// Find the industry
		var totalLength int
		for _, car := range cars {
			totalLength += car.Length
		}

		// In a real implementation, we'd check the siding length from the industry model
		// For now, check against a reasonable limit
		const maxSidingLength = 500
		if totalLength > maxSidingLength {
			// Mark cars for removal (keep first ones, remove extras)
			sortedCars := make([]*models.Car, len(cars))
			copy(sortedCars, cars)
			sort.Slice(sortedCars, func(i, j int) bool {
				return sortedCars[i].CreatedAt < sortedCars[j].CreatedAt
			})

			currentLength := 0
			for _, car := range sortedCars {
				currentLength += car.Length
				if currentLength > maxSidingLength {
					overflowingIndustries = append(overflowingIndustries, car)
				}
			}
		}

		_ = industryID // Suppress unused warning
	}

	// Unassign overflowing cars
	for _, car := range overflowingIndustries {
		car.CurrentTrainID = ""
		ta.addError(fmt.Sprintf("Car %s leaves behind due to siding overflow at %s",
			car.ReportingMarks, car.NextStopID))
	}
}

// assignCarDoors assigns cars to specific doors at industries
func (ta *TrainAssigner) assignCarDoors(carsMoved []*models.Car) {
	// Initialize door assignment recorder if needed
	if _, ok := ta.doorAssignments[ta.layout.ID]; !ok {
		ta.doorAssignments[ta.layout.ID] = NewDoorAssignmentRecorder()
	}

	recorder := ta.doorAssignments[ta.layout.ID]

	// For each car, assign a door at its destination
	for _, car := range carsMoved {
		if car.NextStopID == "" {
			continue
		}

		node := ta.graph.GetNode(car.NextStopID)
		if node == nil || node.Station == nil {
			continue
		}

		// Try to find an industry at the station that uses doors.
		assigned := false
		for _, industry := range node.Station.Industries {
			if industry == nil || !industry.HasDoors || industry.NumberOfDoors <= 0 {
				continue
			}

			doorCount := industry.NumberOfDoors
			occupied := make([]bool, doorCount+1)

			// Mark doors occupied by cars currently at this station (not on our train)
			for _, existing := range ta.cars {
				if existing.CurrentLocationID == node.Station.ID {
					if d := recorder.GetDoor(existing); d != nil {
						if *d > 0 && *d <= doorCount {
							occupied[*d] = true
						}
					}
				}
			}

			// Mark doors taken by already-recorded arriving cars for this industry
			for _, existing := range recorder.industryToCarMapping[industry.ID] {
				if d := recorder.GetDoor(existing); d != nil {
					if *d > 0 && *d <= doorCount {
						occupied[*d] = true
					}
				}
			}

			// Find free doors
			var free []int
			for i := 1; i <= doorCount; i++ {
				if !occupied[i] {
					free = append(free, i)
				}
			}
			if len(free) == 0 {
				continue
			}

			// Choose randomly among free doors using our RNG.
			idx := ta.rng.Intn(len(free))
			chosen := free[idx]
			recorder.SetCarDoor(car, industry, chosen)
			assigned = true
			break
		}
		if !assigned {
			// No industry door assignment possible; skip.
		}
	}
}

// buildStationReachability builds a reachability map for routing decisions
func (ta *TrainAssigner) buildStationReachability() {
	// Build reachability map similar to ObjC: for each train and each stop index,
	// a start station can reach all later stations on the same train. Yards are
	// prioritized earlier in the reachable list.
	reach := make(map[string]map[string]bool)
	for _, tr := range ta.trains {
		if len(tr.Stops) == 0 {
			continue
		}
		for i := 0; i < len(tr.Stops)-1; i++ {
			start := tr.Stops[i]
			if _, ok := reach[start]; !ok {
				reach[start] = make(map[string]bool)
			}
			for j := i + 1; j < len(tr.Stops); j++ {
				dest := tr.Stops[j]
				reach[start][dest] = true
			}
		}
	}
	// Save under "all" car type for now.
	ta.stationReachability["all"] = make(map[string]bool)
	for from, tos := range reach {
		// flatten presence (map keyed by string of pair) to simple "from->to" reachable map.
		for to := range tos {
			ta.stationReachability["all"][from+"->"+to] = true
		}
	}
}

// addError adds an error message to the error list
func (ta *TrainAssigner) addError(msg string) {
	ta.errors = append(ta.errors, msg)
}

// DoorAssignmentRecorder tracks door assignments for industries
type DoorAssignmentRecorder struct {
	industryToCarMapping map[string][]*models.Car
	carToDoorMapping     map[string]int
}

// NewDoorAssignmentRecorder creates a new door assignment recorder
func NewDoorAssignmentRecorder() *DoorAssignmentRecorder {
	return &DoorAssignmentRecorder{
		industryToCarMapping: make(map[string][]*models.Car),
		carToDoorMapping:     make(map[string]int),
	}
}

// SetCarDoor assigns a car to a specific door
func (dar *DoorAssignmentRecorder) SetCarDoor(car *models.Car, industry *models.Industry, door int) {
	dar.industryToCarMapping[industry.ID] = append(dar.industryToCarMapping[industry.ID], car)
	dar.carToDoorMapping[car.ID] = door
}

// GetDoor retrieves the assigned door for a car
func (dar *DoorAssignmentRecorder) GetDoor(car *models.Car) *int {
	if door, ok := dar.carToDoorMapping[car.ID]; ok {
		return &door
	}
	return nil
}

// ExportAssignments returns a slice of models.DoorAssignment for external use.
func (dar *DoorAssignmentRecorder) ExportAssignments() []models.DoorAssignment {
	var out []models.DoorAssignment
	for industryID, cars := range dar.industryToCarMapping {
		for _, car := range cars {
			if d := dar.GetDoor(car); d != nil {
				out = append(out, models.DoorAssignment{CarID: car.ID, IndustryID: industryID, DoorNumber: *d})
			}
		}
	}
	return out
}

// CarAssignmentStatus represents the result of a car assignment attempt
type CarAssignmentStatus int

const (
	CarAssignmentSuccess CarAssignmentStatus = iota
	CarAssignmentRoutingProblem
	CarAssignmentNoMoveNeeded
	CarAssignmentNoRoomAtDestination
	CarAssignmentNoTrainsWithSpace
)
