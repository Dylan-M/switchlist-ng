package models

// Train represents a train with assigned cars
type Train struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Type      string   `json:"type"` // Local, manifest, etc.
	CarIDs    []string `json:"car_ids"`
	Stops     []string `json:"stops"`      // Station IDs in route order
	MaxLength int      `json:"max_length"` // Maximum train length in feet
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

// Car represents a railroad car
type Car struct {
	ID                 string `json:"id"`
	Number             string `json:"number"`
	ReportingMarks     string `json:"reporting_marks"` // e.g., "SP 1234"
	Type               string `json:"type"`            // Box, Flat, Tank, etc.
	Owner              string `json:"owner"`
	HomeDivision       string `json:"home_division"`        // Where the car wants to go home
	CurrentLocationID  string `json:"current_location_id"`  // Current industry/yard
	CurrentTrainID     string `json:"current_train_id"`     // Current train assignment
	CargoID            string `json:"cargo_id"`             // Current cargo
	Length             int    `json:"length"`               // Car length in feet
	IsLoaded           bool   `json:"is_loaded"`            // Whether car has cargo
	NextStopID         string `json:"next_stop_id"`         // Next delivery location
	IntermediateDestID string `json:"intermediate_dest_id"` // Intermediate staging yard
	DaysUntilUnloaded  int    `json:"days_until_unloaded"`
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
}

// Industry represents a location/industry
type Industry struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Abbr          string   `json:"abbr"`
	PlaceID       string   `json:"place_id"` // Station where this industry is located
	CarTypes      []string `json:"car_types"`
	AvailCars     int      `json:"avail_cars"`
	HasDoors      bool     `json:"has_doors"`       // Whether specific door spotting is enabled
	NumberOfDoors int      `json:"number_of_doors"` // Number of spotting doors
	SidingLength  int      `json:"siding_length"`   // Maximum length in feet
	Division      string   `json:"division"`        // Division requirement for cars
	CreatedAt     string   `json:"created_at"`
	UpdatedAt     string   `json:"updated_at"`
}

// Layout represents the layout configuration
type Layout struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Industries []Industry `json:"industries"`
	CreatedAt  string     `json:"created_at"`
	UpdatedAt  string     `json:"updated_at"`
}

// Place represents a station/town in the layout
type Place struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Industries []*Industry `json:"industries"`
	Yards      []*Yard     `json:"yards"`
	Division   string      `json:"division"`
	IsOffline  bool        `json:"is_offline"`
	CreatedAt  string      `json:"created_at"`
	UpdatedAt  string      `json:"updated_at"`
}

// Yard represents an inline yard at a place
type Yard struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	PlaceID      string `json:"place_id"`
	SidingLength int    `json:"siding_length"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

// Cargo represents goods being transported
type Cargo struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	SourceID        string `json:"source_id"`
	DestinationID   string `json:"destination_id"`
	CarTypeRequired string `json:"car_type_required"`
	CarsPerMonth    int    `json:"cars_per_month"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

// TrainStop represents a station stop on a train route
type TrainStop struct {
	StationID string
	Order     int
}

// CarAssignment represents the assignment of a car to a train
type CarAssignment struct {
	CarID                 string
	TrainID               string
	SourceIndustryID      string
	DestinationIndustryID string
	NextStop              string
	IntermediateDestID    string
	CurrentLocation       string
	DoorNumber            *int
	Success               bool
	Error                 string
}

// DoorAssignment represents door spotting for a car at an industry
type DoorAssignment struct {
	CarID      string `json:"car_id"`
	IndustryID string `json:"industry_id"`
	DoorNumber int    `json:"door_number"`
}
