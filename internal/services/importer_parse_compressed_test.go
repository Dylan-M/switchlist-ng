package services

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

func TestImporter_ParseExportData_CompressedBase64(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	t.Cleanup(func() { os.Setenv("HOME", oldHome) })

	if err := db.InitDatabase(); err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	t.Cleanup(func() { db.Close(); os.Remove(filepath.Join(tmpDir, "switchlist-ng.db")) })

	layout, err := db.CreateLayout("imp1")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	if _, err := db.CreatePlace(layout.ID, "P1", "D1"); err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}

	e := NewExporter()
	data, err := e.ExportLayout(ExportOptions{LayoutID: layout.ID, IncludePlaces: true, Compress: true})
	if err != nil {
		t.Fatalf("ExportLayout failed: %v", err)
	}

	im := NewImporter()
	_, err = im.ParseExportData(data)
	if err != nil {
		t.Fatalf("ParseExportData for compressed data failed: %v", err)
	}
}
