package main

import (
	"os/exec"
	"strings"
	"testing"
)

// Tests for cmd/agent/suricata_commands_update.go
//
// Every exported handler here starts with `if !isSuricataInstalled() {...}`,
// and isSuricataInstalled() is implemented purely via
// execCommand("which", "suricata").Run() == nil. Swapping execCommand to
// always fail forces all four handlers down their deterministic
// "Suricata is not installed" early-return branch regardless of whether
// Suricata actually happens to be installed on the host running the test.
// The remaining logic in each handler dispatches on the *real* package
// manager (detectPackageManager uses exec.LookPath directly, not a
// swappable var) and shells out to system package managers, so it is not
// safely reachable in a hermetic, non-isolated tree; only the guaranteed
// early-return branch is exercised here.

func ag2SuriCommUpdaFailingExec(name string, args ...string) *exec.Cmd {
	return exec.Command("false")
}

func TestAG2SuriCommUpda_SuricataCheckUpdate_NotInstalled(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = ag2SuriCommUpdaFailingExec

	w := &WebSocketAgent{}
	result := w.suricataCheckUpdate(nil)

	if result == nil {
		t.Fatal("expected non-nil CommandResult")
	}
	if result.Success {
		t.Error("expected Success=false when Suricata is not installed")
	}
	if !strings.Contains(result.Error, "not installed") {
		t.Errorf("expected error to mention 'not installed', got %q", result.Error)
	}
}

func TestAG2SuriCommUpda_SuricataUpdate_NotInstalled(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = ag2SuriCommUpdaFailingExec

	w := &WebSocketAgent{}
	result := w.suricataUpdate(nil)

	if result == nil {
		t.Fatal("expected non-nil CommandResult")
	}
	if result.Success {
		t.Error("expected Success=false when Suricata is not installed")
	}
	if !strings.Contains(result.Error, "not installed") {
		t.Errorf("expected error to mention 'not installed', got %q", result.Error)
	}
}

func TestAG2SuriCommUpda_SuricataCheckRulesetUpdate_NotInstalled(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = ag2SuriCommUpdaFailingExec

	w := &WebSocketAgent{}
	result := w.suricataCheckRulesetUpdate(nil)

	if result == nil {
		t.Fatal("expected non-nil CommandResult")
	}
	if result.Success {
		t.Error("expected Success=false when Suricata is not installed")
	}
	if !strings.Contains(result.Error, "not installed") {
		t.Errorf("expected error to mention 'not installed', got %q", result.Error)
	}
}

func TestAG2SuriCommUpda_SuricataUpdateRules_NotInstalled(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = ag2SuriCommUpdaFailingExec

	w := &WebSocketAgent{}
	result := w.suricataUpdateRules(nil)

	if result == nil {
		t.Fatal("expected non-nil CommandResult")
	}
	if result.Success {
		t.Error("expected Success=false when Suricata is not installed")
	}
	if !strings.Contains(result.Error, "not installed") {
		t.Errorf("expected error to mention 'not installed', got %q", result.Error)
	}
}
