package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// CN1MainTestPrintUsage verifies printUsage writes the usage text to stderr.
// It intentionally does not call main() itself, which parses os.Args and can
// call os.Exit -- unsafe inside a test process.
func CN1MainTestPrintUsage(t *testing.T) {
	origStderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}
	os.Stderr = w

	printUsage()

	_ = w.Close()
	os.Stderr = origStderr

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	out := buf.String()
	if !strings.Contains(out, "privycs-connect") {
		t.Errorf("expected usage output to mention privycs-connect, got: %s", out)
	}
	if !strings.Contains(out, "Usage:") {
		t.Errorf("expected usage output to contain 'Usage:', got: %s", out)
	}
}

// CN1MainTestCmdStatus_Runs exercises cmdStatus(), which never calls
// os.Exit regardless of enrollment state, making it safe to call directly.
func CN1MainTestCmdStatus_Runs(t *testing.T) {
	origStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}
	os.Stdout = w

	cmdStatus(nil)

	_ = w.Close()
	os.Stdout = origStdout

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	if buf.Len() == 0 {
		t.Error("expected cmdStatus to print some status output")
	}
}

// CN1MainTestCmdUnenroll_NotEnrolled exercises the safe not-enrolled branch
// of cmdUnenroll, which returns without calling os.Exit or touching the
// filesystem. Skips if this host happens to already be enrolled, to avoid
// tearing down a real WireGuard interface or state.
func CN1MainTestCmdUnenroll_NotEnrolled(t *testing.T) {
	if HasEnrollment() {
		t.Skip("device already enrolled in this environment; skipping to avoid touching real state")
	}

	origStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}
	os.Stdout = w

	cmdUnenroll(nil)

	_ = w.Close()
	os.Stdout = origStdout

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	if !strings.Contains(buf.String(), "Not enrolled") {
		t.Errorf("expected 'Not enrolled' message, got: %s", buf.String())
	}
}

// CN1MainTestCmdService_Status exercises the "status" action of cmdService,
// which is the only action that never calls os.Exit. execCommand is swapped
// defensively in case a real systemd unit happens to be installed.
func CN1MainTestCmdService_Status(t *testing.T) {
	origExec := execCommand
	t.Cleanup(func() { execCommand = origExec })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}

	origStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}
	os.Stdout = w

	cmdService([]string{"status"})

	_ = w.Close()
	os.Stdout = origStdout

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	if buf.Len() == 0 {
		t.Error("expected cmdService status to print output")
	}
}
