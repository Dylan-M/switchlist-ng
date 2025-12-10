package services

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

func setupDBForServiceTests(t *testing.T) {
	tmp := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmp)
	t.Cleanup(func() { os.Setenv("HOME", oldHome) })

	if err := db.InitDatabase(); err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	t.Cleanup(func() { db.Close(); os.Remove(filepath.Join(tmp, "switchlist-ng.db")) })
}

func TestExportLayoutToFile_And_GetExportStatistics(t *testing.T) {
	setupDBForServiceTests(t)

	// Create layout and one train/car to exercise counts
	layout, err := db.CreateLayout("Svc1")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	if _, err := db.CreateTrain(layout.ID, "T1"); err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}
	if _, err := db.CreateCar(layout.ID, "C1", "box", "Owner", "home", ""); err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}

	exporter := NewExporter()

	// ExportLayoutToFile should not error (function currently a stub)
	if err := exporter.ExportLayoutToFile(ExportOptions{LayoutID: layout.ID, IncludeTrains: true}, "out.yaml"); err != nil {
		t.Fatalf("ExportLayoutToFile returned error: %v", err)
	}

	// GetExportStatistics without compression
	stats, err := exporter.GetExportStatistics(ExportOptions{LayoutID: layout.ID, IncludeTrains: true, IncludeCars: true, Compress: false})
	if err != nil {
		t.Fatalf("GetExportStatistics failed: %v", err)
	}
	if stats.UncompressedSize == 0 {
		t.Fatalf("expected non-zero uncompressed size")
	}

	// With compression flag (function implementation may encode/compress), ensure fields populated
	stats2, err := exporter.GetExportStatistics(ExportOptions{LayoutID: layout.ID, IncludeTrains: true, IncludeCars: true, Compress: true})
	if err != nil {
		t.Fatalf("GetExportStatistics(compress) failed: %v", err)
	}
	if stats2.CompressedSize == 0 {
		t.Fatalf("expected non-zero compressed size")
	}
}
