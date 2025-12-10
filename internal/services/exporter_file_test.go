package services

import "testing"

func TestExporter_ExportLayoutToFile_InvalidOpts(t *testing.T) {
	e := NewExporter()

	// Passing an empty LayoutID should cause ExportLayout (and thus ExportLayoutToFile) to error
	opts := ExportOptions{}
	if err := e.ExportLayoutToFile(opts, "./out.yaml"); err == nil {
		t.Fatalf("expected error when exporting with empty layout id")
	}
}
