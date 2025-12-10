package services

import (
	"bytes"
	"compress/gzip"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestImporter_ParseExportData_Gzipped(t *testing.T) {
	im := NewImporter()

	export := &ExportFormat{
		Version:    "1.0",
		LayoutID:   "lz-1",
		LayoutName: "LZ",
	}

	data, err := yaml.Marshal(export)
	if err != nil {
		t.Fatalf("failed to marshal yaml: %v", err)
	}

	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	if _, err := gw.Write(data); err != nil {
		t.Fatalf("failed to gzip data: %v", err)
	}
	if err := gw.Close(); err != nil {
		t.Fatalf("failed to close gzip writer: %v", err)
	}

	// Pass raw gzipped bytes (starts with 0x1f 0x8b) to ParseExportData
	parsed, err := im.ParseExportData(buf.Bytes())
	if err != nil {
		t.Fatalf("ParseExportData failed for gzipped data: %v", err)
	}
	if parsed.LayoutID != "lz-1" {
		t.Fatalf("unexpected parsed layout id: %v", parsed.LayoutID)
	}
}
