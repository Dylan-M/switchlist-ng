package algorithms

import (
	"testing"

	"github.com/dylanmyers/switchlist-ng/internal/models"
)

func TestAssign_MultiLegRoute_AssignsToCorrectTrain(t *testing.T) {
	// Places P1 -> P2 -> P3
	p1 := &models.Place{ID: "P1", Name: "Source"}
	p2 := &models.Place{ID: "P2", Name: "Mid"}
	p3 := &models.Place{ID: "P3", Name: "Dest"}
	places := []*models.Place{p1, p2, p3}

	// Create two trains: one services P1 -> P2 (front leg), another P2 -> P3 (mid->dest)
	trainFront := &models.Train{ID: "T-front", Name: "FrontTrain", Stops: []string{"P1", "P2"}, CarIDs: []string{}}
	trainMid := &models.Train{ID: "T-mid", Name: "MidTrain", Stops: []string{"P2", "P3"}, CarIDs: []string{}}
	trains := []*models.Train{trainFront, trainMid}

	// Cargo from P1 to P3
	cargo := &models.Cargo{ID: "CG1", Name: "cargo", SourceID: "P1", DestinationID: "P3", CarTypeRequired: "Box"}
	cargos := []*models.Cargo{cargo}

	// Car at P1 carrying cargo
	car := &models.Car{ID: "CARX", Number: "CX", Type: "Box", CurrentLocationID: "P1", CargoID: "CG1", Length: 40}
	cars := []*models.Car{car}

	layout := &models.Layout{ID: "L-ml", Name: "Layout ML"}
	assigner := NewTrainAssigner(layout, trains, places, cars, cargos, false, false)
	errs := assigner.AssignCarsToTrains()
	if len(errs) != 0 {
		t.Fatalf("expected no errors but got: %v", errs)
	}
	if cars[0].CurrentTrainID == "" {
		t.Fatalf("expected car to be assigned to a train, but CurrentTrainID is empty")
	}
	// The assigner assigns the car to the train servicing the first hop (P1->P2),
	// so expect it to be assigned to the front train.
	if cars[0].CurrentTrainID != trainFront.ID {
		t.Fatalf("expected car assigned to train %s, got %s", trainFront.ID, cars[0].CurrentTrainID)
	}
}
