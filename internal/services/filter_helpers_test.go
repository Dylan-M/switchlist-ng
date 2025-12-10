package services

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

func TestFilterTrains(t *testing.T) {
	trains := []*models.Train{{ID: "T1"}, {ID: "T2"}, {ID: "T3"}}
	filtered := filterTrains(trains, []string{"T2", "T3"})
	if len(filtered) != 2 {
		t.Fatalf("expected 2 trains, got %d", len(filtered))
	}
	if filtered[0].ID != "T2" && filtered[1].ID != "T3" {
		// order is not guaranteed, just ensure both exist
		foundT2, foundT3 := false, false
		for _, tr := range filtered {
			if tr.ID == "T2" {
				foundT2 = true
			}
			if tr.ID == "T3" {
				foundT3 = true
			}
		}
		if !foundT2 || !foundT3 {
			t.Fatalf("filtered trains missing expected IDs: %v", filtered)
		}
	}
}

func TestFilterCars(t *testing.T) {
	cars := []*models.Car{{ID: "C1"}, {ID: "C2"}, {ID: "C3"}}
	filtered := filterCars(cars, []string{"C1"})
	if len(filtered) != 1 || filtered[0].ID != "C1" {
		t.Fatalf("expected only C1 in filtered cars, got %v", filtered)
	}
}
