package main

import (
	"os/exec"
	"strings"
	"testing"
)

// ============================================================================
// uc3suriinst_ultracov_test.go
// ----------------------------------------------------------------------------
// Coverage for cmd/agent/suricata_install.go via package-level var swaps.
//
// suricata_install.go shells out exclusively through the swappable
// `execCommand` var (the only primitive it uses; it otherwise touches only
// os.ReadFile/os.Stat and pure string logic). By swapping execCommand we can
// drive both the success and the failure branches of the installer helpers
// (package install per-distro, YAML config via sed, rule update, systemd
// service setup, start/verify) without a real Suricata install.
//
// All identifiers are prefixed "Uc3SuriInst" to avoid collisions with the
// many other *_ultracov_test.go files in this package. Tests that swap the
// process-global execCommand MUST NOT run in parallel (data race) and always
// restore the original via t.Cleanup.
// ============================================================================

// uc3SuriInstOK returns a command that exits 0 with empty output.
func uc3SuriInstOK() *exec.Cmd { return exec.Command("true") }

// uc3SuriInstFail returns a command that exits non-zero.
func uc3SuriInstFail() *exec.Cmd { return exec.Command("false") }

// uc3SuriInstSwap swaps the package-level execCommand var and restores it.
func uc3SuriInstSwap(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc3SuriInstAllOK swaps execCommand so every command succeeds.
func uc3SuriInstAllOK(t *testing.T) {
	uc3SuriInstSwap(t, func(name string, args ...string) *exec.Cmd { return uc3SuriInstOK() })
}

// uc3SuriInstAllFail swaps execCommand so every command fails.
func uc3SuriInstAllFail(t *testing.T) {
	uc3SuriInstSwap(t, func(name string, args ...string) *exec.Cmd { return uc3SuriInstFail() })
}

// uc3SuriInstAgent builds a WebSocketAgent with a non-nil config so that
// sendProgress (which reads w.config.AgentID and calls SendMessage) does not
// panic. authenticated stays false so SendMessage returns a benign error that
// is logged and ignored by the installer.
func uc3SuriInstAgent() *WebSocketAgent {
	return &WebSocketAgent{config: &GatewayClientConfig{AgentID: "uc3-suri-inst"}}
}

// ----------------------------------------------------------------------------
// suricataInstall: argument validation early-returns (no exec reached)
// ----------------------------------------------------------------------------

func TestUc3SuriInstInstallArgValidation(t *testing.T) {
	w := uc3SuriInstAgent()
	cases := []struct {
		name string
		args map[string]interface{}
	}{
		{"missing_interface", map[string]interface{}{"home_net": "10.0.0.0/24", "mode": "ids"}},
		{"missing_home_net", map[string]interface{}{"interface": "eth0", "mode": "ids"}},
		{"invalid_mode", map[string]interface{}{"interface": "eth0", "home_net": "10.0.0.0/24", "mode": "bogus"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := w.suricataInstall(tc.args)
			if res == nil || res.Success {
				t.Fatalf("%s: expected Success=false, got %+v", tc.name, res)
			}
			if res.Error == "" {
				t.Fatalf("%s: expected non-empty Error", tc.name)
			}
		})
	}
}

// suricataInstall: interface validation failure (ip link show fails).
func TestUc3SuriInstInstallInterfaceValidationFails(t *testing.T) {
	w := uc3SuriInstAgent()
	uc3SuriInstAllFail(t) // `ip link show eth0` fails -> validateInterface error
	res := w.suricataInstall(map[string]interface{}{
		"interface": "eth0", "home_net": "10.0.0.0/24", "mode": "ids",
	})
	if res == nil || res.Success {
		t.Fatalf("expected Success=false when interface missing, got %+v", res)
	}
	if !strings.Contains(res.Error, "does not exist") {
		t.Fatalf("expected interface-does-not-exist error, got %q", res.Error)
	}
}

// suricataInstall: interface OK but HOME_NET malformed -> homenet validation
// failure branch (mode defaults to ids when omitted).
func TestUc3SuriInstInstallHomeNetValidationFails(t *testing.T) {
	w := uc3SuriInstAgent()
	uc3SuriInstAllOK(t) // ip link show succeeds
	res := w.suricataInstall(map[string]interface{}{
		"interface": "eth0", "home_net": "not-a-cidr",
	})
	if res == nil || res.Success {
		t.Fatalf("expected Success=false for bad HOME_NET, got %+v", res)
	}
	if !strings.Contains(res.Error, "invalid CIDR") {
		t.Fatalf("expected invalid CIDR error, got %q", res.Error)
	}
}

// ----------------------------------------------------------------------------
// sendProgress: exercised directly (SendMessage returns benign error path).
// ----------------------------------------------------------------------------

func TestUc3SuriInstSendProgress(t *testing.T) {
	w := uc3SuriInstAgent()
	// authenticated is false -> SendMessage returns an error that is logged and
	// swallowed; the call must not panic.
	w.sendProgress("check", 5, "hello", "in_progress")
}

// ----------------------------------------------------------------------------
// validateInterface: success and failure branches.
// ----------------------------------------------------------------------------

func TestUc3SuriInstValidateInterface(t *testing.T) {
	w := &WebSocketAgent{}

	uc3SuriInstAllOK(t)
	if err := w.validateInterface("eth0"); err != nil {
		t.Fatalf("expected nil error when ip link succeeds, got %v", err)
	}

	uc3SuriInstAllFail(t)
	if err := w.validateInterface("eth0"); err == nil {
		t.Fatalf("expected error when ip link fails")
	}
}

// ----------------------------------------------------------------------------
// validateHomenetCIDRs: pure parser branches.
// ----------------------------------------------------------------------------

func TestUc3SuriInstValidateHomenetCIDRs(t *testing.T) {
	w := &WebSocketAgent{}
	cases := []struct {
		name    string
		in      string
		wantErr bool
	}{
		{"single_valid", "10.0.0.0/24", false},
		{"multi_valid", "10.0.0.0/24, 192.168.1.0/24", false},
		{"no_slash", "10.0.0.0", true},
		{"too_many_slashes", "10.0.0.0/24/8", true},
		{"bad_octets", "10.0.0/24", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := w.validateHomenetCIDRs(tc.in)
			if tc.wantErr && err == nil {
				t.Fatalf("%s: expected error", tc.name)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("%s: unexpected error %v", tc.name, err)
			}
		})
	}
}

// ----------------------------------------------------------------------------
// detectDistribution: environment-driven; assert consistency (err<->empty).
// ----------------------------------------------------------------------------

func TestUc3SuriInstDetectDistribution(t *testing.T) {
	w := &WebSocketAgent{}
	distro, err := w.detectDistribution()
	if err == nil && distro == "" {
		t.Fatalf("expected non-empty distro when no error")
	}
	if err != nil && distro != "" {
		t.Fatalf("expected empty distro when error, got %q", distro)
	}
}

// ----------------------------------------------------------------------------
// aptCommand: sets DEBIAN_FRONTEND=noninteractive in the child env.
// ----------------------------------------------------------------------------

func TestUc3SuriInstAptCommand(t *testing.T) {
	uc3SuriInstSwap(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("echo", args...)
	})
	cmd := aptCommand("update", "-qq")
	found := false
	for _, e := range cmd.Env {
		if e == "DEBIAN_FRONTEND=noninteractive" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected DEBIAN_FRONTEND=noninteractive in env, got %v", cmd.Env)
	}
}

// ----------------------------------------------------------------------------
// installSuricataPackages: per-distro success + failure + verify branches.
// ----------------------------------------------------------------------------

func TestUc3SuriInstInstallPackagesSuccess(t *testing.T) {
	for _, distro := range []string{"debian", "ubuntu", "fedora", "centos", "rhel", "rocky", "almalinux"} {
		t.Run(distro, func(t *testing.T) {
			w := uc3SuriInstAgent()
			uc3SuriInstAllOK(t) // every step incl. `which suricata` succeeds
			if err := w.installSuricataPackages(distro); err != nil {
				t.Fatalf("%s: expected success, got %v", distro, err)
			}
		})
	}
}

func TestUc3SuriInstInstallPackagesUnsupported(t *testing.T) {
	w := uc3SuriInstAgent()
	uc3SuriInstAllOK(t)
	if err := w.installSuricataPackages("gentoo"); err == nil {
		t.Fatalf("expected error for unsupported distro")
	}
}

func TestUc3SuriInstInstallPackagesFailure(t *testing.T) {
	// All commands fail: debian/ubuntu -> apt update fails; fedora -> dnf fails;
	// centos family -> EPEL install fails.
	for _, distro := range []string{"debian", "ubuntu", "fedora", "centos"} {
		t.Run(distro, func(t *testing.T) {
			w := uc3SuriInstAgent()
			uc3SuriInstAllFail(t)
			if err := w.installSuricataPackages(distro); err == nil {
				t.Fatalf("%s: expected error when commands fail", distro)
			}
		})
	}
}

// Everything succeeds except the final `which suricata` verification.
func TestUc3SuriInstInstallPackagesVerifyFails(t *testing.T) {
	w := uc3SuriInstAgent()
	uc3SuriInstSwap(t, func(name string, args ...string) *exec.Cmd {
		if name == "which" {
			return uc3SuriInstFail()
		}
		return uc3SuriInstOK()
	})
	if err := w.installSuricataPackages("debian"); err == nil {
		t.Fatalf("expected verification failure when `which suricata` fails")
	}
}

// ----------------------------------------------------------------------------
// configureSuricata: interface validation + sed branches.
// ----------------------------------------------------------------------------

func TestUc3SuriInstConfigureSuricataInvalidInterface(t *testing.T) {
	w := uc3SuriInstAgent()
	uc3SuriInstAllOK(t)
	if err := w.configureSuricata("eth0;rm -rf /", "10.0.0.0/24", "ids"); err == nil {
		t.Fatalf("expected error for invalid interface name")
	}
}

func TestUc3SuriInstConfigureSuricataSuccess(t *testing.T) {
	w := uc3SuriInstAgent()
	uc3SuriInstAllOK(t)
	if err := w.configureSuricata("eth0", "10.0.0.0/24", "ids"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestUc3SuriInstConfigureSuricataInterfaceSedFails(t *testing.T) {
	w := uc3SuriInstAgent()
	// First (interface) sed fails immediately.
	uc3SuriInstSwap(t, func(name string, args ...string) *exec.Cmd {
		if name == "sed" {
			return uc3SuriInstFail()
		}
		return uc3SuriInstOK()
	})
	if err := w.configureSuricata("eth0", "10.0.0.0/24", "ids"); err == nil {
		t.Fatalf("expected error when interface sed fails")
	}
}

func TestUc3SuriInstConfigureSuricataHomeNetSedFails(t *testing.T) {
	w := uc3SuriInstAgent()
	// First sed (interface) succeeds, second sed (HOME_NET) fails.
	var sedCalls int
	uc3SuriInstSwap(t, func(name string, args ...string) *exec.Cmd {
		if name == "sed" {
			sedCalls++
			if sedCalls >= 2 {
				return uc3SuriInstFail()
			}
		}
		return uc3SuriInstOK()
	})
	if err := w.configureSuricata("eth0", "10.0.0.0/24", "ids"); err == nil {
		t.Fatalf("expected error when HOME_NET sed fails")
	}
}

// ----------------------------------------------------------------------------
// updateSuricataRules: full success, update failure, config-test failure, and
// the suricata-update-missing path (drives installSuricataUpdate).
// ----------------------------------------------------------------------------

func TestUc3SuriInstUpdateRulesSuccess(t *testing.T) {
	w := uc3SuriInstAgent()
	uc3SuriInstAllOK(t) // which -> found; suricata-update ok; seds ok; suricata -T ok
	if err := w.updateSuricataRules(); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestUc3SuriInstUpdateRulesUpdateFails(t *testing.T) {
	w := uc3SuriInstAgent()
	// `which suricata-update` present, but running `suricata-update` fails.
	uc3SuriInstSwap(t, func(name string, args ...string) *exec.Cmd {
		if name == "suricata-update" {
			return uc3SuriInstFail()
		}
		return uc3SuriInstOK()
	})
	if err := w.updateSuricataRules(); err == nil {
		t.Fatalf("expected error when suricata-update fails")
	}
}

func TestUc3SuriInstUpdateRulesConfigTestFails(t *testing.T) {
	w := uc3SuriInstAgent()
	// `suricata -T` config test fails (name=="suricata"); which/suricata-update ok.
	uc3SuriInstSwap(t, func(name string, args ...string) *exec.Cmd {
		if name == "suricata" {
			return uc3SuriInstFail()
		}
		return uc3SuriInstOK()
	})
	if err := w.updateSuricataRules(); err == nil {
		t.Fatalf("expected error when config test fails")
	}
}

func TestUc3SuriInstUpdateRulesSuricataUpdateMissing(t *testing.T) {
	w := uc3SuriInstAgent()
	// `which` always fails -> suricata-update considered missing everywhere,
	// installSuricataUpdate() runs through its apt+pip fallbacks, then the
	// "skipping rule update" else-branch is taken; final `suricata -T` succeeds.
	uc3SuriInstSwap(t, func(name string, args ...string) *exec.Cmd {
		if name == "which" {
			return uc3SuriInstFail()
		}
		return uc3SuriInstOK()
	})
	if err := w.updateSuricataRules(); err != nil {
		t.Fatalf("expected success on missing-suricata-update path, got %v", err)
	}
}

// ----------------------------------------------------------------------------
// installSuricataUpdate: direct coverage of the apt-success early return.
// ----------------------------------------------------------------------------

func TestUc3SuriInstInstallSuricataUpdateAptSuccess(t *testing.T) {
	w := uc3SuriInstAgent()
	// apt install succeeds AND `which suricata-update` succeeds -> return after apt.
	uc3SuriInstAllOK(t)
	w.installSuricataUpdate() // must not panic; returns via apt branch
}

func TestUc3SuriInstInstallSuricataUpdatePipFallback(t *testing.T) {
	w := uc3SuriInstAgent()
	// `which` fails everywhere so apt+pip3 branches are all rejected and the
	// final --break-system-packages CombinedOutput branch runs (success here).
	uc3SuriInstSwap(t, func(name string, args ...string) *exec.Cmd {
		if name == "which" {
			return uc3SuriInstFail()
		}
		return uc3SuriInstOK()
	})
	w.installSuricataUpdate()
}

func TestUc3SuriInstInstallSuricataUpdateAllFail(t *testing.T) {
	w := uc3SuriInstAgent()
	// Every command fails -> final pip3 --break-system-packages CombinedOutput
	// returns an error and the warning branch is taken.
	uc3SuriInstAllFail(t)
	w.installSuricataUpdate()
}

// ----------------------------------------------------------------------------
// configureSuricataService: success + each failure branch.
// ----------------------------------------------------------------------------

func TestUc3SuriInstConfigureServiceSuccess(t *testing.T) {
	w := uc3SuriInstAgent()
	uc3SuriInstAllOK(t)
	if err := w.configureSuricataService("eth0"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
}

func TestUc3SuriInstConfigureServiceEnableFails(t *testing.T) {
	w := uc3SuriInstAgent()
	uc3SuriInstAllFail(t) // `systemctl enable` fails first
	if err := w.configureSuricataService("eth0"); err == nil {
		t.Fatalf("expected error when enable fails")
	}
}

func TestUc3SuriInstConfigureServiceMkdirFails(t *testing.T) {
	w := uc3SuriInstAgent()
	uc3SuriInstSwap(t, func(name string, args ...string) *exec.Cmd {
		if name == "mkdir" {
			return uc3SuriInstFail()
		}
		return uc3SuriInstOK()
	})
	if err := w.configureSuricataService("eth0"); err == nil {
		t.Fatalf("expected error when mkdir fails")
	}
}

func TestUc3SuriInstConfigureServiceTeeFails(t *testing.T) {
	w := uc3SuriInstAgent()
	uc3SuriInstSwap(t, func(name string, args ...string) *exec.Cmd {
		if name == "tee" {
			return uc3SuriInstFail()
		}
		return uc3SuriInstOK()
	})
	if err := w.configureSuricataService("eth0"); err == nil {
		t.Fatalf("expected error when tee fails")
	}
}

func TestUc3SuriInstConfigureServiceReloadFails(t *testing.T) {
	w := uc3SuriInstAgent()
	// enable succeeds, daemon-reload (second systemctl call) fails.
	uc3SuriInstSwap(t, func(name string, args ...string) *exec.Cmd {
		if name == "systemctl" && len(args) > 0 && args[0] == "daemon-reload" {
			return uc3SuriInstFail()
		}
		return uc3SuriInstOK()
	})
	if err := w.configureSuricataService("eth0"); err == nil {
		t.Fatalf("expected error when daemon-reload fails")
	}
}

// ----------------------------------------------------------------------------
// startSuricataService: start-failure branch, and immediate-active success.
// (The 60x2s wait loop failure branch is intentionally NOT exercised.)
// ----------------------------------------------------------------------------

func TestUc3SuriInstStartServiceStartFails(t *testing.T) {
	w := uc3SuriInstAgent()
	uc3SuriInstSwap(t, func(name string, args ...string) *exec.Cmd {
		if name == "systemctl" && len(args) > 0 && args[0] == "start" {
			return uc3SuriInstFail()
		}
		return uc3SuriInstOK()
	})
	if err := w.startSuricataService(); err == nil {
		t.Fatalf("expected error when systemctl start fails")
	}
}

func TestUc3SuriInstStartServiceActiveImmediately(t *testing.T) {
	w := uc3SuriInstAgent()
	// start succeeds and is-active succeeds on the first poll -> returns fast.
	uc3SuriInstAllOK(t)
	if err := w.startSuricataService(); err != nil {
		t.Fatalf("expected success when service is active immediately, got %v", err)
	}
}

// ----------------------------------------------------------------------------
// verifySuricataInstallation: service-not-running branch (fast, no sleep).
// ----------------------------------------------------------------------------

func TestUc3SuriInstVerifyServiceNotRunning(t *testing.T) {
	w := &WebSocketAgent{}
	uc3SuriInstAllFail(t) // `systemctl is-active` fails -> returns before the sleep
	if err := w.verifySuricataInstallation(); err == nil {
		t.Fatalf("expected error when service is not running")
	}
}
