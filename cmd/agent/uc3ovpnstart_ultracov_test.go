package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"
)

// ============================================================================
// Coverage for cmd/agent/ovpn_overlay_startup.go
//
// These tests exercise the OvpnOverlayStartupManager lifecycle functions by
// swapping the package-level shell-out / privileged-file primitives
// (execCommand, writeFileWithSudo) so the exec/file paths are reached without
// touching real kernel/netns state.
//
// IMPORTANT: these tests mutate process-global vars, so they MUST NOT run in
// parallel and MUST restore every swapped var via t.Cleanup.
// ============================================================================

// uc3OvpnStartSwapExecTrue makes every execCommand call resolve to /bin/true:
// .Run() -> nil, .Output()/.CombinedOutput() -> ("", nil).
func uc3OvpnStartSwapExecTrue(t *testing.T) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}
}

// uc3OvpnStartSwapExecFalse makes every execCommand call resolve to /bin/false:
// .Run() -> error, .Output()/.CombinedOutput() -> ("", error).
func uc3OvpnStartSwapExecFalse(t *testing.T) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}
}

func uc3OvpnStartSwapWriteFileNoop(t *testing.T) {
	t.Helper()
	orig := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = orig })
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error { return nil }
}

func uc3OvpnStartSwapWriteFileErr(t *testing.T) {
	t.Helper()
	orig := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = orig })
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error {
		return fmt.Errorf("write boom")
	}
}

// uc3OvpnStartNewMgr builds a manager with a fresh in-memory state and a nil
// agent (so startExit skips the ensureNamespaceIPv4Routing path). maxRetries is
// forced to 1 and retryDelay to 0 to keep the retry loop fast.
func uc3OvpnStartNewMgr(agentID string) *OvpnOverlayStartupManager {
	state := NewOvpnOverlayState(agentID)
	m := NewOvpnOverlayStartupManager(state, nil)
	m.maxRetries = 1
	m.retryDelay = 0
	return m
}

func TestUc3OvpnStartNewManager(t *testing.T) {
	state := NewOvpnOverlayState("agent-uc3-new")
	m := NewOvpnOverlayStartupManager(state, nil)
	if m == nil {
		t.Fatal("expected non-nil manager")
	}
	if m.state != state {
		t.Error("state not wired")
	}
	if m.maxRetries != maxRetryCount {
		t.Errorf("maxRetries=%d want %d", m.maxRetries, maxRetryCount)
	}
	if m.retryDelay != retryDelaySeconds*time.Second {
		t.Errorf("retryDelay=%v want %v", m.retryDelay, retryDelaySeconds*time.Second)
	}
}

func TestUc3OvpnStartRunStartupSequenceEmpty(t *testing.T) {
	uc3OvpnStartSwapExecTrue(t)
	m := uc3OvpnStartNewMgr("agent-uc3-empty")
	// Avoid the 60s WaitForConfigSync block.
	m.state.MarkConfigSyncDone()

	if err := m.RunStartupSequence(context.Background()); err != nil {
		t.Fatalf("RunStartupSequence returned error: %v", err)
	}
	// sync.Once: a second call is a no-op and must still report nil.
	if err := m.RunStartupSequence(context.Background()); err != nil {
		t.Fatalf("second RunStartupSequence returned error: %v", err)
	}
}

func TestUc3OvpnStartRunStartupSequenceSyncError(t *testing.T) {
	uc3OvpnStartSwapExecFalse(t)
	m := uc3OvpnStartNewMgr("agent-uc3-syncerr")
	m.state.MarkConfigSyncDone()

	// `ip netns list` fails -> SyncWithSystem returns an error.
	if err := m.runStartupSequenceInternal(context.Background()); err == nil {
		t.Fatal("expected error when system sync fails")
	}
}

func TestUc3OvpnStartRunStartupSequenceNeedStart(t *testing.T) {
	uc3OvpnStartSwapExecTrue(t)
	m := uc3OvpnStartNewMgr("agent-uc3-needstart")
	m.state.MarkConfigSyncDone()

	name := "uc3ovpnstart-need-x1"
	m.state.SetExit(&OvpnOverlayExitEntry{
		ExitName:  name,
		ExitID:    4101,
		Autostart: true,
		Status:    "inactive",
	})

	// Sequence completes even though the individual exit fails to start
	// (config file does not exist) -- the entry is marked "error".
	if err := m.RunStartupSequence(context.Background()); err != nil {
		t.Fatalf("RunStartupSequence returned error: %v", err)
	}
	entry, ok := m.state.GetExit(name)
	if !ok {
		t.Fatal("exit entry vanished from state")
	}
	if entry.Status != "error" {
		t.Errorf("status=%q want error", entry.Status)
	}
	if entry.LastError == "" {
		t.Error("expected LastError to be recorded")
	}
}

func TestUc3OvpnStartStartExitConfigNotFound(t *testing.T) {
	uc3OvpnStartSwapExecTrue(t)
	m := uc3OvpnStartNewMgr("agent-uc3-cfgmissing")
	entry := &OvpnOverlayExitEntry{ExitName: "uc3ovpnstart-nocfg-1", ExitID: 4102}

	err := m.startExit(entry)
	if err == nil {
		t.Fatal("expected error for missing config file")
	}
}

func TestUc3OvpnStartStartExitWithRetryFails(t *testing.T) {
	uc3OvpnStartSwapExecTrue(t)
	m := uc3OvpnStartNewMgr("agent-uc3-retryfail")
	entry := &OvpnOverlayExitEntry{ExitName: "uc3ovpnstart-retry-1", ExitID: 4103}

	if err := m.startExitWithRetry(context.Background(), entry); err == nil {
		t.Fatal("expected error after exhausting retries")
	}
	if entry.RetryCount != 1 {
		t.Errorf("RetryCount=%d want 1", entry.RetryCount)
	}
}

func TestUc3OvpnStartStartExitWithRetryCtxCancelled(t *testing.T) {
	uc3OvpnStartSwapExecTrue(t)
	m := uc3OvpnStartNewMgr("agent-uc3-ctxcancel")
	entry := &OvpnOverlayExitEntry{ExitName: "uc3ovpnstart-ctx-1", ExitID: 4104}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := m.startExitWithRetry(ctx, entry)
	if err != context.Canceled {
		t.Fatalf("err=%v want context.Canceled", err)
	}
}

func TestUc3OvpnStartActivateExitStartFails(t *testing.T) {
	uc3OvpnStartSwapExecTrue(t)
	uc3OvpnStartSwapWriteFileNoop(t)
	m := uc3OvpnStartNewMgr("agent-uc3-activate")

	name := "uc3ovpnstart-activate-1"
	err := m.ActivateExit(
		context.Background(),
		name,
		4105, // exitID
		7,    // providerID
		"remote vpn.example 1194\nauth-user-pass /tmp/ovpn-auth.txt\n",
		"user\npass\n",
		true,  // autostart
		false, // useDCO
		"",    // vethSubnet
	)
	// startExit fails because the config file was not really written (noop mock).
	if err == nil {
		t.Fatal("expected ActivateExit to fail at startExit")
	}
	if _, ok := m.state.GetExit(name); !ok {
		t.Error("expected state entry to be created before start attempt")
	}
}

func TestUc3OvpnStartActivateExitMkdirFails(t *testing.T) {
	uc3OvpnStartSwapExecFalse(t)
	uc3OvpnStartSwapWriteFileNoop(t)
	m := uc3OvpnStartNewMgr("agent-uc3-mkdirfail")

	err := m.ActivateExit(
		context.Background(),
		"uc3ovpnstart-mkdir-1",
		4106, 7,
		"config",
		"",
		true, false, "",
	)
	if err == nil {
		t.Fatal("expected error when config directory creation fails")
	}
}

func TestUc3OvpnStartActivateExitWriteConfigFails(t *testing.T) {
	uc3OvpnStartSwapExecTrue(t)
	uc3OvpnStartSwapWriteFileErr(t)
	m := uc3OvpnStartNewMgr("agent-uc3-writefail")

	err := m.ActivateExit(
		context.Background(),
		"uc3ovpnstart-write-1",
		4107, 7,
		"config",
		"",
		true, false, "",
	)
	if err == nil {
		t.Fatal("expected error when writing config fails")
	}
}

func TestUc3OvpnStartDeactivateExitNotInState(t *testing.T) {
	uc3OvpnStartSwapExecTrue(t)
	m := uc3OvpnStartNewMgr("agent-uc3-deact-missing")

	// Not in state and (per empty netns list) not running -> no-op nil.
	if err := m.DeactivateExit("uc3ovpnstart-absent-1", 4108, true); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestUc3OvpnStartDeactivateExitRemove(t *testing.T) {
	uc3OvpnStartSwapExecTrue(t)
	m := uc3OvpnStartNewMgr("agent-uc3-deact-remove")

	name := "uc3ovpnstart-deact-remove-1"
	m.state.SetExit(&OvpnOverlayExitEntry{ExitName: name, ExitID: 4109, Autostart: true, Status: "active"})

	if err := m.DeactivateExit(name, 4109, true); err != nil {
		t.Fatalf("DeactivateExit error: %v", err)
	}
	if _, ok := m.state.GetExit(name); ok {
		t.Error("expected entry removed from state")
	}
}

func TestUc3OvpnStartDeactivateExitKeep(t *testing.T) {
	uc3OvpnStartSwapExecTrue(t)
	m := uc3OvpnStartNewMgr("agent-uc3-deact-keep")

	name := "uc3ovpnstart-deact-keep-1"
	m.state.SetExit(&OvpnOverlayExitEntry{ExitName: name, ExitID: 4110, Autostart: true, Status: "active"})

	if err := m.DeactivateExit(name, 4110, false); err != nil {
		t.Fatalf("DeactivateExit error: %v", err)
	}
	entry, ok := m.state.GetExit(name)
	if !ok {
		t.Fatal("expected entry retained in state")
	}
	if entry.Status != "inactive" {
		t.Errorf("status=%q want inactive", entry.Status)
	}
	if entry.Autostart {
		t.Error("expected autostart cleared")
	}
}

func TestUc3OvpnStartGetStatus(t *testing.T) {
	uc3OvpnStartSwapExecTrue(t)
	m := uc3OvpnStartNewMgr("agent-uc3-status")

	m.state.SetExit(&OvpnOverlayExitEntry{ExitName: "uc3ovpnstart-st-1", ExitID: 4111, Autostart: true, ConfigHash: "h1", UseDCO: true, ProviderID: 3})
	m.state.SetExit(&OvpnOverlayExitEntry{ExitName: "uc3ovpnstart-st-2", ExitID: 4112, Autostart: false})

	statuses := m.GetStatus()
	if len(statuses) != 2 {
		t.Fatalf("len(statuses)=%d want 2", len(statuses))
	}
	for _, s := range statuses {
		if _, ok := s["autostart"]; !ok {
			t.Error("missing autostart key")
		}
		if _, ok := s["config_hash"]; !ok {
			t.Error("missing config_hash key")
		}
		if _, ok := s["retry_count"]; !ok {
			t.Error("missing retry_count key")
		}
	}
}

func TestUc3OvpnStartRecoverFailedExits(t *testing.T) {
	uc3OvpnStartSwapExecTrue(t)
	m := uc3OvpnStartNewMgr("agent-uc3-recover")

	// Eligible: status error + autostart + retry budget remaining.
	m.state.SetExit(&OvpnOverlayExitEntry{ExitName: "uc3ovpnstart-rec-1", ExitID: 4113, Autostart: true, Status: "error", RetryCount: 0})
	// Ineligible: not in error state -> skipped.
	m.state.SetExit(&OvpnOverlayExitEntry{ExitName: "uc3ovpnstart-rec-2", ExitID: 4114, Autostart: true, Status: "active"})

	// Should iterate without panicking (recovery start fails on missing config).
	m.RecoverFailedExits(context.Background())
}

func TestUc3OvpnStartSyncWithGatewayAndCleanupError(t *testing.T) {
	uc3OvpnStartSwapExecFalse(t)
	m := uc3OvpnStartNewMgr("agent-uc3-syncgw-err")

	// `ip netns list` fails -> GetRunningOvpnOverlayNamespaces errors.
	if err := m.SyncWithGatewayAndCleanup(context.Background(), []string{"uc3ovpnstart-x"}); err == nil {
		t.Fatal("expected error when listing namespaces fails")
	}
}

func TestUc3OvpnStartSyncWithGatewayAndCleanupOK(t *testing.T) {
	uc3OvpnStartSwapExecTrue(t)
	m := uc3OvpnStartNewMgr("agent-uc3-syncgw-ok")

	name := "uc3ovpnstart-syncgw-1"
	m.state.SetExit(&OvpnOverlayExitEntry{ExitName: name, ExitID: 4115, Autostart: true, Status: "active"})

	if err := m.SyncWithGatewayAndCleanup(context.Background(), []string{name}); err != nil {
		t.Fatalf("SyncWithGatewayAndCleanup error: %v", err)
	}
	entry, ok := m.state.GetExit(name)
	if !ok {
		t.Fatal("expected entry retained")
	}
	// No running namespace (empty netns list) -> status resolved to inactive.
	if entry.Status != "inactive" {
		t.Errorf("status=%q want inactive", entry.Status)
	}
}
