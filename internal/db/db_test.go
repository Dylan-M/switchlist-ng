package db

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCreateUpdateDeleteLayout(t *testing.T) {
	setupTestDB(t)

	// Create
	layout, err := CreateLayout("Test Layout")
	if err != nil {
		t.Fatalf("CreateLayout error: %v", err)
	}
	if layout.ID == "" {
		t.Fatalf("expected non-empty layout ID")
	}

	// Read
	got, err := GetLayout(layout.ID)
	if err != nil {
		t.Fatalf("GetLayout error: %v", err)
	}
	if got.Name != "Test Layout" {
		t.Fatalf("unexpected layout name: %s", got.Name)
	}

	// Delete
	if err := DeleteLayout(layout.ID); err != nil {
		t.Fatalf("DeleteLayout error: %v", err)
	}

	// After delete, GetLayout should return an error (no rows)
	if _, err := GetLayout(layout.ID); err == nil {
		t.Fatalf("expected error when fetching deleted layout")
	}
}

func TestCreateTrainCreateCarAndAssign(t *testing.T) {
	setupTestDB(t)

	layout, err := CreateLayout("L1")
	if err != nil {
		t.Fatalf("CreateLayout error: %v", err)
	}

	train, err := CreateTrain(layout.ID, "Local 1")
	if err != nil {
		t.Fatalf("CreateTrain error: %v", err)
	}

	car, err := CreateCar(layout.ID, "1234", "Box", "Owner", "DIV", "")
	if err != nil {
		t.Fatalf("CreateCar error: %v", err)
	}

	// Assign car to train
	if err := AssignCarsToTrain(train.ID, []string{car.ID}); err != nil {
		t.Fatalf("AssignCarsToTrain error: %v", err)
	}

	// Verify train now lists the car
	got, err := GetTrain(train.ID)
	if err != nil {
		t.Fatalf("GetTrain error: %v", err)
	}
	if len(got.CarIDs) != 1 || got.CarIDs[0] != car.ID {
		t.Fatalf("expected train to have assigned car, got: %#v", got.CarIDs)
	}
}

func TestAssignCarsToTrainErrors(t *testing.T) {
	setupTestDB(t)

	layout, err := CreateLayout("L2")
	if err != nil {
		t.Fatalf("CreateLayout error: %v", err)
	}

	car, err := CreateCar(layout.ID, "9999", "Box", "Owner", "DIV", "")
	if err != nil {
		t.Fatalf("CreateCar error: %v", err)
	}

	// Assign to non-existent train
	if err := AssignCarsToTrain("no-such-train", []string{car.ID}); err == nil {
		t.Fatalf("expected error assigning to missing train")
	}

	// Create train and attempt to assign non-existent car
	train, err := CreateTrain(layout.ID, "T2")
	if err != nil {
		t.Fatalf("CreateTrain error: %v", err)
	}
	if err := AssignCarsToTrain(train.ID, []string{"no-such-car"}); err == nil {
		t.Fatalf("expected error assigning missing car")
	}
}

func TestDataPersistenceAcrossInit(t *testing.T) {
	// Use a stable temp dir to persist the DB file across Init/Close
	tmp := t.TempDir()
	if err := os.Setenv("HOME", tmp); err != nil {
		t.Fatalf("failed to set HOME: %v", err)
	}
	if err := InitDatabase(); err != nil {
		t.Fatalf("InitDatabase failed: %v", err)
	}

	layout, err := CreateLayout("Persistent")
	if err != nil {
		t.Fatalf("CreateLayout error: %v", err)
	}

	// Close DB and re-init
	if err := Close(); err != nil {
		t.Fatalf("Close error: %v", err)
	}
	if err := InitDatabase(); err != nil {
		t.Fatalf("Re-InitDatabase failed: %v", err)
	}

	// Ensure database file still exists
	dbPath := filepath.Join(os.Getenv("HOME"), ".switchlist-ng", "switchlist-ng.db")
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("expected db file to exist: %v", err)
	}

	// Verify the layout is still retrievable
	if _, err := GetLayout(layout.ID); err != nil {
		t.Fatalf("expected persisted layout, got error: %v", err)
	}
}

func TestConcurrentCreateLayouts(t *testing.T) {
	setupTestDB(t)

	// Allow SQLite to wait instead of returning SQLITE_BUSY immediately
	if DB != nil {
		if _, err := DB.Exec("PRAGMA busy_timeout = 30000"); err != nil {
			t.Logf("warning: failed to set busy_timeout: %v", err)
		}
		// Use WAL to improve concurrent writer/readers behavior in tests
		if _, err := DB.Exec("PRAGMA journal_mode = WAL"); err != nil {
			t.Logf("warning: failed to set journal_mode=WAL: %v", err)
		}
	}

	const N = 20
	var wg sync.WaitGroup
	wg.Add(N)
	for i := 0; i < N; i++ {
		go func(i int) {
			defer wg.Done()
			name := fmt.Sprintf("L%d", i)
			var lastErr error
			const maxRetries = 10
			for r := 0; r < maxRetries; r++ {
				if _, err := CreateLayout(name); err != nil {
					lastErr = err
					// Retry on SQLITE_BUSY / database locked
					if strings.Contains(err.Error(), "database is locked") || strings.Contains(err.Error(), "SQLITE_BUSY") {
						// exponential backoff with longer waits
						sleep := time.Duration(50*(1<<uint(r))) * time.Millisecond
						time.Sleep(sleep)
						continue
					}
					t.Errorf("CreateLayout concurrent error: %v", err)
					return
				}
				// success
				return
			}
			if lastErr != nil {
				t.Errorf("CreateLayout concurrent error after retries: %v", lastErr)
			}
		}(i)
	}
	wg.Wait()

	layouts, err := GetAllLayouts()
	if err != nil {
		t.Fatalf("GetAllLayouts error: %v", err)
	}
	if len(layouts) < N {
		t.Fatalf("expected at least %d layouts, got %d", N, len(layouts))
	}
}
