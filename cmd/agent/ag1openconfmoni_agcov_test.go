package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Note: Start() is intentionally NOT exercised - it spawns a long-lived
// monitorLoop goroutine (blocking select over a ticker), which is explicitly
// excluded from this batch.

func AG1OpenConfMoniFakeExecOK(name string, args ...string) *exec.Cmd {
	return exec.Command("true")
}

// ============================================================================
// Stop (never started - safe early-return branch)
// ============================================================================

func TestAG1OpenConfMoniStopNeverStarted(t *testing.T) {
	m := NewOpenVPNConfigMonitor(nil)
	m.Stop()
}

// ============================================================================
// checkAndSync
// ============================================================================

func TestAG1OpenConfMoniCheckAndSyncNoFiles(t *testing.T) {
	dir := t.TempDir()
	m := NewOpenVPNConfigMonitor(nil)
	m.configDir = dir

	if err := m.checkAndSync(); err != nil {
		t.Errorf("expected nil error with no config files, got %v", err)
	}
}

func TestAG1OpenConfMoniCheckAndSyncWithNewFile(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = AG1OpenConfMoniFakeExecOK

	dir := t.TempDir()
	confPath := filepath.Join(dir, "server1.conf")
	content := "port 1194\nproto udp\ndev tun0\nserver 10.8.0.0 255.255.255.0\n"
	if err := os.WriteFile(confPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	m := NewOpenVPNConfigMonitor(nil) // no agent - sendConfigSyncToGateway fails fast
	m.configDir = dir

	// New file detected -> hasChanges=true -> syncConfigurations attempted,
	// which fails because there is no agent - this still exercises the
	// change-detection and sync-attempt code paths without side effects.
	err := m.checkAndSync()
	if err == nil {
		t.Error("expected error from checkAndSync when agent is nil (sync must fail)")
	}
}

// ============================================================================
// syncConfigurations
// ============================================================================

func TestAG1OpenConfMoniSyncConfigurationsNoAgent(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = AG1OpenConfMoniFakeExecOK

	dir := t.TempDir()
	confPath := filepath.Join(dir, "server2.conf")
	content := "port 1195\nproto tcp\ndev tun1\n"
	if err := os.WriteFile(confPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	m := NewOpenVPNConfigMonitor(nil)
	m.configDir = dir

	err := m.syncConfigurations([]string{confPath}, nil)
	if err == nil {
		t.Error("expected error from syncConfigurations when agent is nil")
	}
}

func TestAG1OpenConfMoniSyncConfigurationsEmptyList(t *testing.T) {
	m := NewOpenVPNConfigMonitor(nil)
	err := m.syncConfigurations([]string{}, nil)
	if err == nil {
		t.Error("expected error from syncConfigurations when agent is nil, even with no files")
	}
}
