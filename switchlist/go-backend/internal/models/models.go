package models

// Train represents a train with assigned cars
type Train struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Type      string   `json:"type"` // Local, manifest, etc.
	CarIDs    []string `json:"car_ids"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

// Car represents a railroad car
type Car struct {
	ID         string `json:"id"`
	Number     string `json:"number"`
	Type       string `json:"type"` // Box, Flat, Tank, etc.
	Owner      string `json:"owner"`
	Home       string `json:"home"`
	IndustryID string `json:"industry_id"`
	Cargo      string `json:"cargo"`
	Note       string `json:"note"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

// Industry represents a location/industry
type Industry struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Abbr      string   `json:"abbr"`
	CarTypes  []string `json:"car_types"`
	AvailCars int      `json:"avail_cars"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

// Layout represents the layout configuration
type Layout struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Industries []Industry `json:"industries"`
	CreatedAt  string     `json:"created_at"`
	UpdatedAt  string     `json:"updated_at"`
}
