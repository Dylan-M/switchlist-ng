package main

import (
	"testing"
)

// TestStartFyneUI tests that startFyneUI can be called without panicking (stub version for tests)
func TestStartFyneUI(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("startFyneUI panicked: %v", r)
		}
	}()

	// During tests, this calls the stub version which just returns
	startFyneUI()
}
