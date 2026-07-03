package main

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
)

// ----------------------------------------------------------------------------
// protocol_openvpn.go
// ----------------------------------------------------------------------------

func TestCN1ProtOpenNewOpenVPNProtocol(t *testing.T) {
	log := NewLogger(false)
	o := NewOpenVPNProtocol(log)
	if o == nil {
		t.Fatal("NewOpenVPNProtocol returned nil")
	}
	if !strings.HasSuffix(o.configPath, "privycs0.ovpn") {
		t.Errorf("configPath = %q, want suffix privycs0.ovpn", o.configPath)
	}
	if o.log != log {
		t.Error("expected logger to be stored")
	}
}

func TestCN1ProtOpenName(t *testing.T) {
	o := NewOpenVPNProtocol(NewLogger(false))
	if o.Name() != "openvpn" {
		t.Errorf("Name() = %q, want openvpn", o.Name())
	}
}

func TestCN1ProtOpenIsAvailable(t *testing.T) {
	o := NewOpenVPNProtocol(NewLogger(false))
	_, lookErr := exec.LookPath("openvpn")
	want := lookErr == nil
	if got := o.IsAvailable(); got != want {
		t.Errorf("IsAvailable() = %v, want %v (matches exec.LookPath result)", got, want)
	}
}

func TestCN1ProtOpenConfigure(t *testing.T) {
	o := NewOpenVPNProtocol(NewLogger(false))
	t.Cleanup(func() { _ = os.Remove(o.configPath) })

	cfg := []byte("client\ndev tun\nremote vpn.example.com 51820\ncipher AES-256-GCM\n")
	if err := o.Configure(cfg); err != nil {
		t.Fatalf("Configure: %v", err)
	}

	written, err := os.ReadFile(o.configPath)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", o.configPath, err)
	}
	if string(written) != string(cfg) {
		t.Errorf("config file content mismatch: got %q", string(written))
	}
	if o.serverAddr != "vpn.example.com:51820" {
		t.Errorf("serverAddr = %q, want vpn.example.com:51820", o.serverAddr)
	}
}

func TestCN1ProtOpenConfigureNoRemoteLine(t *testing.T) {
	o := NewOpenVPNProtocol(NewLogger(false))
	t.Cleanup(func() { _ = os.Remove(o.configPath) })

	cfg := []byte("client\ndev tun\n")
	if err := o.Configure(cfg); err != nil {
		t.Fatalf("Configure: %v", err)
	}
	if o.serverAddr != "" {
		t.Errorf("serverAddr = %q, want empty when no remote line present", o.serverAddr)
	}
}

func TestCN1ProtOpenStatusNoPidFile(t *testing.T) {
	o := NewOpenVPNProtocol(NewLogger(false))
	pidPath := statePath("openvpn.pid")
	_ = os.Remove(pidPath)

	status := o.Status()
	if status.Protocol != "openvpn" {
		t.Errorf("Protocol = %q, want openvpn", status.Protocol)
	}
	if status.Connected {
		t.Error("expected Connected=false when no pid file exists")
	}
}

func TestCN1ProtOpenStatusWithPidFile(t *testing.T) {
	o := NewOpenVPNProtocol(NewLogger(false))
	pidPath := statePath("openvpn.pid")
	// os.Process.Signal(nil) always fails the syscall.Signal type
	// assertion, so Status() reports Connected=false even for a live pid.
	// This test locks in that observed (current) behavior.
	if err := os.WriteFile(pidPath, []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
		t.Fatalf("write pid file: %v", err)
	}
	t.Cleanup(func() { _ = os.Remove(pidPath) })

	status := o.Status()
	if status.Connected {
		t.Error("expected Connected=false due to proc.Signal(nil) semantics")
	}
}

func TestCN1ProtOpenStatusInvalidPidContent(t *testing.T) {
	o := NewOpenVPNProtocol(NewLogger(false))
	pidPath := statePath("openvpn.pid")
	if err := os.WriteFile(pidPath, []byte("not-a-pid"), 0600); err != nil {
		t.Fatalf("write pid file: %v", err)
	}
	t.Cleanup(func() { _ = os.Remove(pidPath) })

	status := o.Status()
	if status.Connected {
		t.Error("expected Connected=false for unparsable pid content")
	}
}

func TestCN1ProtOpenDownNoPidFileNoCmd(t *testing.T) {
	o := NewOpenVPNProtocol(NewLogger(false))
	pidPath := statePath("openvpn.pid")
	_ = os.Remove(pidPath)

	if err := o.Down(nil); err != nil { //nolint:staticcheck // ctx unused by Down
		t.Fatalf("Down: %v", err)
	}
}

func TestCN1ProtOpenDownZeroPid(t *testing.T) {
	o := NewOpenVPNProtocol(NewLogger(false))
	pidPath := statePath("openvpn.pid")
	// pid=0 fails the "pid > 0" guard, so Down() skips the
	// Signal/sleep/Kill branch entirely and just removes the file.
	if err := os.WriteFile(pidPath, []byte("0"), 0600); err != nil {
		t.Fatalf("write pid file: %v", err)
	}

	if err := o.Down(nil); err != nil { //nolint:staticcheck // ctx unused by Down
		t.Fatalf("Down: %v", err)
	}
	if _, err := os.Stat(pidPath); !os.IsNotExist(err) {
		t.Error("expected pid file to be removed by Down()")
	}
}

func TestCN1ProtOpenDownKillsOwnProcess(t *testing.T) {
	o := NewOpenVPNProtocol(NewLogger(false))
	pidPath := statePath("openvpn.pid")
	_ = os.Remove(pidPath)

	// Start a short-lived real process and attach it as o.cmd so Down()
	// exercises the "kill by process command" branch.
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Skipf("could not start helper process: %v", err)
	}
	o.cmd = cmd

	if err := o.Down(nil); err != nil { //nolint:staticcheck // ctx unused by Down
		t.Fatalf("Down: %v", err)
	}
	if o.cmd != nil {
		t.Error("expected o.cmd to be nil after Down()")
	}
	_, _ = cmd.Process.Wait()
}
