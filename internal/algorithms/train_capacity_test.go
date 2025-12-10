package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

func TestCalculateTrainLengthAndCapacity(t *testing.T) {
	// Create two cars of lengths 50 and 60
	cars := []*models.Car{
		{ID: "c1", Length: 50},
		{ID: "c2", Length: 60},
	}

	// Create a train that already has c1 assigned
	train := &models.Train{ID: "t1", CarIDs: []string{"c1"}, MaxLength: 100}

	ta := &TrainAssigner{
		cars:                 cars,
		respectSidingLengths: true,
	}

	// calculateTrainLength should sum car lengths
	l := ta.calculateTrainLength(train)
	if l != 50 {
		t.Fatalf("expected train length 50, got %d", l)
	}

	// trainCanAcceptCar should reject adding c2 because 50+60 > MaxLength (100)
	if ta.trainCanAcceptCar(train, cars[1]) {
		t.Fatalf("expected trainCanAcceptCar to return false due to siding length limit")
	}
}
