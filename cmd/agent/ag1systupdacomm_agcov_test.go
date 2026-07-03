package main

import (
	"os/exec"
	"testing"
)

// Tests for cmd/agent/system_updates_commands.go
//
// getUpgradablePackages dispatches to per-package-manager helpers based on
// the detected PackageManager. The per-package-manager helpers each shell
// out to a real binary (apt/pacman/dnf/yum/zypper/apk) via exec.Command
// (not the swappable execCommand var), so the only branch that is safe to
// exercise identically on every machine is the "binary not installed"
// error path. Each test guards with exec.LookPath and skips if the real
// binary happens to be present, to stay deterministic across hosts.

func TestAG1SystUpdaComm_getUpgradablePackages_Unknown(t *testing.T) {
	t.Parallel()
	pkgs, err := getUpgradablePackages(PackageManagerUnknown)
	if err == nil {
		t.Fatalf("expected error for unknown package manager, got packages=%v", pkgs)
	}
	if pkgs != nil {
		t.Fatalf("expected nil packages on error, got %v", pkgs)
	}
}

func TestAG1SystUpdaComm_getPacmanUpgradablePackages_NotInstalled(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("pacman"); err == nil {
		t.Skip("pacman present on this host; skipping absence-path test")
	}
	pkgs, err := getPacmanUpgradablePackages()
	if err == nil {
		t.Fatalf("expected error when pacman is not installed, got packages=%v", pkgs)
	}
}

func TestAG1SystUpdaComm_getDNFUpgradablePackages_NotInstalled(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("dnf"); err == nil {
		t.Skip("dnf present on this host; skipping absence-path test")
	}
	pkgs, err := getDNFUpgradablePackages()
	if err == nil {
		t.Fatalf("expected error when dnf is not installed, got packages=%v", pkgs)
	}
}

func TestAG1SystUpdaComm_getYUMUpgradablePackages_NotInstalled(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("yum"); err == nil {
		t.Skip("yum present on this host; skipping absence-path test")
	}
	pkgs, err := getYUMUpgradablePackages()
	if err == nil {
		t.Fatalf("expected error when yum is not installed, got packages=%v", pkgs)
	}
}

func TestAG1SystUpdaComm_getZypperUpgradablePackages_NotInstalled(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("zypper"); err == nil {
		t.Skip("zypper present on this host; skipping absence-path test")
	}
	pkgs, err := getZypperUpgradablePackages()
	if err == nil {
		t.Fatalf("expected error when zypper is not installed, got packages=%v", pkgs)
	}
}

func TestAG1SystUpdaComm_getAPKUpgradablePackages_NotInstalled(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("apk"); err == nil {
		t.Skip("apk present on this host; skipping absence-path test")
	}
	pkgs, err := getAPKUpgradablePackages()
	if err == nil {
		t.Fatalf("expected error when apk is not installed, got packages=%v", pkgs)
	}
}
