package testutil

import (
	"context"
	"os/exec"
)

// OSCommandRunner is the production implementation of CommandRunner. It is
// kept in pkg/testutil (rather than next to the production callers) because:
//
//   - The interface and the OS-backed implementation belong together; if the
//     interface signature changes, this file fails to compile and points at
//     every misalignment immediately.
//
//   - Production code that wires this up does
//     `var runner testutil.CommandRunner = testutil.OSCommandRunner{}`
//     so the test-double dependency lives in the test-helper package; no
//     production package imports testify or testdoubles.
//
// The struct is intentionally zero-sized: there is no per-runner state. If a
// future need for sudo-toggle / dry-run flags arises, those become fields.
type OSCommandRunner struct{}

// Run shells out via exec.CommandContext.
func (OSCommandRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	// #nosec G204 -- callers in this codebase already validate command names
	// and argument sets via pkg/security/command_validator before reaching
	// the runner; the runner itself is intentionally transparent.
	return exec.CommandContext(ctx, name, args...).Output()
}

// RunCombined shells out and returns interleaved stdout+stderr.
func (OSCommandRunner) RunCombined(ctx context.Context, name string, args ...string) ([]byte, error) {
	// #nosec G204 -- see Run().
	return exec.CommandContext(ctx, name, args...).CombinedOutput()
}
