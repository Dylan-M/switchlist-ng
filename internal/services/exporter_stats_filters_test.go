package services

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

func TestExporter_GetExportStatistics_WithFilters(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	t.Cleanup(func() { os.Setenv("HOME", oldHome) })

	if err := db.InitDatabase(); err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	t.Cleanup(func() { db.Close(); os.Remove(filepath.Join(tmpDir, "switchlist-ng.db")) })

	layout, err := db.CreateLayout("s1")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	t1, err := db.CreateTrain(layout.ID, "T1")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}
	_, err = db.CreateTrain(layout.ID, "T2")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}

	c1, err := db.CreateCar(layout.ID, "C1", "Box", "O", "H", "")
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}
	_, err = db.CreateCar(layout.ID, "C2", "Flat", "O", "H", "")
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}

	e := NewExporter()

	// Filter by train id
	stats, err := e.GetExportStatistics(ExportOptions{LayoutID: layout.ID, IncludeTrains: true, TrainIDs: []string{t1.ID}})
	if err != nil {
		t.Fatalf("GetExportStatistics failed: %v", err)
	}
	if stats.TrainCount != 1 {
		t.Fatalf("expected TrainCount=1, got %d", stats.TrainCount)
	}

	// Filter by car id
	stats2, err := e.GetExportStatistics(ExportOptions{LayoutID: layout.ID, IncludeCars: true, CarIDs: []string{c1.ID}})
	if err != nil {
		t.Fatalf("GetExportStatistics failed: %v", err)
	}
	if stats2.CarCount != 1 {
		t.Fatalf("expected CarCount=1, got %d", stats2.CarCount)
	}
}
