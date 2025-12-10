package services

import (
	"encoding/base64"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

// Exporter returns base64 encoded gzip bytes when Compress=true; verify parse
func TestExporter_CompressProducesGzipBase64(t *testing.T) {
	setupTestDB(t)

	layout, err := db.CreateLayout("CompressLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	_, err = db.CreateTrain(layout.ID, "T1")
	if err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}

	exporter := NewExporter()
	data, err := exporter.ExportLayout(ExportOptions{LayoutID: layout.ID, IncludeTrains: true, Compress: true})
	if err != nil {
		t.Fatalf("ExportLayout failed: %v", err)
	}

	if len(data) == 0 {
		t.Fatalf("expected non-empty compressed export data")
	}

	// Should be base64 text
	_, err = base64.StdEncoding.DecodeString(string(data))
	if err != nil {
		t.Fatalf("expected base64 encoded gzip payload, decode failed: %v", err)
	}
}
