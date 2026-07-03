//go:build !windows

package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

// ----------------------------------------------------------------------------
// service.go
// ----------------------------------------------------------------------------

func TestCN1ServGenerateServiceUnit(t *testing.T) {
	unit := generateServiceUnit()

	expectedPath := statePath("privycs0.conf")
	if !strings.Contains(unit, expectedPath) {
		t.Errorf("unit does not contain conf path %q:\n%s", expectedPath, unit)
	}
	if !strings.Contains(unit, "Description=Privycs Connect VPN Client") {
		t.Error("unit missing Description line")
	}
	if !strings.Contains(unit, "ExecStart=/usr/bin/wg-quick up "+expectedPath) {
		t.Error("unit missing expected ExecStart line")
	}
	if !strings.Contains(unit, "ExecStop=/usr/bin/wg-quick down "+expectedPath) {
		t.Error("unit missing expected ExecStop line")
	}
	if !strings.Contains(unit, "WantedBy=multi-user.target") {
		t.Error("unit missing WantedBy line")
	}
}

// The remaining service.go functions all gate on isRoot() first (except
// serviceStatus, which only stats a fixed path). On a non-root test runner
// they must fail fast without ever invoking execCommand.

func TestCN1ServServiceInstallRequiresRoot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root; non-root branch not reachable")
	}
	if err := serviceInstall(NewLogger(false)); err == nil {
		t.Fatal("expected error when not root")
	}
}

func TestCN1ServServiceUninstallRequiresRoot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root; non-root branch not reachable")
	}
	if err := serviceUninstall(NewLogger(false)); err == nil {
		t.Fatal("expected error when not root")
	}
}

func TestCN1ServServiceEnableRequiresRoot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root; non-root branch not reachable")
	}
	if err := serviceEnable(NewLogger(false)); err == nil {
		t.Fatal("expected error when not root")
	}
}

func TestCN1ServServiceDisableRequiresRoot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root; non-root branch not reachable")
	}
	if err := serviceDisable(NewLogger(false)); err == nil {
		t.Fatal("expected error when not root")
	}
}

func TestCN1ServServiceStartRequiresRoot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root; non-root branch not reachable")
	}
	if err := serviceStart(NewLogger(false)); err == nil {
		t.Fatal("expected error when not root")
	}
}

func TestCN1ServServiceStopRequiresRoot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root; non-root branch not reachable")
	}
	if err := serviceStop(NewLogger(false)); err == nil {
		t.Fatal("expected error when not root")
	}
}

// serviceStatus prints "Not installed" when the systemd unit file does not
// exist at the fixed serviceUnitPath, without ever calling execCommand.
func TestCN1ServServiceStatusNotInstalled(t *testing.T) {
	if _, err := os.Stat(serviceUnitPath); err == nil {
		t.Skip("service unit unexpectedly present on this host")
	}

	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w

	serviceStatus(NewLogger(false))

	_ = w.Close()
	os.Stdout = oldStdout

	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if !strings.Contains(string(out), "Not installed") {
		t.Errorf("expected \"Not installed\" in output, got %q", string(out))
	}
}

// ensureResolvconf only performs a PATH lookup (no execCommand invocation)
// unless resolvconf is missing AND the process is root, in which case it
// would try to install a package manager -- skip in that scenario.
func TestCN1ServEnsureResolvconf(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root; ensureResolvconf may attempt a package install")
	}
	// Must not panic regardless of whether resolvconf is present.
	ensureResolvconf(NewLogger(false))
}
