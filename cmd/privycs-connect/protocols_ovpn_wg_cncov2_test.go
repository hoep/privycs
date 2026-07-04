package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// ----------------------------------------------------------------------------
// protocol_openvpn.go -- Up() branches not covered by protocol_openvpn_cncov_test.go
// ----------------------------------------------------------------------------

// withFakeOpenVPNOnPath prepends a temp dir containing an executable stub
// named "openvpn" to PATH, so exec.LookPath("openvpn") (used directly by
// OpenVPNProtocol.IsAvailable, not through the execCommand DI seam) succeeds
// deterministically regardless of whether the real binary is installed on
// the host running the test.
func withFakeOpenVPNOnPath(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake-binary PATH trick targets unix shell stubs")
	}
	dir := t.TempDir()
	fake := filepath.Join(dir, "openvpn")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nexit 0\n"), 0755); err != nil { //nolint:gosec // test fixture, fixed content
		t.Fatalf("write fake openvpn stub: %v", err)
	}
	origPath := os.Getenv("PATH")
	t.Cleanup(func() { _ = os.Setenv("PATH", origPath) })
	if err := os.Setenv("PATH", dir+string(os.PathListSeparator)+origPath); err != nil {
		t.Fatalf("set PATH: %v", err)
	}
}

func TestCN2ProtOpenUpBinaryNotFound(t *testing.T) {
	if _, err := exec.LookPath("openvpn"); err == nil {
		t.Skip("openvpn binary present on PATH; binary-not-found branch not reachable")
	}
	o := NewOpenVPNProtocol(NewLogger(false))
	err := o.Up(context.Background())
	if err == nil {
		t.Fatal("expected error when openvpn binary is not found")
	}
	pe, ok := err.(*ProtocolError)
	if !ok {
		t.Fatalf("expected *ProtocolError, got %T: %v", err, err)
	}
	if pe.Protocol != "openvpn" {
		t.Errorf("Protocol = %q, want openvpn", pe.Protocol)
	}
}

func TestCN2ProtOpenUpConfigMissing(t *testing.T) {
	withFakeOpenVPNOnPath(t)

	o := NewOpenVPNProtocol(NewLogger(false))
	_ = os.Remove(o.configPath)

	err := o.Up(context.Background())
	if err == nil {
		t.Fatal("expected error when config file is missing")
	}
	pe, ok := err.(*ProtocolError)
	if !ok {
		t.Fatalf("expected *ProtocolError, got %T: %v", err, err)
	}
	if pe.Message == "" {
		t.Error("expected non-empty error message")
	}
}

func TestCN2ProtOpenUpStartSucceeds(t *testing.T) {
	withFakeOpenVPNOnPath(t)

	origCtx := execCommandContext
	t.Cleanup(func() { execCommandContext = origCtx })
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}

	o := NewOpenVPNProtocol(NewLogger(false))
	if err := os.WriteFile(o.configPath, []byte("client\ndev tun\n"), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	t.Cleanup(func() { _ = os.Remove(o.configPath) })

	if err := o.Up(context.Background()); err != nil {
		t.Fatalf("Up: %v", err)
	}
	if o.connectedAt.IsZero() {
		t.Error("expected connectedAt to be set after successful start")
	}
	if o.cmd == nil || o.cmd.Process == nil {
		t.Fatal("expected o.cmd.Process to be set after successful start")
	}
	_, _ = o.cmd.Process.Wait() // reap to avoid a zombie process
}

func TestCN2ProtOpenUpStartFails(t *testing.T) {
	withFakeOpenVPNOnPath(t)

	origCtx := execCommandContext
	t.Cleanup(func() { execCommandContext = origCtx })
	missing := filepath.Join(t.TempDir(), "does-not-exist-xyz")
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command(missing)
	}

	o := NewOpenVPNProtocol(NewLogger(false))
	if err := os.WriteFile(o.configPath, []byte("client\ndev tun\n"), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	t.Cleanup(func() { _ = os.Remove(o.configPath) })

	if err := o.Up(context.Background()); err == nil {
		t.Fatal("expected error when the openvpn process fails to start")
	}
}

// ----------------------------------------------------------------------------
// protocol_wireguard.go -- Up() cfg-regeneration branch + pure helper edges
// ----------------------------------------------------------------------------

func TestCN2ProtWireUpRegeneratesConfFromEnrolledState(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root; this test relies on the non-root WireGuardUp failure branch")
	}

	cfg := &EnrolledConfig{}
	cfg.Interface.PrivateKey = "cN2-private-key"
	cfg.Interface.Address = "10.10.0.2/32"
	cfg.Peer.PublicKey = "cN2-public-key"
	cfg.Peer.Endpoint = "vpn.example.com:51820"
	cfg.Peer.AllowedIPs = "10.10.0.0/24"
	if err := SaveEnrolledConfig(cfg); err != nil {
		t.Fatalf("SaveEnrolledConfig: %v", err)
	}
	t.Cleanup(func() { _ = ClearState() })

	confPath := filepath.Join(t.TempDir(), "wg-cncov2.conf")
	w := NewWireGuardProtocol(confPath, "wg-cncov2-up", NewLogger(false))

	err := w.Up(context.Background())
	if err == nil {
		t.Fatal("expected error from WireGuardUp when not root")
	}

	// The cfg != nil branch must have run WriteWireGuardConf before
	// WireGuardUp failed on the root check.
	if _, statErr := os.Stat(confPath); statErr != nil {
		t.Errorf("expected regenerated conf file at %s: %v", confPath, statErr)
	}
}

func TestCN2ProtWireParseBytesEdgeCases(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"512 B", 512},
		{"1.00 KiB", 1024},
		{"1.00 GiB", 1024 * 1024 * 1024},
		{"100", 100},
		{"", 0},
	}
	for _, c := range cases {
		if got := parseBytes(c.in); got != c.want {
			t.Errorf("parseBytes(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestCN2ProtWireParseWgTransferSingleField(t *testing.T) {
	rx, tx := parseWgTransfer("transfer: 5.00 KiB received")
	if rx != 5*1024 {
		t.Errorf("rx = %d, want %d", rx, 5*1024)
	}
	if tx != 0 {
		t.Errorf("tx = %d, want 0", tx)
	}
}

func TestCN2ProtWireParseWgTransferEmpty(t *testing.T) {
	rx, tx := parseWgTransfer("transfer:")
	if rx != 0 || tx != 0 {
		t.Errorf("rx=%d tx=%d, want 0,0 for empty transfer line", rx, tx)
	}
}
