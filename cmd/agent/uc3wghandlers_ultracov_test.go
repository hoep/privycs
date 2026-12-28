package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Tests for cmd/agent/websocket_agent_wireguard.go.
//
// The WireGuard interface-management handlers shell out through the swappable
// package-level vars (execCommand, readFileWithSudo). These tests swap those
// globals to drive the success and error branches of the handlers without
// touching real kernel/netns state. Every swap is restored via t.Cleanup and
// NO test uses t.Parallel -- swapping process-global vars is inherently racy
// under parallelism.

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

// uc3WgHandlersSwapExec swaps execCommand for the duration of the test.
func uc3WgHandlersSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc3WgHandlersSwapReadFile swaps readFileWithSudo for the duration of the test.
func uc3WgHandlersSwapReadFile(t *testing.T, fn func(path string) ([]byte, error)) {
	t.Helper()
	orig := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = orig })
	readFileWithSudo = fn
}

// uc3WgHandlersTrue returns a *exec.Cmd that exits 0 with empty output.
func uc3WgHandlersTrue() *exec.Cmd { return exec.Command("true") }

// uc3WgHandlersFalse returns a *exec.Cmd that exits 1 with empty output.
func uc3WgHandlersFalse() *exec.Cmd { return exec.Command("false") }

// uc3WgHandlersStderr returns a *exec.Cmd that writes msg to stderr and exits 1.
// Used to feed a specific substring into a wrapped CombinedOutput error.
func uc3WgHandlersStderr(msg string) *exec.Cmd {
	return exec.Command("sh", "-c", "echo '"+msg+"' 1>&2; exit 1")
}

// uc3WgHandlersAllOK swaps execCommand so every invocation succeeds.
func uc3WgHandlersAllOK(t *testing.T) {
	uc3WgHandlersSwapExec(t, func(_ string, _ ...string) *exec.Cmd { return uc3WgHandlersTrue() })
}

// uc3WgHandlersKey is a 44-char WireGuard-style public key (>=12 chars so the
// handlers' publicKey[:12] slices are safe) with no shell-dangerous chars.
const uc3WgHandlersKey = "abcABCdefDEF0123456789abcABCdefDEF0123456789="

// ---------------------------------------------------------------------------
// getInterfaceNameFromArgs
// ---------------------------------------------------------------------------

func TestUc3WgHandlersGetInterfaceNameFromArgs(t *testing.T) {
	cases := []struct {
		name string
		args map[string]interface{}
		want string
	}{
		{"legacy interface key", map[string]interface{}{"interface": "wg0"}, "wg0"},
		{"unified interface_name key", map[string]interface{}{"interface_name": "wg1"}, "wg1"},
		{"interface preferred over name", map[string]interface{}{"interface": "wg0", "interface_name": "wg1"}, "wg0"},
		{"empty interface falls through", map[string]interface{}{"interface": "", "interface_name": "wg2"}, "wg2"},
		{"missing", map[string]interface{}{}, ""},
		{"wrong type", map[string]interface{}{"interface": 123}, ""},
	}
	for _, tc := range cases {
		if got := getInterfaceNameFromArgs(tc.args); got != tc.want {
			t.Errorf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}
}

// ---------------------------------------------------------------------------
// updateWireguardConfig
// ---------------------------------------------------------------------------

func TestUc3WgHandlersUpdateWireguardConfigValidation(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersAllOK(t)

	if r := w.updateWireguardConfig(map[string]interface{}{"config": "x"}); r.Success {
		t.Error("expected failure with missing interface name")
	}
	if r := w.updateWireguardConfig(map[string]interface{}{"interface": "wg0"}); r.Success {
		t.Error("expected failure with missing config content")
	}
	if r := w.updateWireguardConfig(map[string]interface{}{"interface": "bad name!", "config": "x"}); r.Success {
		t.Error("expected failure with invalid interface name")
	}
}

func TestUc3WgHandlersUpdateWireguardConfigSuccess(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersAllOK(t)

	args := map[string]interface{}{
		"interface":      "wg0",
		"config":         "[Interface]\nPrivateKey = xxx\n",
		"interface_role": "server",
		"mtu":            float64(1420),
	}
	r := w.updateWireguardConfig(args)
	if !r.Success {
		t.Fatalf("expected success, got error: %s", r.Error)
	}
}

func TestUc3WgHandlersUpdateWireguardConfigObfuscatedSuccess(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersAllOK(t)

	// obfuscation_enabled=true routes through awg-quick (also whitelisted).
	args := map[string]interface{}{
		"interface_name":      "awg0",
		"config":              "[Interface]\nPrivateKey = xxx\n",
		"obfuscation_enabled": true,
	}
	if r := w.updateWireguardConfig(args); !r.Success {
		t.Fatalf("expected success on amneziawg path, got: %s", r.Error)
	}
}

func TestUc3WgHandlersUpdateWireguardConfigUpFailsRollback(t *testing.T) {
	w := &WebSocketAgent{}
	// Everything succeeds except the "up" bring-up, which triggers the
	// rollback branch (restore backup, retry up, retry also fails).
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if (name == "wg-quick" || name == "awg-quick") && len(args) > 0 && args[0] == "up" {
			return uc3WgHandlersFalse()
		}
		return uc3WgHandlersTrue()
	})

	args := map[string]interface{}{
		"interface": "wg0",
		"config":    "[Interface]\nPrivateKey = xxx\n",
	}
	r := w.updateWireguardConfig(args)
	if r.Success {
		t.Fatal("expected failure when interface bring-up fails")
	}
	if !strings.Contains(r.Error, "rolled back") {
		t.Errorf("expected rollback error, got: %s", r.Error)
	}
}

// ---------------------------------------------------------------------------
// addWireguardPeer
// ---------------------------------------------------------------------------

func TestUc3WgHandlersAddWireguardPeerValidation(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersAllOK(t)

	if r := w.addWireguardPeer(map[string]interface{}{"interface": "wg0"}); r.Success {
		t.Error("expected failure with missing public_key")
	}
	if r := w.addWireguardPeer(map[string]interface{}{"public_key": uc3WgHandlersKey}); r.Success {
		t.Error("expected failure with missing interface")
	}
	if r := w.addWireguardPeer(map[string]interface{}{"interface": "bad!", "public_key": uc3WgHandlersKey}); r.Success {
		t.Error("expected failure with invalid interface name")
	}
}

func TestUc3WgHandlersAddWireguardPeerSuccess(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersAllOK(t)

	args := map[string]interface{}{
		"interface":   "wg0",
		"public_key":  uc3WgHandlersKey,
		"allowed_ips": "10.8.0.2/32",
		"endpoint":    "203.0.113.1:51820",
	}
	r := w.addWireguardPeer(args)
	if !r.Success {
		t.Fatalf("expected success, got: %s", r.Error)
	}
}

// wg cannot access an AmneziaWG interface; the peer is then added with awg.
func TestUc3WgHandlersAddWireguardPeerAmneziaWG(t *testing.T) {
	w := &WebSocketAgent{}
	var tools []string
	uc3WgHandlersSwapExec(t, func(name string, _ ...string) *exec.Cmd {
		tools = append(tools, name)
		if name == "awg" {
			return uc3WgHandlersTrue()
		}
		return uc3WgHandlersFalse()
	})

	r := w.addWireguardPeer(map[string]interface{}{
		"interface":   "awg0",
		"public_key":  uc3WgHandlersKey,
		"allowed_ips": "10.8.0.2/32",
	})
	if !r.Success || len(tools) != 2 || tools[0] != "wg" || tools[1] != "awg" {
		t.Errorf("want wg then awg and success, got tools=%v success=%v error=%s", tools, r.Success, r.Error)
	}
}

func TestUc3WgHandlersAddWireguardPeerExecFails(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersSwapExec(t, func(_ string, _ ...string) *exec.Cmd { return uc3WgHandlersFalse() })

	args := map[string]interface{}{
		"interface":  "wg0",
		"public_key": uc3WgHandlersKey,
	}
	if r := w.addWireguardPeer(args); r.Success {
		t.Error("expected failure when wg set command fails")
	}
}

// ---------------------------------------------------------------------------
// removeWireguardPeer
// ---------------------------------------------------------------------------

func TestUc3WgHandlersRemoveWireguardPeerValidation(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersAllOK(t)

	if r := w.removeWireguardPeer(map[string]interface{}{"interface": "wg0"}); r.Success {
		t.Error("expected failure with missing public_key")
	}
	if r := w.removeWireguardPeer(map[string]interface{}{"interface": "bad!", "public_key": uc3WgHandlersKey}); r.Success {
		t.Error("expected failure with invalid interface name")
	}
}

func TestUc3WgHandlersRemoveWireguardPeerReadConfigFails(t *testing.T) {
	w := &WebSocketAgent{}
	// "cat" (readConfigFile) fails -> handler bails before touching anything.
	uc3WgHandlersSwapExec(t, func(name string, _ ...string) *exec.Cmd {
		if name == "cat" {
			return uc3WgHandlersFalse()
		}
		return uc3WgHandlersTrue()
	})

	args := map[string]interface{}{"interface": "wg0", "public_key": uc3WgHandlersKey}
	if r := w.removeWireguardPeer(args); r.Success {
		t.Error("expected failure when config read fails")
	}
}

func TestUc3WgHandlersRemoveWireguardPeerSuccess(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersAllOK(t)

	args := map[string]interface{}{"interface": "wg0", "public_key": uc3WgHandlersKey}
	r := w.removeWireguardPeer(args)
	if !r.Success {
		t.Fatalf("expected success (config + running), got: %s", r.Error)
	}
}

func TestUc3WgHandlersRemoveWireguardPeerInterfaceNotRunning(t *testing.T) {
	w := &WebSocketAgent{}
	// syncconf fails with a "No such device" style message -> treated as
	// success (config already updated, interface simply not up).
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if len(args) > 0 && args[0] == "syncconf" {
			return uc3WgHandlersStderr("No such device")
		}
		return uc3WgHandlersTrue()
	})

	args := map[string]interface{}{"interface": "wg0", "public_key": uc3WgHandlersKey}
	r := w.removeWireguardPeer(args)
	if !r.Success {
		t.Fatalf("expected success on not-running interface, got: %s", r.Error)
	}
	if !strings.Contains(r.Result.(string), "not running") {
		t.Errorf("expected not-running result, got: %v", r.Result)
	}
}

func TestUc3WgHandlersRemoveWireguardPeerSyncFailsRollback(t *testing.T) {
	w := &WebSocketAgent{}
	// syncconf fails with a generic (non-"No such device") message -> real
	// failure path with config rollback.
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if len(args) > 0 && args[0] == "syncconf" {
			return uc3WgHandlersStderr("generic sync failure")
		}
		return uc3WgHandlersTrue()
	})

	args := map[string]interface{}{
		"interface":           "awg0",
		"public_key":          uc3WgHandlersKey,
		"obfuscation_enabled": true,
	}
	if r := w.removeWireguardPeer(args); r.Success {
		t.Error("expected failure when syncconf fails with a real error")
	}
}

// ---------------------------------------------------------------------------
// restartWireguardInterface
// ---------------------------------------------------------------------------

func TestUc3WgHandlersRestartWireguardInterfaceValidation(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersAllOK(t)

	if r := w.restartWireguardInterface(map[string]interface{}{}); r.Success {
		t.Error("expected failure with missing interface name")
	}
	if r := w.restartWireguardInterface(map[string]interface{}{"interface": "bad!"}); r.Success {
		t.Error("expected failure with invalid interface name")
	}
}

func TestUc3WgHandlersRestartWireguardInterfaceSuccess(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersAllOK(t)

	if r := w.restartWireguardInterface(map[string]interface{}{"interface": "wg0"}); !r.Success {
		t.Fatalf("expected success, got: %s", r.Error)
	}
}

func TestUc3WgHandlersRestartWireguardInterfaceUpFails(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if len(args) > 0 && args[0] == "up" {
			return uc3WgHandlersFalse()
		}
		return uc3WgHandlersTrue()
	})

	if r := w.restartWireguardInterface(map[string]interface{}{"interface": "wg0"}); r.Success {
		t.Error("expected failure when bring-up fails")
	}
}

// ---------------------------------------------------------------------------
// startWireguardInterface
// ---------------------------------------------------------------------------

func TestUc3WgHandlersStartWireguardInterfaceValidation(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersAllOK(t)
	uc3WgHandlersSwapReadFile(t, func(_ string) ([]byte, error) { return nil, os.ErrNotExist })

	if r := w.startWireguardInterface(map[string]interface{}{}); r.Success {
		t.Error("expected failure with missing interface name")
	}
	if r := w.startWireguardInterface(map[string]interface{}{"interface": "bad!"}); r.Success {
		t.Error("expected failure with invalid interface name")
	}
}

func TestUc3WgHandlersStartWireguardInterfaceSuccess(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersAllOK(t)
	// No config file readable -> the host-default-route safety guard is skipped.
	uc3WgHandlersSwapReadFile(t, func(_ string) ([]byte, error) { return nil, os.ErrNotExist })

	if r := w.startWireguardInterface(map[string]interface{}{"interface": "wg0"}); !r.Success {
		t.Fatalf("expected success, got: %s", r.Error)
	}
}

func TestUc3WgHandlersStartWireguardInterfaceRefusesHostDefaultRoute(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersAllOK(t)
	// Config that installs a host default route must be refused on the host.
	uc3WgHandlersSwapReadFile(t, func(_ string) ([]byte, error) {
		return []byte("[Interface]\nPostUp = ip route replace default dev wg0\n"), nil
	})

	r := w.startWireguardInterface(map[string]interface{}{"interface": "wg0"})
	if r.Success {
		t.Fatal("expected refusal for config installing a host default route")
	}
	if !strings.Contains(r.Error, "host default route") {
		t.Errorf("expected host-default-route error, got: %s", r.Error)
	}
}

func TestUc3WgHandlersStartWireguardInterfaceExecFails(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersSwapExec(t, func(_ string, _ ...string) *exec.Cmd { return uc3WgHandlersFalse() })
	uc3WgHandlersSwapReadFile(t, func(_ string) ([]byte, error) { return nil, os.ErrNotExist })

	if r := w.startWireguardInterface(map[string]interface{}{"interface": "wg0"}); r.Success {
		t.Error("expected failure when wg-quick up fails")
	}
}

// ---------------------------------------------------------------------------
// stopWireguardInterface
// ---------------------------------------------------------------------------

func TestUc3WgHandlersStopWireguardInterfaceValidation(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersAllOK(t)

	if r := w.stopWireguardInterface(map[string]interface{}{}); r.Success {
		t.Error("expected failure with missing interface name")
	}
	if r := w.stopWireguardInterface(map[string]interface{}{"interface": "bad!"}); r.Success {
		t.Error("expected failure with invalid interface name")
	}
}

func TestUc3WgHandlersStopWireguardInterfaceSuccess(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersAllOK(t)
	// Variant detection reads the conf location; keep it off the real host.
	uc3WgHandlersSwapReadFile(t, func(_ string) ([]byte, error) { return nil, os.ErrNotExist })

	if r := w.stopWireguardInterface(map[string]interface{}{"interface": "wg0"}); !r.Success {
		t.Fatalf("expected success, got: %s", r.Error)
	}
}

func TestUc3WgHandlersStopWireguardInterfaceExecFails(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersSwapExec(t, func(_ string, _ ...string) *exec.Cmd { return uc3WgHandlersFalse() })
	// Variant detection reads the conf location; keep it off the real host.
	uc3WgHandlersSwapReadFile(t, func(_ string) ([]byte, error) { return nil, os.ErrNotExist })

	if r := w.stopWireguardInterface(map[string]interface{}{"interface": "wg0"}); r.Success {
		t.Error("expected failure when wg-quick down fails")
	}
}

// ---------------------------------------------------------------------------
// deleteWireguardInterface
// ---------------------------------------------------------------------------

func TestUc3WgHandlersDeleteWireguardInterfaceValidation(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersAllOK(t)

	if r := w.deleteWireguardInterface(map[string]interface{}{}); r.Success {
		t.Error("expected failure with missing interface name")
	}
	if r := w.deleteWireguardInterface(map[string]interface{}{"interface": "bad!"}); r.Success {
		t.Error("expected failure with invalid interface name")
	}
}

func TestUc3WgHandlersDeleteWireguardInterfaceSuccess(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersAllOK(t)

	// rm -f (stubbed to succeed) is a no-op for a missing config -> success.
	args := map[string]interface{}{"interface": "uc3wgnope0"}
	if r := w.deleteWireguardInterface(args); !r.Success {
		t.Fatalf("expected success, got: %s", r.Error)
	}
}

// The config lives in root-owned /etc/wireguard: it must be removed through
// execCommand (sudo), not os.Remove, which failed with "permission denied"
// for the unprivileged agent user and refused every interface delete.
func TestUc3WgHandlersDeleteWireguardInterfaceRemovesConfigViaExec(t *testing.T) {
	w := &WebSocketAgent{}
	var calls []string
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
		calls = append(calls, name+" "+strings.Join(args, " "))
		return uc3WgHandlersTrue()
	})
	if r := w.deleteWireguardInterface(map[string]interface{}{"interface": "wg7"}); !r.Success {
		t.Fatalf("expected success, got: %s", r.Error)
	}
	// Both variants are torn down: an AmneziaWG interface used to keep
	// running after its delete because only wg-quick / /etc/wireguard was
	// handled.
	for _, want := range []string{
		"rm -f -- /etc/wireguard/wg7.conf /etc/amnezia/amneziawg/wg7.conf",
		"wg-quick down wg7",
		"awg-quick down wg7",
		"systemctl disable wg-quick@wg7",
		"systemctl disable awg-quick@wg7",
	} {
		found := false
		for _, c := range calls {
			if c == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing %q; calls: %v", want, calls)
		}
	}
}

func TestUc3WgHandlersDeleteWireguardInterfaceReportsRemoveFailure(t *testing.T) {
	w := &WebSocketAgent{}
	uc3WgHandlersSwapExec(t, func(name string, _ ...string) *exec.Cmd {
		if name == "rm" {
			return uc3WgHandlersStderr("rm: cannot remove: Read-only file system")
		}
		return uc3WgHandlersTrue()
	})
	r := w.deleteWireguardInterface(map[string]interface{}{"interface": "wg7"})
	if r.Success || !strings.Contains(r.Error, "Read-only file system") {
		t.Fatalf("expected a failure carrying rm's message, got success=%v error=%q", r.Success, r.Error)
	}
}
