package services

import (
	"os"
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/db"
)

func TestImporter_ValidateImportData_UnsupportedVersion(t *testing.T) {
	// Unsupported version and missing fields should be reported
	exp := &ExportFormat{Version: "2.0", LayoutID: "", LayoutName: ""}
	im := NewImporter()
	errs := im.ValidateImportData(exp)
	if len(errs) == 0 {
		t.Fatalf("expected validation errors for bad export format")
	}
}

func TestImportLayout_TargetMissing(t *testing.T) {
	tmp := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmp)
	t.Cleanup(func() { os.Setenv("HOME", oldHome) })

	if err := db.InitDatabase(); err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	im := NewImporter()
	res := im.ImportLayout(&ExportFormat{Version: "1.0"}, ImportOptions{TargetLayoutID: "no-such"})
	if len(res.Errors) == 0 {
		t.Fatalf("expected error when target layout missing")
	}
}
