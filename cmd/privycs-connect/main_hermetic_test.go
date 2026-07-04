package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMain points the privycs-connect state directory at a throwaway temp dir via
// the PRIVYCS_CONNECT_STATE_DIR override, so tests never touch the real
// /etc/privycs/connect. That path is root-owned and absent on clean CI runners,
// where the default stateDir() fallback resolves to ~/.privycs -- a directory that
// is never created in the test path, so state file writes fail with
// "no such file or directory". Relocating to a writable, existing temp dir keeps
// the suite hermetic and portable (passes as root or non-root, with or without
// /etc/privycs present).
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "privycs-connect-test-state-")
	if err != nil {
		panic(err)
	}
	if err := os.Setenv("PRIVYCS_CONNECT_STATE_DIR", dir); err != nil {
		panic(err)
	}
	// Redirect the strongSwan config dir into the throwaway temp dir too, so no
	// test can ever write to (or delete) a live /etc/swanctl on the host/CI runner.
	if err := os.Setenv("PRIVYCS_CONNECT_SWANCTL_DIR", filepath.Join(dir, "swanctl")); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}
