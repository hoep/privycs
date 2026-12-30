package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ============================================================================
// uc8coredns_ultracov_test.go
//
// Coverage for cmd/agent/coredns_manager.go achieved by exercising the pure
// accessors/status builders directly and by swapping the package-level
// execCommand primitive with canned stubs for the exec-backed lifecycle
// helpers (EnsureInstalled, EnsureDirectories, isSystemdAvailable,
// startWithSystemd, stopWithSystemd, Reload, IsHealthy).
//
// All top-level identifiers are prefixed "Uc8Coredns" to stay collision-free
// with the many other *_ultracov_test.go files in this package.
//
// NOTE: none of these tests call t.Parallel() because they mutate global vars.
// Every swap is restored via t.Cleanup. No .Start()/goroutine loops are
// spawned; only synchronous methods are exercised.
// ============================================================================

// uc8CoredsTrue returns a *exec.Cmd that runs successfully (exit 0).
func uc8CoredsTrue() *exec.Cmd { return exec.Command("true") }

// uc8CoredsFalse returns a *exec.Cmd that exits non-zero.
func uc8CoredsFalse() *exec.Cmd { return exec.Command("false") }

// uc8CoredsPrintf returns a *exec.Cmd whose stdout is exactly s (no newline).
func uc8CoredsPrintf(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }

// uc8CoredsSwapExec swaps the package-level execCommand var and registers a
// cleanup to restore it.
func uc8CoredsSwapExec(t *testing.T, fn func(string, ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// ----------------------------------------------------------------------------
// NewCoreDNSManager + default paths
// ----------------------------------------------------------------------------

func TestUc8CorednsNewManagerDefaults(t *testing.T) {
	m := NewCoreDNSManager()
	if m == nil {
		t.Fatal("NewCoreDNSManager returned nil")
	}
	if m.configPath != "/etc/coredns/Corefile" {
		t.Fatalf("unexpected configPath: %s", m.configPath)
	}
	if m.binaryPath != "/usr/local/bin/coredns" {
		t.Fatalf("unexpected binaryPath: %s", m.binaryPath)
	}
	if m.dataDir != "/var/lib/coredns" {
		t.Fatalf("unexpected dataDir: %s", m.dataDir)
	}
	if m.logPath != "/var/log/coredns/coredns.log" {
		t.Fatalf("unexpected logPath: %s", m.logPath)
	}
	if m.IsRunning() {
		t.Fatal("fresh manager must not report running")
	}
}

// ----------------------------------------------------------------------------
// IsInstalled — binary present / absent / alt-path fallback
// ----------------------------------------------------------------------------

func TestUc8CorednsIsInstalledPresent(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "coredns")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write bin: %v", err)
	}
	m := NewCoreDNSManager()
	m.binaryPath = bin
	if !m.IsInstalled() {
		t.Fatal("IsInstalled should be true when binary exists")
	}
}

func TestUc8CorednsIsInstalledAbsent(t *testing.T) {
	m := NewCoreDNSManager()
	// A path guaranteed not to exist; alt path /usr/bin/coredns is very unlikely
	// on the test host, so we assert absence only when the alt path is missing.
	m.binaryPath = filepath.Join(t.TempDir(), "does-not-exist-coredns")
	if _, err := os.Stat("/usr/bin/coredns"); err == nil {
		t.Skip("host has /usr/bin/coredns; alt-path fallback would make this true")
	}
	if m.IsInstalled() {
		t.Fatal("IsInstalled should be false when neither binary nor alt exists")
	}
}

// ----------------------------------------------------------------------------
// EnsureInstalled — already-installed short circuit + apt-get success/fallback
// ----------------------------------------------------------------------------

func TestUc8CorednsEnsureInstalledAlready(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "coredns")
	if err := os.WriteFile(bin, []byte("x"), 0o755); err != nil {
		t.Fatalf("write bin: %v", err)
	}
	m := NewCoreDNSManager()
	m.binaryPath = bin
	if err := m.EnsureInstalled(); err != nil {
		t.Fatalf("EnsureInstalled should short-circuit when installed: %v", err)
	}
}

func TestUc8CorednsEnsureInstalledAptSuccess(t *testing.T) {
	m := NewCoreDNSManager()
	m.binaryPath = filepath.Join(t.TempDir(), "missing-coredns")
	if _, err := os.Stat("/usr/bin/coredns"); err == nil {
		t.Skip("host has /usr/bin/coredns; IsInstalled would short-circuit")
	}
	uc8CoredsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name != "apt-get" {
			t.Fatalf("expected apt-get, got %s", name)
		}
		return uc8CoredsTrue()
	})
	if err := m.EnsureInstalled(); err != nil {
		t.Fatalf("EnsureInstalled apt success path should not error: %v", err)
	}
}

func TestUc8CorednsEnsureInstalledAptFailFallback(t *testing.T) {
	m := NewCoreDNSManager()
	m.binaryPath = filepath.Join(t.TempDir(), "missing-coredns")
	if _, err := os.Stat("/usr/bin/coredns"); err == nil {
		t.Skip("host has /usr/bin/coredns; IsInstalled would short-circuit")
	}
	uc8CoredsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc8CoredsFalse() // apt-get fails -> installFromBinary -> error
	})
	if err := m.EnsureInstalled(); err == nil {
		t.Fatal("EnsureInstalled should error when apt fails and binary install is unsupported")
	}
}

// ----------------------------------------------------------------------------
// installFromBinary — always returns an error (unsupported fallback)
// ----------------------------------------------------------------------------

func TestUc8CorednsInstallFromBinary(t *testing.T) {
	m := NewCoreDNSManager()
	if err := m.installFromBinary(); err == nil {
		t.Fatal("installFromBinary must return an error")
	}
}

// ----------------------------------------------------------------------------
// EnsureDirectories — os.MkdirAll succeeds under a temp root
// ----------------------------------------------------------------------------

func TestUc8CorednsEnsureDirectories(t *testing.T) {
	root := t.TempDir()
	m := NewCoreDNSManager()
	m.configPath = filepath.Join(root, "etc", "coredns", "Corefile")
	m.dataDir = filepath.Join(root, "var", "lib", "coredns")
	m.logPath = filepath.Join(root, "var", "log", "coredns", "coredns.log")

	// os.MkdirAll under a writable temp root succeeds; execCommand must NOT be
	// hit, but stub it defensively so a fallback can't spawn a real mkdir.
	uc8CoredsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc8CoredsTrue()
	})
	if err := m.EnsureDirectories(); err != nil {
		t.Fatalf("EnsureDirectories should succeed: %v", err)
	}
	for _, d := range []string{filepath.Dir(m.configPath), m.dataDir, filepath.Dir(m.logPath)} {
		if fi, err := os.Stat(d); err != nil || !fi.IsDir() {
			t.Fatalf("expected directory %s to exist: %v", d, err)
		}
	}
}

// ----------------------------------------------------------------------------
// isSystemdAvailable — success / failure via systemctl stub
// ----------------------------------------------------------------------------

func TestUc8CorednsIsSystemdAvailable(t *testing.T) {
	m := NewCoreDNSManager()

	uc8CoredsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name != "systemctl" {
			t.Fatalf("expected systemctl, got %s", name)
		}
		return uc8CoredsTrue()
	})
	if !m.isSystemdAvailable() {
		t.Fatal("isSystemdAvailable should be true when systemctl exits 0")
	}

	uc8CoredsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc8CoredsFalse()
	})
	if m.isSystemdAvailable() {
		t.Fatal("isSystemdAvailable should be false when systemctl exits non-zero")
	}
}

// ----------------------------------------------------------------------------
// startWithSystemd — success sets isRunning; failure surfaces error
// ----------------------------------------------------------------------------

func TestUc8CorednsStartWithSystemdSuccess(t *testing.T) {
	m := NewCoreDNSManager()
	uc8CoredsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		// enable (ignored) + start (checked) both succeed
		return uc8CoredsTrue()
	})
	if err := m.startWithSystemd(); err != nil {
		t.Fatalf("startWithSystemd success path errored: %v", err)
	}
	if !m.IsRunning() {
		t.Fatal("startWithSystemd success must set isRunning")
	}
}

func TestUc8CorednsStartWithSystemdFailure(t *testing.T) {
	m := NewCoreDNSManager()
	uc8CoredsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if len(args) > 0 && args[0] == "enable" {
			return uc8CoredsTrue() // enable ignored
		}
		return uc8CoredsFalse() // start fails
	})
	if err := m.startWithSystemd(); err == nil {
		t.Fatal("startWithSystemd should error when start fails")
	}
	if m.IsRunning() {
		t.Fatal("failed start must not mark running")
	}
}

// ----------------------------------------------------------------------------
// stopWithSystemd — success clears isRunning; failure surfaces error
// ----------------------------------------------------------------------------

func TestUc8CorednsStopWithSystemdSuccess(t *testing.T) {
	m := NewCoreDNSManager()
	m.isRunning = true
	uc8CoredsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc8CoredsTrue()
	})
	if err := m.stopWithSystemd(); err != nil {
		t.Fatalf("stopWithSystemd success path errored: %v", err)
	}
	if m.IsRunning() {
		t.Fatal("stopWithSystemd success must clear isRunning")
	}
}

func TestUc8CorednsStopWithSystemdFailure(t *testing.T) {
	m := NewCoreDNSManager()
	m.isRunning = true
	uc8CoredsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc8CoredsFalse()
	})
	if err := m.stopWithSystemd(); err == nil {
		t.Fatal("stopWithSystemd should error when stop fails")
	}
}

// ----------------------------------------------------------------------------
// Reload — not-running starts; systemd reload success/failure branches
// ----------------------------------------------------------------------------

func TestUc8CorednsReloadNotRunningStarts(t *testing.T) {
	m := NewCoreDNSManager()
	// Not installed -> Start() returns "not installed" error, but Reload routed
	// through the start-instead path (running==false).
	m.binaryPath = filepath.Join(t.TempDir(), "missing")
	if _, err := os.Stat("/usr/bin/coredns"); err == nil {
		t.Skip("host has /usr/bin/coredns; Start would proceed further")
	}
	if err := m.Reload(); err == nil {
		t.Fatal("Reload on not-installed+not-running should surface Start error")
	}
}

func TestUc8CorednsReloadSystemdSuccess(t *testing.T) {
	m := NewCoreDNSManager()
	m.isRunning = true
	uc8CoredsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name != "systemctl" {
			t.Fatalf("expected systemctl, got %s", name)
		}
		// both --version (isSystemdAvailable) and reload succeed
		return uc8CoredsTrue()
	})
	if err := m.Reload(); err != nil {
		t.Fatalf("Reload systemd success path errored: %v", err)
	}
}

// ----------------------------------------------------------------------------
// IsHealthy — not-running false, cached value, and 200 health probe
// ----------------------------------------------------------------------------

func TestUc8CorednsIsHealthyNotRunning(t *testing.T) {
	m := NewCoreDNSManager()
	m.isRunning = false
	if m.IsHealthy() {
		t.Fatal("IsHealthy must be false when not running")
	}
}

func TestUc8CorednsIsHealthyProbe200(t *testing.T) {
	m := NewCoreDNSManager()
	m.isRunning = true
	// Ensure the 5s health-check cache is expired so the probe runs.
	m.lastHealthCheck = time.Now().Add(-time.Hour)
	uc8CoredsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name != "curl" {
			t.Fatalf("expected curl, got %s", name)
		}
		return uc8CoredsPrintf("200")
	})
	if !m.IsHealthy() {
		t.Fatal("IsHealthy should be true when health endpoint returns 200")
	}
}

func TestUc8CorednsIsHealthyProbeNon200(t *testing.T) {
	m := NewCoreDNSManager()
	m.isRunning = true
	m.lastHealthCheck = time.Now().Add(-time.Hour)
	uc8CoredsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc8CoredsPrintf("500")
	})
	if m.IsHealthy() {
		t.Fatal("IsHealthy should be false when health endpoint returns non-200")
	}
}

func TestUc8CorednsIsHealthyProbeError(t *testing.T) {
	m := NewCoreDNSManager()
	m.isRunning = true
	m.lastHealthCheck = time.Now().Add(-time.Hour)
	uc8CoredsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc8CoredsFalse() // curl error -> unhealthy
	})
	if m.IsHealthy() {
		t.Fatal("IsHealthy should be false when curl errors")
	}
}

func TestUc8CorednsIsHealthyCached(t *testing.T) {
	m := NewCoreDNSManager()
	m.isRunning = true
	m.healthStatus = true
	m.lastHealthCheck = time.Now() // fresh -> returns cached value, no exec
	uc8CoredsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		t.Fatal("cached IsHealthy must not invoke execCommand")
		return uc8CoredsTrue()
	})
	if !m.IsHealthy() {
		t.Fatal("IsHealthy should return cached true within 5s window")
	}
}

func TestUc8CorednsIsHealthyCustomHealthPort(t *testing.T) {
	m := NewCoreDNSManager()
	m.configPath = filepath.Join(t.TempDir(), "missing") // not the Corefile of this host
	m.isRunning = true
	m.lastHealthCheck = time.Now().Add(-time.Hour)
	m.config = &CoreDNSConfig{HealthPort: 9153}
	uc8CoredsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		joined := strings.Join(args, " ")
		if !strings.Contains(joined, "9153") {
			t.Fatalf("expected custom health port 9153 in args: %s", joined)
		}
		return uc8CoredsPrintf("200")
	})
	if !m.IsHealthy() {
		t.Fatal("IsHealthy should honor custom HealthPort and return true on 200")
	}
}

// ----------------------------------------------------------------------------
// GetStatus — with and without a config attached
// ----------------------------------------------------------------------------

func TestUc8CorednsGetStatusNoConfig(t *testing.T) {
	m := NewCoreDNSManager()
	m.binaryPath = filepath.Join(t.TempDir(), "missing")
	status := m.GetStatus()
	if _, ok := status["installed"]; !ok {
		t.Fatal("status missing installed key")
	}
	if status["running"] != false {
		t.Fatal("fresh manager status.running should be false")
	}
	if status["config_path"] != m.configPath {
		t.Fatal("status config_path mismatch")
	}
	if _, ok := status["config_version"]; ok {
		t.Fatal("config_version should be absent when no config")
	}
}

func TestUc8CorednsGetStatusWithConfig(t *testing.T) {
	m := NewCoreDNSManager()
	m.binaryPath = filepath.Join(t.TempDir(), "missing")
	m.config = &CoreDNSConfig{
		ConfigVersion:   7,
		CoreDNSPort:     5353,
		UpstreamServers: []string{"10.0.0.1", "10.0.0.2"},
	}
	status := m.GetStatus()
	if status["config_version"] != 7 {
		t.Fatalf("config_version want 7, got %v", status["config_version"])
	}
	if status["port"] != 5353 {
		t.Fatalf("port want 5353, got %v", status["port"])
	}
	ups, ok := status["upstream_servers"].([]string)
	if !ok || len(ups) != 2 {
		t.Fatalf("upstream_servers not propagated: %v", status["upstream_servers"])
	}
}

// ----------------------------------------------------------------------------
// Start — already-running short circuit + not-installed error
// ----------------------------------------------------------------------------

func TestUc8CorednsStartAlreadyRunning(t *testing.T) {
	m := NewCoreDNSManager()
	m.isRunning = true
	if err := m.Start(); err != nil {
		t.Fatalf("Start should no-op when already running: %v", err)
	}
}

func TestUc8CorednsStartNotInstalled(t *testing.T) {
	m := NewCoreDNSManager()
	m.binaryPath = filepath.Join(t.TempDir(), "missing")
	if _, err := os.Stat("/usr/bin/coredns"); err == nil {
		t.Skip("host has /usr/bin/coredns; Start would proceed past install check")
	}
	if err := m.Start(); err == nil {
		t.Fatal("Start should error when CoreDNS not installed")
	}
}

// ----------------------------------------------------------------------------
// Stop — not-running short circuit
// ----------------------------------------------------------------------------

func TestUc8CorednsStopNotRunning(t *testing.T) {
	m := NewCoreDNSManager()
	m.isRunning = false
	if err := m.Stop(); err != nil {
		t.Fatalf("Stop should no-op when not running: %v", err)
	}
}
