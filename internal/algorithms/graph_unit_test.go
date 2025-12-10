package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

func TestLayoutGraph_FindPath_NoPath(t *testing.T) {
	trains := []*models.Train{{ID: "T1", Stops: []string{"A", "B"}}}
	places := []*models.Place{{ID: "A"}, {ID: "B"}, {ID: "C"}}

	g := NewLayoutGraph(trains, places)

	_, err := g.FindPath("A", "C")
	if err == nil {
		t.Fatalf("expected error when no path exists from A to C")
	}

	if !g.EdgeExists("A", "B") {
		t.Fatalf("expected edge A->B to exist")
	}
}
