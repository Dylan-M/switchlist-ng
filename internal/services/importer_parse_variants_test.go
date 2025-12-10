package services

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

// Tests ParseExportData with plain YAML, raw gzip bytes, and base64(gzip) bytes.
func TestParseExportData_Variants(t *testing.T) {
	setupTestDBLocal(t)

	// Create a layout to export
	l, err := db.CreateLayout("imp-variants")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	// Export plain YAML
	exp := NewExporter()
	plain, err := exp.ExportLayout(ExportOptions{LayoutID: l.ID, IncludePlaces: true, IncludeTrains: false, IncludeCars: false, IncludeCargos: false, Compress: false})
	if err != nil {
		t.Fatalf("ExportLayout plain failed: %v", err)
	}

	im := NewImporter()
	p, err := im.ParseExportData(plain)
	if err != nil {
		t.Fatalf("ParseExportData plain failed: %v", err)
	}
	if p.LayoutID != l.ID {
		t.Fatalf("parsed layout id mismatch: got %s expected %s", p.LayoutID, l.ID)
	}

	// Create raw gzip bytes from the plain YAML
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	if _, err := gw.Write(plain); err != nil {
		t.Fatalf("gzip write failed: %v", err)
	}
	gw.Close()
	rawGzip := buf.Bytes()

	p2, err := im.ParseExportData(rawGzip)
	if err != nil {
		t.Fatalf("ParseExportData raw gzip failed: %v", err)
	}
	if p2.LayoutID != l.ID {
		t.Fatalf("parsed layout id mismatch after raw gzip: got %s expected %s", p2.LayoutID, l.ID)
	}

	// Create base64(gzip) bytes — exporter typically returns base64 when Compress=true
	var buf2 bytes.Buffer
	gw2 := gzip.NewWriter(&buf2)
	if _, err := gw2.Write(plain); err != nil {
		t.Fatalf("gzip write failed: %v", err)
	}
	gw2.Close()
	enc := base64.StdEncoding.EncodeToString(buf2.Bytes())

	p3, err := im.ParseExportData([]byte(enc))
	if err != nil {
		t.Fatalf("ParseExportData base64+gzip failed: %v", err)
	}
	if p3.LayoutID != l.ID {
		t.Fatalf("parsed layout id mismatch after base64 gzip: got %s expected %s", p3.LayoutID, l.ID)
	}

	// sanity check: JSON marshal result for coverage
	_, _ = json.Marshal(p3)
}
