package services

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestImporter_ParseExportData_PlainYAML(t *testing.T) {
	im := NewImporter()

	export := &ExportFormat{
		Version:    "1.0",
		LayoutID:   "layout-x",
		LayoutName: "Layout X",
	}

	data, err := yaml.Marshal(export)
	if err != nil {
		t.Fatalf("failed to marshal yaml: %v", err)
	}

	parsed, err := im.ParseExportData(data)
	if err != nil {
		t.Fatalf("ParseExportData returned error: %v", err)
	}
	if parsed.LayoutID != "layout-x" {
		t.Fatalf("unexpected parsed layout id: %v", parsed.LayoutID)
	}
}
