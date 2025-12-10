package services

import (
	"testing"
)

func TestLayoutService_CRUD(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	ls := NewLayoutService()

	// Create
	layout, err := ls.CreateLayout("TestLayout")
	if err != nil {
		t.Fatalf("CreateLayout failed: %v", err)
	}
	if layout.ID == "" {
		t.Fatalf("expected layout ID to be set")
	}

	// Get
	got, err := ls.GetLayout(layout.ID)
	if err != nil {
		t.Fatalf("GetLayout failed: %v", err)
	}
	if got.Name != "TestLayout" {
		t.Fatalf("unexpected layout name: %v", got.Name)
	}

	// GetAll
	all, err := ls.GetAllLayouts()
	if err != nil {
		t.Fatalf("GetAllLayouts failed: %v", err)
	}
	if len(all) == 0 {
		t.Fatalf("expected at least one layout from GetAllLayouts")
	}

	// Update
	updated, err := ls.UpdateLayout(layout.ID, "Renamed")
	if err != nil {
		t.Fatalf("UpdateLayout failed: %v", err)
	}
	if updated.Name != "Renamed" {
		t.Fatalf("UpdateLayout did not change name: %v", updated.Name)
	}

	// Delete
	if err := ls.DeleteLayout(layout.ID); err != nil {
		t.Fatalf("DeleteLayout failed: %v", err)
	}
	if _, err := ls.GetLayout(layout.ID); err == nil {
		t.Fatalf("expected GetLayout to fail after delete")
	}
}
