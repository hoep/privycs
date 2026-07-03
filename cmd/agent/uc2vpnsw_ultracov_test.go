package main

import (
	"os"
	"strings"
	"testing"
)

// Tests for cmd/agent/vpn_software_commands.go.
//
// These exercise functions that shell out (via the swappable runCommand var)
// or touch privileged files (via writeFileWithSudo). All globals are restored
// through t.Cleanup and no test uses t.Parallel (swapping process-global vars
// is inherently racy under parallelism).

// uc2VpnSwSwapRun swaps runCommand for the duration of the test.
func uc2VpnSwSwapRun(t *testing.T, fn func(name string, args ...string) (string, error)) {
	t.Helper()
	orig := runCommand
	t.Cleanup(func() { runCommand = orig })
	runCommand = fn
}

// uc2VpnSwSwapWrite swaps writeFileWithSudo for the duration of the test.
func uc2VpnSwSwapWrite(t *testing.T, fn func(path string, data []byte, perm os.FileMode) error) {
	t.Helper()
	orig := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = orig })
	writeFileWithSudo = fn
}

// uc2VpnSwOK is a runCommand replacement that succeeds for everything.
func uc2VpnSwOK(_ string, _ ...string) (string, error) { return "ok", nil }

// -------------------------------------------------------------------------
// findBinary
// -------------------------------------------------------------------------

func TestUc2VpnSwFindBinary(t *testing.T) {
	// "sh" is present on every Linux host used for the build/test env.
	if got := findBinary("sh"); got == "" {
		t.Fatalf("findBinary(sh) = empty, expected a resolved path")
	}
	if got := findBinary("privycs-no-such-binary-xyz-123"); got != "" {
		t.Fatalf("findBinary(nonexistent) = %q, expected empty", got)
	}
}

// -------------------------------------------------------------------------
// get*Status parsers (kernel module + service flags via lsmod / systemctl)
// -------------------------------------------------------------------------

func TestUc2VpnSwWireGuardStatusKernelModule(t *testing.T) {
	uc2VpnSwSwapRun(t, func(name string, args ...string) (string, error) {
		if name == "lsmod" {
			return "Module Size Used\nwireguard 94208 0\n", nil
		}
		return "wireguard-tools v1.0.20210914\n", nil
	})
	st := getWireGuardStatus()
	if st["kernel_module"] != true {
		t.Fatalf("kernel_module = %v, expected true (lsmod contained wireguard)", st["kernel_module"])
	}
	// Sanity: the canonical keys are always present.
	for _, k := range []string{"status", "installed", "tools", "service_enabled", "service_running"} {
		if _, ok := st[k]; !ok {
			t.Fatalf("missing key %q in wireguard status", k)
		}
	}
}

func TestUc2VpnSwWireGuardStatusNoKernelModule(t *testing.T) {
	uc2VpnSwSwapRun(t, func(name string, args ...string) (string, error) {
		if name == "lsmod" {
			return "Module Size Used\n", nil // no wireguard line
		}
		return "", nil
	})
	st := getWireGuardStatus()
	if st["kernel_module"] != false {
		t.Fatalf("kernel_module = %v, expected false", st["kernel_module"])
	}
}

func TestUc2VpnSwAmneziaWGStatusKernelModule(t *testing.T) {
	uc2VpnSwSwapRun(t, func(name string, args ...string) (string, error) {
		if name == "lsmod" {
			return "amneziawg 200704 0\n", nil
		}
		return "amneziawg-tools\n", nil
	})
	st := getAmneziaWGStatus()
	if st["kernel_module"] != true {
		t.Fatalf("amneziawg kernel_module = %v, expected true", st["kernel_module"])
	}

	// And the negative case (lsmod errors -> module stays false).
	uc2VpnSwSwapRun(t, func(name string, args ...string) (string, error) {
		if name == "lsmod" {
			return "", os.ErrNotExist
		}
		return "", nil
	})
	st2 := getAmneziaWGStatus()
	if st2["kernel_module"] != false {
		t.Fatalf("amneziawg kernel_module = %v, expected false on lsmod error", st2["kernel_module"])
	}
}

func TestUc2VpnSwOpenVPNStatusServiceFlags(t *testing.T) {
	uc2VpnSwSwapRun(t, func(name string, args ...string) (string, error) {
		if name == "systemctl" && len(args) > 0 {
			switch args[0] {
			case "is-enabled":
				return "enabled\n", nil
			case "is-active":
				return "active\n", nil
			}
		}
		return "OpenVPN 2.6.3 x86_64-pc-linux-gnu\n", nil
	})
	st := getOpenVPNStatus()
	if st["service_enabled"] != true {
		t.Fatalf("openvpn service_enabled = %v, expected true", st["service_enabled"])
	}
	if st["service_running"] != true {
		t.Fatalf("openvpn service_running = %v, expected true", st["service_running"])
	}
	for _, k := range []string{"status", "installed", "server", "easyrsa"} {
		if _, ok := st[k]; !ok {
			t.Fatalf("missing key %q in openvpn status", k)
		}
	}
}

func TestUc2VpnSwStrongSwanStatusServiceFlags(t *testing.T) {
	uc2VpnSwSwapRun(t, func(name string, args ...string) (string, error) {
		if name == "systemctl" && len(args) > 0 {
			switch args[0] {
			case "is-enabled":
				return "enabled\n", nil
			case "is-active":
				return "active\n", nil
			}
		}
		return "strongSwan 5.9.8\n", nil
	})
	st := getStrongSwanStatus()
	if st["service_enabled"] != true {
		t.Fatalf("strongswan service_enabled = %v, expected true", st["service_enabled"])
	}
	if st["service_running"] != true {
		t.Fatalf("strongswan service_running = %v, expected true", st["service_running"])
	}
	for _, k := range []string{"status", "installed", "core", "swanctl", "charon"} {
		if _, ok := st[k]; !ok {
			t.Fatalf("missing key %q in strongswan status", k)
		}
	}
}

// -------------------------------------------------------------------------
// vpnSoftwareStatusCommand (aggregates all four + is_container)
// -------------------------------------------------------------------------

func TestUc2VpnSwStatusCommand(t *testing.T) {
	uc2VpnSwSwapRun(t, func(name string, args ...string) (string, error) {
		if name == "systemd-detect-virt" {
			return "none\n", nil // bare metal -> is_container false
		}
		return "", nil
	})
	w := &WebSocketAgent{}
	res := w.vpnSoftwareStatusCommand(nil)
	if !res.Success {
		t.Fatalf("status command Success = false, expected true")
	}
	m, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("Result is not a map: %T", res.Result)
	}
	for _, k := range []string{"wireguard", "amneziawg", "openvpn", "strongswan", "is_container"} {
		if _, ok := m[k]; !ok {
			t.Fatalf("status result missing key %q", k)
		}
	}
	if m["is_container"] != false {
		t.Fatalf("is_container = %v, expected false (systemd-detect-virt reported none)", m["is_container"])
	}
}

// -------------------------------------------------------------------------
// vpnSoftwareInstallCommand dispatch
// -------------------------------------------------------------------------

func TestUc2VpnSwInstallCommandUnknown(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.vpnSoftwareInstallCommand(map[string]interface{}{"software": "not-a-vpn"})
	if res.Success {
		t.Fatalf("install of unknown software Success = true, expected false")
	}
	if !strings.Contains(res.Error, "Unknown software") {
		t.Fatalf("Error = %q, expected to mention Unknown software", res.Error)
	}
}

// -------------------------------------------------------------------------
// vpnSoftwareEnableCommand / vpnSoftwareDisableCommand
// -------------------------------------------------------------------------

func TestUc2VpnSwEnablePerInterfaceAndUnknown(t *testing.T) {
	w := &WebSocketAgent{}

	for _, sw := range []string{"wireguard", "amneziawg"} {
		res := w.vpnSoftwareEnableCommand(map[string]interface{}{"software": sw})
		if !res.Success {
			t.Fatalf("enable %s Success = false, expected true (per-interface)", sw)
		}
	}

	res := w.vpnSoftwareEnableCommand(map[string]interface{}{"software": "bogus"})
	if res.Success || !strings.Contains(res.Error, "Unknown software") {
		t.Fatalf("enable bogus = %+v, expected Unknown software failure", res)
	}
}

func TestUc2VpnSwEnableOpenVPNNoGlobalUnit(t *testing.T) {
	// list-unit-files returns nothing -> unitExists("openvpn") false -> per-interface success.
	uc2VpnSwSwapRun(t, func(name string, args ...string) (string, error) {
		if len(args) > 0 && args[0] == "list-unit-files" {
			return "0 unit files listed.\n", nil
		}
		return "ok", nil
	})
	w := &WebSocketAgent{}
	res := w.vpnSoftwareEnableCommand(map[string]interface{}{"software": "openvpn"})
	if !res.Success {
		t.Fatalf("enable openvpn (no global unit) Success = false, expected true")
	}
	m := res.Result.(map[string]interface{})
	if !strings.Contains(m["message"].(string), "per-interface") {
		t.Fatalf("message = %q, expected per-interface note", m["message"])
	}
}

func TestUc2VpnSwEnableOpenVPNGlobalUnitSuccess(t *testing.T) {
	// list-unit-files echoes the unit -> unitExists true -> enable runs and succeeds.
	uc2VpnSwSwapRun(t, func(name string, args ...string) (string, error) {
		if len(args) > 1 && args[0] == "list-unit-files" {
			return args[1], nil // "openvpn.service"
		}
		return "enabled", nil
	})
	w := &WebSocketAgent{}
	res := w.vpnSoftwareEnableCommand(map[string]interface{}{"software": "openvpn"})
	if !res.Success {
		t.Fatalf("enable openvpn (global unit) Success = false, expected true")
	}
	m := res.Result.(map[string]interface{})
	if !strings.Contains(m["message"].(string), "enabled") {
		t.Fatalf("message = %q, expected enabled note", m["message"])
	}
}

func TestUc2VpnSwEnableOpenVPNGlobalUnitFailure(t *testing.T) {
	// unitExists true, but systemctl enable fails -> failure branch.
	uc2VpnSwSwapRun(t, func(name string, args ...string) (string, error) {
		if len(args) > 1 && args[0] == "list-unit-files" {
			return args[1], nil
		}
		if len(args) > 0 && args[0] == "enable" {
			return "job failed", os.ErrPermission
		}
		return "ok", nil
	})
	w := &WebSocketAgent{}
	res := w.vpnSoftwareEnableCommand(map[string]interface{}{"software": "openvpn"})
	if res.Success {
		t.Fatalf("enable openvpn with failing systemctl Success = true, expected false")
	}
	if !strings.Contains(res.Error, "Failed to enable") {
		t.Fatalf("Error = %q, expected Failed to enable", res.Error)
	}
}

func TestUc2VpnSwEnableStrongSwanSuccess(t *testing.T) {
	uc2VpnSwSwapRun(t, func(name string, args ...string) (string, error) {
		if len(args) > 1 && args[0] == "list-unit-files" {
			return args[1], nil // first candidate exists
		}
		return "enabled", nil
	})
	w := &WebSocketAgent{}
	res := w.vpnSoftwareEnableCommand(map[string]interface{}{"software": "strongswan"})
	if !res.Success {
		t.Fatalf("enable strongswan Success = false, expected true")
	}
}

func TestUc2VpnSwDisablePerInterfaceAndUnknown(t *testing.T) {
	w := &WebSocketAgent{}
	for _, sw := range []string{"wireguard", "amneziawg"} {
		res := w.vpnSoftwareDisableCommand(map[string]interface{}{"software": sw})
		if !res.Success {
			t.Fatalf("disable %s Success = false, expected true", sw)
		}
	}
	res := w.vpnSoftwareDisableCommand(map[string]interface{}{"software": "bogus"})
	if res.Success || !strings.Contains(res.Error, "Unknown software") {
		t.Fatalf("disable bogus = %+v, expected Unknown software failure", res)
	}
}

func TestUc2VpnSwDisableOpenVPNGlobalUnitSuccess(t *testing.T) {
	uc2VpnSwSwapRun(t, func(name string, args ...string) (string, error) {
		if len(args) > 1 && args[0] == "list-unit-files" {
			return args[1], nil
		}
		return "disabled", nil
	})
	w := &WebSocketAgent{}
	res := w.vpnSoftwareDisableCommand(map[string]interface{}{"software": "openvpn"})
	if !res.Success {
		t.Fatalf("disable openvpn (global unit) Success = false, expected true")
	}
}

func TestUc2VpnSwDisableOpenVPNGlobalUnitFailure(t *testing.T) {
	uc2VpnSwSwapRun(t, func(name string, args ...string) (string, error) {
		if len(args) > 1 && args[0] == "list-unit-files" {
			return args[1], nil
		}
		if len(args) > 0 && args[0] == "disable" {
			return "job failed", os.ErrPermission
		}
		return "ok", nil
	})
	w := &WebSocketAgent{}
	res := w.vpnSoftwareDisableCommand(map[string]interface{}{"software": "openvpn"})
	if res.Success || !strings.Contains(res.Error, "Failed to disable") {
		t.Fatalf("disable openvpn failure = %+v, expected Failed to disable", res)
	}
}

// -------------------------------------------------------------------------
// install* functions (package-manager aware: the build host determines pm)
// -------------------------------------------------------------------------

func uc2VpnSwPMSupported() bool {
	switch detectPackageManager() {
	case PackageManagerAPT, PackageManagerDNF, PackageManagerYUM:
		return true
	default:
		return false
	}
}

func TestUc2VpnSwInstallWireGuard(t *testing.T) {
	uc2VpnSwSwapRun(t, uc2VpnSwOK)
	// kernelModule=false avoids the container probe / modprobe; tools-only path.
	res := installWireGuard(map[string]interface{}{"kernelModule": false, "tools": true})
	if uc2VpnSwPMSupported() {
		if !res.Success {
			t.Fatalf("installWireGuard Success = false on supported pm, Error=%q", res.Error)
		}
	} else if res.Success {
		t.Fatalf("installWireGuard Success = true on unsupported pm, expected failure")
	}
}

func TestUc2VpnSwInstallWireGuardFailure(t *testing.T) {
	uc2VpnSwSwapRun(t, func(name string, args ...string) (string, error) {
		return "boom", os.ErrPermission
	})
	res := installWireGuard(map[string]interface{}{"kernelModule": false, "tools": true})
	if uc2VpnSwPMSupported() && res.Success {
		t.Fatalf("installWireGuard Success = true despite failing commands, expected false")
	}
}

func TestUc2VpnSwInstallOpenVPN(t *testing.T) {
	uc2VpnSwSwapRun(t, uc2VpnSwOK)
	res := installOpenVPN(map[string]interface{}{"server": true, "easyrsa": true})
	if uc2VpnSwPMSupported() {
		if !res.Success {
			t.Fatalf("installOpenVPN Success = false on supported pm, Error=%q", res.Error)
		}
	} else if res.Success {
		t.Fatalf("installOpenVPN Success = true on unsupported pm, expected failure")
	}
}

func TestUc2VpnSwInstallStrongSwan(t *testing.T) {
	uc2VpnSwSwapRun(t, uc2VpnSwOK)
	res := installStrongSwan(map[string]interface{}{"core": true, "swanctl": true, "charon": true})
	if uc2VpnSwPMSupported() {
		if !res.Success {
			t.Fatalf("installStrongSwan Success = false on supported pm, Error=%q", res.Error)
		}
	} else if res.Success {
		t.Fatalf("installStrongSwan Success = true on unsupported pm, expected failure")
	}
}

func TestUc2VpnSwInstallAmneziaWG(t *testing.T) {
	// systemd-detect-virt -> container so the kernel-module path is skipped;
	// everything else succeeds. writeFileWithSudo is stubbed to a no-op.
	uc2VpnSwSwapRun(t, func(name string, args ...string) (string, error) {
		if name == "systemd-detect-virt" {
			return "lxc\n", nil
		}
		return "ok", nil
	})
	uc2VpnSwSwapWrite(t, func(string, []byte, os.FileMode) error { return nil })
	res := installAmneziaWG(map[string]interface{}{"kernelModule": false, "tools": true})
	if uc2VpnSwPMSupported() {
		if !res.Success {
			t.Fatalf("installAmneziaWG Success = false on supported pm, Error=%q", res.Error)
		}
	} else if res.Success {
		t.Fatalf("installAmneziaWG Success = true on unsupported pm, expected failure")
	}
}

// -------------------------------------------------------------------------
// installAmneziaWGDebian (apt path, package-manager independent)
// -------------------------------------------------------------------------

func TestUc2VpnSwInstallAmneziaWGDebianSuccess(t *testing.T) {
	uc2VpnSwSwapRun(t, uc2VpnSwOK)
	uc2VpnSwSwapWrite(t, func(string, []byte, os.FileMode) error { return nil })
	var out strings.Builder
	res := installAmneziaWGDebian(&out, false /*kernelModule*/, true /*tools*/, true /*inContainer*/)
	if res != nil {
		t.Fatalf("installAmneziaWGDebian returned %+v, expected nil (success)", res)
	}
	if !strings.Contains(out.String(), "installed: amneziawg-tools") {
		t.Fatalf("output missing install confirmation: %q", out.String())
	}
}

func TestUc2VpnSwInstallAmneziaWGDebianUpdateFailure(t *testing.T) {
	uc2VpnSwSwapRun(t, func(name string, args ...string) (string, error) {
		if name == "apt-get" && len(args) > 0 && args[0] == "update" {
			return "cannot reach mirror", os.ErrPermission
		}
		return "ok", nil
	})
	uc2VpnSwSwapWrite(t, func(string, []byte, os.FileMode) error { return nil })
	var out strings.Builder
	res := installAmneziaWGDebian(&out, false, true, true)
	if res == nil || res.Success {
		t.Fatalf("expected failure result on initial apt-get update error, got %+v", res)
	}
	if !strings.Contains(res.Error, "Failed initial apt-get update") {
		t.Fatalf("Error = %q, expected initial apt-get update failure", res.Error)
	}
}

func TestUc2VpnSwInstallAmneziaWGDebianNothingToInstall(t *testing.T) {
	uc2VpnSwSwapRun(t, uc2VpnSwOK)
	uc2VpnSwSwapWrite(t, func(string, []byte, os.FileMode) error { return nil })
	var out strings.Builder
	res := installAmneziaWGDebian(&out, false /*kernelModule*/, false /*tools*/, true /*inContainer*/)
	if res == nil || res.Success {
		t.Fatalf("expected failure when neither module nor tools selected, got %+v", res)
	}
	if !strings.Contains(res.Error, "nothing to install") {
		t.Fatalf("Error = %q, expected nothing-to-install message", res.Error)
	}
}

// -------------------------------------------------------------------------
// runtimeUname
// -------------------------------------------------------------------------

func TestUc2VpnSwRuntimeUname(t *testing.T) {
	uc2VpnSwSwapRun(t, func(name string, args ...string) (string, error) {
		return "6.1.0-18-amd64\n", nil
	})
	if got := runtimeUname(); got != "6.1.0-18-amd64\n" {
		t.Fatalf("runtimeUname = %q, expected raw uname output", got)
	}

	uc2VpnSwSwapRun(t, func(name string, args ...string) (string, error) {
		return "", os.ErrNotExist
	})
	if got := runtimeUname(); got != "" {
		t.Fatalf("runtimeUname on error = %q, expected empty string", got)
	}
}

// -------------------------------------------------------------------------
// kernelHeadersErrorHint (pure, three branches)
// -------------------------------------------------------------------------

func TestUc2VpnSwKernelHeadersErrorHint(t *testing.T) {
	pve := kernelHeadersErrorHint("6.8.12-1-pve", "proxmox-headers-6.8.12-1-pve", os.ErrNotExist)
	if !strings.Contains(pve, "Proxmox") {
		t.Fatalf("pve hint = %q, expected Proxmox guidance", pve)
	}

	cloud := kernelHeadersErrorHint("6.1.0-cloud-amd64", "linux-headers-6.1.0-cloud-amd64", os.ErrNotExist)
	if !strings.Contains(cloud, "cloud") {
		t.Fatalf("cloud hint = %q, expected cloud guidance", cloud)
	}

	generic := kernelHeadersErrorHint("6.1.0-18-amd64", "linux-headers-6.1.0-18-amd64", os.ErrNotExist)
	if !strings.Contains(generic, "Align the running kernel") {
		t.Fatalf("generic hint = %q, expected generic guidance", generic)
	}
}
