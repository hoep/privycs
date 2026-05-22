package main

import (
	"os"
	"os/exec"
	"runtime"

	"github.com/hoep/privycs/internal/version"
)

// execSimple runs a command and returns stdout, stderr, error
func execSimple(name string, args ...string) (string, string, error) {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	return string(out), "", err
}

// getOSName returns the OS name for enrollment
func getOSName() string {
	return runtime.GOOS
}

// getArchName returns the architecture for enrollment
func getArchName() string {
	return runtime.GOARCH
}

// getConnectVersion returns the version string
func getConnectVersion() string {
	return version.Version
}

// writeFile writes data to a file
func writeFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0600)
}

// readFile reads a file's contents
func readFile(path string) ([]byte, error) {
	// #nosec G304 -- privycs-connect reads its own config/state/update file at an internal path
	return os.ReadFile(path)
}
