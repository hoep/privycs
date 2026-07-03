package main

import (
	"os/exec"
	"testing"
)

// Tests for cmd/agent/wireguard_kernel_monitor.go
//
// NOTE: Start() is intentionally NOT tested here: it spawns the background
// monitorLoop goroutine, which this batch excludes on purpose.

func AG1WireKernMoniNewMonitor() *WireGuardKernelMonitor {
	return &WireGuardKernelMonitor{
		checkInterval: 0,
		stopCh:        make(chan struct{}),
		peerStates:    make(map[string]*KernelPeerState),
	}
}

func TestAG1WireKernMoniInitializeKernelTimeWithEvent(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	dmesgOutput := "[100.100] some unrelated line\n[177097.366456] wireguard: wg0: Interface created\n"
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", dmesgOutput)
	}

	m := AG1WireKernMoniNewMonitor()
	m.initializeKernelTime()

	if m.lastKernelTime != 177097.366456 {
		t.Errorf("expected lastKernelTime 177097.366456, got %v", m.lastKernelTime)
	}
}

func TestAG1WireKernMoniInitializeKernelTimeNoWireGuardEvents(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "[1.0] unrelated kernel line\n")
	}

	m := AG1WireKernMoniNewMonitor()
	m.initializeKernelTime()

	if m.lastKernelTime != 0 {
		t.Errorf("expected lastKernelTime to remain 0 with no WireGuard events, got %v", m.lastKernelTime)
	}
}

func TestAG1WireKernMoniInitializeKernelTimeCommandFailure(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	m := AG1WireKernMoniNewMonitor()
	// Must not panic when dmesg fails.
	m.initializeKernelTime()

	if m.lastKernelTime != 0 {
		t.Errorf("expected lastKernelTime to remain 0 on command failure, got %v", m.lastKernelTime)
	}
}
