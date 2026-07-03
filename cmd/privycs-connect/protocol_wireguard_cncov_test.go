package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// ----------------------------------------------------------------------------
// protocol_wireguard.go
// ----------------------------------------------------------------------------

func TestCN1ProtWireNewWireGuardProtocolAndName(t *testing.T) {
	log := NewLogger(false)
	w := NewWireGuardProtocol("/tmp/privycs-cncov.conf", "wg-cncov0", log)
	if w == nil {
		t.Fatal("NewWireGuardProtocol returned nil")
	}
	if w.confPath != "/tmp/privycs-cncov.conf" {
		t.Errorf("confPath = %q", w.confPath)
	}
	if w.ifaceName != "wg-cncov0" {
		t.Errorf("ifaceName = %q", w.ifaceName)
	}
	if w.Name() != "wireguard" {
		t.Errorf("Name() = %q, want wireguard", w.Name())
	}
}

func TestCN1ProtWireIsAvailableTrue(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd { return exec.Command("true") }

	w := NewWireGuardProtocol("", "wg0", NewLogger(false))
	if !w.IsAvailable() {
		t.Error("expected IsAvailable() to be true when lookup succeeds")
	}
}

func TestCN1ProtWireIsAvailableFalse(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd { return exec.Command("false") }

	w := NewWireGuardProtocol("", "wg0", NewLogger(false))
	if w.IsAvailable() {
		t.Error("expected IsAvailable() to be false when lookup fails")
	}
}

func TestCN1ProtWireUpRequiresRoot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root; non-root branch not reachable")
	}
	confPath := filepath.Join(t.TempDir(), "wg.conf")
	w := NewWireGuardProtocol(confPath, "wg-cncov-up", NewLogger(false))

	if err := w.Up(context.Background()); err == nil {
		t.Fatal("expected error when not root")
	}
}

func TestCN1ProtWireDownRequiresRoot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root; non-root branch not reachable")
	}
	w := NewWireGuardProtocol("", "wg-cncov-down", NewLogger(false))

	if err := w.Down(context.Background()); err == nil {
		t.Fatal("expected error when not root")
	}
}

func TestCN1ProtWireStatusUp(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	canned := "interface: wg0\n" +
		"  public key: abc123\n" +
		"  listening port: 51820\n" +
		"\n" +
		"peer: xyz789\n" +
		"  endpoint: 1.2.3.4:51820\n" +
		"  allowed ips: 0.0.0.0/0\n" +
		"  latest handshake: 5 seconds ago\n" +
		"  transfer: 1.00 KiB received, 2.00 KiB sent\n"

	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", canned)
	}

	w := NewWireGuardProtocol("", "wg0", NewLogger(false))
	status := w.Status()

	if !status.Connected {
		t.Fatal("expected Connected=true")
	}
	if status.ServerAddress != "1.2.3.4:51820" {
		t.Errorf("ServerAddress = %q", status.ServerAddress)
	}
	if status.LastHandshake != "5 seconds ago" {
		t.Errorf("LastHandshake = %q", status.LastHandshake)
	}
	if status.BytesRx != 1024 {
		t.Errorf("BytesRx = %d, want 1024", status.BytesRx)
	}
	if status.BytesTx != 2048 {
		t.Errorf("BytesTx = %d, want 2048", status.BytesTx)
	}
	if status.ConnectedAt == "" {
		t.Error("expected ConnectedAt to be set")
	}
}

func TestCN1ProtWireStatusDown(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd { return exec.Command("false") }

	w := NewWireGuardProtocol("", "wg0", NewLogger(false))
	status := w.Status()

	if status.Connected {
		t.Error("expected Connected=false when wg show fails")
	}
}

func TestCN1ProtWireConfigure(t *testing.T) {
	w := NewWireGuardProtocol("", "wg0", NewLogger(false))
	if err := w.Configure([]byte("anything")); err != nil {
		t.Errorf("Configure returned error: %v", err)
	}
}
