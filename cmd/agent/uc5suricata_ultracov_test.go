package main

import (
	"os"
	"os/exec"
	"sync/atomic"
	"testing"
)

// ============================================================================
// uc5suricata_ultracov_test.go
// ----------------------------------------------------------------------------
// Additional coverage for cmd/agent/suricata_install.go via package-level var
// swaps. suricata_install.go shells out exclusively through the swappable
// `execCommand` var (plus os.ReadFile/os.Stat + pure string logic), so by
// swapping execCommand we can drive branches that the existing
// uc3suriinst_ultracov_test.go leaves uncovered:
//
//   - suricataInstall: full end-to-end success orchestration
//   - verifySuricataInstallation: the EVE-log-present success path
//   - startSuricataService: the wait-loop iteration (is-active flaps then OK)
//   - installSuricataUpdate: the pip3 (--upgrade) success early-return branch
//   - installSuricataPackages: centos yum->dnf fallback + ubuntu PPA-fail branch
//
// All identifiers are prefixed "Uc5Suricata" to avoid collisions with the many
// other *_ultracov_test.go files in this package. Tests that swap the
// process-global execCommand MUST NOT run in parallel (data race) and always
// restore the original via t.Cleanup.
// ============================================================================

// uc5SuricataOK returns a command that exits 0 with empty output.
func uc5SuricataOK() *exec.Cmd { return exec.Command("true") }

// uc5SuricataFail returns a command that exits non-zero.
func uc5SuricataFail() *exec.Cmd { return exec.Command("false") }

// uc5SuricataSwap swaps the package-level execCommand var and restores it.
func uc5SuricataSwap(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc5SuricataAllOK swaps execCommand so every command succeeds.
func uc5SuricataAllOK(t *testing.T) {
	uc5SuricataSwap(t, func(name string, args ...string) *exec.Cmd { return uc5SuricataOK() })
}

// uc5SuricataAgent builds a WebSocketAgent with a non-nil config so that
// sendProgress (which reads w.config.AgentID and calls SendMessage) does not
// panic. authenticated stays false so SendMessage returns a benign error that
// is logged and ignored by the installer.
func uc5SuricataAgent() *WebSocketAgent {
	return &WebSocketAgent{config: &GatewayClientConfig{AgentID: "uc5-suricata"}}
}

// uc5SuricataEveExists reports whether the EVE log that
// verifySuricataInstallation checks for is present on this host.
func uc5SuricataEveExists() bool {
	_, err := os.Stat("/var/log/suricata/eve.json")
	return err == nil
}

// ----------------------------------------------------------------------------
// suricataInstall: full end-to-end success orchestration.
//
// detectDistribution reads the real /etc/os-release. Every shelled-out command
// is stubbed to succeed, so all installer steps pass. The final verify step
// requires /var/log/suricata/eve.json to exist; if it does not (host without a
// live Suricata), the test is skipped rather than asserting a false failure.
// ----------------------------------------------------------------------------

func TestUc5SuricataInstallFullSuccess(t *testing.T) {
	if !uc5SuricataEveExists() {
		t.Skip("skipping full-success path: /var/log/suricata/eve.json not present on host")
	}
	w := uc5SuricataAgent()
	uc5SuricataAllOK(t)
	res := w.suricataInstall(map[string]interface{}{
		"interface": "eth0", "home_net": "10.0.0.0/24", "mode": "ids",
	})
	if res == nil || !res.Success {
		t.Fatalf("expected Success=true for full install path, got %+v", res)
	}
}

// suricataInstall reaches installSuricataPackages then fails there when the
// package-install commands fail. This drives the mid-pipeline error return
// (packages step) that the argument/validation early-returns do not.
func TestUc5SuricataInstallPackagesStepFails(t *testing.T) {
	w := uc5SuricataAgent()
	// ip link (validateInterface) + everything before packages succeed, but the
	// package manager commands fail. distro comes from the real /etc/os-release.
	var calls int32
	uc5SuricataSwap(t, func(name string, args ...string) *exec.Cmd {
		// Let the interface validation `ip link show` succeed, then fail apt/yum/dnf.
		if name == "ip" {
			return uc5SuricataOK()
		}
		if name == "apt-get" || name == "yum" || name == "dnf" {
			atomic.AddInt32(&calls, 1)
			return uc5SuricataFail()
		}
		return uc5SuricataOK()
	})
	res := w.suricataInstall(map[string]interface{}{
		"interface": "eth0", "home_net": "10.0.0.0/24", "mode": "ids",
	})
	if res == nil || res.Success {
		t.Fatalf("expected Success=false when package install fails, got %+v", res)
	}
}

// ----------------------------------------------------------------------------
// verifySuricataInstallation: success path (service active + EVE log present).
// ----------------------------------------------------------------------------

func TestUc5SuricataVerifyInstallationSuccess(t *testing.T) {
	if !uc5SuricataEveExists() {
		t.Skip("skipping verify-success path: /var/log/suricata/eve.json not present on host")
	}
	w := uc5SuricataAgent()
	uc5SuricataAllOK(t) // systemctl is-active succeeds
	if err := w.verifySuricataInstallation(); err != nil {
		t.Fatalf("expected nil error when service active and EVE log exists, got %v", err)
	}
}

// ----------------------------------------------------------------------------
// startSuricataService: exercise the poll loop body. is-active fails on the
// first poll (one 2s sleep) then succeeds on the second -> returns nil.
// ----------------------------------------------------------------------------

func TestUc5SuricataStartServiceWaitLoop(t *testing.T) {
	w := uc5SuricataAgent()
	var isActiveCalls int32
	uc5SuricataSwap(t, func(name string, args ...string) *exec.Cmd {
		if name == "systemctl" && len(args) > 0 && args[0] == "is-active" {
			// Fail the first poll, succeed the second.
			if atomic.AddInt32(&isActiveCalls, 1) == 1 {
				return uc5SuricataFail()
			}
			return uc5SuricataOK()
		}
		return uc5SuricataOK() // systemctl start succeeds
	})
	if err := w.startSuricataService(); err != nil {
		t.Fatalf("expected success after is-active flaps then recovers, got %v", err)
	}
	if isActiveCalls < 2 {
		t.Fatalf("expected at least 2 is-active polls, got %d", isActiveCalls)
	}
}

// ----------------------------------------------------------------------------
// installSuricataUpdate: pip3 (--upgrade) success early-return branch.
//
// apt install of suricata-update fails (so the apt early-return is skipped),
// then `pip3 install --upgrade suricata-update` succeeds AND `which
// suricata-update` succeeds -> returns via the pip3 branch (before the
// --break-system-packages fallback).
// ----------------------------------------------------------------------------

func TestUc5SuricataInstallSuricataUpdatePip3Branch(t *testing.T) {
	w := uc5SuricataAgent()
	uc5SuricataSwap(t, func(name string, args ...string) *exec.Cmd {
		if name == "apt-get" {
			return uc5SuricataFail() // apt update + apt install both fail
		}
		// pip3 and which both succeed -> pip3 branch return.
		return uc5SuricataOK()
	})
	w.installSuricataUpdate() // must not panic; returns via pip3 branch
}

// ----------------------------------------------------------------------------
// installSuricataPackages: centos family yum->dnf fallback success.
//
// yum fails for both EPEL and Suricata, dnf succeeds for both, and the final
// `which suricata` verification succeeds.
// ----------------------------------------------------------------------------

func TestUc5SuricataInstallPackagesCentosDnfFallback(t *testing.T) {
	for _, distro := range []string{"centos", "rhel", "rocky", "almalinux"} {
		t.Run(distro, func(t *testing.T) {
			w := uc5SuricataAgent()
			uc5SuricataSwap(t, func(name string, args ...string) *exec.Cmd {
				if name == "yum" {
					return uc5SuricataFail() // force dnf fallback
				}
				return uc5SuricataOK() // dnf + which succeed
			})
			if err := w.installSuricataPackages(distro); err != nil {
				t.Fatalf("%s: expected success via dnf fallback, got %v", distro, err)
			}
		})
	}
}

// centos family: yum fails AND dnf fails for EPEL -> EPEL install error return.
func TestUc5SuricataInstallPackagesCentosEpelFails(t *testing.T) {
	w := uc5SuricataAgent()
	uc5SuricataSwap(t, func(name string, args ...string) *exec.Cmd {
		if name == "yum" || name == "dnf" {
			return uc5SuricataFail()
		}
		return uc5SuricataOK()
	})
	if err := w.installSuricataPackages("centos"); err == nil {
		t.Fatalf("expected error when both yum and dnf EPEL install fail")
	}
}

// ubuntu: PPA add fails (warning branch) but standard-repo install of Suricata
// still succeeds -> overall success.
func TestUc5SuricataInstallPackagesUbuntuPPAFails(t *testing.T) {
	w := uc5SuricataAgent()
	uc5SuricataSwap(t, func(name string, args ...string) *exec.Cmd {
		if name == "add-apt-repository" {
			return uc5SuricataFail() // PPA unavailable -> warning, continue
		}
		return uc5SuricataOK() // apt-get + which succeed
	})
	if err := w.installSuricataPackages("ubuntu"); err != nil {
		t.Fatalf("expected success when PPA add fails but standard repos work, got %v", err)
	}
}

// ----------------------------------------------------------------------------
// detectDistribution: environment-driven; assert err<->empty consistency.
// ----------------------------------------------------------------------------

func TestUc5SuricataDetectDistributionConsistency(t *testing.T) {
	w := &WebSocketAgent{}
	distro, err := w.detectDistribution()
	if err == nil && distro == "" {
		t.Fatalf("expected non-empty distro when no error")
	}
	if err != nil && distro != "" {
		t.Fatalf("expected empty distro when error, got %q", distro)
	}
}
