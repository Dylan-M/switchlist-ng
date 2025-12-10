package services

import "testing"

func TestExporter_ExportLayout_Minimal(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	layoutID := createTestLayout(t, "export-minimal")

	e := NewExporter()
	data, err := e.ExportLayout(ExportOptions{LayoutID: layoutID})
	if err != nil {
		t.Fatalf("unexpected error from ExportLayout: %v", err)
	}
	if len(data) == 0 {
		t.Fatalf("expected non-empty export data")
	}
}
