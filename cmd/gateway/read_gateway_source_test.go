package main

import (
	"os"
	"testing"
)

// readGatewaySource returns a production source file from this package, for
// assertions that cannot be made through behaviour alone.
func readGatewaySource(t *testing.T, file string) string {
	t.Helper()
	b, err := os.ReadFile(file) // #nosec G304 -- test-supplied path inside the package
	if err != nil {
		t.Fatalf("read %s: %v", file, err)
	}
	return string(b)
}
