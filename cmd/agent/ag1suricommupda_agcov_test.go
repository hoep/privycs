package main

import (
	"os/exec"
	"strings"
	"testing"
)

// Tests for cmd/agent/suricata_commands_update.go
//
// isSuricataInstalled() is implemented purely via
// execCommand("which", "suricata").Run() == nil, so swapping execCommand to
// always fail deterministically forces every one of these handlers down
// their "Suricata is not installed" early-return branch regardless of
// whether Suricata actually happens to be installed on the host running the
// test. This keeps the tests hermetic and portable across CI machines while
// still exercising the exec-backed EXEC functions in this file.

func AG1SuriCommUpdaFailingExec(name string, args ...string) *exec.Cmd {
	return exec.Command("false")
}

func TestAG1SuriCommUpdaSuricataCheckUpdateNotInstalled(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = AG1SuriCommUpdaFailingExec

	w := &WebSocketAgent{}
	result := w.suricataCheckUpdate(nil)

	if result == nil {
		t.Fatalf("expected non-nil CommandResult")
	}
	if result.Success {
		t.Errorf("expected Success=false when Suricata is not installed")
	}
	if !strings.Contains(result.Error, "not installed") {
		t.Errorf("expected error to mention 'not installed', got %q", result.Error)
	}
}

func TestAG1SuriCommUpdaSuricataUpdateNotInstalled(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = AG1SuriCommUpdaFailingExec

	w := &WebSocketAgent{}
	result := w.suricataUpdate(nil)

	if result == nil {
		t.Fatalf("expected non-nil CommandResult")
	}
	if result.Success {
		t.Errorf("expected Success=false when Suricata is not installed")
	}
	if !strings.Contains(result.Error, "not installed") {
		t.Errorf("expected error to mention 'not installed', got %q", result.Error)
	}
}

func TestAG1SuriCommUpdaSuricataCheckRulesetUpdateNotInstalled(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = AG1SuriCommUpdaFailingExec

	w := &WebSocketAgent{}
	result := w.suricataCheckRulesetUpdate(nil)

	if result == nil {
		t.Fatalf("expected non-nil CommandResult")
	}
	if result.Success {
		t.Errorf("expected Success=false when Suricata is not installed")
	}
	if !strings.Contains(result.Error, "not installed") {
		t.Errorf("expected error to mention 'not installed', got %q", result.Error)
	}
}

func TestAG1SuriCommUpdaSuricataUpdateRulesNotInstalled(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = AG1SuriCommUpdaFailingExec

	w := &WebSocketAgent{}
	result := w.suricataUpdateRules(nil)

	if result == nil {
		t.Fatalf("expected non-nil CommandResult")
	}
	if result.Success {
		t.Errorf("expected Success=false when Suricata is not installed")
	}
	if !strings.Contains(result.Error, "not installed") {
		t.Errorf("expected error to mention 'not installed', got %q", result.Error)
	}
}
