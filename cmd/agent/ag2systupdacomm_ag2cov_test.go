package main

import (
	"os/exec"
	"testing"
)

// Tests for cmd/agent/system_updates_commands.go
//
// getUpgradablePackages dispatches to per-package-manager helpers. Every
// per-manager helper shells out via the real os/exec.Command (not the
// swappable execCommand var), so the only branch that is safe and
// deterministic on every host is the "binary not installed" error path.
// Each test guards with exec.LookPath and skips if the real binary happens
// to be present on the machine running the test, keeping the suite portable.

func TestAG2SystUpdaComm_getUpgradablePackages_UnsupportedManager(t *testing.T) {
	t.Parallel()
	pkgs, err := getUpgradablePackages(PackageManager("does-not-exist"))
	if err == nil {
		t.Fatalf("expected error for an unsupported package manager, got packages=%v", pkgs)
	}
	if pkgs != nil {
		t.Fatalf("expected nil packages on error, got %v", pkgs)
	}
}

func TestAG2SystUpdaComm_getUpgradablePackages_DispatchesToPacman(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("pacman"); err == nil {
		t.Skip("pacman present on this host; skipping absence-path test")
	}
	pkgs, err := getUpgradablePackages(PackageManagerPacman)
	if err == nil {
		t.Fatalf("expected error when pacman is not installed, got packages=%v", pkgs)
	}
	if pkgs != nil {
		t.Fatalf("expected nil packages on error, got %v", pkgs)
	}
}

func TestAG2SystUpdaComm_getPacmanUpgradablePackages_NotInstalled(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("pacman"); err == nil {
		t.Skip("pacman present on this host; skipping absence-path test")
	}
	pkgs, err := getPacmanUpgradablePackages()
	if err == nil {
		t.Fatalf("expected error when pacman is not installed, got packages=%v", pkgs)
	}
	if pkgs != nil {
		t.Fatalf("expected nil packages on error, got %v", pkgs)
	}
}

func TestAG2SystUpdaComm_getZypperUpgradablePackages_NotInstalled(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("zypper"); err == nil {
		t.Skip("zypper present on this host; skipping absence-path test")
	}
	pkgs, err := getZypperUpgradablePackages()
	if err == nil {
		t.Fatalf("expected error when zypper is not installed, got packages=%v", pkgs)
	}
	if pkgs != nil {
		t.Fatalf("expected nil packages on error, got %v", pkgs)
	}
}

func TestAG2SystUpdaComm_getAPKUpgradablePackages_NotInstalled(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("apk"); err == nil {
		t.Skip("apk present on this host; skipping absence-path test")
	}
	pkgs, err := getAPKUpgradablePackages()
	if err == nil {
		t.Fatalf("expected error when apk is not installed, got packages=%v", pkgs)
	}
	if pkgs != nil {
		t.Fatalf("expected nil packages on error, got %v", pkgs)
	}
}
