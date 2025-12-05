package services

import (
	"fmt"

	"github.com/dylanmyers/switchlist/internal/db"
	"github.com/dylanmyers/switchlist/internal/models"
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
	// TODO: Implement switch list generation in Phase 6
	return nil, fmt.Errorf("not yet implemented")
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
func (s *CarService) CreateCar(number, carType, owner, home, industryID string) (*models.Car, error) {
	return db.CreateCar(number, carType, owner, home, industryID)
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
