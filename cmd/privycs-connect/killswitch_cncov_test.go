package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// ----------------------------------------------------------------------------
// killswitch.go
// ----------------------------------------------------------------------------

func cn1KillFakeExecOK(name string, args ...string) *exec.Cmd {
	return exec.Command("true")
}

func TestCN1KillNewKillSwitch(t *testing.T) {
	log := NewLogger(false)
	ks := NewKillSwitch(log)
	if ks == nil {
		t.Fatal("NewKillSwitch returned nil")
	}
	if ks.vpnIface != "privycs0" {
		t.Errorf("vpnIface = %q, want privycs0", ks.vpnIface)
	}
	if ks.enabled {
		t.Error("new KillSwitch should not be enabled")
	}
	if ks.active {
		t.Error("new KillSwitch should not be active")
	}
}

func TestCN1KillEnableDisableIsEnabled(t *testing.T) {
	log := NewLogger(false)
	ks := NewKillSwitch(log)

	ks.Enable()
	if !ks.IsEnabled() {
		t.Error("expected IsEnabled() true after Enable()")
	}

	ks.Disable()
	if ks.IsEnabled() {
		t.Error("expected IsEnabled() false after Disable()")
	}
}

func TestCN1KillActivateDeactivateNotEnabled(t *testing.T) {
	// Activate() on a disabled kill switch must be a no-op and must not
	// shell out at all.
	log := NewLogger(false)
	ks := NewKillSwitch(log)
	ks.Activate()
	if ks.active {
		t.Error("Activate() should be a no-op when not enabled")
	}

	// Deactivate() when not active must also be a no-op.
	ks.Deactivate()
	if ks.active {
		t.Error("Deactivate() should leave active=false when already inactive")
	}
}

func TestCN1KillActivateDeactivateEnabled(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1KillFakeExecOK

	log := NewLogger(false)
	ks := NewKillSwitch(log)
	ks.Enable()

	ks.Activate()
	if !ks.active {
		t.Error("expected active=true after Activate() on enabled kill switch")
	}

	// Second Activate() call should be a no-op (already active).
	ks.Activate()
	if !ks.active {
		t.Error("expected active to remain true")
	}

	ks.Deactivate()
	if ks.active {
		t.Error("expected active=false after Deactivate()")
	}
}

func TestCN1KillDisableWhileActive(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1KillFakeExecOK

	log := NewLogger(false)
	ks := NewKillSwitch(log)
	ks.Enable()
	ks.Activate()
	if !ks.active {
		t.Fatal("setup: expected active kill switch")
	}

	ks.Disable()
	if ks.IsEnabled() {
		t.Error("expected disabled after Disable()")
	}
	if ks.active {
		t.Error("expected active=false after Disable() while active")
	}
}

func TestCN1KillApplyRemoveLinux(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1KillFakeExecOK

	log := NewLogger(false)
	ks := NewKillSwitch(log)
	// Should not panic regardless of return values (errors are ignored by design).
	ks.applyLinux()
	ks.removeLinux()
}

func TestCN1KillApplyRemoveMacOS(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1KillFakeExecOK

	log := NewLogger(false)
	ks := NewKillSwitch(log)
	// On a non-darwin host /etc/pf.anchors typically doesn't exist so
	// writeFileRoot fails and applyMacOS logs a warning and returns early;
	// either way this must not panic.
	ks.applyMacOS()
	ks.removeMacOS()
}

func TestCN1KillApplyRemoveWindows(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1KillFakeExecOK

	log := NewLogger(false)
	ks := NewKillSwitch(log)
	ks.applyWindows()
	ks.removeWindows()
}

func TestCN1KillApplyRulesRemoveRulesDispatch(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1KillFakeExecOK

	log := NewLogger(false)
	ks := NewKillSwitch(log)
	// applyRules/removeRules dispatch on runtime.GOOS; exercised indirectly
	// via Activate/Deactivate above, call directly too for coverage.
	ks.applyRules()
	ks.removeRules()
}

func TestCN1KillSaveKillSwitchConfig(t *testing.T) {
	saveKillSwitchConfig(true)
	data, err := readFile(statePath("killswitch"))
	if err != nil {
		t.Fatalf("readFile: %v", err)
	}
	if string(data) != "1" {
		t.Errorf("saveKillSwitchConfig(true) wrote %q, want \"1\"", string(data))
	}

	saveKillSwitchConfig(false)
	data, err = readFile(statePath("killswitch"))
	if err != nil {
		t.Fatalf("readFile: %v", err)
	}
	if string(data) != "0" {
		t.Errorf("saveKillSwitchConfig(false) wrote %q, want \"0\"", string(data))
	}
}

func TestCN1KillWriteFileRoot(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "root-file.txt")

	if err := writeFileRoot(path, []byte("hello")); err != nil {
		t.Fatalf("writeFileRoot: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(data) != "hello" {
		t.Errorf("content = %q, want hello", string(data))
	}

	// Error branch: parent directory does not exist.
	badPath := filepath.Join(dir, "nonexistent-subdir", "file.txt")
	if err := writeFileRoot(badPath, []byte("x")); err == nil {
		t.Error("expected error writing to nonexistent directory")
	}
}
