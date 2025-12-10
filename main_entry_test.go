package main

import (
	"os"
	"testing"
)

// TestMainEntry_Mode exercises main() in test mode which initializes DB and exits.
func TestMain_ExitEarlyInTestMode(t *testing.T) {
	// Ensure environment variable is set to trigger early exit.
	os.Setenv("SWITCHLIST_TEST_MODE", "true")
	defer os.Unsetenv("SWITCHLIST_TEST_MODE")

	// Call main(); it should initialize DB and return quickly.
	main()
}

// TestStartAPIServer_RegistersHandlers calls startAPIServer with listening disabled
// to exercise the route registration and related logging without binding a socket.
func TestStartAPIServer_NoListen(t *testing.T) {
	os.Setenv("SWITCHLIST_NO_LISTEN", "true")
	defer os.Unsetenv("SWITCHLIST_NO_LISTEN")

	// Calling startAPIServer should return quickly when SWITCHLIST_NO_LISTEN is set.
	startAPIServer()
}
