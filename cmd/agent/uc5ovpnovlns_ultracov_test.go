package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// ============================================================================
// Coverage for cmd/agent/websocket_agent_ovpn_overlay_namespace.go
//
// Every function in the target file reaches the system exclusively through the
// package-level swappable primitives (execCommand, writeFileWithSudo, ...) plus
// a handful of os.ReadFile/os.Stat calls on internally-constructed system paths.
// These tests swap execCommand / writeFileWithSudo for in-process fakes and
// drive the WebSocket command handlers and their helpers through both their
// success and failure branches, without touching real kernel/netns state or a
// live WebSocket.
//
// All identifiers are prefixed Uc5OvpnOvlNs to avoid collisions with the many
// other *_ultracov_test.go files in package main. NONE of these tests call
// t.Parallel(): they swap process-global vars and restore them via t.Cleanup.
// ============================================================================

// ---- fake command builders -------------------------------------------------

func uc5OvpnOvlNsOK() *exec.Cmd   { return exec.Command("true") }  // Run/Output ok, empty out
func uc5OvpnOvlNsFail() *exec.Cmd { return exec.Command("false") } // Run/Output/CombinedOutput err

// uc5OvpnOvlNsEcho yields a command whose stdout (Output/CombinedOutput) is s.
func uc5OvpnOvlNsEcho(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }

// uc5OvpnOvlNsErrOut yields a command that exits non-zero AND prints s to stderr,
// so CombinedOutput returns (s, err) — used to hit the "No such file" branch.
func uc5OvpnOvlNsErrOut(s string) *exec.Cmd {
	return exec.Command("sh", "-c", "printf '%s' \"$1\" >&2; exit 1", "sh", s)
}

// uc5OvpnOvlNsDispatch swaps execCommand for a dispatcher keyed on the joined
// "name arg1 arg2 ..." string. Restored via t.Cleanup.
func uc5OvpnOvlNsDispatch(t *testing.T, dispatch func(joined string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return dispatch(strings.TrimSpace(name + " " + strings.Join(args, " ")))
	}
}

// uc5OvpnOvlNsAllOK swaps execCommand so every invocation succeeds with empty out.
func uc5OvpnOvlNsAllOK(t *testing.T) {
	uc5OvpnOvlNsDispatch(t, func(string) *exec.Cmd { return uc5OvpnOvlNsOK() })
}

// uc5OvpnOvlNsFakeFiles swaps the sudo file primitives for in-memory no-ops.
func uc5OvpnOvlNsFakeFiles(t *testing.T) {
	t.Helper()
	ow := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = ow })
	writeFileWithSudo = func(string, []byte, os.FileMode) error { return nil }
}

// uc5OvpnOvlNsAgent builds a WebSocketAgent with an initialized overlay state.
func uc5OvpnOvlNsAgent(t *testing.T) *WebSocketAgent {
	t.Helper()
	return &WebSocketAgent{ovpnOverlayState: NewOvpnOverlayState("agent-uc5")}
}

// ============================================================================
// Argument-validation branches (no exec / file mocking required)
// ============================================================================

func TestUc5OvpnOvlNsCommandArgValidation(t *testing.T) {
	w := &WebSocketAgent{}

	checks := []struct {
		name    string
		got     *CommandResult
		wantErr string
	}{
		{"create-noname", w.ovpnOverlayNamespaceCreateCommand(map[string]interface{}{}), "exit_name required"},
		{"create-noid", w.ovpnOverlayNamespaceCreateCommand(map[string]interface{}{"exit_name": "x"}), "exit_id required"},
		{"create-badname", w.ovpnOverlayNamespaceCreateCommand(map[string]interface{}{"exit_name": "bad name!", "exit_id": float64(3)}), "invalid exit_name"},
		{"setup-noname", w.ovpnOverlaySetupRoutingCommand(map[string]interface{}{}), "exit_name required"},
		{"setup-noid", w.ovpnOverlaySetupRoutingCommand(map[string]interface{}{"exit_name": "x"}), "exit_id required"},
		{"start-noname", w.ovpnOverlayStartCommand(map[string]interface{}{}), "exit_name required"},
		{"start-noid", w.ovpnOverlayStartCommand(map[string]interface{}{"exit_name": "x"}), "exit_id required"},
		{"stop-noname", w.ovpnOverlayStopCommand(map[string]interface{}{}), "exit_name required"},
		{"del-noname", w.ovpnOverlayNamespaceDeleteCommand(map[string]interface{}{}), "exit_name required"},
		{"del-noid", w.ovpnOverlayNamespaceDeleteCommand(map[string]interface{}{"exit_name": "x"}), "exit_id required"},
		{"status-noname", w.ovpnOverlayStatusCommand(map[string]interface{}{}), "exit_name required"},
		{"activate-noname", w.ovpnOverlayActivateCommand(map[string]interface{}{}), "exit_name and config_content required"},
		{"activate-badname", w.ovpnOverlayActivateCommand(map[string]interface{}{"exit_name": "bad!", "config_content": "x"}), "invalid exit_name"},
		{"deactivate-noname", w.ovpnOverlayDeactivateCommand(map[string]interface{}{}), "exit_name required"},
		{"rename-noid", w.ovpnOverlayRenameCommand(map[string]interface{}{}), "exit_id required"},
		{"rename-noold", w.ovpnOverlayRenameCommand(map[string]interface{}{"exit_id": float64(1)}), "old_exit_name required"},
		{"rename-nonew", w.ovpnOverlayRenameCommand(map[string]interface{}{"exit_id": float64(1), "old_exit_name": "a"}), "new_exit_name required"},
		{"rename-same", w.ovpnOverlayRenameCommand(map[string]interface{}{"exit_id": float64(1), "old_exit_name": "a", "new_exit_name": "a"}), "must be different"},
		{"rename-badnew", w.ovpnOverlayRenameCommand(map[string]interface{}{"exit_id": float64(1), "old_exit_name": "a", "new_exit_name": "b!"}), "invalid new_exit_name"},
	}

	for _, c := range checks {
		if c.got.Success {
			t.Errorf("%s: expected Success=false", c.name)
			continue
		}
		if !strings.Contains(c.got.Error, c.wantErr) {
			t.Errorf("%s: error = %q, want contains %q", c.name, c.got.Error, c.wantErr)
		}
	}
}

func TestUc5OvpnOvlNsConfigSyncGuards(t *testing.T) {
	// Missing exits key.
	w := uc5OvpnOvlNsAgent(t)
	if r := w.ovpnOverlayConfigSyncCommand(map[string]interface{}{}); r.Success || !strings.Contains(r.Error, "exits array required") {
		t.Errorf("missing exits: %+v", r)
	}
	// exits is not an array.
	if r := w.ovpnOverlayConfigSyncCommand(map[string]interface{}{"exits": "nope"}); r.Success || !strings.Contains(r.Error, "must be an array") {
		t.Errorf("bad exits type: %+v", r)
	}
	// state nil.
	w2 := &WebSocketAgent{}
	if r := w2.ovpnOverlayConfigSyncCommand(map[string]interface{}{"exits": []interface{}{}}); r.Success || !strings.Contains(r.Error, "not initialized") {
		t.Errorf("nil state: %+v", r)
	}
}

// ============================================================================
// Namespace + veth creation
// ============================================================================

func TestUc5OvpnOvlNsNamespaceCreateSuccess(t *testing.T) {
	// netns list -> empty (namespace absent, triggers create);
	// link show   -> fail (veth absent, triggers full veth create); everything else ok.
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		switch {
		case strings.Contains(j, "netns list"):
			return uc5OvpnOvlNsEcho("")
		case strings.Contains(j, "link show"):
			return uc5OvpnOvlNsFail()
		default:
			return uc5OvpnOvlNsOK()
		}
	})
	w := &WebSocketAgent{}
	r := w.ovpnOverlayNamespaceCreateCommand(map[string]interface{}{"exit_name": "exitA", "exit_id": float64(7)})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
	m, ok := r.Result.(map[string]interface{})
	if !ok || m["namespace"] != "ns-exitA" || m["exit_id"] != 7 {
		t.Fatalf("unexpected result: %+v", r.Result)
	}
}

func TestUc5OvpnOvlNsNamespaceCreateVethFailCleanup(t *testing.T) {
	// veth "link add" fails -> command reports failure and namespace cleanup runs.
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		switch {
		case strings.Contains(j, "netns list"):
			return uc5OvpnOvlNsEcho("")
		case strings.Contains(j, "link show"):
			return uc5OvpnOvlNsFail()
		case strings.Contains(j, "link add"):
			return uc5OvpnOvlNsFail()
		default:
			return uc5OvpnOvlNsOK()
		}
	})
	w := &WebSocketAgent{}
	r := w.ovpnOverlayNamespaceCreateCommand(map[string]interface{}{"exit_name": "exitB", "exit_id": float64(8)})
	if r.Success || !strings.Contains(r.Error, "create veth pair failed") {
		t.Fatalf("expected veth failure, got %+v", r)
	}
}

func TestUc5OvpnOvlNsCreateNamespaceAlreadyExists(t *testing.T) {
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		if strings.Contains(j, "netns list") {
			return uc5OvpnOvlNsEcho("ns-exists\n")
		}
		return uc5OvpnOvlNsOK()
	})
	w := &WebSocketAgent{}
	if err := w.createOvpnNetworkNamespace("ns-exists"); err != nil {
		t.Fatalf("already-exists branch should be nil, got %v", err)
	}
}

func TestUc5OvpnOvlNsCreateNamespaceAddFails(t *testing.T) {
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		switch {
		case strings.Contains(j, "netns list"):
			return uc5OvpnOvlNsEcho("")
		case strings.Contains(j, "netns add"):
			return uc5OvpnOvlNsFail()
		default:
			return uc5OvpnOvlNsOK()
		}
	})
	w := &WebSocketAgent{}
	if err := w.createOvpnNetworkNamespace("ns-add"); err == nil {
		t.Fatal("expected error from netns add failure")
	}
}

func TestUc5OvpnOvlNsCreateVethAlreadyExists(t *testing.T) {
	// link show succeeds -> veth already present -> ensure-up branch, returns nil.
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd { return uc5OvpnOvlNsOK() })
	w := &WebSocketAgent{}
	if err := w.createOvpnVethPairByID("ns-x", 5); err != nil {
		t.Fatalf("veth-exists branch should be nil, got %v", err)
	}
}

// ============================================================================
// Routing setup
// ============================================================================

func TestUc5OvpnOvlNsSetupRoutingWithCIDR(t *testing.T) {
	uc5OvpnOvlNsAllOK(t)
	w := uc5OvpnOvlNsAgent(t)
	r := w.ovpnOverlaySetupRoutingCommand(map[string]interface{}{
		"exit_name":    "rt1",
		"exit_id":      float64(4),
		"vpn_endpoint": "203.0.113.10:1194",
		"veth_subnet":  "10.201.9.0/30",
	})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
}

func TestUc5OvpnOvlNsSetupRoutingFallbackCalc(t *testing.T) {
	// No CIDR in args and no state entry -> CalculateOvpnVethSubnet fallback path.
	uc5OvpnOvlNsAllOK(t)
	w := uc5OvpnOvlNsAgent(t)
	r := w.ovpnOverlaySetupRoutingCommand(map[string]interface{}{
		"exit_name":    "rt2",
		"exit_id":      float64(6),
		"vpn_endpoint": "198.51.100.5", // no port -> endpoint used verbatim
	})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
}

func TestUc5OvpnOvlNsSetupRoutingFromState(t *testing.T) {
	// CIDR pulled from agent state when absent from args.
	uc5OvpnOvlNsAllOK(t)
	w := uc5OvpnOvlNsAgent(t)
	w.ovpnOverlayState.SetExit(&OvpnOverlayExitEntry{ExitName: "rt3", ExitID: 11, VethSubnet: "10.201.20.0/30"})
	r := w.ovpnOverlaySetupRoutingCommand(map[string]interface{}{
		"exit_name": "rt3",
		"exit_id":   float64(11),
	})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
}

// ============================================================================
// Start command / startOpenVPNInNamespace
// ============================================================================

func TestUc5OvpnOvlNsStartCommandOpenvpnFails(t *testing.T) {
	// mkdir ok, pgrep empty (no existing pids), the openvpn exec fails ->
	// startOpenVPNInNamespace returns before its 2s wait.
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		switch {
		case strings.HasPrefix(j, "mkdir"):
			return uc5OvpnOvlNsOK()
		case strings.HasPrefix(j, "pgrep"):
			return uc5OvpnOvlNsEcho("")
		case strings.Contains(j, "openvpn"):
			return uc5OvpnOvlNsFail()
		default:
			return uc5OvpnOvlNsOK()
		}
	})
	uc5OvpnOvlNsFakeFiles(t)
	w := &WebSocketAgent{}
	r := w.ovpnOverlayStartCommand(map[string]interface{}{
		"exit_name":      "startx",
		"exit_id":        float64(2),
		"config_content": "client\nremote 1.2.3.4 1194\n",
		"auth_content":   "user\npass\n",
		"use_dco":        false,
	})
	if r.Success || !strings.Contains(r.Error, "start openvpn failed") {
		t.Fatalf("expected start failure, got %+v", r)
	}
}

func TestUc5OvpnOvlNsStartCommandMkdirFails(t *testing.T) {
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		if strings.HasPrefix(j, "mkdir") {
			return uc5OvpnOvlNsFail()
		}
		return uc5OvpnOvlNsOK()
	})
	uc5OvpnOvlNsFakeFiles(t)
	w := &WebSocketAgent{}
	r := w.ovpnOverlayStartCommand(map[string]interface{}{
		"exit_name":      "startmk",
		"exit_id":        float64(3),
		"config_content": "client\n",
	})
	if r.Success || !strings.Contains(r.Error, "config directory") {
		t.Fatalf("expected mkdir failure, got %+v", r)
	}
}

// ============================================================================
// Stop command / stopOpenVPNInNamespace (pid file absent -> not-running path)
// ============================================================================

func TestUc5OvpnOvlNsStopCommandNotRunning(t *testing.T) {
	uc5OvpnOvlNsAllOK(t)
	w := &WebSocketAgent{}
	r := w.ovpnOverlayStopCommand(map[string]interface{}{"exit_name": "stopnr"})
	if !r.Success {
		t.Fatalf("expected success (not-running), got %+v", r)
	}
}

func TestUc5OvpnOvlNsStopHelperNotRunning(t *testing.T) {
	uc5OvpnOvlNsAllOK(t)
	w := &WebSocketAgent{}
	if err := w.stopOpenVPNInNamespace("ns-h", "hh", GetOvpnPidPath("uc5-absent-pid")); err != nil {
		t.Fatalf("expected nil for absent pid file, got %v", err)
	}
}

// ============================================================================
// Delete command + verify/delete helpers
// ============================================================================

func TestUc5OvpnOvlNsNamespaceDeleteSuccess(t *testing.T) {
	// netns list -> empty (verify: namespace gone), link show -> fail (verify: veth gone),
	// everything else ok.
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		switch {
		case strings.Contains(j, "netns list"):
			return uc5OvpnOvlNsEcho("")
		case strings.Contains(j, "link show"):
			return uc5OvpnOvlNsFail()
		default:
			return uc5OvpnOvlNsOK()
		}
	})
	w := uc5OvpnOvlNsAgent(t)
	w.ovpnOverlayState.SetExit(&OvpnOverlayExitEntry{ExitName: "delx", ExitID: 9})
	r := w.ovpnOverlayNamespaceDeleteCommand(map[string]interface{}{"exit_name": "delx", "exit_id": float64(9)})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
	m := r.Result.(map[string]interface{})
	if m["verified"] != true || m["namespace_deleted"] != true {
		t.Fatalf("expected verified+deleted, got %+v", m)
	}
	if _, ok := w.ovpnOverlayState.GetExit("delx"); ok {
		t.Fatal("expected state entry removed")
	}
}

func TestUc5OvpnOvlNsDeleteNamespaceNotExist(t *testing.T) {
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		if strings.Contains(j, "netns del") {
			return uc5OvpnOvlNsErrOut("Cannot remove namespace file: No such file or directory")
		}
		return uc5OvpnOvlNsOK()
	})
	w := &WebSocketAgent{}
	if err := w.deleteOvpnNetworkNamespace("ns-missing"); err != nil {
		t.Fatalf("no-such-file branch should be nil, got %v", err)
	}
}

func TestUc5OvpnOvlNsDeleteNamespaceRealError(t *testing.T) {
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		if strings.Contains(j, "netns del") {
			return uc5OvpnOvlNsFail()
		}
		return uc5OvpnOvlNsOK()
	})
	w := &WebSocketAgent{}
	if err := w.deleteOvpnNetworkNamespace("ns-boom"); err == nil {
		t.Fatal("expected real error from netns del")
	}
}

func TestUc5OvpnOvlNsVerifyDeleted(t *testing.T) {
	// All gone -> true.
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		if strings.Contains(j, "netns list") {
			return uc5OvpnOvlNsEcho("")
		}
		if strings.Contains(j, "link show") {
			return uc5OvpnOvlNsFail()
		}
		return uc5OvpnOvlNsOK()
	})
	w := &WebSocketAgent{}
	if !w.verifyOvpnOverlayDeleted("ns-gone", GetOvpnConfigPath("uc5-absent-cfg"), "v0-ovpn-99") {
		t.Fatal("expected verified=true")
	}
	// Namespace still present -> false.
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		if strings.Contains(j, "netns list") {
			return uc5OvpnOvlNsEcho("ns-still\n")
		}
		return uc5OvpnOvlNsFail()
	})
	if w.verifyOvpnOverlayDeleted("ns-still", GetOvpnConfigPath("uc5-absent-cfg"), "v0-ovpn-98") {
		t.Fatal("expected verified=false when namespace present")
	}
}

// ============================================================================
// Status command / status helpers
// ============================================================================

func TestUc5OvpnOvlNsStatusCommandNamespacePresent(t *testing.T) {
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		if strings.Contains(j, "netns list") {
			return uc5OvpnOvlNsEcho("ns-stat1\n")
		}
		return uc5OvpnOvlNsOK()
	})
	w := &WebSocketAgent{}
	r := w.ovpnOverlayStatusCommand(map[string]interface{}{"exit_name": "stat1", "exit_id": float64(4)})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
	m := r.Result.(map[string]interface{})
	if m["namespace_exists"] != true {
		t.Fatalf("expected namespace_exists true, got %+v", m)
	}
}

func TestUc5OvpnOvlNsStatusCommandNamespaceAbsent(t *testing.T) {
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		if strings.Contains(j, "netns list") {
			return uc5OvpnOvlNsEcho("")
		}
		return uc5OvpnOvlNsOK()
	})
	w := &WebSocketAgent{}
	r := w.ovpnOverlayStatusCommand(map[string]interface{}{"exit_name": "stat2", "exit_id": float64(5)})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
	m := r.Result.(map[string]interface{})
	if m["namespace_exists"] != false {
		t.Fatalf("expected namespace_exists false, got %+v", m)
	}
}

// ============================================================================
// Deactivate (fallback path -> CleanupOvpnOverlayNamespace)
// ============================================================================

func TestUc5OvpnOvlNsDeactivateFallback(t *testing.T) {
	uc5OvpnOvlNsAllOK(t)
	w := &WebSocketAgent{} // no startup manager -> fallback cleanup
	r := w.ovpnOverlayDeactivateCommand(map[string]interface{}{
		"exit_name":        "deac",
		"exit_id":          float64(12),
		"remove_autostart": true,
	})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
}

func TestUc5OvpnOvlNsCleanupHelper(t *testing.T) {
	uc5OvpnOvlNsAllOK(t)
	if err := CleanupOvpnOverlayNamespace("cleanupx", 13); err != nil {
		t.Fatalf("cleanup should not error, got %v", err)
	}
}

// ============================================================================
// Activate (fallback path, no startup manager)
// ============================================================================

func TestUc5OvpnOvlNsActivateFallbackStartFails(t *testing.T) {
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		switch {
		case strings.HasPrefix(j, "mkdir"):
			return uc5OvpnOvlNsOK()
		case strings.HasPrefix(j, "pgrep"):
			return uc5OvpnOvlNsEcho("")
		case strings.Contains(j, "netns list"):
			return uc5OvpnOvlNsEcho("")
		case strings.Contains(j, "link show"):
			return uc5OvpnOvlNsFail()
		case strings.Contains(j, "openvpn"):
			return uc5OvpnOvlNsFail() // start fails fast (before 2s wait)
		default:
			return uc5OvpnOvlNsOK()
		}
	})
	uc5OvpnOvlNsFakeFiles(t)
	w := &WebSocketAgent{} // no startup manager -> manual fallback branch
	r := w.ovpnOverlayActivateCommand(map[string]interface{}{
		"exit_name":      "actx",
		"exit_id":        float64(14),
		"config_content": "client\nremote 1.2.3.4 1194\nauth-user-pass /tmp/ovpn-auth.txt\n",
		"auth_content":   "user\npass\n",
		"vpn_endpoint":   "1.2.3.4:1194",
		"veth_subnet":    "10.201.14.0/30",
		"autostart":      true,
	})
	if r.Success || !strings.Contains(r.Error, "start openvpn failed") {
		t.Fatalf("expected start failure in fallback activate, got %+v", r)
	}
}

// ============================================================================
// Rename
// ============================================================================

func TestUc5OvpnOvlNsRenameOldNamespaceMissing(t *testing.T) {
	// netns list empty -> new namespace absent (ok) AND old namespace absent
	// -> early "nothing to rename" branch, updates state.
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		if strings.Contains(j, "netns list") {
			return uc5OvpnOvlNsEcho("")
		}
		return uc5OvpnOvlNsOK()
	})
	w := uc5OvpnOvlNsAgent(t)
	r := w.ovpnOverlayRenameCommand(map[string]interface{}{
		"exit_id":       float64(20),
		"old_exit_name": "roldA",
		"new_exit_name": "rnewA",
	})
	if r.Success || !strings.Contains(r.Error, "nothing to rename") {
		t.Fatalf("expected nothing-to-rename, got %+v", r)
	}
	if _, ok := w.ovpnOverlayState.GetExit("rnewA"); !ok {
		t.Fatal("expected new state entry created")
	}
}

func TestUc5OvpnOvlNsRenameTargetExists(t *testing.T) {
	// netns list contains the NEW namespace -> target-exists guard.
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		if strings.Contains(j, "netns list") {
			return uc5OvpnOvlNsEcho("ns-rnewB\n")
		}
		return uc5OvpnOvlNsOK()
	})
	w := uc5OvpnOvlNsAgent(t)
	r := w.ovpnOverlayRenameCommand(map[string]interface{}{
		"exit_id":       float64(21),
		"old_exit_name": "roldB",
		"new_exit_name": "rnewB",
	})
	if r.Success || !strings.Contains(r.Error, "already exists") {
		t.Fatalf("expected target-exists guard, got %+v", r)
	}
}

func TestUc5OvpnOvlNsRenameFullPathStartFails(t *testing.T) {
	// netns list echoes the OLD namespace (contains ns-roldC, but NOT ns-rnewC),
	// so the target-exists guard passes and old namespace is considered running.
	// The full rename sequence runs; the final OpenVPN start fails fast.
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		switch {
		case strings.Contains(j, "netns list"):
			return uc5OvpnOvlNsEcho("ns-roldC\n")
		case strings.HasPrefix(j, "mkdir"):
			return uc5OvpnOvlNsOK()
		case strings.HasPrefix(j, "pgrep"):
			return uc5OvpnOvlNsEcho("")
		case strings.Contains(j, "link show"):
			return uc5OvpnOvlNsFail()
		case strings.Contains(j, "openvpn"):
			return uc5OvpnOvlNsFail()
		default:
			return uc5OvpnOvlNsOK()
		}
	})
	uc5OvpnOvlNsFakeFiles(t)
	w := uc5OvpnOvlNsAgent(t)
	r := w.ovpnOverlayRenameCommand(map[string]interface{}{
		"exit_id":        float64(22),
		"old_exit_name":  "roldC",
		"new_exit_name":  "rnewC",
		"vpn_endpoint":   "1.2.3.4:1194",
		"config_content": "client\nauth-user-pass /tmp/ovpn-auth.txt\n",
		"auth_content":   "user\npass\n",
		"veth_subnet":    "10.201.22.0/30",
	})
	if r.Success || !strings.Contains(r.Error, "failed to start OpenVPN") {
		t.Fatalf("expected full-path start failure, got %+v", r)
	}
}

// ============================================================================
// List command
// ============================================================================

func TestUc5OvpnOvlNsListCommand(t *testing.T) {
	// No pid files -> empty namespace list, count 0, Success true.
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		if strings.Contains(j, "netns list") {
			return uc5OvpnOvlNsEcho("ns-l1\nns-l2\n")
		}
		return uc5OvpnOvlNsOK()
	})
	w := uc5OvpnOvlNsAgent(t)
	r := w.ovpnOverlayListCommand(map[string]interface{}{})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
	if m := r.Result.(map[string]interface{}); m["count"] != 0 {
		t.Fatalf("expected count 0, got %+v", m)
	}
	// Error path.
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd { return uc5OvpnOvlNsFail() })
	if r := w.ovpnOverlayListCommand(map[string]interface{}{}); r.Success {
		t.Fatalf("expected failure on netns list error, got %+v", r)
	}
}

// ============================================================================
// Pure system-query helpers
// ============================================================================

func TestUc5OvpnOvlNsRunningNamespaceHelpers(t *testing.T) {
	// IsOvpnOverlayNamespaceRunning: present.
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		if strings.Contains(j, "netns list") {
			return uc5OvpnOvlNsEcho("ns-present\n")
		}
		return uc5OvpnOvlNsOK()
	})
	if !IsOvpnOverlayNamespaceRunning("present") {
		t.Fatal("expected running=true")
	}
	// Absent.
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		if strings.Contains(j, "netns list") {
			return uc5OvpnOvlNsFail()
		}
		return uc5OvpnOvlNsOK()
	})
	if IsOvpnOverlayNamespaceRunning("absent") {
		t.Fatal("expected running=false on list error")
	}
}

func TestUc5OvpnOvlNsGetRunningNamespaces(t *testing.T) {
	// Lists two ns-* entries; neither has a PID file -> empty result, no error.
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		if strings.Contains(j, "netns list") {
			return uc5OvpnOvlNsEcho("ns-foo\nns-bar\nother\n")
		}
		return uc5OvpnOvlNsOK()
	})
	got, err := GetRunningOvpnOverlayNamespaces()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected 0 (no pid files), got %v", got)
	}
	// Error path.
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd { return uc5OvpnOvlNsFail() })
	if _, err := GetRunningOvpnOverlayNamespaces(); err == nil {
		t.Fatal("expected error on netns list failure")
	}
}

func TestUc5OvpnOvlNsIsOpenVPNRunningAbsentPid(t *testing.T) {
	uc5OvpnOvlNsAllOK(t)
	if IsOpenVPNRunningInNamespace("uc5-no-pidfile") {
		t.Fatal("expected false when pid file absent")
	}
}

func TestUc5OvpnOvlNsGetOverlayStatus(t *testing.T) {
	// Not running -> early return with namespace_exists=false.
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		if strings.Contains(j, "netns list") {
			return uc5OvpnOvlNsEcho("")
		}
		return uc5OvpnOvlNsOK()
	})
	st := GetOvpnOverlayStatus("gstat-absent")
	if st["namespace_exists"] != false {
		t.Fatalf("expected namespace_exists false, got %+v", st)
	}
	// Running -> namespace_exists true, tun check executed.
	uc5OvpnOvlNsDispatch(t, func(j string) *exec.Cmd {
		if strings.Contains(j, "netns list") {
			return uc5OvpnOvlNsEcho("ns-gstat-present\n")
		}
		return uc5OvpnOvlNsOK()
	})
	st = GetOvpnOverlayStatus("gstat-present")
	if st["namespace_exists"] != true || st["tun_exists"] != true {
		t.Fatalf("expected namespace+tun present, got %+v", st)
	}
}
