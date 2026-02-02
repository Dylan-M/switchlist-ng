package db

import (
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Dylan-M/switchlist-ng/internal/models"
	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaFS embed.FS

var DB *sql.DB
var (
	idCounter int64
	idMutex   sync.Mutex
)

// InitDatabase initializes the SQLite database
func InitDatabase() error {
	dataDir := filepath.Join(os.Getenv("HOME"), ".switchlist-ng")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}

	dbPath := filepath.Join(dataDir, "switchlist-ng.db")

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	// Configure SQLite pragmas to reduce lock contention in CI/tests
	pragmas := []string{
		"PRAGMA busy_timeout = 30000",      // 30 seconds timeout for locked database
		"PRAGMA journal_mode = WAL",        // Write-ahead logging for better concurrency
		"PRAGMA synchronous = NORMAL",      // Reduce sync overhead, safer than OFF with WAL
	}
	for _, pragma := range pragmas {
		if _, err := db.Exec(pragma); err != nil {
			return fmt.Errorf("failed to execute %s: %w", pragma, err)
		}
	}
	// Set connection pool to match expected concurrent connections
	db.SetMaxOpenConns(25)

	DB = db

	// Use embedded schema.sql so builds with -trimpath still work
	schemaBytes, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		return fmt.Errorf("failed to read embedded schema: %w", err)
	}
	if _, err := db.Exec(string(schemaBytes)); err != nil {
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
		"SELECT id, name, train_type FROM trains WHERE layout_id = ? AND deleted_at IS NULL ORDER BY created_at DESC",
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
		"SELECT id, name, train_type FROM trains WHERE id = ? AND deleted_at IS NULL",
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
		"INSERT INTO trains (id, name, train_type, layout_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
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
	err := DB.QueryRow("SELECT id, train_type FROM trains WHERE id = ?", id).Scan(&train.ID, &train.Type)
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
	// Validate train exists
	var tmp string
	if err := DB.QueryRow("SELECT id FROM trains WHERE id = ? AND deleted_at IS NULL", trainID).Scan(&tmp); err != nil {
		return fmt.Errorf("train not found: %s", trainID)
	}

	// Validate each car exists before inserting relationship
	for _, carID := range carIDs {
		if err := DB.QueryRow("SELECT id FROM cars WHERE id = ? AND deleted_at IS NULL", carID).Scan(&tmp); err != nil {
			return fmt.Errorf("car not found: %s", carID)
		}
		id := generateID()
		_, err := DB.Exec(
			"INSERT INTO train_cars (id, train_id, car_id, created_at) VALUES (?, ?, ?, ?)",
			id, trainID, carID, now,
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
		"SELECT id, number, car_type, owner, home, current_location FROM cars WHERE layout_id = ? AND deleted_at IS NULL ORDER BY created_at DESC",
		layoutID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cars []*models.Car
	for rows.Next() {
		car := &models.Car{}
		if err := rows.Scan(&car.ID, &car.Number, &car.Type, &car.Owner, &car.HomeDivision, &car.CurrentLocationID); err != nil {
			return nil, err
		}
		cars = append(cars, car)
	}
	return cars, nil
}

func GetCar(id string) (*models.Car, error) {
	car := &models.Car{}
	err := DB.QueryRow(
		"SELECT id, number, car_type, owner, home, current_location FROM cars WHERE id = ? AND deleted_at IS NULL",
		id,
	).Scan(&car.ID, &car.Number, &car.Type, &car.Owner, &car.HomeDivision, &car.CurrentLocationID)
	if err != nil {
		return nil, err
	}
	return car, nil
}

func CreateCar(layoutID, number, carType, owner, homeDivision, currentLocationID string) (*models.Car, error) {
	id := generateID()
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := DB.Exec(
		"INSERT INTO cars (id, layout_id, number, car_type, owner, home, current_location, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		id, layoutID, number, carType, owner, homeDivision, currentLocationID, now, now,
	)
	if err != nil {
		return nil, err
	}
	return &models.Car{
		ID:                id,
		Number:            number,
		Type:              carType,
		Owner:             owner,
		HomeDivision:      homeDivision,
		CurrentLocationID: currentLocationID,
	}, nil
}

func UpdateCar(id, number, carType, owner, homeDivision, currentLocationID string) (*models.Car, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := DB.Exec(
		"UPDATE cars SET number = ?, car_type = ?, owner = ?, home = ?, current_location = ?, updated_at = ? WHERE id = ?",
		number, carType, owner, homeDivision, currentLocationID, now, id,
	)
	if err != nil {
		return nil, err
	}
	return &models.Car{
		ID:                id,
		Number:            number,
		Type:              carType,
		Owner:             owner,
		HomeDivision:      homeDivision,
		CurrentLocationID: currentLocationID,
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

// Place CRUD Operations
func GetPlaces(layoutID string) ([]*models.Place, error) {
	rows, err := DB.Query(
		"SELECT id, name, division FROM places WHERE layout_id = ? AND deleted_at IS NULL ORDER BY created_at DESC",
		layoutID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var places []*models.Place
	for rows.Next() {
		place := &models.Place{}
		if err := rows.Scan(&place.ID, &place.Name, &place.Division); err != nil {
			return nil, err
		}
		place.Industries = []*models.Industry{}
		place.Yards = []*models.Yard{}
		places = append(places, place)
	}
	return places, nil
}

func GetPlace(id string) (*models.Place, error) {
	place := &models.Place{}
	err := DB.QueryRow(
		"SELECT id, name, division FROM places WHERE id = ? AND deleted_at IS NULL",
		id,
	).Scan(&place.ID, &place.Name, &place.Division)
	if err != nil {
		return nil, err
	}
	place.Industries = []*models.Industry{}
	place.Yards = []*models.Yard{}
	return place, nil
}

func CreatePlace(layoutID, name, division string) (*models.Place, error) {
	id := generateID()
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := DB.Exec(
		"INSERT INTO places (id, name, division, layout_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
		id, name, division, layoutID, now, now,
	)
	if err != nil {
		return nil, err
	}
	return &models.Place{
		ID:         id,
		Name:       name,
		Division:   division,
		Industries: []*models.Industry{},
		Yards:      []*models.Yard{},
	}, nil
}

// Cargo CRUD Operations
func GetCargos(layoutID string) ([]*models.Cargo, error) {
	rows, err := DB.Query(
		"SELECT id, name, source_id, destination_id, car_type_required, cars_per_month FROM cargos WHERE layout_id = ? AND deleted_at IS NULL ORDER BY created_at DESC",
		layoutID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cargos []*models.Cargo
	for rows.Next() {
		cargo := &models.Cargo{}
		if err := rows.Scan(&cargo.ID, &cargo.Name, &cargo.SourceID, &cargo.DestinationID, &cargo.CarTypeRequired, &cargo.CarsPerMonth); err != nil {
			return nil, err
		}
		cargos = append(cargos, cargo)
	}
	return cargos, nil
}

func GetCargo(id string) (*models.Cargo, error) {
	cargo := &models.Cargo{}
	err := DB.QueryRow(
		"SELECT id, name, source_id, destination_id, car_type_required, cars_per_month FROM cargos WHERE id = ? AND deleted_at IS NULL",
		id,
	).Scan(&cargo.ID, &cargo.Name, &cargo.SourceID, &cargo.DestinationID, &cargo.CarTypeRequired, &cargo.CarsPerMonth)
	if err != nil {
		return nil, err
	}
	return cargo, nil
}

func CreateCargo(layoutID, name, sourceID, destinationID, carTypeRequired string, carsPerMonth int) (*models.Cargo, error) {
	id := generateID()
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := DB.Exec(
		"INSERT INTO cargos (id, name, source_id, destination_id, car_type_required, cars_per_month, layout_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		id, name, sourceID, destinationID, carTypeRequired, carsPerMonth, layoutID, now, now,
	)
	if err != nil {
		return nil, err
	}
	return &models.Cargo{
		ID:              id,
		Name:            name,
		SourceID:        sourceID,
		DestinationID:   destinationID,
		CarTypeRequired: carTypeRequired,
		CarsPerMonth:    carsPerMonth,
	}, nil
}

// UpdatePlace updates an existing place
func UpdatePlace(id, name, division string) (*models.Place, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := DB.Exec(
		"UPDATE places SET name = ?, division = ?, updated_at = ? WHERE id = ?",
		name, division, now, id,
	)
	if err != nil {
		return nil, err
	}
	return GetPlace(id)
}

// UpdateCargo updates an existing cargo
func UpdateCargo(id, name, sourceID, destinationID, carTypeRequired string, carsPerMonth int) (*models.Cargo, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := DB.Exec(
		"UPDATE cargos SET name = ?, source_id = ?, destination_id = ?, car_type_required = ?, cars_per_month = ?, updated_at = ? WHERE id = ?",
		name, sourceID, destinationID, carTypeRequired, carsPerMonth, now, id,
	)
	if err != nil {
		return nil, err
	}
	return GetCargo(id)
}
