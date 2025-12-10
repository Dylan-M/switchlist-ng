package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

func TestLayoutGraph_FindPathAndNeighbors(t *testing.T) {
	places := []*models.Place{{ID: "A"}, {ID: "B"}, {ID: "C"}}
	trains := []*models.Train{{ID: "T1", Stops: []string{"A", "B", "C"}}}

	g := NewLayoutGraph(trains, places)

	if !g.EdgeExists("A", "B") {
		t.Fatalf("expected edge A->B to exist")
	}
	if !g.EdgeExists("B", "A") {
		t.Fatalf("expected edge B->A to exist (bidirectional)")
	}

	path, err := g.FindPath("A", "C")
	if err != nil {
		t.Fatalf("unexpected error finding path A->C: %v", err)
	}
	if len(path) != 3 || path[0] != "A" || path[2] != "C" {
		t.Fatalf("unexpected path A->C: %#v", path)
	}

	// Nonexistent path should return an error
	if _, err := g.FindPath("A", "Z"); err == nil {
		t.Fatalf("expected error finding path to unknown station")
	}

	neighbors := g.GetNeighbors("B")
	if len(neighbors) < 1 {
		t.Fatalf("expected neighbors for B, got none")
	}

	ordered := g.StationsInReasonableOrder()
	if len(ordered) != 3 {
		t.Fatalf("expected 3 stations in order, got %d", len(ordered))
	}
}
