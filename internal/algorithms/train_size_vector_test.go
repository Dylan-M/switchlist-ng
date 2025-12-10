package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

// This test ensures TrainSizeVector enforces per-stop maxima similar to ObjC TrainSizeVector.
func TestTrainSizeVector_Exceeds(t *testing.T) {
	// Stops: A -> B -> C
	stops := []string{"A", "B", "C"}

	// Car1: length 60, gets off at B (present at A and B)
	c1 := &models.Car{ID: "c1", Length: 60, NextStopID: "B"}
	// Car2: length 60, gets off at C (present at A, B, C)
	c2 := &models.Car{ID: "c2", Length: 60, NextStopID: "C"}

	// Train max length 100. Summed lengths are 120 but distributed: at B it's 120, which exceeds.
	vec := NewTrainSizeVector([]*models.Car{c1, c2}, stops)
	if !vec.ExceedsLength(100) {
		t.Fatalf("expected vector to exceed length 100, counts=%v", vec.counts)
	}

	// If we remove c1, should not exceed
	vec2 := NewTrainSizeVector([]*models.Car{c2}, stops)
	if vec2.ExceedsLength(100) {
		t.Fatalf("unexpected exceed for single car c2, counts=%v", vec2.counts)
	}
}
