package services

import "testing"

func TestIndustryService_CRUD(t *testing.T) {
	setupTestDB(t)
	defer cleanupTestDB(t)

	layout := createTestLayout(t, "industry-layout")

	is := NewIndustryService()

	// Create
	ind, err := is.CreateIndustry(layout, "Factory", "FX")
	if err != nil {
		t.Fatalf("CreateIndustry failed: %v", err)
	}
	if ind.ID == "" {
		t.Fatalf("expected industry ID set")
	}

	// GetIndustries
	inds, err := is.GetIndustries(layout)
	if err != nil {
		t.Fatalf("GetIndustries failed: %v", err)
	}
	if len(inds) == 0 {
		t.Fatalf("expected at least one industry")
	}

	// GetIndustry
	got, err := is.GetIndustry(ind.ID)
	if err != nil {
		t.Fatalf("GetIndustry failed: %v", err)
	}
	if got.ID != ind.ID {
		t.Fatalf("GetIndustry returned wrong industry: %v", got)
	}

	// Update
	up, err := is.UpdateIndustry(ind.ID, "Works", "WK")
	if err != nil {
		t.Fatalf("UpdateIndustry failed: %v", err)
	}
	if up.Name != "Works" {
		t.Fatalf("UpdateIndustry did not change name: %v", up.Name)
	}

	// Delete
	if err := is.DeleteIndustry(ind.ID); err != nil {
		t.Fatalf("DeleteIndustry failed: %v", err)
	}
}
