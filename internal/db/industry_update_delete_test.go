package db

import (
	"os"
	"path/filepath"
	"testing"
)

// Note: this file is in package db and calls the package-level InitDatabase
// using the same package name to avoid import cycles.

func TestUpdateAndDeleteIndustry(t *testing.T) {
	tmp := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmp)
	t.Cleanup(func() { os.Setenv("HOME", oldHome) })

	if err := InitDatabase(); err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	t.Cleanup(func() { Close(); os.Remove(filepath.Join(tmp, ".switchlist-ng", "switchlist-ng.db")) })

	// Create a layout and an industry
	layout, err := CreateLayout("Ltest")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}

	ind, err := CreateIndustry(layout.ID, "Farm", "FM")
	if err != nil {
		t.Fatalf("CreateIndustry failed: %v", err)
	}

	// Update the industry
	updated, err := UpdateIndustry(ind.ID, "Farm Updated", "FU")
	if err != nil {
		t.Fatalf("UpdateIndustry failed: %v", err)
	}
	if updated.Name != "Farm Updated" || updated.Abbr != "FU" {
		t.Fatalf("unexpected updated fields: %v", updated)
	}

	// Delete the industry
	if err := DeleteIndustry(ind.ID); err != nil {
		t.Fatalf("DeleteIndustry failed: %v", err)
	}
}
