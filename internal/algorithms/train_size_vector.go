package algorithms

import (
	"github.com/dylanmyers/switchlist-ng/internal/models"
)

// TrainSizeVector represents the cumulative train length at each stop in visit order.
type TrainSizeVector struct {
	counts []int
}

// NewTrainSizeVector builds a vector for the provided cars and stops.
// cars should be the list of cars assigned to the train in visit order.
// For each car, we look for its NextStopID in stops to determine how long
// it remains on the train. If NextStopID is not present, we conservatively
// assume the car stays for the whole route.
func NewTrainSizeVector(cars []*models.Car, stops []string) *TrainSizeVector {
	vec := &TrainSizeVector{counts: make([]int, len(stops))}

	// Build index map for stops
	idx := make(map[string]int)
	for i, s := range stops {
		idx[s] = i
	}

	for _, car := range cars {
		// Amount contributed at each stop position is car.Length
		// Determine last index (exclusive) where car is present. If NextStopID maps to k,
		// car will be present up to and including that stop index.
		last := len(stops) - 1
		if car.NextStopID != "" {
			if j, ok := idx[car.NextStopID]; ok {
				last = j
			}
		}

		// If NextStopID not found or empty, conservatively assume car occupies all stops.
		for i := 0; i <= last && i < len(vec.counts); i++ {
			vec.counts[i] += car.Length
		}
	}

	return vec
}

// AddVector adds another vector's counts into this vector.
func (v *TrainSizeVector) AddVector(other *TrainSizeVector) {
	// Ensure same length by extending if necessary.
	if len(other.counts) > len(v.counts) {
		// extend v
		ext := make([]int, len(other.counts))
		copy(ext, v.counts)
		v.counts = ext
	}
	for i := 0; i < len(other.counts); i++ {
		v.counts[i] += other.counts[i]
	}
}

// ExceedsLength returns true if any position exceeds the provided max length.
func (v *TrainSizeVector) ExceedsLength(max int) bool {
	if max <= 0 {
		return false
	}
	for _, c := range v.counts {
		if c > max {
			return true
		}
	}
	return false
}
