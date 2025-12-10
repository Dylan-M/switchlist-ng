package services

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"io"
	"testing"
)

func TestExporter_ExportLayout_CompressDecodable(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	layoutID := createTestLayout(t, "export-compress")

	e := NewExporter()
	data, err := e.ExportLayout(ExportOptions{LayoutID: layoutID, Compress: true})
	if err != nil {
		t.Fatalf("unexpected error from ExportLayout compress: %v", err)
	}
	// Should be base64 encoded
	decoded, err := base64.StdEncoding.DecodeString(string(data))
	if err != nil {
		t.Fatalf("expected base64 data, decode failed: %v", err)
	}
	// Ungzip the decoded bytes
	r, err := gzip.NewReader(bytes.NewReader(decoded))
	if err != nil {
		t.Fatalf("failed to create gzip reader: %v", err)
	}
	defer r.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("failed to read gzip content: %v", err)
	}
	if len(out) == 0 {
		t.Fatalf("expected non-empty uncompressed export data")
	}
}

func TestExporter_GetExportStatistics_Minimal(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	layoutID := createTestLayout(t, "export-stats")

	e := NewExporter()
	stats, err := e.GetExportStatistics(ExportOptions{LayoutID: layoutID, IncludeCars: true, IncludeTrains: true})
	if err != nil {
		t.Fatalf("GetExportStatistics returned error: %v", err)
	}
	if stats.UncompressedSize == 0 {
		t.Fatalf("expected uncompressed size > 0")
	}
}
