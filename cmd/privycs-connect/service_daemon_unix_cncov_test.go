//go:build !windows

package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// ----------------------------------------------------------------------------
// service_daemon_unix.go
// ----------------------------------------------------------------------------

func cn1ServDaemUnixFakeExecOK(name string, args ...string) *exec.Cmd {
	return exec.Command("true")
}

func cn1ServDaemUnixFakeExecFail(name string, args ...string) *exec.Cmd {
	return exec.Command("false")
}

// daemonServiceInstall/Uninstall require root; on a non-root test runner
// this must return an error without touching the filesystem. If the test
// happens to run as root we still must not leave a real systemd unit
// behind, so any created file is removed afterwards.
func TestCN1ServDaemUnixDaemonServiceInstallUninstall(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1ServDaemUnixFakeExecOK

	log := NewLogger(false)

	err := daemonServiceInstall(log)
	if !isRoot() {
		if err == nil {
			t.Error("expected error from daemonServiceInstall when not root")
		}
	} else {
		t.Cleanup(func() { _ = os.Remove(daemonSystemdPath) })
	}

	err = daemonServiceUninstall(log)
	if !isRoot() {
		if err == nil {
			t.Error("expected error from daemonServiceUninstall when not root")
		}
	}
}

func TestCN1ServDaemUnixDaemonServiceStart(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1ServDaemUnixFakeExecOK

	log := NewLogger(false)
	err := daemonServiceStart(log)
	if !isRoot() {
		if err == nil {
			t.Error("expected error from daemonServiceStart when not root")
		}
	} else if err != nil {
		t.Errorf("daemonServiceStart: %v", err)
	}
}

func TestCN1ServDaemUnixDaemonServiceStop(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1ServDaemUnixFakeExecOK

	log := NewLogger(false)
	if err := daemonServiceStop(log); err != nil {
		t.Errorf("daemonServiceStop: %v", err)
	}
}

func TestCN1ServDaemUnixDaemonServiceStatus(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	log := NewLogger(false)

	execCommand = cn1ServDaemUnixFakeExecOK
	if !daemonServiceStatus(log) {
		t.Error("expected daemonServiceStatus() true when command succeeds")
	}

	execCommand = cn1ServDaemUnixFakeExecFail
	if daemonServiceStatus(log) {
		t.Error("expected daemonServiceStatus() false when command fails")
	}
}

func TestCN1ServDaemUnixDaemonInstallUninstallLinux(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1ServDaemUnixFakeExecOK

	log := NewLogger(false)

	err := daemonInstallLinux(log)
	// Writing the real systemd unit path requires root; on a non-root
	// runner this must fail with the wrapped write error.
	if err != nil && !strings.Contains(err.Error(), "failed to write service file") {
		t.Errorf("unexpected error from daemonInstallLinux: %v", err)
	}
	if err == nil {
		t.Cleanup(func() { _ = os.Remove(daemonSystemdPath) })
	}

	if err := daemonUninstallLinux(log); err != nil {
		t.Errorf("daemonUninstallLinux: %v", err)
	}
}

func TestCN1ServDaemUnixDaemonInstallUninstallMacOS(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1ServDaemUnixFakeExecOK

	log := NewLogger(false)

	err := daemonInstallMacOS(log)
	// On Linux test hosts /Library does not exist, so this must fail with
	// the wrapped plist-write error. Clean up if it somehow succeeded.
	if err != nil && !strings.Contains(err.Error(), "failed to write plist") {
		t.Errorf("unexpected error from daemonInstallMacOS: %v", err)
	}
	if err == nil {
		t.Cleanup(func() { _ = os.Remove(daemonLaunchdPath) })
	}

	if err := daemonUninstallMacOS(log); err != nil {
		t.Errorf("daemonUninstallMacOS: %v", err)
	}
}
