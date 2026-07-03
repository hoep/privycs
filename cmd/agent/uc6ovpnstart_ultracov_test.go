package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"
)

// ============================================================================
// Coverage for cmd/agent/ovpn_overlay_startup.go
//
// The OpenVPN overlay startup manager drives namespace / veth / OpenVPN
// lifecycle exclusively through the swappable package-level primitives
// (execCommand, writeFileWithSudo) and pure path/subnet helpers. These tests
// swap those primitives with in-process fakes so the manager's control flow
// (config-sync wait, system sync, retry loop, activate/deactivate, status,
// recovery) runs for real without touching the kernel, netns, or a live
// WebSocket. Deep startExit paths that would require a real running OpenVPN
// daemon (time.Sleep(3s), /var/run PID files) are intentionally exercised only
// up to their early config-not-found return.
//
// All identifiers are prefixed Uc6OvpnStart to avoid collisions with the many
// other *_ultracov_test.go files in this package. Because every test swaps a
// process-global var, NONE use t.Parallel(); all restore via t.Cleanup.
// ============================================================================

// uc6OvpnStartSwapExec replaces execCommand for the duration of the test.
func uc6OvpnStartSwapExec(t *testing.T, fn func(string, ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc6OvpnStartSwapWrite replaces writeFileWithSudo for the duration of the test.
func uc6OvpnStartSwapWrite(t *testing.T, fn func(string, []byte, os.FileMode) error) {
	t.Helper()
	orig := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = orig })
	writeFileWithSudo = fn
}

// uc6OvpnStartOK is a fake command that succeeds and produces no stdout,
// satisfying both .Run() (exit 0) and .Output()/.CombinedOutput() (empty).
func uc6OvpnStartOK() *exec.Cmd { return exec.Command("printf", "%s", "") }

// uc6OvpnStartAllOK returns a universal OK fake regardless of args.
func uc6OvpnStartAllOK(_ string, _ ...string) *exec.Cmd { return uc6OvpnStartOK() }

// uc6OvpnStartTempConfigDir points the overlay config dir at a fresh temp dir
// (so GetOvpnConfigPath resolves to a nonexistent file → startExit returns
// "config file not found" before touching any exec primitive) and restores the
// previous config on cleanup.
func uc6OvpnStartTempConfigDir(t *testing.T) string {
	t.Helper()
	base, prefix, origDir := GetOvpnOverlayNetworkConfig()
	dir := t.TempDir()
	SetOvpnOverlayNetworkConfig("", 0, dir)
	t.Cleanup(func() { SetOvpnOverlayNetworkConfig(base, prefix, origDir) })
	return dir
}

// uc6OvpnStartMgr builds a manager with a nil WebSocketAgent (every m.agent use
// is guarded by m.agent != nil) and a fresh in-memory state.
func uc6OvpnStartMgr() (*OvpnOverlayStartupManager, *OvpnOverlayState) {
	st := NewOvpnOverlayState("uc6-agent")
	m := NewOvpnOverlayStartupManager(st, nil)
	return m, st
}

// ---------------------------------------------------------------------------
// Constructor
// ---------------------------------------------------------------------------

func TestUc6OvpnStartNewManager(t *testing.T) {
	st := NewOvpnOverlayState("uc6-agent")
	m := NewOvpnOverlayStartupManager(st, nil)
	if m == nil {
		t.Fatal("expected non-nil manager")
	}
	if m.state != st {
		t.Error("state not wired")
	}
	if m.maxRetries != maxRetryCount {
		t.Errorf("maxRetries = %d, want %d", m.maxRetries, maxRetryCount)
	}
	if m.retryDelay != retryDelaySeconds*time.Second {
		t.Errorf("retryDelay = %v, want %v", m.retryDelay, retryDelaySeconds*time.Second)
	}
}

// ---------------------------------------------------------------------------
// startExit — early config-not-found return (no exec, no daemon)
// ---------------------------------------------------------------------------

func TestUc6OvpnStartStartExitConfigMissing(t *testing.T) {
	uc6OvpnStartTempConfigDir(t)
	m, _ := uc6OvpnStartMgr()

	entry := &OvpnOverlayExitEntry{ExitName: "uc6missing", ExitID: 7}
	err := m.startExit(entry)
	if err == nil {
		t.Fatal("expected error for missing config file")
	}
	if got := err.Error(); got == "" || !containsUc6(got, "config file not found") {
		t.Errorf("unexpected error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// startExitWithRetry
// ---------------------------------------------------------------------------

func TestUc6OvpnStartRetryContextCancelled(t *testing.T) {
	m, _ := uc6OvpnStartMgr()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	entry := &OvpnOverlayExitEntry{ExitName: "uc6ctx", ExitID: 1}
	err := m.startExitWithRetry(ctx, entry)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestUc6OvpnStartRetryAllAttemptsFail(t *testing.T) {
	uc6OvpnStartTempConfigDir(t)
	m, _ := uc6OvpnStartMgr()
	m.maxRetries = 2
	m.retryDelay = 0

	entry := &OvpnOverlayExitEntry{ExitName: "uc6fail", ExitID: 3}
	err := m.startExitWithRetry(context.Background(), entry)
	if err == nil {
		t.Fatal("expected error after all attempts fail")
	}
	if entry.RetryCount != m.maxRetries {
		t.Errorf("RetryCount = %d, want %d", entry.RetryCount, m.maxRetries)
	}
	if !containsUc6(err.Error(), "failed after") {
		t.Errorf("unexpected error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// RunStartupSequence
// ---------------------------------------------------------------------------

func TestUc6OvpnStartRunStartupEmptyState(t *testing.T) {
	uc6OvpnStartSwapExec(t, uc6OvpnStartAllOK) // "ip netns list" → empty output
	m, st := uc6OvpnStartMgr()
	st.MarkConfigSyncDone() // skip the 60s config-sync wait

	if err := m.RunStartupSequence(context.Background()); err != nil {
		t.Fatalf("RunStartupSequence: %v", err)
	}
}

func TestUc6OvpnStartRunStartupAutostartNeedStartFails(t *testing.T) {
	uc6OvpnStartTempConfigDir(t)
	uc6OvpnStartSwapExec(t, uc6OvpnStartAllOK) // netns list empty → autostart exit not running
	m, st := uc6OvpnStartMgr()
	m.maxRetries = 1
	m.retryDelay = 0
	st.MarkConfigSyncDone()

	st.SetExit(&OvpnOverlayExitEntry{ExitName: "uc6auto", ExitID: 9, Autostart: true})

	if err := m.RunStartupSequence(context.Background()); err != nil {
		t.Fatalf("RunStartupSequence returned error: %v", err)
	}
	entry, ok := st.GetExit("uc6auto")
	if !ok {
		t.Fatal("entry vanished from state")
	}
	if entry.Status != "error" {
		t.Errorf("Status = %q, want error (start should have failed with missing config)", entry.Status)
	}
}

func TestUc6OvpnStartRunStartupOnceGuard(t *testing.T) {
	uc6OvpnStartSwapExec(t, uc6OvpnStartAllOK)
	m, st := uc6OvpnStartMgr()
	st.MarkConfigSyncDone()

	if err := m.RunStartupSequence(context.Background()); err != nil {
		t.Fatalf("first run: %v", err)
	}
	// Second call must be a no-op via sync.Once and still return nil.
	if err := m.RunStartupSequence(context.Background()); err != nil {
		t.Fatalf("second run (once-guarded): %v", err)
	}
}

// ---------------------------------------------------------------------------
// SyncWithGatewayAndCleanup
// ---------------------------------------------------------------------------

func TestUc6OvpnStartSyncWithGatewayInactive(t *testing.T) {
	uc6OvpnStartSwapExec(t, uc6OvpnStartAllOK) // netns list empty → namespace not running
	m, st := uc6OvpnStartMgr()
	st.SetExit(&OvpnOverlayExitEntry{ExitName: "uc6sync", ExitID: 4, Autostart: true, Status: "active"})

	if err := m.SyncWithGatewayAndCleanup(context.Background(), []string{"uc6sync"}); err != nil {
		t.Fatalf("SyncWithGatewayAndCleanup: %v", err)
	}
	entry, _ := st.GetExit("uc6sync")
	if entry.Status != "inactive" {
		t.Errorf("Status = %q, want inactive", entry.Status)
	}
}

// ---------------------------------------------------------------------------
// ActivateExit — new exit, write mocked, start fails at missing config
// ---------------------------------------------------------------------------

func TestUc6OvpnStartActivateExitNewStartFails(t *testing.T) {
	uc6OvpnStartTempConfigDir(t)
	uc6OvpnStartSwapExec(t, uc6OvpnStartAllOK) // mkdir + namespace checks succeed
	var wrote int
	uc6OvpnStartSwapWrite(t, func(string, []byte, os.FileMode) error { wrote++; return nil })

	m, st := uc6OvpnStartMgr()
	m.maxRetries = 1
	m.retryDelay = 0

	err := m.ActivateExit(context.Background(), "uc6act", 11, 2, "client\nauth-user-pass /tmp/ovpn-auth.txt\n", "user\npass\n", true, false, "10.201.11.0/30")
	if err == nil {
		t.Fatal("expected start failure (config not written to real disk)")
	}
	if wrote < 1 {
		t.Errorf("writeFileWithSudo not invoked (wrote=%d)", wrote)
	}
	// Entry is created in state before the start attempt.
	if entry, ok := st.GetExit("uc6act"); !ok {
		t.Error("expected entry created in state")
	} else if entry.VethSubnet != "10.201.11.0/30" {
		t.Errorf("VethSubnet = %q, want 10.201.11.0/30", entry.VethSubnet)
	}
}

// ---------------------------------------------------------------------------
// DeactivateExit
// ---------------------------------------------------------------------------

func TestUc6OvpnStartDeactivateNotInStateNoNamespace(t *testing.T) {
	uc6OvpnStartSwapExec(t, uc6OvpnStartAllOK) // netns list empty → not running
	m, st := uc6OvpnStartMgr()

	if err := m.DeactivateExit("uc6absent", 5, true); err != nil {
		t.Fatalf("DeactivateExit: %v", err)
	}
	if _, ok := st.GetExit("uc6absent"); ok {
		t.Error("no entry should have been created")
	}
}

func TestUc6OvpnStartDeactivateRemoveAutostart(t *testing.T) {
	uc6OvpnStartSwapExec(t, uc6OvpnStartAllOK)
	m, st := uc6OvpnStartMgr()
	st.SetExit(&OvpnOverlayExitEntry{ExitName: "uc6deact", ExitID: 6, Autostart: true, Status: "active"})

	if err := m.DeactivateExit("uc6deact", 6, true); err != nil {
		t.Fatalf("DeactivateExit: %v", err)
	}
	if _, ok := st.GetExit("uc6deact"); ok {
		t.Error("entry should have been removed (removeAutostart=true)")
	}
}

func TestUc6OvpnStartDeactivateKeepAutostart(t *testing.T) {
	uc6OvpnStartSwapExec(t, uc6OvpnStartAllOK)
	m, st := uc6OvpnStartMgr()
	st.SetExit(&OvpnOverlayExitEntry{ExitName: "uc6keep", ExitID: 8, Autostart: true, Status: "active"})

	if err := m.DeactivateExit("uc6keep", 8, false); err != nil {
		t.Fatalf("DeactivateExit: %v", err)
	}
	entry, ok := st.GetExit("uc6keep")
	if !ok {
		t.Fatal("entry should remain (removeAutostart=false)")
	}
	if entry.Status != "inactive" {
		t.Errorf("Status = %q, want inactive", entry.Status)
	}
	if entry.Autostart {
		t.Error("Autostart should be cleared")
	}
}

// ---------------------------------------------------------------------------
// GetStatus
// ---------------------------------------------------------------------------

func TestUc6OvpnStartGetStatus(t *testing.T) {
	uc6OvpnStartSwapExec(t, uc6OvpnStartAllOK) // netns list empty → namespace_exists false
	m, st := uc6OvpnStartMgr()
	st.SetExit(&OvpnOverlayExitEntry{ExitName: "uc6s1", ExitID: 1, Autostart: true, ConfigHash: "h1", ProviderID: 3})
	st.SetExit(&OvpnOverlayExitEntry{ExitName: "uc6s2", ExitID: 2, UseDCO: true})

	statuses := m.GetStatus()
	if len(statuses) != 2 {
		t.Fatalf("len(statuses) = %d, want 2", len(statuses))
	}
	for _, s := range statuses {
		for _, k := range []string{"autostart", "config_hash", "use_dco", "provider_id", "last_start", "last_error", "retry_count", "exit_name"} {
			if _, ok := s[k]; !ok {
				t.Errorf("status missing key %q", k)
			}
		}
	}
}

func TestUc6OvpnStartGetStatusEmpty(t *testing.T) {
	uc6OvpnStartSwapExec(t, uc6OvpnStartAllOK)
	m, _ := uc6OvpnStartMgr()
	if s := m.GetStatus(); len(s) != 0 {
		t.Errorf("expected empty status, got %d", len(s))
	}
}

// ---------------------------------------------------------------------------
// RecoverFailedExits
// ---------------------------------------------------------------------------

func TestUc6OvpnStartRecoverFailedExits(t *testing.T) {
	uc6OvpnStartTempConfigDir(t)               // recovery start will fail at missing config
	uc6OvpnStartSwapExec(t, uc6OvpnStartAllOK) // any exec inside retry succeeds/empty
	m, st := uc6OvpnStartMgr()
	m.maxRetries = 1
	m.retryDelay = 0

	// Qualifies for recovery: error + autostart + retry budget remaining.
	st.SetExit(&OvpnOverlayExitEntry{ExitName: "uc6rec", ExitID: 1, Autostart: true, Status: "error", RetryCount: 0})
	// Does NOT qualify (active status) — exercises the skip branch.
	st.SetExit(&OvpnOverlayExitEntry{ExitName: "uc6ok", ExitID: 2, Autostart: true, Status: "active"})

	// Must not panic; recovery attempt is best-effort and swallows errors.
	m.RecoverFailedExits(context.Background())
}

// ---------------------------------------------------------------------------
// small helper (prefixed to avoid collisions)
// ---------------------------------------------------------------------------

func containsUc6(haystack, needle string) bool {
	return len(haystack) >= len(needle) && indexUc6(haystack, needle) >= 0
}

func indexUc6(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
