//go:build !windows

package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// CN1WireUnixTestIsRoot verifies isRoot() agrees with the real effective UID.
func CN1WireUnixTestIsRoot(t *testing.T) {
	t.Parallel()
	want := os.Geteuid() == 0
	if got := isRoot(); got != want {
		t.Errorf("isRoot()=%v, want %v", got, want)
	}
}

// CN1WireUnixTestWireGuardUp_RequiresRoot covers the early non-root guard in
// WireGuardUp, which returns before ever shelling out.
func CN1WireUnixTestWireGuardUp_RequiresRoot(t *testing.T) {
	if isRoot() {
		t.Skip("running as root; cannot exercise the non-root guard")
	}
	log := NewLogger(false)
	err := WireGuardUp("/tmp/does-not-matter.conf", "privycs-test0", log)
	if err == nil {
		t.Fatal("expected error requiring root/sudo privileges")
	}
	if !strings.Contains(err.Error(), "root") {
		t.Errorf("expected error to mention root privileges, got: %v", err)
	}
}

// CN1WireUnixTestWireGuardDown_RequiresRoot covers the early non-root guard
// in WireGuardDown.
func CN1WireUnixTestWireGuardDown_RequiresRoot(t *testing.T) {
	if isRoot() {
		t.Skip("running as root; cannot exercise the non-root guard")
	}
	log := NewLogger(false)
	err := WireGuardDown("/tmp/does-not-matter.conf", "privycs-test0", log)
	if err == nil {
		t.Fatal("expected error requiring root/sudo privileges")
	}
}

// CN1WireUnixTestWireGuardStatus_Up swaps execCommand to simulate a running
// interface.
func CN1WireUnixTestWireGuardStatus_Up(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "public key: abc123\ntransfer: 100 B received\n")
	}

	isUp, out, err := WireGuardStatus("privycs-test0")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !isUp {
		t.Error("expected isUp=true when output contains 'public key:'")
	}
	if !strings.Contains(out, "public key:") {
		t.Errorf("expected output to contain 'public key:', got %q", out)
	}
}

// CN1WireUnixTestWireGuardStatus_Down swaps execCommand to a failing command
// to simulate a down/nonexistent interface.
func CN1WireUnixTestWireGuardStatus_Down(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	isUp, out, err := WireGuardStatus("privycs-test0")
	if err != nil {
		t.Fatalf("expected nil error even when command fails, got %v", err)
	}
	if isUp {
		t.Error("expected isUp=false when command fails")
	}
	if out != "" {
		t.Errorf("expected empty output, got %q", out)
	}
}
