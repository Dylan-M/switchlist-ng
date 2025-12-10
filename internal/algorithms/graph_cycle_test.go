package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

// Test graph with a cycle A->B->C->A and ensure FindPath handles it
func TestLayoutGraphCycle(t *testing.T) {
	a := &models.Place{ID: "A"}
	b := &models.Place{ID: "B"}
	c := &models.Place{ID: "C"}

	// Create trains that form a cycle
	t1 := &models.Train{ID: "t1", Stops: []string{"A", "B"}}
	t2 := &models.Train{ID: "t2", Stops: []string{"B", "C"}}
	t3 := &models.Train{ID: "t3", Stops: []string{"C", "A"}}

	graph := NewLayoutGraph([]*models.Train{t1, t2, t3}, []*models.Place{a, b, c})

	path, err := graph.FindPath("A", "C")
	if err != nil {
		t.Fatalf("expected path A->...->C in cycle, got error: %v", err)
	}
	if len(path) == 0 {
		t.Fatalf("expected non-empty path in cycle")
	}
}
