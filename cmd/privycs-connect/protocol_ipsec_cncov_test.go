package main

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

// CN1ProtIpseTestNewIPSecProtocol verifies the constructor sets sane defaults.
func CN1ProtIpseTestNewIPSecProtocol(t *testing.T) {
	t.Parallel()
	log := NewLogger(false)
	p := NewIPSecProtocol(log)
	if p == nil {
		t.Fatal("expected non-nil protocol")
	}
	if p.connName != "privycs-connect" {
		t.Errorf("expected default connName 'privycs-connect', got %q", p.connName)
	}
	if p.Name() != "ipsec" {
		t.Errorf("expected Name() 'ipsec', got %q", p.Name())
	}
}

// CN1ProtIpseTestIsAvailable checks the linux branch against a real LookPath.
func CN1ProtIpseTestIsAvailable(t *testing.T) {
	t.Parallel()
	p := NewIPSecProtocol(NewLogger(false))
	_, lookErr := exec.LookPath("swanctl")
	want := lookErr == nil
	if got := p.IsAvailable(); got != want {
		t.Errorf("IsAvailable()=%v, want %v (swanctl in PATH=%v)", got, want, want)
	}
}

// CN1ProtIpseTestUp_NotAvailable exercises the early-return error path of Up()
// when swanctl cannot be found, without shelling out.
func CN1ProtIpseTestUp_NotAvailable(t *testing.T) {
	p := NewIPSecProtocol(NewLogger(false))
	if p.IsAvailable() {
		t.Skip("swanctl available on this host; not-available branch not exercised")
	}
	err := p.Up(context.Background())
	if err == nil {
		t.Fatal("expected error when swanctl is not available")
	}
	pe, ok := err.(*ProtocolError)
	if !ok {
		t.Fatalf("expected *ProtocolError, got %T", err)
	}
	if pe.Protocol != "ipsec" {
		t.Errorf("expected Protocol 'ipsec', got %q", pe.Protocol)
	}
}

// CN1ProtIpseTestDown exercises Down(), which dispatches to downLinux() on
// this platform; the underlying command is swapped out.
func CN1ProtIpseTestDown(t *testing.T) {
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, "true")
	}

	p := NewIPSecProtocol(NewLogger(false))
	if err := p.Down(context.Background()); err != nil {
		t.Fatalf("expected nil error from Down, got %v", err)
	}
}

// CN1ProtIpseTestConfigure_InvalidJSON covers the JSON-unmarshal error branch
// of Configure() without ever touching real system config directories.
func CN1ProtIpseTestConfigure_InvalidJSON(t *testing.T) {
	t.Parallel()
	p := NewIPSecProtocol(NewLogger(false))
	err := p.Configure([]byte("{not valid json"))
	if err == nil {
		t.Fatal("expected error for invalid JSON config")
	}
}

// CN1ProtIpseTestConfigureMacOS calls the macOS configure path directly; it
// only logs and never touches the filesystem or shells out.
func CN1ProtIpseTestConfigureMacOS(t *testing.T) {
	t.Parallel()
	p := NewIPSecProtocol(NewLogger(false))
	cfg := &IPSecConfig{ConnectionName: "test-conn", RemoteAddress: "203.0.113.5"}
	if err := p.configureMacOS(cfg); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

// CN1ProtIpseTestStatus_Connected swaps execCommand so Status() (linux
// branch) observes an ESTABLISHED session.
func CN1ProtIpseTestStatus_Connected(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "state: ESTABLISHED\n")
	}

	p := NewIPSecProtocol(NewLogger(false))
	p.serverAddr = "203.0.113.5"
	status := p.Status()
	if status.Protocol != "ipsec" {
		t.Errorf("expected Protocol 'ipsec', got %q", status.Protocol)
	}
	if status.ServerAddress != "203.0.113.5" {
		t.Errorf("expected ServerAddress preserved, got %q", status.ServerAddress)
	}
	if !status.Connected {
		t.Error("expected Connected=true when output contains ESTABLISHED")
	}
}

// CN1ProtIpseTestStatus_NotConnected swaps execCommand to a failing command
// so Status() reports disconnected.
func CN1ProtIpseTestStatus_NotConnected(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	p := NewIPSecProtocol(NewLogger(false))
	status := p.Status()
	if status.Connected {
		t.Error("expected Connected=false when command fails")
	}
}

// CN1ProtIpseTestUpLinux_Success covers the successful swanctl initiate path.
func CN1ProtIpseTestUpLinux_Success(t *testing.T) {
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, "true")
	}

	p := NewIPSecProtocol(NewLogger(false))
	if err := p.upLinux(context.Background()); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if p.connectedAt.IsZero() {
		t.Error("expected connectedAt to be set on success")
	}
}

// CN1ProtIpseTestUpLinux_Error covers the failed swanctl initiate path.
func CN1ProtIpseTestUpLinux_Error(t *testing.T) {
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, "false")
	}

	p := NewIPSecProtocol(NewLogger(false))
	if err := p.upLinux(context.Background()); err == nil {
		t.Fatal("expected error when swanctl initiate fails")
	}
}

// CN1ProtIpseTestDownLinux covers downLinux(), which always returns nil and
// resets connectedAt.
func CN1ProtIpseTestDownLinux(t *testing.T) {
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, "true")
	}

	p := NewIPSecProtocol(NewLogger(false))
	p.connectedAt = time.Now()
	if err := p.downLinux(context.Background()); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !p.connectedAt.IsZero() {
		t.Error("expected connectedAt to be reset to zero")
	}
}

// CN1ProtIpseTestUpMacOS_Success covers the successful scutil start path.
func CN1ProtIpseTestUpMacOS_Success(t *testing.T) {
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, "true")
	}

	p := NewIPSecProtocol(NewLogger(false))
	if err := p.upMacOS(context.Background()); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if p.connectedAt.IsZero() {
		t.Error("expected connectedAt to be set on success")
	}
}

// CN1ProtIpseTestUpMacOS_Error covers the failed scutil start path.
func CN1ProtIpseTestUpMacOS_Error(t *testing.T) {
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, "false")
	}

	p := NewIPSecProtocol(NewLogger(false))
	if err := p.upMacOS(context.Background()); err == nil {
		t.Fatal("expected error when scutil start fails")
	}
}

// CN1ProtIpseTestDownMacOS covers downMacOS(), which always returns nil.
func CN1ProtIpseTestDownMacOS(t *testing.T) {
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, "true")
	}

	p := NewIPSecProtocol(NewLogger(false))
	p.connectedAt = time.Now()
	if err := p.downMacOS(context.Background()); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !p.connectedAt.IsZero() {
		t.Error("expected connectedAt to be reset to zero")
	}
}

// CN1ProtIpseTestConfigureWindows_Success covers the successful
// Add-VpnConnection PowerShell path.
func CN1ProtIpseTestConfigureWindows_Success(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}

	p := NewIPSecProtocol(NewLogger(false))
	cfg := &IPSecConfig{ConnectionName: "test-conn", RemoteAddress: "203.0.113.5"}
	if err := p.configureWindows(cfg); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

// CN1ProtIpseTestConfigureWindows_Error covers the failed PowerShell path.
func CN1ProtIpseTestConfigureWindows_Error(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	p := NewIPSecProtocol(NewLogger(false))
	cfg := &IPSecConfig{ConnectionName: "test-conn", RemoteAddress: "203.0.113.5"}
	if err := p.configureWindows(cfg); err == nil {
		t.Fatal("expected error when powershell command fails")
	}
}

// CN1ProtIpseTestUpWindows_Success covers the successful rasdial path.
func CN1ProtIpseTestUpWindows_Success(t *testing.T) {
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, "true")
	}

	p := NewIPSecProtocol(NewLogger(false))
	if err := p.upWindows(context.Background()); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

// CN1ProtIpseTestUpWindows_Error covers the failed rasdial path.
func CN1ProtIpseTestUpWindows_Error(t *testing.T) {
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, "false")
	}

	p := NewIPSecProtocol(NewLogger(false))
	if err := p.upWindows(context.Background()); err == nil {
		t.Fatal("expected error when rasdial fails")
	}
}

// CN1ProtIpseTestDownWindows covers downWindows(), which always returns nil.
func CN1ProtIpseTestDownWindows(t *testing.T) {
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, "true")
	}

	p := NewIPSecProtocol(NewLogger(false))
	if err := p.downWindows(context.Background()); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}
