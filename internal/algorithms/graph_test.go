package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

func TestLayoutGraph_GetNodeAndNeighbors(t *testing.T) {
	// Create simple places
	pA := &models.Place{ID: "A", Name: "A"}
	pB := &models.Place{ID: "B", Name: "B"}
	pC := &models.Place{ID: "C", Name: "C"}

	// Train connecting A -> B -> C
	trains := []*models.Train{
		{ID: "t1", Stops: []string{"A", "B", "C"}},
	}

	places := []*models.Place{pA, pB, pC}
	g := NewLayoutGraph(trains, places)

	// GetNode
	node := g.GetNode("B")
	if node == nil || node.StationID != "B" {
		t.Fatalf("expected node B, got %v", node)
	}

	// EdgeExists
	if !g.EdgeExists("A", "B") {
		t.Fatalf("expected edge A->B to exist")
	}

	// Neighbors of B should include A and C
	neigh := g.GetNeighbors("B")
	if len(neigh) < 2 {
		t.Fatalf("expected at least 2 neighbors for B, got %d", len(neigh))
	}
}

func TestStationsInReasonableOrder(t *testing.T) {
	// Create places and two trains with different starts
	p1 := &models.Place{ID: "1"}
	p2 := &models.Place{ID: "2"}
	p3 := &models.Place{ID: "3"}

	trains := []*models.Train{
		{ID: "tr1", Stops: []string{"1", "2"}},
		{ID: "tr2", Stops: []string{"3"}},
	}

	g := NewLayoutGraph(trains, []*models.Place{p1, p2, p3})

	ordered := g.StationsInReasonableOrder()
	if len(ordered) != 3 {
		t.Fatalf("expected 3 stations in order, got %d", len(ordered))
	}

	// Ensure starts are present in front part of result
	foundStart := false
	for i := 0; i < 2 && i < len(ordered); i++ {
		if ordered[i].StationID == "1" || ordered[i].StationID == "3" {
			foundStart = true
			break
		}
	}
	if !foundStart {
		t.Fatalf("expected a start station near beginning, got %v", ordered)
	}
}
