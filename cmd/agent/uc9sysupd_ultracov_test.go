package main

import (
	"os/exec"
	"testing"
)

// ============================================================================
// Coverage for cmd/agent/system_updates_commands.go
//
// Strategy:
//   - Pure functions (classifyAgentOutputLine, getAgentOSInfo,
//     detectPackageManager) are called directly.
//   - execCommand-backed functions (updatePackageDatabase, getUpgradeCommand)
//     are exercised by swapping the package-level execCommand var.
//   - The parser functions (getAPTUpgradablePackages, ...) shell out via
//     exec.Command directly (NOT swappable), so only the unsupported-manager
//     dispatch path of getUpgradablePackages is unit-tested here.
//   - sendUpdateResult/sendUpgradeOutput/sendUpgradeComplete are driven through
//     a zero-value WebSocketAgent: sendMessage uses select-with-default over a
//     nil channel, hitting the default branch (no block, no goroutine, no panic).
//
// All process-global var swaps are restored via t.Cleanup; NEVER t.Parallel.
// ============================================================================

// Uc9SysUpdAllManagers is every real (non-unknown) package manager.
var Uc9SysUpdAllManagers = []PackageManager{
	PackageManagerAPT,
	PackageManagerPacman,
	PackageManagerDNF,
	PackageManagerYUM,
	PackageManagerZypper,
	PackageManagerAPK,
}

// Uc9SysUpdSwapExecCommand replaces execCommand with a factory that always
// returns the given command, restoring the original on cleanup.
func Uc9SysUpdSwapExecCommand(t *testing.T, factory func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = factory
}

func TestUc9SysUpdClassifyAgentOutputLine(t *testing.T) {
	cases := []struct {
		line string
		want string
	}{
		{"An ERROR occurred", "error"},
		{"the build failed badly", "error"},
		{"this is a warning message", "warning"},
		{"warn: low disk", "warning"},
		{"all done here", "success"},
		{"operation complete", "success"},
		{"Unpacking package foo", "success"},
		{"Setting up bar", "success"},
		{"just some informational text", "info"},
		{"", "info"},
	}
	for _, c := range cases {
		if got := classifyAgentOutputLine(c.line); got != c.want {
			t.Errorf("classifyAgentOutputLine(%q) = %q, want %q", c.line, got, c.want)
		}
	}
}

func TestUc9SysUpdClassifyErrorBeatsWarning(t *testing.T) {
	// A line containing both "error" and "warning" must classify as error
	// because the error branch is evaluated first.
	if got := classifyAgentOutputLine("error and warning together"); got != "error" {
		t.Fatalf("expected error precedence, got %q", got)
	}
}

func TestUc9SysUpdGetAgentOSInfo(t *testing.T) {
	// On any Linux CI host this reads /etc/os-release (or returns a fallback);
	// it must never return an empty string.
	got := getAgentOSInfo()
	if got == "" {
		t.Fatal("getAgentOSInfo returned empty string")
	}
}

func TestUc9SysUpdDetectPackageManager(t *testing.T) {
	pm := detectPackageManager()
	valid := map[PackageManager]bool{
		PackageManagerAPT:     true,
		PackageManagerPacman:  true,
		PackageManagerDNF:     true,
		PackageManagerYUM:     true,
		PackageManagerZypper:  true,
		PackageManagerAPK:     true,
		PackageManagerUnknown: true,
	}
	if !valid[pm] {
		t.Fatalf("detectPackageManager returned unexpected value %q", pm)
	}
}

func TestUc9SysUpdUpdatePackageDatabaseSuccess(t *testing.T) {
	// Every command "succeeds" (exit 0) via /bin/true.
	Uc9SysUpdSwapExecCommand(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	})
	for _, pm := range Uc9SysUpdAllManagers {
		if err := updatePackageDatabase(pm); err != nil {
			t.Errorf("updatePackageDatabase(%q) unexpected error: %v", pm, err)
		}
	}
}

func TestUc9SysUpdUpdatePackageDatabaseCommandError(t *testing.T) {
	// Every command "fails" (exit 1) via /bin/false.
	Uc9SysUpdSwapExecCommand(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	})
	for _, pm := range Uc9SysUpdAllManagers {
		if err := updatePackageDatabase(pm); err == nil {
			t.Errorf("updatePackageDatabase(%q) expected error, got nil", pm)
		}
	}
}

func TestUc9SysUpdUpdatePackageDatabaseUnsupported(t *testing.T) {
	// Unsupported manager returns an error without ever invoking execCommand.
	Uc9SysUpdSwapExecCommand(t, func(name string, args ...string) *exec.Cmd {
		t.Fatal("execCommand must not be called for unsupported manager")
		return nil
	})
	if err := updatePackageDatabase(PackageManagerUnknown); err == nil {
		t.Fatal("expected error for unsupported package manager")
	}
}

func TestUc9SysUpdGetUpgradeCommandSupported(t *testing.T) {
	Uc9SysUpdSwapExecCommand(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	})
	for _, pm := range Uc9SysUpdAllManagers {
		cmd, err := getUpgradeCommand(pm)
		if err != nil {
			t.Errorf("getUpgradeCommand(%q) unexpected error: %v", pm, err)
		}
		if cmd == nil {
			t.Errorf("getUpgradeCommand(%q) returned nil command", pm)
		}
	}
}

func TestUc9SysUpdGetUpgradeCommandUnsupported(t *testing.T) {
	Uc9SysUpdSwapExecCommand(t, func(name string, args ...string) *exec.Cmd {
		t.Fatal("execCommand must not be called for unsupported manager")
		return nil
	})
	cmd, err := getUpgradeCommand(PackageManagerUnknown)
	if err == nil {
		t.Fatal("expected error for unsupported package manager")
	}
	if cmd != nil {
		t.Fatal("expected nil command for unsupported package manager")
	}
}

func TestUc9SysUpdGetUpgradablePackagesUnsupported(t *testing.T) {
	// Only the unsupported-dispatch branch is safe to unit-test; the real
	// manager branches shell out via exec.Command (not swappable).
	pkgs, err := getUpgradablePackages(PackageManagerUnknown)
	if err == nil {
		t.Fatal("expected error for unsupported package manager")
	}
	if pkgs != nil {
		t.Fatal("expected nil package slice on error")
	}
}

func TestUc9SysUpdSendHelpersDoNotPanic(t *testing.T) {
	// Zero-value agent: prioritySendCh is nil, so sendMessage's select hits the
	// default branch (no block, no goroutine) and returns an ignored error.
	w := &WebSocketAgent{}

	w.sendUpdateResult("update_check_result", map[string]interface{}{
		"count":           2,
		"package_manager": string(PackageManagerAPT),
		"packages": []PackageInfo{
			{Name: "curl", CurrentVersion: "8.4.0", NewVersion: "8.5.0", Arch: "amd64"},
		},
	})
	w.sendUpgradeOutput("info", "Starting upgrade...")
	w.sendUpgradeOutput("error", "boom")
	w.sendUpgradeComplete(true, "")
	w.sendUpgradeComplete(false, "failed")
}
