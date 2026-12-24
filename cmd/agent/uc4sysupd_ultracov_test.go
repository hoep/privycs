package main

import (
	"encoding/json"
	"os/exec"
	"testing"
	"time"
)

// ============================================================================
// Coverage for cmd/agent/system_updates_commands.go
//
// Reachable via var-swaps of the agent's shell-out primitive execCommand
// (updatePackageDatabase, getUpgradeCommand), plus pure parsers/classifiers
// and the channel-backed send helpers (which only need a buffered
// prioritySendCh, no live WebSocket). Per-package-manager list parsers use
// hardcoded exec.Command (not swappable) and are intentionally not driven.
//
// PROCESS-GLOBAL var swaps => never t.Parallel(); always restore via t.Cleanup.
// ============================================================================

// Uc4SysUpdSwapExec replaces the swappable execCommand with a factory and
// restores it after the test.
func Uc4SysUpdSwapExec(t *testing.T, factory func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = factory
}

// Uc4SysUpdTrueCmd returns a command that exits 0.
func Uc4SysUpdTrueCmd(_ string, _ ...string) *exec.Cmd { return exec.Command("true") }

// Uc4SysUpdFalseCmd returns a command that exits non-zero.
func Uc4SysUpdFalseCmd(_ string, _ ...string) *exec.Cmd { return exec.Command("false") }

// Uc4SysUpdAllPMs is the set of concrete package managers.
var Uc4SysUpdAllPMs = []PackageManager{
	PackageManagerAPT,
	PackageManagerPacman,
	PackageManagerDNF,
	PackageManagerYUM,
	PackageManagerZypper,
	PackageManagerAPK,
}

func TestUc4SysUpdClassifyAgentOutputLine(t *testing.T) {
	cases := []struct {
		line string
		want string
	}{
		{"E: Some ERROR occurred", "error"},
		{"install failed for pkg", "error"},
		{"WARNING: low disk", "warning"},
		{"this is a warn message", "warning"},
		{"Unpacking libfoo ...", "success"},
		{"Setting up libbar ...", "success"},
		{"operation complete", "success"},
		{"done processing", "success"},
		{"Reading package lists", "info"},
		{"", "info"},
	}
	for _, c := range cases {
		if got := classifyAgentOutputLine(c.line); got != c.want {
			t.Errorf("classifyAgentOutputLine(%q) = %q, want %q", c.line, got, c.want)
		}
	}
}

func TestUc4SysUpdGetAgentOSInfo(t *testing.T) {
	// Reads /etc/os-release directly (not swappable). Must return a non-empty
	// string regardless of what's on the host.
	if got := getAgentOSInfo(); got == "" {
		t.Fatal("getAgentOSInfo() returned empty string")
	}
}

func TestUc4SysUpdDetectPackageManager(t *testing.T) {
	pm := detectPackageManager()
	valid := map[PackageManager]bool{
		PackageManagerAPT: true, PackageManagerPacman: true, PackageManagerDNF: true,
		PackageManagerYUM: true, PackageManagerZypper: true, PackageManagerAPK: true,
		PackageManagerUnknown: true,
	}
	if !valid[pm] {
		t.Fatalf("detectPackageManager() returned unexpected value %q", pm)
	}
}

func TestUc4SysUpdUpdatePackageDatabaseSuccess(t *testing.T) {
	Uc4SysUpdSwapExec(t, Uc4SysUpdTrueCmd)
	for _, pm := range Uc4SysUpdAllPMs {
		if err := updatePackageDatabase(pm); err != nil {
			t.Errorf("updatePackageDatabase(%q) success path returned err: %v", pm, err)
		}
	}
}

func TestUc4SysUpdUpdatePackageDatabaseError(t *testing.T) {
	Uc4SysUpdSwapExec(t, Uc4SysUpdFalseCmd)
	for _, pm := range Uc4SysUpdAllPMs {
		if err := updatePackageDatabase(pm); err == nil {
			t.Errorf("updatePackageDatabase(%q) error path returned nil err", pm)
		}
	}
}

func TestUc4SysUpdUpdatePackageDatabaseUnknown(t *testing.T) {
	// Default branch returns an error without invoking execCommand.
	Uc4SysUpdSwapExec(t, func(_ string, _ ...string) *exec.Cmd {
		t.Fatal("execCommand should not be called for unknown package manager")
		return nil
	})
	if err := updatePackageDatabase(PackageManagerUnknown); err == nil {
		t.Fatal("updatePackageDatabase(unknown) returned nil err")
	}
}

func TestUc4SysUpdGetUpgradeCommand(t *testing.T) {
	Uc4SysUpdSwapExec(t, Uc4SysUpdTrueCmd)
	for _, pm := range Uc4SysUpdAllPMs {
		cmd, err := getUpgradeCommand(pm)
		if err != nil {
			t.Errorf("getUpgradeCommand(%q) returned err: %v", pm, err)
		}
		if cmd == nil {
			t.Errorf("getUpgradeCommand(%q) returned nil cmd", pm)
		}
	}
}

func TestUc4SysUpdGetUpgradeCommandUnknown(t *testing.T) {
	cmd, err := getUpgradeCommand(PackageManagerUnknown)
	if err == nil {
		t.Fatal("getUpgradeCommand(unknown) returned nil err")
	}
	if cmd != nil {
		t.Fatalf("getUpgradeCommand(unknown) returned non-nil cmd: %v", cmd)
	}
}

func TestUc4SysUpdGetUpgradablePackagesUnknown(t *testing.T) {
	pkgs, err := getUpgradablePackages(PackageManagerUnknown)
	if err == nil {
		t.Fatal("getUpgradablePackages(unknown) returned nil err")
	}
	if pkgs != nil {
		t.Fatalf("getUpgradablePackages(unknown) returned non-nil slice: %v", pkgs)
	}
}

// Uc4SysUpdNewAgent builds a WebSocketAgent whose send helpers can enqueue
// messages without a live WebSocket connection.
func Uc4SysUpdNewAgent(buf int) *WebSocketAgent {
	return &WebSocketAgent{prioritySendCh: make(chan []byte, buf)}
}

func Uc4SysUpdDrainType(t *testing.T, w *WebSocketAgent) GatewayMessage {
	t.Helper()
	select {
	case data := <-w.prioritySendCh:
		var msg GatewayMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			t.Fatalf("failed to unmarshal enqueued message: %v", err)
		}
		return msg
	default:
		t.Fatal("expected a message on prioritySendCh, got none")
		return GatewayMessage{}
	}
}

func TestUc4SysUpdSendUpdateResult(t *testing.T) {
	w := Uc4SysUpdNewAgent(4)
	w.sendUpdateResult("update_check_result", map[string]interface{}{"count": 0})
	msg := Uc4SysUpdDrainType(t, w)
	if msg.Type != "update_check_result" {
		t.Fatalf("sendUpdateResult type = %q, want update_check_result", msg.Type)
	}
}

func TestUc4SysUpdSendUpgradeOutput(t *testing.T) {
	w := Uc4SysUpdNewAgent(4)
	w.sendUpgradeOutput("info", "hello world")
	msg := Uc4SysUpdDrainType(t, w)
	if msg.Type != "upgrade_output" {
		t.Fatalf("sendUpgradeOutput type = %q, want upgrade_output", msg.Type)
	}
}

func TestUc4SysUpdSendUpgradeComplete(t *testing.T) {
	w := Uc4SysUpdNewAgent(4)
	w.sendUpgradeComplete(true, "")
	msg := Uc4SysUpdDrainType(t, w)
	if msg.Type != "upgrade_complete" {
		t.Fatalf("sendUpgradeComplete type = %q, want upgrade_complete", msg.Type)
	}
}

// TestUc4SysUpdSystemUpgrade drives the high-level systemUpgrade orchestrator.
// detectPackageManager() inspects the real host (not swappable); either way the
// function must return a non-nil result and enqueue completion messages without
// blocking. When a package manager is present, execCommand is swapped so the
// upgrade "command" is a fast, successful printf that also exercises the
// stdout/stderr streaming goroutines.
func TestUc4SysUpdSystemUpgrade(t *testing.T) {
	Uc4SysUpdSwapExec(t, func(_ string, _ ...string) *exec.Cmd {
		return exec.Command("printf", "unpacking libfoo\ndone\n")
	})
	w := Uc4SysUpdNewAgent(256)
	res := w.systemUpgrade(map[string]interface{}{})
	if res == nil {
		t.Fatal("systemUpgrade returned nil result")
	}
	// A completion message must always be enqueued.
	select {
	case <-w.prioritySendCh:
	default:
		t.Fatal("systemUpgrade enqueued no messages")
	}
}

// TestUc4SysUpdSystemCheckUpdates drives systemCheckUpdates end-to-end. The
// package-database refresh goes through the swapped execCommand; the upgradable
// list parser shells out to the real package manager (not swappable), so the
// result's Success flag is host-dependent and only structural invariants are
// asserted.
func TestUc4SysUpdSystemCheckUpdates(t *testing.T) {
	Uc4SysUpdSwapExec(t, Uc4SysUpdTrueCmd)
	w := Uc4SysUpdNewAgent(256)
	res := w.systemCheckUpdates(map[string]interface{}{})
	if res == nil {
		t.Fatal("systemCheckUpdates returned nil result")
	}
}

// A slow upgrade is announced and awaited, never killed.
func TestSystemUpgrade_SlowIsNotKilled(t *testing.T) {
	if detectPackageManager() == PackageManagerUnknown {
		t.Skip("no package manager")
	}
	old := upgradeSlowNotice
	upgradeSlowNotice = 50 * time.Millisecond
	t.Cleanup(func() { upgradeSlowNotice = old })
	Uc4SysUpdSwapExec(t, func(_ string, _ ...string) *exec.Cmd {
		return exec.Command("sleep", "0.3")
	})
	w := Uc4SysUpdNewAgent(256)
	if res := w.systemUpgrade(map[string]interface{}{}); !res.Success {
		t.Fatalf("slow upgrade failed: %s", res.Error)
	}
}
