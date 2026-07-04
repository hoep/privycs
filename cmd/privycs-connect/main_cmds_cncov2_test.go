package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// cn2BackupStateFiles snapshots the three well-known state files (if present)
// and returns a restore func to be registered via t.Cleanup. This keeps tests
// in this file from permanently clobbering state left behind by other tests
// in the package, regardless of test execution order.
func cn2BackupStateFiles(t *testing.T) func() {
	t.Helper()

	paths := []string{
		statePath("connect.json"),
		statePath("wg-config.json"),
		statePath("privycs0.conf"),
	}

	type snapshot struct {
		data    []byte
		existed bool
	}
	snaps := make([]snapshot, len(paths))
	for i, p := range paths {
		data, err := os.ReadFile(p)
		snaps[i] = snapshot{data: data, existed: err == nil}
	}

	// Start each test from a clean slate.
	for _, p := range paths {
		_ = os.Remove(p)
	}

	return func() {
		for i, p := range paths {
			if snaps[i].existed {
				_ = os.WriteFile(p, snaps[i].data, 0600)
			} else {
				_ = os.Remove(p)
			}
		}
	}
}

// cn2CaptureStdout redirects os.Stdout for the duration of fn and returns
// everything written to it.
func cn2CaptureStdout(t *testing.T, fn func()) string {
	t.Helper()

	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}
	os.Stdout = w

	fn()

	_ = w.Close()
	os.Stdout = orig

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	return buf.String()
}

// CN2MainTestCmdStatus_EnrolledActiveConnection exercises cmdStatus with a
// full enrollment (state + config) present and a mocked "wg show" that
// reports an active connection with handshake/transfer lines and NAT
// traversal fields set, hitting the "Connection: Active" and "NAT Traversal"
// print blocks. cmdStatus never calls os.Exit, so it is always safe to
// invoke directly.
func CN2MainTestCmdStatus_EnrolledActiveConnection(t *testing.T) {
	restore := cn2BackupStateFiles(t)
	t.Cleanup(restore)

	origExec := execCommand
	t.Cleanup(func() { execCommand = origExec })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "public key: abc123\nlatest handshake: 1 minute ago\ntransfer: 100 B received, 200 B sent\n")
	}

	state := &ConnectState{
		GatewayURL:  "https://vpn.example.com",
		AgentID:     "agent-cn2",
		PeerID:      7,
		InterfName:  "privycs0",
		EnrolledAt:  time.Now().Truncate(time.Second),
		LastConnect: time.Now().Truncate(time.Second),
	}
	if err := SaveState(state); err != nil {
		t.Fatalf("SaveState failed: %v", err)
	}

	cfg := &EnrolledConfig{}
	cfg.Interface.Address = "10.8.0.5/32"
	cfg.Interface.DNS = "10.8.0.1"
	cfg.Peer.Endpoint = "vpn.example.com:51820"
	cfg.Peer.AllowedIPs = "0.0.0.0/0"
	cfg.NATTraversal = &NATTraversalInfo{
		STUNServer:    "stun.example.com:3478",
		TURNServer:    "turn.example.com:3478",
		TCPTunnelHost: "tunnel.example.com",
		TCPTunnelPort: 8443,
	}
	if err := SaveEnrolledConfig(cfg); err != nil {
		t.Fatalf("SaveEnrolledConfig failed: %v", err)
	}

	out := cn2CaptureStdout(t, func() { cmdStatus(nil) })

	for _, want := range []string{
		"Enrollment",
		"Gateway:     https://vpn.example.com",
		"Peer ID:     7",
		"Last Connect:",
		"WireGuard Config",
		"Connection: Active",
		"latest handshake:",
		"transfer:",
		"NAT Traversal",
		"STUN:       stun.example.com:3478",
		"TURN:       turn.example.com:3478",
		"TCP Tunnel: tunnel.example.com:8443",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected status output to contain %q, got:\n%s", want, out)
		}
	}
}

// CN2MainTestCmdStatus_EnrolledNoConfigInactive exercises cmdStatus when
// enrollment state exists but the enrolled config file does not (LoadEnrolledConfig
// fails, cfg stays nil) and the mocked "wg show" fails, hitting the
// "Connection: Inactive" branch and skipping the config/NAT print blocks.
func CN2MainTestCmdStatus_EnrolledNoConfigInactive(t *testing.T) {
	restore := cn2BackupStateFiles(t)
	t.Cleanup(restore)

	origExec := execCommand
	t.Cleanup(func() { execCommand = origExec })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	state := &ConnectState{
		GatewayURL: "https://vpn.example.com",
		AgentID:    "agent-cn2-b",
		PeerID:     9,
		InterfName: "privycs0",
		EnrolledAt: time.Now().Truncate(time.Second),
		// LastConnect intentionally left zero to hit the IsZero() skip branch.
	}
	if err := SaveState(state); err != nil {
		t.Fatalf("SaveState failed: %v", err)
	}

	out := cn2CaptureStdout(t, func() { cmdStatus(nil) })

	if strings.Contains(out, "Last Connect:") {
		t.Errorf("expected no Last Connect line for zero LastConnect, got:\n%s", out)
	}
	if strings.Contains(out, "WireGuard Config") {
		t.Errorf("expected no WireGuard Config block when enrolled config is missing, got:\n%s", out)
	}
	if !strings.Contains(out, "Connection: Inactive") {
		t.Errorf("expected 'Connection: Inactive', got:\n%s", out)
	}
	if !strings.Contains(out, "Run 'privycs-connect up' to connect") {
		t.Errorf("expected hint to run 'up', got:\n%s", out)
	}
}

// CN2MainTestCmdStatus_CorruptState exercises the "Error reading state"
// branch of cmdStatus, hit when connect.json exists (so HasEnrollment is
// true) but contains invalid JSON.
func CN2MainTestCmdStatus_CorruptState(t *testing.T) {
	restore := cn2BackupStateFiles(t)
	t.Cleanup(restore)

	if err := os.WriteFile(statePath("connect.json"), []byte("{not valid json"), 0600); err != nil {
		t.Fatalf("failed to write corrupt state file: %v", err)
	}

	out := cn2CaptureStdout(t, func() { cmdStatus(nil) })

	if !strings.Contains(out, "Status: Error reading state") {
		t.Errorf("expected 'Status: Error reading state', got:\n%s", out)
	}
}

// CN2MainTestCmdUnenroll_EnrolledClearsState exercises the enrolled branch of
// cmdUnenroll: it loads state, calls WireGuardDown (mocked, error discarded
// by the caller so this is safe regardless of root privileges) and then
// ClearState, which unconditionally returns nil -- so this whole path never
// reaches the os.Exit(1) guard, making it safe to call directly in-process.
func CN2MainTestCmdUnenroll_EnrolledClearsState(t *testing.T) {
	restore := cn2BackupStateFiles(t)
	t.Cleanup(restore)

	origExec := execCommand
	t.Cleanup(func() { execCommand = origExec })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}

	state := &ConnectState{
		GatewayURL: "https://vpn.example.com",
		AgentID:    "agent-cn2-unenroll",
		PeerID:     11,
		InterfName: "privycs0",
		EnrolledAt: time.Now().Truncate(time.Second),
	}
	if err := SaveState(state); err != nil {
		t.Fatalf("SaveState failed: %v", err)
	}
	if !HasEnrollment() {
		t.Fatal("expected HasEnrollment()==true before cmdUnenroll")
	}

	out := cn2CaptureStdout(t, func() { cmdUnenroll(nil) })

	if !strings.Contains(out, "Enrollment removed") {
		t.Errorf("expected 'Enrollment removed' message, got:\n%s", out)
	}
	if HasEnrollment() {
		t.Error("expected HasEnrollment()==false after cmdUnenroll")
	}
}

// CN2MainTestCmdDown_EnrolledSuccess exercises cmdDown's only branch that
// does not terminate the process via os.Exit: the full success path, which
// requires WireGuardDown to get past its isRoot() gate. In a non-root test
// process every other branch of cmdDown calls os.Exit(1), which would kill
// the whole test binary, so this test skips itself when not running as root
// rather than exercising those guard branches.
func CN2MainTestCmdDown_EnrolledSuccess(t *testing.T) {
	if !isRoot() {
		t.Skip("cmdDown only avoids os.Exit(1) when WireGuardDown passes its isRoot() gate; skipping under non-root test process")
	}

	restore := cn2BackupStateFiles(t)
	t.Cleanup(restore)

	origExec := execCommand
	t.Cleanup(func() { execCommand = origExec })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}

	state := &ConnectState{
		GatewayURL: "https://vpn.example.com",
		AgentID:    "agent-cn2-down",
		PeerID:     13,
		InterfName: "privycs0",
		EnrolledAt: time.Now().Truncate(time.Second),
	}
	if err := SaveState(state); err != nil {
		t.Fatalf("SaveState failed: %v", err)
	}

	out := cn2CaptureStdout(t, func() { cmdDown(nil) })

	if !strings.Contains(out, "Disconnected") {
		t.Errorf("expected 'Disconnected' message, got:\n%s", out)
	}
}
