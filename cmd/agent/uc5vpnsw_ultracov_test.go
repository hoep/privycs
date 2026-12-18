package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Coverage tests for cmd/agent/vpn_software_commands.go
//
// Strategy: the file relies on the package-level swappable primitive
// `runCommand` and `writeFileWithSudo`, plus PATH-based lookups
// (detectPackageManager / findBinary use exec.LookPath). We drive all
// exec/file paths deterministically by swapping runCommand/writeFileWithSudo
// and by pointing PATH at a temp dir populated with fake (never-executed)
// binaries.
//
// HARD RULE: process-global var swaps => never t.Parallel(); always restore
// via t.Cleanup.
// ---------------------------------------------------------------------------

// Uc5VpnSwMkExec creates an empty executable file named `name` inside dir.
// findBinary / exec.LookPath only inspect the mode bits — the file is never run.
func Uc5VpnSwMkExec(t *testing.T, dir, name string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write fake bin %s: %v", name, err)
	}
}

// Uc5VpnSwPathDir returns a fresh temp dir and points PATH exclusively at it
// (t.Setenv restores automatically). Callers add fake binaries as needed.
func Uc5VpnSwPathDir(t *testing.T, bins ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, b := range bins {
		Uc5VpnSwMkExec(t, dir, b)
	}
	t.Setenv("PATH", dir)
	return dir
}

// Uc5VpnSwSetRun swaps runCommand for the duration of the test.
func Uc5VpnSwSetRun(t *testing.T, fn func(name string, args ...string) (string, error)) {
	t.Helper()
	orig := runCommand
	t.Cleanup(func() { runCommand = orig })
	runCommand = fn
}

// Uc5VpnSwSetWrite swaps writeFileWithSudo for the duration of the test.
func Uc5VpnSwSetWrite(t *testing.T, fn func(path string, data []byte, perm os.FileMode) error) {
	t.Helper()
	orig := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = orig })
	writeFileWithSudo = fn
}

// Uc5VpnSwOK is a runCommand mock that succeeds for everything, returning a
// sensible canned output based on the command so status parsers see data.
func Uc5VpnSwOK(name string, args ...string) (string, error) {
	base := filepath.Base(name)
	switch {
	case base == "systemd-detect-virt":
		return "none\n", nil
	case base == "lsmod":
		return "Module Size Used\nwireguard 100 0\namneziawg 90 0\n", nil
	case base == "systemctl":
		if len(args) > 0 && args[0] == "is-enabled" {
			return "enabled\n", nil
		}
		if len(args) > 0 && args[0] == "is-active" {
			return "active\n", nil
		}
		if len(args) > 0 && args[0] == "list-unit-files" {
			// echo the requested unit back so unitExists() is satisfied
			if len(args) > 1 {
				return args[1] + " enabled\n", nil
			}
		}
		return "", nil
	case base == "uname":
		return "6.1.0-test-amd64\n", nil
	case strings.Contains(strings.Join(args, " "), "--version"):
		return base + " v1.2.3\n", nil
	default:
		return "", nil
	}
}

// ---- findBinary ----------------------------------------------------------

func TestUc5VpnSwFindBinary(t *testing.T) {
	dir := Uc5VpnSwPathDir(t, "uc5fakebin")
	if got := findBinary("uc5fakebin"); got == "" {
		t.Fatalf("expected findBinary to locate uc5fakebin in PATH")
	}
	_ = dir
	if got := findBinary("uc5definitely-absent-xyz"); got != "" {
		t.Fatalf("expected empty for missing binary, got %q", got)
	}
}

func TestUc5VpnSwFindBinarySearchPaths(t *testing.T) {
	// Empty PATH forces the binarySearchPaths fallback; a nonexistent name
	// exercises the final empty return.
	t.Setenv("PATH", "")
	if got := findBinary("uc5nope-nope"); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

// ---- status functions ----------------------------------------------------

func TestUc5VpnSwWireGuardStatus(t *testing.T) {
	Uc5VpnSwPathDir(t, "wg", "wg-quick")
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	st := getWireGuardStatus()
	if st["installed"] != true || st["tools"] != true {
		t.Fatalf("wireguard status not installed: %#v", st)
	}
	if st["kernel_module"] != true {
		t.Fatalf("expected kernel_module true from lsmod: %#v", st)
	}
	if _, ok := st["version"]; !ok {
		t.Fatalf("expected version set: %#v", st)
	}
}

func TestUc5VpnSwAmneziaWGStatus(t *testing.T) {
	Uc5VpnSwPathDir(t, "awg", "awg-quick")
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	st := getAmneziaWGStatus()
	if st["installed"] != true || st["kernel_module"] != true {
		t.Fatalf("amneziawg status wrong: %#v", st)
	}
}

func TestUc5VpnSwOpenVPNStatus(t *testing.T) {
	Uc5VpnSwPathDir(t, "openvpn", "easyrsa")
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	st := getOpenVPNStatus()
	if st["installed"] != true || st["easyrsa"] != true {
		t.Fatalf("openvpn status wrong: %#v", st)
	}
	if st["service_enabled"] != true || st["service_running"] != true {
		t.Fatalf("expected service enabled/running: %#v", st)
	}
}

func TestUc5VpnSwOpenVPNStatusTemplateOnly(t *testing.T) {
	// openvpn installed but `is-enabled openvpn` errors (template-only host):
	// installed => treated as enabled.
	Uc5VpnSwPathDir(t, "openvpn")
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		if filepath.Base(name) == "systemctl" {
			return "", errors.New("no such unit")
		}
		if strings.Contains(strings.Join(args, " "), "--version") {
			return "OpenVPN 2.6\nother\n", nil
		}
		return "", nil
	})
	st := getOpenVPNStatus()
	if st["service_enabled"] != true {
		t.Fatalf("expected installed=>enabled fallback: %#v", st)
	}
}

func TestUc5VpnSwStrongSwanStatus(t *testing.T) {
	Uc5VpnSwPathDir(t, "ipsec", "swanctl", "charon-systemd")
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	st := getStrongSwanStatus()
	if st["installed"] != true || st["core"] != true || st["swanctl"] != true || st["charon"] != true {
		t.Fatalf("strongswan status wrong: %#v", st)
	}
	if st["service_enabled"] != true || st["service_running"] != true {
		t.Fatalf("expected service enabled/running: %#v", st)
	}
}

func TestUc5VpnSwStrongSwanStatusSwanctlVersionFallback(t *testing.T) {
	// Only swanctl present (no ipsec) => version falls back to swanctl --version.
	Uc5VpnSwPathDir(t, "swanctl")
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	st := getStrongSwanStatus()
	if st["swanctl"] != true {
		t.Fatalf("expected swanctl true: %#v", st)
	}
	if _, ok := st["version"]; !ok {
		t.Fatalf("expected swanctl version fallback: %#v", st)
	}
}

// Without the legacy `ipsec` starter (Debian 13, RHEL) the core is still
// installed when swanctl/charon are -- they depend on it.
func TestStrongSwanStatusCoreWithoutIpsecStarter(t *testing.T) {
	Uc5VpnSwPathDir(t, "swanctl", "charon-systemd")
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	st := getStrongSwanStatus()
	if st["core"] != true || st["swanctl"] != true || st["charon"] != true {
		t.Fatalf("core must be reported with swanctl+charon: %#v", st)
	}
}

// ---- command dispatchers -------------------------------------------------

func TestUc5VpnSwStatusCommand(t *testing.T) {
	Uc5VpnSwPathDir(t, "wg")
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	w := &WebSocketAgent{}
	res := w.vpnSoftwareStatusCommand(map[string]interface{}{})
	if !res.Success {
		t.Fatalf("expected success")
	}
	m, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map result")
	}
	for _, k := range []string{"wireguard", "amneziawg", "openvpn", "strongswan", "is_container"} {
		if _, ok := m[k]; !ok {
			t.Fatalf("missing status key %q: %#v", k, m)
		}
	}
}

func TestUc5VpnSwInstallCommandDispatch(t *testing.T) {
	// Unsupported package manager path keeps every installer fast & deterministic.
	t.Setenv("PATH", "")
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	w := &WebSocketAgent{}
	for _, sw := range []string{"wireguard", "amneziawg", "openvpn", "strongswan"} {
		res := w.vpnSoftwareInstallCommand(map[string]interface{}{"software": sw})
		if res == nil {
			t.Fatalf("nil result for %s", sw)
		}
	}
	if res := w.vpnSoftwareInstallCommand(map[string]interface{}{"software": "bogus"}); res.Success {
		t.Fatalf("expected failure for unknown software")
	}
}

func TestUc5VpnSwEnableCommand(t *testing.T) {
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	w := &WebSocketAgent{}

	// per-interface messages (no service action)
	for _, sw := range []string{"wireguard", "amneziawg"} {
		if res := w.vpnSoftwareEnableCommand(map[string]interface{}{"software": sw}); !res.Success {
			t.Fatalf("expected success for %s enable", sw)
		}
	}
	// openvpn: unit exists (mock echoes unit) => runs systemctl enable
	if res := w.vpnSoftwareEnableCommand(map[string]interface{}{"software": "openvpn"}); !res.Success {
		t.Fatalf("expected openvpn enable success")
	}
	// strongswan
	if res := w.vpnSoftwareEnableCommand(map[string]interface{}{"software": "strongswan"}); !res.Success {
		t.Fatalf("expected strongswan enable success")
	}
	// unknown
	if res := w.vpnSoftwareEnableCommand(map[string]interface{}{"software": "nope"}); res.Success {
		t.Fatalf("expected unknown enable failure")
	}
}

func TestUc5VpnSwEnableCommandOpenVPNTemplateOnly(t *testing.T) {
	// unitExists("openvpn") false => "nothing global to enable" success branch.
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		if len(args) > 0 && args[0] == "list-unit-files" {
			return "0 unit files listed.\n", nil
		}
		return "", nil
	})
	w := &WebSocketAgent{}
	res := w.vpnSoftwareEnableCommand(map[string]interface{}{"software": "openvpn"})
	if !res.Success {
		t.Fatalf("expected template-only success")
	}
}

func TestUc5VpnSwEnableCommandServiceError(t *testing.T) {
	// strongswan enable where systemctl enable --now fails.
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		if len(args) > 0 && args[0] == "list-unit-files" {
			return "strongswan.service enabled\n", nil
		}
		if len(args) > 0 && args[0] == "enable" {
			return "boom", errors.New("enable failed")
		}
		return "", nil
	})
	w := &WebSocketAgent{}
	res := w.vpnSoftwareEnableCommand(map[string]interface{}{"software": "strongswan"})
	if res.Success {
		t.Fatalf("expected enable failure to surface")
	}
}

func TestUc5VpnSwDisableCommand(t *testing.T) {
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	w := &WebSocketAgent{}
	for _, sw := range []string{"wireguard", "amneziawg", "openvpn", "strongswan"} {
		if res := w.vpnSoftwareDisableCommand(map[string]interface{}{"software": sw}); !res.Success {
			t.Fatalf("expected disable success for %s", sw)
		}
	}
	if res := w.vpnSoftwareDisableCommand(map[string]interface{}{"software": "nope"}); res.Success {
		t.Fatalf("expected unknown disable failure")
	}
}

func TestUc5VpnSwDisableCommandOpenVPNTemplateOnly(t *testing.T) {
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		if len(args) > 0 && args[0] == "list-unit-files" {
			return "0 unit files listed.\n", nil
		}
		return "", nil
	})
	w := &WebSocketAgent{}
	if res := w.vpnSoftwareDisableCommand(map[string]interface{}{"software": "openvpn"}); !res.Success {
		t.Fatalf("expected template-only disable success")
	}
}

func TestUc5VpnSwDisableCommandServiceError(t *testing.T) {
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		if len(args) > 0 && args[0] == "list-unit-files" {
			return "openvpn.service enabled\n", nil
		}
		if len(args) > 0 && args[0] == "disable" {
			return "boom", errors.New("disable failed")
		}
		return "", nil
	})
	w := &WebSocketAgent{}
	if res := w.vpnSoftwareDisableCommand(map[string]interface{}{"software": "openvpn"}); res.Success {
		t.Fatalf("expected disable failure to surface")
	}
}

// ---- installers: APT path ------------------------------------------------

func TestUc5VpnSwInstallWireGuardAPT(t *testing.T) {
	Uc5VpnSwPathDir(t, "apt")
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	res := installWireGuard(map[string]interface{}{"kernelModule": true, "tools": true})
	if !res.Success {
		t.Fatalf("expected apt wireguard install success: %#v", res)
	}
}

func TestUc5VpnSwInstallWireGuardAPTUpdateFail(t *testing.T) {
	Uc5VpnSwPathDir(t, "apt")
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		if filepath.Base(name) == "systemd-detect-virt" {
			return "none", nil
		}
		if filepath.Base(name) == "apt-get" && len(args) > 0 && args[0] == "update" {
			return "err", errors.New("update failed")
		}
		return "", nil
	})
	res := installWireGuard(map[string]interface{}{})
	if res.Success {
		t.Fatalf("expected apt update failure to fail install")
	}
}

func TestUc5VpnSwInstallWireGuardContainer(t *testing.T) {
	// Container detected => kernel module skipped, tools only.
	Uc5VpnSwPathDir(t, "apt")
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		if filepath.Base(name) == "systemd-detect-virt" {
			return "lxc\n", nil
		}
		return "", nil
	})
	res := installWireGuard(map[string]interface{}{"kernelModule": true, "tools": true})
	if !res.Success {
		t.Fatalf("expected container install success: %#v", res)
	}
}

func TestUc5VpnSwInstallWireGuardDNF(t *testing.T) {
	Uc5VpnSwPathDir(t, "dnf")
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	res := installWireGuard(map[string]interface{}{"kernelModule": true, "tools": true})
	if !res.Success {
		t.Fatalf("expected dnf wireguard install success: %#v", res)
	}
}

func TestUc5VpnSwInstallWireGuardUnsupported(t *testing.T) {
	t.Setenv("PATH", "")
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	res := installWireGuard(map[string]interface{}{})
	if res.Success {
		t.Fatalf("expected unsupported pm failure")
	}
}

func TestUc5VpnSwInstallOpenVPN(t *testing.T) {
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)

	Uc5VpnSwPathDir(t, "apt")
	if res := installOpenVPN(map[string]interface{}{"server": true, "easyrsa": true}); !res.Success {
		t.Fatalf("expected apt openvpn install success")
	}

	Uc5VpnSwPathDir(t, "dnf")
	if res := installOpenVPN(map[string]interface{}{}); !res.Success {
		t.Fatalf("expected dnf openvpn install success")
	}

	t.Setenv("PATH", "")
	if res := installOpenVPN(map[string]interface{}{}); res.Success {
		t.Fatalf("expected unsupported openvpn failure")
	}
}

func TestUc5VpnSwInstallOpenVPNAPTUpdateFail(t *testing.T) {
	Uc5VpnSwPathDir(t, "apt")
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		if filepath.Base(name) == "apt-get" && len(args) > 0 && args[0] == "update" {
			return "", errors.New("nope")
		}
		return "", nil
	})
	if res := installOpenVPN(map[string]interface{}{}); res.Success {
		t.Fatalf("expected apt update failure")
	}
}

func TestUc5VpnSwInstallStrongSwan(t *testing.T) {
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	Uc5VpnSwSetWrite(t, func(string, []byte, os.FileMode) error { return nil })

	Uc5VpnSwPathDir(t, "apt")
	if res := installStrongSwan(map[string]interface{}{"core": true, "swanctl": true, "charon": true}); !res.Success {
		t.Fatalf("expected apt strongswan install success")
	}

	Uc5VpnSwPathDir(t, "dnf")
	if res := installStrongSwan(map[string]interface{}{}); !res.Success {
		t.Fatalf("expected dnf strongswan install success")
	}

	t.Setenv("PATH", "")
	if res := installStrongSwan(map[string]interface{}{}); res.Success {
		t.Fatalf("expected unsupported strongswan failure")
	}
}

func TestUc5VpnSwInstallStrongSwanAPTInstallFail(t *testing.T) {
	Uc5VpnSwPathDir(t, "apt")
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		if filepath.Base(name) == "apt-get" && len(args) > 0 && args[0] == "install" {
			return "", errors.New("boom")
		}
		return "", nil
	})
	if res := installStrongSwan(map[string]interface{}{}); res.Success {
		t.Fatalf("expected apt install failure")
	}
}

// ---- installAmneziaWG (top-level) ---------------------------------------

func TestUc5VpnSwInstallAmneziaWGAPT(t *testing.T) {
	Uc5VpnSwPathDir(t, "apt")
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	Uc5VpnSwSetWrite(t, func(string, []byte, os.FileMode) error { return nil })
	res := installAmneziaWG(map[string]interface{}{"tools": true, "kernelModule": true})
	if !res.Success {
		t.Fatalf("expected apt amneziawg install success: %#v", res)
	}
}

func TestUc5VpnSwInstallAmneziaWGContainer(t *testing.T) {
	Uc5VpnSwPathDir(t, "apt")
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		if filepath.Base(name) == "systemd-detect-virt" {
			return "docker\n", nil
		}
		return "", nil
	})
	Uc5VpnSwSetWrite(t, func(string, []byte, os.FileMode) error { return nil })
	res := installAmneziaWG(map[string]interface{}{"tools": true, "kernelModule": true})
	if !res.Success {
		t.Fatalf("expected container amneziawg install success: %#v", res)
	}
}

func TestUc5VpnSwInstallAmneziaWGDNF(t *testing.T) {
	Uc5VpnSwPathDir(t, "dnf")
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	Uc5VpnSwSetWrite(t, func(string, []byte, os.FileMode) error { return nil })
	res := installAmneziaWG(map[string]interface{}{"tools": true, "kernelModule": true})
	if !res.Success {
		t.Fatalf("expected dnf amneziawg install success: %#v", res)
	}
}

func TestUc5VpnSwInstallAmneziaWGDNFEL10(t *testing.T) {
	// rpm -E %rhel returns 10 => centos-stream chroot branch.
	Uc5VpnSwPathDir(t, "dnf")
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		base := filepath.Base(name)
		if base == "rpm" && len(args) >= 2 && args[0] == "-E" {
			return "10\n", nil
		}
		if base == "uname" {
			return "x86_64\n", nil
		}
		return "", nil
	})
	Uc5VpnSwSetWrite(t, func(string, []byte, os.FileMode) error { return nil })
	res := installAmneziaWG(map[string]interface{}{"tools": true, "kernelModule": true})
	if !res.Success {
		t.Fatalf("expected EL10 amneziawg install success: %#v", res)
	}
}

func TestUc5VpnSwInstallAmneziaWGDNFInstallFail(t *testing.T) {
	Uc5VpnSwPathDir(t, "dnf")
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		base := filepath.Base(name)
		// Fail the FINAL package install (amneziawg-dkms/tools), not the setup steps.
		if base == "dnf" && len(args) >= 2 && args[0] == "install" {
			for _, a := range args {
				if strings.HasPrefix(a, "amneziawg-") {
					return "err", errors.New("pkg fail")
				}
			}
		}
		return "", nil
	})
	Uc5VpnSwSetWrite(t, func(string, []byte, os.FileMode) error { return nil })
	res := installAmneziaWG(map[string]interface{}{"tools": true, "kernelModule": true})
	if res.Success {
		t.Fatalf("expected dnf amneziawg package failure")
	}
}

func TestUc5VpnSwInstallAmneziaWGUnsupported(t *testing.T) {
	t.Setenv("PATH", "")
	Uc5VpnSwSetRun(t, func(string, ...string) (string, error) { return "", nil })
	res := installAmneziaWG(map[string]interface{}{})
	if res.Success {
		t.Fatalf("expected unsupported amneziawg failure")
	}
}

// ---- installAmneziaWGDebian (direct) ------------------------------------

func TestUc5VpnSwInstallAmneziaWGDebianSuccess(t *testing.T) {
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	Uc5VpnSwSetWrite(t, func(string, []byte, os.FileMode) error { return nil })
	var out strings.Builder
	res := installAmneziaWGDebian(&out, true, true, false)
	if res != nil {
		t.Fatalf("expected nil (success), got %#v", res)
	}
}

func TestUc5VpnSwInstallAmneziaWGDebianContainer(t *testing.T) {
	// container => header install skipped
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	Uc5VpnSwSetWrite(t, func(string, []byte, os.FileMode) error { return nil })
	var out strings.Builder
	if res := installAmneziaWGDebian(&out, true, true, true); res != nil {
		t.Fatalf("expected success in container, got %#v", res)
	}
}

func TestUc5VpnSwInstallAmneziaWGDebianUpdateFail(t *testing.T) {
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		if filepath.Base(name) == "apt-get" && len(args) > 0 && args[0] == "update" {
			return "", errors.New("update fail")
		}
		return "", nil
	})
	var out strings.Builder
	res := installAmneziaWGDebian(&out, false, true, true)
	if res == nil || res.Success {
		t.Fatalf("expected update failure")
	}
}

func TestUc5VpnSwInstallAmneziaWGDebianPrereqFail(t *testing.T) {
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		if filepath.Base(name) == "apt-get" && len(args) > 1 && args[0] == "install" {
			// prerequisite install (gnupg2 curl) fails
			for _, a := range args {
				if a == "gnupg2" {
					return "", errors.New("prereq fail")
				}
			}
		}
		return "", nil
	})
	var out strings.Builder
	res := installAmneziaWGDebian(&out, false, true, true)
	if res == nil || res.Success {
		t.Fatalf("expected prereq failure")
	}
}

func TestUc5VpnSwInstallAmneziaWGDebianHeaderRetry(t *testing.T) {
	// First header install fails, retry succeeds after apt-get update.
	calls := 0
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		if filepath.Base(name) == "apt-get" && len(args) > 1 && args[0] == "install" {
			for _, a := range args {
				if strings.HasPrefix(a, "linux-headers-") || strings.HasPrefix(a, "proxmox-headers-") {
					calls++
					if calls == 1 {
						return "", errors.New("headers missing")
					}
					return "", nil
				}
			}
		}
		if filepath.Base(name) == "uname" {
			return "6.1.0-test-amd64\n", nil
		}
		return "", nil
	})
	Uc5VpnSwSetWrite(t, func(string, []byte, os.FileMode) error { return nil })
	var out strings.Builder
	if res := installAmneziaWGDebian(&out, true, true, false); res != nil {
		t.Fatalf("expected header retry success, got %#v", res)
	}
}

func TestUc5VpnSwInstallAmneziaWGDebianHeaderRetryFail(t *testing.T) {
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		if filepath.Base(name) == "apt-get" && len(args) > 1 && args[0] == "install" {
			for _, a := range args {
				if strings.HasPrefix(a, "linux-headers-") {
					return "", errors.New("headers missing")
				}
			}
		}
		if filepath.Base(name) == "uname" {
			return "6.1.0-test-amd64\n", nil
		}
		return "", nil
	})
	var out strings.Builder
	res := installAmneziaWGDebian(&out, true, true, false)
	if res == nil || res.Success {
		t.Fatalf("expected header retry failure")
	}
}

func TestUc5VpnSwInstallAmneziaWGDebianKeyFail(t *testing.T) {
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		if filepath.Base(name) == "bash" {
			return "", errors.New("gpg fail")
		}
		return "", nil
	})
	Uc5VpnSwSetWrite(t, func(string, []byte, os.FileMode) error { return nil })
	var out strings.Builder
	res := installAmneziaWGDebian(&out, false, true, true)
	if res == nil || res.Success {
		t.Fatalf("expected key fetch failure")
	}
}

func TestUc5VpnSwInstallAmneziaWGDebianListWriteFail(t *testing.T) {
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	Uc5VpnSwSetWrite(t, func(path string, _ []byte, _ os.FileMode) error {
		if strings.HasSuffix(path, "amnezia.list") {
			return errors.New("write fail")
		}
		return nil
	})
	var out strings.Builder
	res := installAmneziaWGDebian(&out, false, true, true)
	if res == nil || res.Success {
		t.Fatalf("expected list write failure")
	}
}

func TestUc5VpnSwInstallAmneziaWGDebianFinalUpdateFail(t *testing.T) {
	// Second apt-get update (against the PPA) fails.
	calls := 0
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		if filepath.Base(name) == "apt-get" && len(args) > 0 && args[0] == "update" {
			calls++
			if calls >= 2 {
				return "", errors.New("ppa update fail")
			}
		}
		return "", nil
	})
	Uc5VpnSwSetWrite(t, func(string, []byte, os.FileMode) error { return nil })
	var out strings.Builder
	res := installAmneziaWGDebian(&out, false, true, true)
	if res == nil || res.Success {
		t.Fatalf("expected ppa update failure")
	}
}

func TestUc5VpnSwInstallAmneziaWGDebianNothingSelected(t *testing.T) {
	Uc5VpnSwSetRun(t, Uc5VpnSwOK)
	Uc5VpnSwSetWrite(t, func(string, []byte, os.FileMode) error { return nil })
	var out strings.Builder
	res := installAmneziaWGDebian(&out, false, false, true)
	if res == nil || res.Success {
		t.Fatalf("expected 'nothing to install' failure")
	}
}

func TestUc5VpnSwInstallAmneziaWGDebianFinalInstallFail(t *testing.T) {
	Uc5VpnSwSetRun(t, func(name string, args ...string) (string, error) {
		if filepath.Base(name) == "apt-get" && len(args) > 1 && args[0] == "install" {
			for _, a := range args {
				if strings.HasPrefix(a, "amneziawg-") {
					return "", errors.New("dkms build fail")
				}
			}
		}
		return "", nil
	})
	Uc5VpnSwSetWrite(t, func(string, []byte, os.FileMode) error { return nil })
	var out strings.Builder
	res := installAmneziaWGDebian(&out, true, true, true)
	if res == nil || res.Success {
		t.Fatalf("expected final package install failure")
	}
}

// ---- small helpers -------------------------------------------------------

func TestUc5VpnSwRuntimeUname(t *testing.T) {
	Uc5VpnSwSetRun(t, func(string, ...string) (string, error) { return "6.1.0-test\n", nil })
	if got := runtimeUname(); got != "6.1.0-test\n" {
		t.Fatalf("unexpected uname %q", got)
	}
	Uc5VpnSwSetRun(t, func(string, ...string) (string, error) { return "", errors.New("x") })
	if got := runtimeUname(); got != "" {
		t.Fatalf("expected empty on error, got %q", got)
	}
}

func TestUc5VpnSwKernelHeadersErrorHint(t *testing.T) {
	cause := errors.New("exit 100")
	pve := kernelHeadersErrorHint("6.8.0-1-pve", "proxmox-headers-6.8.0-1-pve", cause)
	if !strings.Contains(pve, "Proxmox") {
		t.Fatalf("expected proxmox hint: %q", pve)
	}
	cloud := kernelHeadersErrorHint("6.1.0-cloud-amd64", "linux-headers-6.1.0-cloud-amd64", cause)
	if !strings.Contains(cloud, "cloud") {
		t.Fatalf("expected cloud hint: %q", cloud)
	}
	def := kernelHeadersErrorHint("6.1.0-amd64", "linux-headers-6.1.0-amd64", cause)
	if !strings.Contains(def, "Align the running kernel") {
		t.Fatalf("expected default hint: %q", def)
	}
}
