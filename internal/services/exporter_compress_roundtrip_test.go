package services

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
	"gopkg.in/yaml.v3"
)

func TestExporter_CompressRoundtripProducesValidYAML(t *testing.T) {
	setupTestDBLocal(t)

	layout, err := db.CreateLayout("exp-layout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	if _, err := db.CreatePlace(layout.ID, "P1", "D1"); err != nil {
		t.Fatalf("CreatePlace failed: %v", err)
	}

	if _, err := db.CreateTrain(layout.ID, "T1"); err != nil {
		t.Fatalf("CreateTrain failed: %v", err)
	}

	if _, err := db.CreateCar(layout.ID, "C1", "Box", "O", "HD", ""); err != nil {
		t.Fatalf("CreateCar failed: %v", err)
	}

	e := NewExporter()
	data, err := e.ExportLayout(ExportOptions{LayoutID: layout.ID, IncludePlaces: true, IncludeTrains: true, IncludeCars: true, Compress: true})
	if err != nil {
		t.Fatalf("ExportLayout(compress) failed: %v", err)
	}

	// data is base64-encoded gzipped bytes
	decoded, err := base64.StdEncoding.DecodeString(string(data))
	if err != nil {
		t.Fatalf("failed to base64-decode export data: %v", err)
	}

	gz, err := gzip.NewReader(bytes.NewReader(decoded))
	if err != nil {
		t.Fatalf("failed to create gzip reader: %v", err)
	}
	defer gz.Close()

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(gz); err != nil {
		t.Fatalf("failed to read gzip contents: %v", err)
	}

	var parsed ExportFormat
	if err := yaml.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("failed to unmarshal YAML from compressed export: %v", err)
	}

	if parsed.LayoutID != layout.ID {
		t.Fatalf("expected parsed layout id %s, got %s", layout.ID, parsed.LayoutID)
	}
}
