package main

// assertProductionCaller pins that a function is actually reached from
// production code.
//
// This exists because of a specific failure: StartAutostartInterfaces,
// GetAutostartInterfaces and IsSystemdEnabled were written, tested and called
// from nowhere. Their tests passed, coverage counted them as exercised, and the
// boot autostart they were meant to guarantee simply did not happen. Test
// coverage answers "was this code run", never "can anything reach it".

import (
	"os"
	"strings"
	"testing"
)

// assertProductionCaller fails unless file (a non-test source file in this
// package) contains the given call.
func assertProductionCaller(t *testing.T, file, call, why string) {
	t.Helper()
	if strings.HasSuffix(file, "_test.go") {
		t.Fatalf("assertProductionCaller must point at production source, got %q", file)
	}
	src, err := os.ReadFile(file) // #nosec G304 -- test-supplied path inside the package
	if err != nil {
		t.Fatalf("read %s: %v", file, err)
	}
	if !strings.Contains(string(src), call) {
		t.Errorf("%s does not call %s -- %s", file, call, why)
	}
}
