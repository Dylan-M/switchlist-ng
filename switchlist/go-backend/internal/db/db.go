package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/dylanmyers/switchlist/internal/models"
	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB
var (
	idCounter int64
	idMutex   sync.Mutex
)

// InitDatabase initializes the SQLite database
func InitDatabase() error {
	dataDir := filepath.Join(os.Getenv("HOME"), ".switchlist")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}

	dbPath := filepath.Join(dataDir, "switchlist.db")

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	DB = db

	// Run schema
	schema, err := os.ReadFile("internal/db/schema.sql")
	if err != nil {
		return fmt.Errorf("failed to read schema: %w", err)
	}

	if _, err := db.Exec(string(schema)); err != nil {
		return fmt.Errorf("failed to execute schema: %w", err)
	}

	return nil
}

// Close closes the database connection
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// NextID generates a unique ID
func NextID() int64 {
	idMutex.Lock()
	defer idMutex.Unlock()
	idCounter++
	return idCounter
}

// Helper function to generate UUID-like IDs
func generateID() string {
	return fmt.Sprintf("id_%d_%d", time.Now().UnixNano(), NextID())
}

// Layout CRUD Operations
func GetAllLayouts() ([]*models.Layout, error) {
	rows, err := DB.Query("SELECT id, name FROM layouts WHERE deleted_at IS NULL ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var layouts []*models.Layout
	for rows.Next() {
		layout := &models.Layout{}
		if err := rows.Scan(&layout.ID, &layout.Name); err != nil {
			return nil, err
		}
		layouts = append(layouts, layout)
	}
	return layouts, nil
}

func GetLayout(id string) (*models.Layout, error) {
	layout := &models.Layout{}
	err := DB.QueryRow("SELECT id, name FROM layouts WHERE id = ? AND deleted_at IS NULL", id).
		Scan(&layout.ID, &layout.Name)
	if err != nil {
		return nil, err
	}
	return layout, nil
}

func CreateLayout(name string) (*models.Layout, error) {
	id := generateID()
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := DB.Exec(
		"INSERT INTO layouts (id, name, created_at, updated_at) VALUES (?, ?, ?, ?)",
		id, name, now, now,
	)
	if err != nil {
		return nil, err
	}
	return &models.Layout{ID: id, Name: name}, nil
}

func UpdateLayout(id, name string) (*models.Layout, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := DB.Exec(
		"UPDATE layouts SET name = ?, updated_at = ? WHERE id = ?",
		name, now, id,
	)
	if err != nil {
		return nil, err
	}
	return &models.Layout{ID: id, Name: name}, nil
}

func DeleteLayout(id string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := DB.Exec(
		"UPDATE layouts SET deleted_at = ? WHERE id = ?",
		now, id,
	)
	return err
}

// Train CRUD Operations
func GetTrains(layoutID string) ([]*models.Train, error) {
	rows, err := DB.Query(
		"SELECT id, name, type FROM trains WHERE layout_id = ? AND deleted_at IS NULL ORDER BY created_at DESC",
		layoutID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trains []*models.Train
	for rows.Next() {
		train := &models.Train{}
		if err := rows.Scan(&train.ID, &train.Name, &train.Type); err != nil {
			return nil, err
		}
		// Fetch associated car IDs
		carRows, err := DB.Query("SELECT car_id FROM train_cars WHERE train_id = ?", train.ID)
		if err != nil {
			return nil, err
		}
		for carRows.Next() {
			var carID string
			if err := carRows.Scan(&carID); err != nil {
				carRows.Close()
				return nil, err
			}
			train.CarIDs = append(train.CarIDs, carID)
		}
		carRows.Close()
		trains = append(trains, train)
	}
	return trains, nil
}

func GetTrain(id string) (*models.Train, error) {
	train := &models.Train{}
	err := DB.QueryRow(
		"SELECT id, name, type FROM trains WHERE id = ? AND deleted_at IS NULL",
		id,
	).Scan(&train.ID, &train.Name, &train.Type)
	if err != nil {
		return nil, err
	}
	// Fetch associated car IDs
	carRows, err := DB.Query("SELECT car_id FROM train_cars WHERE train_id = ?", id)
	if err != nil {
		return nil, err
	}
	defer carRows.Close()
	for carRows.Next() {
		var carID string
		if err := carRows.Scan(&carID); err != nil {
			return nil, err
		}
		train.CarIDs = append(train.CarIDs, carID)
	}
	return train, nil
}

func CreateTrain(layoutID, name string) (*models.Train, error) {
	id := generateID()
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := DB.Exec(
		"INSERT INTO trains (id, name, type, layout_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
		id, name, "manifest", layoutID, now, now,
	)
	if err != nil {
		return nil, err
	}
	return &models.Train{ID: id, Name: name, Type: "manifest", CarIDs: []string{}}, nil
}

func UpdateTrain(id, name string) (*models.Train, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	train := &models.Train{}
	err := DB.QueryRow("SELECT id, type FROM trains WHERE id = ?", id).Scan(&train.ID, &train.Type)
	if err != nil {
		return nil, err
	}
	_, err = DB.Exec(
		"UPDATE trains SET name = ?, updated_at = ? WHERE id = ?",
		name, now, id,
	)
	if err != nil {
		return nil, err
	}
	train.Name = name
	train.ID = id
	return train, nil
}

func DeleteTrain(id string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := DB.Exec(
		"UPDATE trains SET deleted_at = ? WHERE id = ?",
		now, id,
	)
	return err
}

func AssignCarsToTrain(trainID string, carIDs []string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	for _, carID := range carIDs {
		_, err := DB.Exec(
			"UPDATE cars SET train_id = ?, updated_at = ? WHERE id = ?",
			trainID, now, carID,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

// Car CRUD Operations
func GetCars(layoutID string) ([]*models.Car, error) {
	rows, err := DB.Query(
		"SELECT id, number, type, owner, home, industry_id FROM cars WHERE layout_id = ? AND deleted_at IS NULL ORDER BY created_at DESC",
		layoutID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cars []*models.Car
	for rows.Next() {
		car := &models.Car{}
		if err := rows.Scan(&car.ID, &car.Number, &car.Type, &car.Owner, &car.Home, &car.IndustryID); err != nil {
			return nil, err
		}
		cars = append(cars, car)
	}
	return cars, nil
}

func GetCar(id string) (*models.Car, error) {
	car := &models.Car{}
	err := DB.QueryRow(
		"SELECT id, number, type, owner, home, industry_id FROM cars WHERE id = ? AND deleted_at IS NULL",
		id,
	).Scan(&car.ID, &car.Number, &car.Type, &car.Owner, &car.Home, &car.IndustryID)
	if err != nil {
		return nil, err
	}
	return car, nil
}

func CreateCar(number, carType, owner, home, industryID string) (*models.Car, error) {
	id := generateID()
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := DB.Exec(
		"INSERT INTO cars (id, number, type, owner, home, industry_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		id, number, carType, owner, home, industryID, now, now,
	)
	if err != nil {
		return nil, err
	}
	return &models.Car{
		ID:         id,
		Number:     number,
		Type:       carType,
		Owner:      owner,
		Home:       home,
		IndustryID: industryID,
	}, nil
}

func UpdateCar(id, number, carType, owner, home, industryID string) (*models.Car, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := DB.Exec(
		"UPDATE cars SET number = ?, type = ?, owner = ?, home = ?, industry_id = ?, updated_at = ? WHERE id = ?",
		number, carType, owner, home, industryID, now, id,
	)
	if err != nil {
		return nil, err
	}
	return &models.Car{
		ID:         id,
		Number:     number,
		Type:       carType,
		Owner:      owner,
		Home:       home,
		IndustryID: industryID,
	}, nil
}

func DeleteCar(id string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := DB.Exec(
		"UPDATE cars SET deleted_at = ? WHERE id = ?",
		now, id,
	)
	return err
}

// Industry CRUD Operations
func GetIndustries(layoutID string) ([]*models.Industry, error) {
	rows, err := DB.Query(
		"SELECT id, name, abbr FROM industries WHERE layout_id = ? AND deleted_at IS NULL ORDER BY created_at DESC",
		layoutID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var industries []*models.Industry
	for rows.Next() {
		industry := &models.Industry{}
		if err := rows.Scan(&industry.ID, &industry.Name, &industry.Abbr); err != nil {
			return nil, err
		}
		industries = append(industries, industry)
	}
	return industries, nil
}

func GetIndustry(id string) (*models.Industry, error) {
	industry := &models.Industry{}
	err := DB.QueryRow(
		"SELECT id, name, abbr FROM industries WHERE id = ? AND deleted_at IS NULL",
		id,
	).Scan(&industry.ID, &industry.Name, &industry.Abbr)
	if err != nil {
		return nil, err
	}
	return industry, nil
}

func CreateIndustry(layoutID, name, abbr string) (*models.Industry, error) {
	id := generateID()
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := DB.Exec(
		"INSERT INTO industries (id, name, abbr, layout_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
		id, name, abbr, layoutID, now, now,
	)
	if err != nil {
		return nil, err
	}
	return &models.Industry{ID: id, Name: name, Abbr: abbr}, nil
}

func UpdateIndustry(id, name, abbr string) (*models.Industry, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := DB.Exec(
		"UPDATE industries SET name = ?, abbr = ?, updated_at = ? WHERE id = ?",
		name, abbr, now, id,
	)
	if err != nil {
		return nil, err
	}
	return &models.Industry{ID: id, Name: name, Abbr: abbr}, nil
}

func DeleteIndustry(id string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := DB.Exec(
		"UPDATE industries SET deleted_at = ? WHERE id = ?",
		now, id,
	)
	return err
}
