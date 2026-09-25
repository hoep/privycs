package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// ============================================================================
// Coverage for cmd/agent/websocket_agent_autostart.go
//
// These tests exercise the interface-autostart command handlers and the
// systemd enumeration/start helpers by swapping the package-level
// `execCommand` var so the code hits real success/failure branches without
// touching the host's systemd or firewall. Because the swap mutates global
// state, NONE of these tests use t.Parallel(); each restores the original
// via t.Cleanup. Every top-level identifier is prefixed "Uc9Autostart".
// ============================================================================

// Uc9AutostartSwapExec swaps execCommand for the duration of the test.
func Uc9AutostartSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// Uc9AutostartTrue returns a *exec.Cmd that exits 0 with no output.
func Uc9AutostartTrue() *exec.Cmd { return exec.Command("true") }

// Uc9AutostartFalse returns a *exec.Cmd that exits 1 with no output.
func Uc9AutostartFalse() *exec.Cmd { return exec.Command("false") }

// Uc9AutostartEcho returns a *exec.Cmd that prints s verbatim (no trailing
// newline added beyond s itself) and exits 0.
func Uc9AutostartEcho(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }

// Uc9AutostartHasArg reports whether target appears anywhere in args.
func Uc9AutostartHasArg(target string, args []string) bool {
	for _, a := range args {
		if a == target {
			return true
		}
	}
	return false
}

// --- setInterfaceAutostartCommand ------------------------------------------

func TestUc9AutostartSetInterfaceMissingName(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.setInterfaceAutostartCommand(map[string]interface{}{
		"autostart": true,
	})
	if res.Success {
		t.Fatalf("expected failure when interface_name missing")
	}
	if res.Error != "interface_name is required" {
		t.Fatalf("unexpected error: %q", res.Error)
	}
}

func TestUc9AutostartSetInterfaceEmptyName(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.setInterfaceAutostartCommand(map[string]interface{}{
		"interface_name": "",
		"autostart":      true,
	})
	if res.Success || res.Error != "interface_name is required" {
		t.Fatalf("expected interface_name required error, got success=%v err=%q", res.Success, res.Error)
	}
}

func TestUc9AutostartSetInterfaceMissingAutostart(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.setInterfaceAutostartCommand(map[string]interface{}{
		"interface_name": "wg0",
	})
	if res.Success || res.Error != "autostart (boolean) is required" {
		t.Fatalf("expected autostart required error, got success=%v err=%q", res.Success, res.Error)
	}
}

func TestUc9AutostartSetInterfaceEnableSuccess(t *testing.T) {
	// Every systemctl call succeeds; is-enabled reports "enabled".
	Uc9AutostartSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if Uc9AutostartHasArg("is-enabled", args) {
			return Uc9AutostartEcho("enabled\n")
		}
		return Uc9AutostartTrue()
	})

	w := &WebSocketAgent{}
	res := w.setInterfaceAutostartCommand(map[string]interface{}{
		"interface_name": "wg0",
		"autostart":      true,
	})
	if !res.Success {
		t.Fatalf("expected success, got err=%q", res.Error)
	}
	m, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("result is not a map: %T", res.Result)
	}
	if m["action"] != "enable" {
		t.Fatalf("expected action=enable, got %v", m["action"])
	}
	if m["systemd_enabled"] != true {
		t.Fatalf("expected systemd_enabled=true, got %v", m["systemd_enabled"])
	}
	if m["interface_name"] != "wg0" {
		t.Fatalf("expected interface_name=wg0, got %v", m["interface_name"])
	}
}

func TestUc9AutostartSetInterfaceEnableObfuscated(t *testing.T) {
	// obfuscation_enabled=true selects the awg-quick@ variant; verify the
	// enable path invokes an awg-quick unit name.
	sawAWGEnable := false
	Uc9AutostartSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if Uc9AutostartHasArg("is-enabled", args) {
			return Uc9AutostartEcho("enabled")
		}
		if Uc9AutostartHasArg("enable", args) && Uc9AutostartHasArg("awg-quick@wg0.service", args) {
			sawAWGEnable = true
		}
		return Uc9AutostartTrue()
	})

	w := &WebSocketAgent{}
	res := w.setInterfaceAutostartCommand(map[string]interface{}{
		"interface_name":      "wg0",
		"autostart":           true,
		"obfuscation_enabled": true,
	})
	if !res.Success {
		t.Fatalf("expected success, got err=%q", res.Error)
	}
	if !sawAWGEnable {
		t.Fatalf("expected awg-quick@wg0.service enable to be invoked")
	}
}

func TestUc9AutostartSetInterfaceDisableSuccess(t *testing.T) {
	Uc9AutostartSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if Uc9AutostartHasArg("is-enabled", args) {
			// After disable, is-enabled should NOT report "enabled".
			return Uc9AutostartEcho("disabled\n")
		}
		return Uc9AutostartTrue()
	})

	w := &WebSocketAgent{}
	res := w.setInterfaceAutostartCommand(map[string]interface{}{
		"interface_name": "wg0",
		"autostart":      false,
	})
	if !res.Success {
		t.Fatalf("expected success, got err=%q", res.Error)
	}
	m := res.Result.(map[string]interface{})
	if m["action"] != "disable" {
		t.Fatalf("expected action=disable, got %v", m["action"])
	}
	if m["systemd_enabled"] != false {
		t.Fatalf("expected systemd_enabled=false, got %v", m["systemd_enabled"])
	}
}

func TestUc9AutostartSetInterfaceCommandFails(t *testing.T) {
	// The primary enable/disable command fails -> Success false.
	Uc9AutostartSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc9AutostartFalse()
	})

	w := &WebSocketAgent{}
	res := w.setInterfaceAutostartCommand(map[string]interface{}{
		"interface_name": "wg0",
		"autostart":      false,
	})
	if res.Success {
		t.Fatalf("expected failure when systemctl disable fails")
	}
	if res.Error == "" {
		t.Fatalf("expected a non-empty error message")
	}
}

// --- setOverlayAutostartCommand --------------------------------------------

func TestUc9AutostartSetOverlayMissingInterfaceID(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.setOverlayAutostartCommand(map[string]interface{}{
		"autostart": true,
	})
	if res.Success || res.Error != "interface_id is required" {
		t.Fatalf("expected interface_id required error, got success=%v err=%q", res.Success, res.Error)
	}
}

func TestUc9AutostartSetOverlayMissingAutostart(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.setOverlayAutostartCommand(map[string]interface{}{
		"interface_id": float64(7),
	})
	if res.Success || res.Error != "autostart (boolean) is required" {
		t.Fatalf("expected autostart required error, got success=%v err=%q", res.Success, res.Error)
	}
}

func TestUc9AutostartSetOverlayStateNotInitialized(t *testing.T) {
	w := &WebSocketAgent{} // overlayState == nil
	res := w.setOverlayAutostartCommand(map[string]interface{}{
		"interface_id": float64(7),
		"autostart":    true,
	})
	if res.Success || res.Error != "Overlay state not initialized" {
		t.Fatalf("expected overlay state error, got success=%v err=%q", res.Success, res.Error)
	}
}

func TestUc9AutostartSetOverlaySuccess(t *testing.T) {
	state := NewOverlayState("uc9-agent")
	// Two namespaces share interface_id 7; one belongs to a different iface.
	state.SetNamespace(&OverlayNamespaceEntry{PeerName: "peerA", PeerID: 1, InterfaceID: 7})
	state.SetNamespace(&OverlayNamespaceEntry{PeerName: "peerB", PeerID: 2, InterfaceID: 7})
	state.SetNamespace(&OverlayNamespaceEntry{PeerName: "peerC", PeerID: 3, InterfaceID: 9})

	w := &WebSocketAgent{overlayState: state}
	res := w.setOverlayAutostartCommand(map[string]interface{}{
		"interface_id": float64(7),
		"autostart":    true,
	})
	if !res.Success {
		t.Fatalf("expected success, got err=%q", res.Error)
	}
	m := res.Result.(map[string]interface{})
	if m["namespaces_updated"] != 2 {
		t.Fatalf("expected 2 namespaces updated, got %v", m["namespaces_updated"])
	}
	if m["autostart"] != true {
		t.Fatalf("expected autostart=true, got %v", m["autostart"])
	}
	// Verify the in-memory flags were actually set for matching entries only.
	for _, e := range state.GetAllNamespaces() {
		if e.InterfaceID == 7 && !e.Autostart {
			t.Fatalf("expected autostart on %s to be true", e.PeerName)
		}
		if e.InterfaceID == 9 && e.Autostart {
			t.Fatalf("expected autostart on %s (other iface) to remain false", e.PeerName)
		}
	}
}

// --- GetAutostartInterfaces ------------------------------------------------
//
// These tests used to mock execCommand and feed the parser lines that the real
// systemctl NEVER emits ("wg-quick@wg0.service enabled enabled"). They passed
// while the function returned an empty list on every real host, because
// `list-unit-files --state=enabled` does not match template INSTANCES at all.
// A mock that invents its dependency's output tests the parser and not the
// premise. They now build a real wants tree instead.

// uc9AutostartWantsTree creates a fake systemd root and points the discovery at
// it. Each entry is a unit symlink name to place under multi-user.target.wants.
func uc9AutostartWantsTree(t *testing.T, units ...string) string {
	t.Helper()
	root := t.TempDir()
	wants := filepath.Join(root, "multi-user.target.wants")
	if err := os.MkdirAll(wants, 0o755); err != nil {
		t.Fatalf("mkdir wants: %v", err)
	}
	for _, u := range units {
		if err := os.WriteFile(filepath.Join(wants, u), []byte("[Unit]\n"), 0o644); err != nil {
			t.Fatalf("write %s: %v", u, err)
		}
	}
	prev := systemdWantsRoot
	systemdWantsRoot = root
	t.Cleanup(func() { systemdWantsRoot = prev })
	return root
}

func TestUc9AutostartGetAutostartInterfaces(t *testing.T) {
	uc9AutostartWantsTree(t,
		"wg-quick@wg0.service",
		"wg-quick@wg1.service",
		"awg-quick@awg9.service",
	)

	w := &WebSocketAgent{}
	ifaces, err := w.GetAutostartInterfaces()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := map[string]bool{}
	for _, i := range ifaces {
		got[i] = true
	}
	for _, want := range []string{"wg0", "wg1", "awg9"} {
		if !got[want] {
			t.Fatalf("expected interface %q in %v", want, ifaces)
		}
	}
	if len(ifaces) != 3 {
		t.Fatalf("expected exactly 3 interfaces, got %v", ifaces)
	}
}

func TestUc9AutostartGetAutostartInterfacesDedup(t *testing.T) {
	// Same iface name enabled under BOTH variants -> deduplicated to one.
	uc9AutostartWantsTree(t, "wg-quick@dup0.service", "awg-quick@dup0.service")

	w := &WebSocketAgent{}
	ifaces, err := w.GetAutostartInterfaces()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ifaces) != 1 || ifaces[0] != "dup0" {
		t.Fatalf("expected exactly one dedup'd interface dup0, got %v", ifaces)
	}
}

func TestUc9AutostartGetAutostartInterfacesVariantAbsentNonFatal(t *testing.T) {
	// No awg-quick@ instance enabled (package not installed); wg-quick@ still
	// enumerates. Absence of one variant must not hide the other.
	uc9AutostartWantsTree(t, "wg-quick@wg0.service")

	w := &WebSocketAgent{}
	ifaces, err := w.GetAutostartInterfaces()
	if err != nil {
		t.Fatalf("expected nil error (a missing variant is not a failure), got %v", err)
	}
	if len(ifaces) != 1 || ifaces[0] != "wg0" {
		t.Fatalf("expected only wg0, got %v", ifaces)
	}
}

// --- IsSystemdEnabled ------------------------------------------------------

func TestUc9AutostartIsSystemdEnabledTrue(t *testing.T) {
	Uc9AutostartSwapExec(t, func(name string, args ...string) *exec.Cmd {
		// wg-quick@ probed first; report enabled.
		if Uc9AutostartHasArg("wg-quick@wg0.service", args) {
			return Uc9AutostartEcho("enabled")
		}
		return Uc9AutostartEcho("disabled")
	})
	if !IsSystemdEnabled("wg0") {
		t.Fatalf("expected IsSystemdEnabled to return true")
	}
}

func TestUc9AutostartIsSystemdEnabledFalse(t *testing.T) {
	Uc9AutostartSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return Uc9AutostartEcho("disabled")
	})
	if IsSystemdEnabled("wg0") {
		t.Fatalf("expected IsSystemdEnabled to return false")
	}
}

func TestUc9AutostartIsSystemdEnabledAWGVariant(t *testing.T) {
	// Only the awg-quick@ variant is enabled; probing both must still find it.
	Uc9AutostartSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if Uc9AutostartHasArg("awg-quick@wg0.service", args) {
			return Uc9AutostartEcho("enabled")
		}
		return Uc9AutostartEcho("disabled")
	})
	if !IsSystemdEnabled("wg0") {
		t.Fatalf("expected IsSystemdEnabled to find the awg-quick variant")
	}
}

// --- StartAutostartInterfaces ----------------------------------------------

// Discovery reads the systemd wants tree, not `systemctl list-unit-files`, since the
// autostart fix of 2026-09-17 -- list-unit-files never listed template instances such as
// wg-quick@wg0, which is why discovery found nothing for months. These two tests kept
// mocking list-unit-files after that change and stopped driving the code: they then
// discovered whatever wg-quick units were REALLY enabled on the machine running them.
// On a developer host with six such units they passed; on the CI runner, which has none,
// StartsWhenNotRunning failed on every run from v0.9.5.99 onwards and SkipsAlreadyRunning
// passed vacuously, having nothing to skip. Both now build the wants tree themselves.
func TestUc9AutostartStartInterfacesStartsWhenNotRunning(t *testing.T) {
	uc9AutostartWantsTree(t, "wg-quick@wg0.service")

	started := false
	Uc9AutostartSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "ip":
			// "ip link show wg0" fails => interface not yet running.
			return Uc9AutostartFalse()
		case name == "systemctl" && Uc9AutostartHasArg("is-enabled", args):
			return Uc9AutostartEcho("enabled")
		case name == "systemctl" && Uc9AutostartHasArg("start", args):
			started = true
			return Uc9AutostartTrue()
		default:
			return Uc9AutostartTrue()
		}
	})

	w := &WebSocketAgent{} // overlayStartup nil -> overlay sequence skipped
	if err := w.StartAutostartInterfaces(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !started {
		t.Fatalf("expected systemctl start to be invoked for wg0")
	}
}

func TestUc9AutostartStartInterfacesSkipsAlreadyRunning(t *testing.T) {
	uc9AutostartWantsTree(t, "wg-quick@wg0.service")

	started := false
	checkedWG0 := false
	Uc9AutostartSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "ip":
			// "ip link show wg0" succeeds => already running => continue.
			if Uc9AutostartHasArg("wg0", args) {
				checkedWG0 = true
			}
			return Uc9AutostartTrue()
		case name == "systemctl" && Uc9AutostartHasArg("start", args):
			started = true
			return Uc9AutostartTrue()
		default:
			return Uc9AutostartTrue()
		}
	})

	w := &WebSocketAgent{}
	if err := w.StartAutostartInterfaces(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Without this, "nothing was started" is also what happens when nothing was
	// discovered -- which is how this test passed on the CI runner while proving nothing.
	if !checkedWG0 {
		t.Fatalf("wg0 was never checked; discovery did not find the enabled unit")
	}
	if started {
		t.Fatalf("expected start NOT to be invoked for an already-running interface")
	}
}

// --- handleAutostartOverlayPeersResponse (early-return branches only) -------
// The full activation path spawns goroutines that touch netns/system state,
// so we only cover the safe early returns here.

func TestUc9AutostartHandlePeersResponseFailure(t *testing.T) {
	w := &WebSocketAgent{}
	// success=false -> logs and returns without spawning goroutines.
	w.handleAutostartOverlayPeersResponse(GatewayMessage{
		Data: map[string]interface{}{
			"success": false,
			"error":   "boom",
		},
	})
}

func TestUc9AutostartHandlePeersResponseNoPeersKey(t *testing.T) {
	w := &WebSocketAgent{}
	// success=true but "peers" absent/wrong-type -> returns.
	w.handleAutostartOverlayPeersResponse(GatewayMessage{
		Data: map[string]interface{}{
			"success": true,
		},
	})
}

func TestUc9AutostartHandlePeersResponseEmptyPeers(t *testing.T) {
	w := &WebSocketAgent{}
	// success=true, peers present but empty -> "nothing to activate" return.
	w.handleAutostartOverlayPeersResponse(GatewayMessage{
		Data: map[string]interface{}{
			"success": true,
			"peers":   []interface{}{},
		},
	})
}
