package services

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

func TestExporter_GetExportStatistics_Branches(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	layout, err := db.CreateLayout("StatsLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	// Add train, car, industry, place, cargo
	_, err = db.CreateTrain(layout.ID, "T1")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}
	_, err = db.CreateCar(layout.ID, "10", "box", "O", "", "")
	if err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}
	_, err = db.CreateIndustry(layout.ID, "Ind", "I1")
	if err != nil {
		t.Fatalf("CreateIndustry failed: %v", err)
	}
	_, err = db.CreatePlace(layout.ID, "P1", "D")
	if err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}
	_, err = db.CreateCargo(layout.ID, "C1", "", "", "box", 1)
	if err != nil {
		t.Fatalf("CreateCargo failed: %v", err)
	}

	e := NewExporter()
	stats, err := e.GetExportStatistics(ExportOptions{LayoutID: layout.ID, IncludeTrains: true, IncludeCars: true, IncludeIndustries: true, IncludePlaces: true, IncludeCargos: true})
	if err != nil {
		t.Fatalf("GetExportStatistics failed: %v", err)
	}
	if stats.TrainCount == 0 || stats.CarCount == 0 || stats.IndustryCount == 0 || stats.PlaceCount == 0 || stats.CargoCount == 0 {
		t.Fatalf("expected non-zero entity counts in stats: %#v", stats)
	}

	// Compressed stats should also return sizes
	stats2, err := e.GetExportStatistics(ExportOptions{LayoutID: layout.ID, Compress: true})
	if err != nil {
		t.Fatalf("GetExportStatistics compressed failed: %v", err)
	}
	if stats2.UncompressedSize == 0 || stats2.CompressedSize == 0 {
		t.Fatalf("expected sizes for compressed stats: %#v", stats2)
	}
}
