package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// ============================================================================
// Coverage tests for websocket_agent_ovpn_overlay_namespace.go
//
// Strategy: the file funnels every privileged action through the swappable
// package-level primitives (execCommand, writeFileWithSudo, mkdirWithSudo,
// readFileWithSudo, ...). We swap those with fakes backed by /bin/true,
// /bin/false and printf so we can drive success and error branches of the
// command handlers, output parsers and cleanup helpers without a live kernel,
// namespaces, sudo or a WebSocket.
//
// HARD RULE: these tests mutate process-global vars -> NEVER t.Parallel();
// every swap is restored via t.Cleanup.
// ============================================================================

// ---- fake *exec.Cmd builders -------------------------------------------------

func uc3OvpnNsTrue() *exec.Cmd  { return exec.Command("true") }  // Run/Output ok, empty output
func uc3OvpnNsFalse() *exec.Cmd { return exec.Command("false") } // Run/Output error

func uc3OvpnNsEcho(s string) *exec.Cmd { return exec.Command("printf", "%s", s) }

// uc3OvpnNsShFail emits out on stdout then exits non-zero (for CombinedOutput
// content-sniffing branches).
func uc3OvpnNsShFail(out string) *exec.Cmd {
	return exec.Command("sh", "-c", "printf '%s' '"+out+"'; exit 1")
}

// ---- swap helpers ------------------------------------------------------------

func uc3OvpnNsSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

func uc3OvpnNsSwapFileNoops(t *testing.T) {
	t.Helper()
	ow := writeFileWithSudo
	om := mkdirWithSudo
	oa := appendFileWithSudo
	t.Cleanup(func() {
		writeFileWithSudo = ow
		mkdirWithSudo = om
		appendFileWithSudo = oa
	})
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error { return nil }
	mkdirWithSudo = func(path string, perm os.FileMode) error { return nil }
	appendFileWithSudo = func(path string, data []byte) error { return nil }
}

// allTrue returns a mock where every command succeeds with empty output.
func uc3OvpnNsAllTrue(name string, args ...string) *exec.Cmd { return uc3OvpnNsTrue() }

// joined helper for matcher mocks.
func uc3OvpnNsJoin(name string, args ...string) string {
	return name + " " + strings.Join(args, " ")
}

// ============================================================================
// ovpnOverlayNamespaceCreateCommand
// ============================================================================

func TestUc3OvpnNsNamespaceCreateValidation(t *testing.T) {
	w := &WebSocketAgent{}

	if r := w.ovpnOverlayNamespaceCreateCommand(map[string]interface{}{}); r.Success {
		t.Fatalf("expected failure for missing exit_name")
	}
	if r := w.ovpnOverlayNamespaceCreateCommand(map[string]interface{}{"exit_name": "foo"}); r.Success {
		t.Fatalf("expected failure for missing exit_id")
	}
	r := w.ovpnOverlayNamespaceCreateCommand(map[string]interface{}{"exit_name": "bad name!", "exit_id": float64(5)})
	if r.Success || !strings.Contains(r.Error, "invalid exit_name") {
		t.Fatalf("expected invalid exit_name failure, got %+v", r)
	}
}

func TestUc3OvpnNsNamespaceCreateSuccessFullPath(t *testing.T) {
	uc3OvpnNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		j := uc3OvpnNsJoin(name, args...)
		// veth does not yet exist -> exercise the create branch
		if strings.Contains(j, "link show") {
			return uc3OvpnNsFalse()
		}
		return uc3OvpnNsTrue()
	})

	w := &WebSocketAgent{}
	r := w.ovpnOverlayNamespaceCreateCommand(map[string]interface{}{
		"exit_name": "uc3exit", "exit_id": float64(7),
	})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
	m, ok := r.Result.(map[string]interface{})
	if !ok || m["namespace"] != "ns-uc3exit" {
		t.Fatalf("unexpected result: %+v", r.Result)
	}
}

func TestUc3OvpnNsNamespaceCreateVethExistsBranch(t *testing.T) {
	// Every command (including "link show") succeeds -> veth-already-exists branch.
	uc3OvpnNsSwapExec(t, uc3OvpnNsAllTrue)
	w := &WebSocketAgent{}
	r := w.ovpnOverlayNamespaceCreateCommand(map[string]interface{}{
		"exit_name": "uc3exit2", "exit_id": float64(8),
	})
	if !r.Success {
		t.Fatalf("expected success (veth exists branch), got %+v", r)
	}
}

func TestUc3OvpnNsNamespaceCreateNamespaceAlreadyExists(t *testing.T) {
	// `ip netns list` reports the namespace -> createOvpnNetworkNamespace early return.
	uc3OvpnNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		j := uc3OvpnNsJoin(name, args...)
		if strings.Contains(j, "netns list") {
			return uc3OvpnNsEcho("ns-uc3exists")
		}
		if strings.Contains(j, "link show") {
			return uc3OvpnNsFalse()
		}
		return uc3OvpnNsTrue()
	})
	w := &WebSocketAgent{}
	r := w.ovpnOverlayNamespaceCreateCommand(map[string]interface{}{
		"exit_name": "uc3exists", "exit_id": float64(9),
	})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
}

// ============================================================================
// ovpnOverlaySetupRoutingCommand / setupOvpnVethRoutingByID
// ============================================================================

func TestUc3OvpnNsSetupRoutingValidation(t *testing.T) {
	w := &WebSocketAgent{}
	if r := w.ovpnOverlaySetupRoutingCommand(map[string]interface{}{}); r.Success {
		t.Fatalf("expected failure for missing exit_name")
	}
	if r := w.ovpnOverlaySetupRoutingCommand(map[string]interface{}{"exit_name": "foo"}); r.Success {
		t.Fatalf("expected failure for missing exit_id")
	}
}

func TestUc3OvpnNsSetupRoutingWithGatewayCIDR(t *testing.T) {
	uc3OvpnNsSwapExec(t, uc3OvpnNsAllTrue)
	w := &WebSocketAgent{}
	r := w.ovpnOverlaySetupRoutingCommand(map[string]interface{}{
		"exit_name":    "uc3r",
		"exit_id":      float64(5),
		"vpn_endpoint": "1.2.3.4:1194",
		"veth_subnet":  "10.201.5.0/30",
	})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
}

func TestUc3OvpnNsSetupRoutingFallbackCalc(t *testing.T) {
	// No veth_subnet, no state -> local CalculateOvpnVethSubnet fallback path.
	uc3OvpnNsSwapExec(t, uc3OvpnNsAllTrue)
	w := &WebSocketAgent{}
	r := w.ovpnOverlaySetupRoutingCommand(map[string]interface{}{
		"exit_name":    "uc3r2",
		"exit_id":      float64(6),
		"vpn_endpoint": "5.6.7.8",
	})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
}

func TestUc3OvpnNsSetupRoutingStateFallback(t *testing.T) {
	// veth_subnet resolved from agent state entry.
	uc3OvpnNsSwapExec(t, uc3OvpnNsAllTrue)
	st := NewOvpnOverlayState("uc3-agent")
	st.SetExit(&OvpnOverlayExitEntry{ExitName: "uc3r3", ExitID: 11, VethSubnet: "10.201.11.0/30"})
	w := &WebSocketAgent{ovpnOverlayState: st}
	r := w.ovpnOverlaySetupRoutingCommand(map[string]interface{}{
		"exit_name":    "uc3r3",
		"exit_id":      float64(11),
		"vpn_endpoint": "9.9.9.9:1194",
	})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
}

// ============================================================================
// ovpnOverlayStopCommand / stopOpenVPNInNamespace (pid-absent fast path)
// ============================================================================

func TestUc3OvpnNsStopValidation(t *testing.T) {
	w := &WebSocketAgent{}
	if r := w.ovpnOverlayStopCommand(map[string]interface{}{}); r.Success {
		t.Fatalf("expected failure for missing exit_name")
	}
}

func TestUc3OvpnNsStopSuccessNoPidFile(t *testing.T) {
	uc3OvpnNsSwapExec(t, uc3OvpnNsAllTrue)
	w := &WebSocketAgent{}
	r := w.ovpnOverlayStopCommand(map[string]interface{}{"exit_name": "uc3-nope-stop-xyz"})
	if !r.Success {
		t.Fatalf("expected success (no pid file), got %+v", r)
	}
}

// ============================================================================
// ovpnOverlayNamespaceDeleteCommand (full cleanup, pid absent)
// ============================================================================

func TestUc3OvpnNsNamespaceDeleteValidation(t *testing.T) {
	w := &WebSocketAgent{}
	if r := w.ovpnOverlayNamespaceDeleteCommand(map[string]interface{}{}); r.Success {
		t.Fatalf("expected failure for missing exit_name")
	}
	if r := w.ovpnOverlayNamespaceDeleteCommand(map[string]interface{}{"exit_name": "foo"}); r.Success {
		t.Fatalf("expected failure for missing exit_id")
	}
}

func TestUc3OvpnNsNamespaceDeleteFullCleanup(t *testing.T) {
	uc3OvpnNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		j := uc3OvpnNsJoin(name, args...)
		// namespace list empty (for verify), veth absent (for verify) -> verified true
		if strings.Contains(j, "netns list") {
			return uc3OvpnNsEcho("")
		}
		if strings.Contains(j, "link show") {
			return uc3OvpnNsFalse()
		}
		return uc3OvpnNsTrue()
	})
	st := NewOvpnOverlayState("uc3-agent")
	st.SetExit(&OvpnOverlayExitEntry{ExitName: "uc3del", ExitID: 12})
	w := &WebSocketAgent{ovpnOverlayState: st}
	r := w.ovpnOverlayNamespaceDeleteCommand(map[string]interface{}{
		"exit_name": "uc3del", "exit_id": float64(12),
	})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
	m, ok := r.Result.(map[string]interface{})
	if !ok || m["namespace_deleted"] != true {
		t.Fatalf("expected namespace_deleted=true, got %+v", r.Result)
	}
	if _, still := st.GetExit("uc3del"); still {
		t.Fatalf("expected exit removed from state")
	}
}

// ============================================================================
// deleteOvpnNetworkNamespace (direct)
// ============================================================================

func TestUc3OvpnNsDeleteNetworkNamespace(t *testing.T) {
	w := &WebSocketAgent{}

	// success
	uc3OvpnNsSwapExec(t, uc3OvpnNsAllTrue)
	if err := w.deleteOvpnNetworkNamespace("ns-uc3a"); err != nil {
		t.Fatalf("expected nil on success, got %v", err)
	}
}

func TestUc3OvpnNsDeleteNetworkNamespaceNoSuchFile(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvpnNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvpnNsShFail("Cannot remove namespace: No such file or directory")
	})
	if err := w.deleteOvpnNetworkNamespace("ns-uc3b"); err != nil {
		t.Fatalf("expected nil for 'No such file', got %v", err)
	}
}

func TestUc3OvpnNsDeleteNetworkNamespaceRealError(t *testing.T) {
	w := &WebSocketAgent{}
	uc3OvpnNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvpnNsFalse()
	})
	if err := w.deleteOvpnNetworkNamespace("ns-uc3c"); err == nil {
		t.Fatalf("expected error for generic failure")
	}
}

// ============================================================================
// verifyOvpnOverlayDeleted (direct)
// ============================================================================

func TestUc3OvpnNsVerifyDeletedTrue(t *testing.T) {
	uc3OvpnNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		j := uc3OvpnNsJoin(name, args...)
		if strings.Contains(j, "netns list") {
			return uc3OvpnNsEcho("") // namespace gone
		}
		if strings.Contains(j, "link show") {
			return uc3OvpnNsFalse() // veth gone
		}
		return uc3OvpnNsTrue()
	})
	w := &WebSocketAgent{}
	if !w.verifyOvpnOverlayDeleted("ns-uc3gone", "/nonexistent/uc3/none.conf", "v0-ovpn-99") {
		t.Fatalf("expected verified true")
	}
}

func TestUc3OvpnNsVerifyDeletedNamespaceStillThere(t *testing.T) {
	uc3OvpnNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		j := uc3OvpnNsJoin(name, args...)
		if strings.Contains(j, "netns list") {
			return uc3OvpnNsEcho("ns-uc3still")
		}
		return uc3OvpnNsTrue()
	})
	w := &WebSocketAgent{}
	if w.verifyOvpnOverlayDeleted("ns-uc3still", "/nonexistent/uc3/none.conf", "v0-ovpn-1") {
		t.Fatalf("expected verified false when namespace persists")
	}
}

// ============================================================================
// ovpnOverlayStatusCommand
// ============================================================================

func TestUc3OvpnNsStatusValidation(t *testing.T) {
	w := &WebSocketAgent{}
	if r := w.ovpnOverlayStatusCommand(map[string]interface{}{}); r.Success {
		t.Fatalf("expected failure for missing exit_name")
	}
}

func TestUc3OvpnNsStatusNamespaceAbsent(t *testing.T) {
	uc3OvpnNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvpnNsEcho("") // netns list -> empty; namespace_exists false
	})
	w := &WebSocketAgent{}
	r := w.ovpnOverlayStatusCommand(map[string]interface{}{"exit_name": "uc3st", "exit_id": float64(3)})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
	m := r.Result.(map[string]interface{})
	if m["namespace_exists"].(bool) {
		t.Fatalf("expected namespace_exists=false")
	}
}

func TestUc3OvpnNsStatusNamespacePresent(t *testing.T) {
	uc3OvpnNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		j := uc3OvpnNsJoin(name, args...)
		if strings.Contains(j, "netns list") {
			return uc3OvpnNsEcho("ns-uc3up")
		}
		return uc3OvpnNsTrue()
	})
	w := &WebSocketAgent{}
	r := w.ovpnOverlayStatusCommand(map[string]interface{}{"exit_name": "uc3up", "exit_id": float64(4)})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
	m := r.Result.(map[string]interface{})
	if !m["namespace_exists"].(bool) {
		t.Fatalf("expected namespace_exists=true")
	}
}

// ============================================================================
// ovpnOverlayDeactivateCommand + CleanupOvpnOverlayNamespace
// ============================================================================

func TestUc3OvpnNsDeactivateValidation(t *testing.T) {
	w := &WebSocketAgent{}
	if r := w.ovpnOverlayDeactivateCommand(map[string]interface{}{}); r.Success {
		t.Fatalf("expected failure for missing exit_name")
	}
}

func TestUc3OvpnNsDeactivateFallbackCleanup(t *testing.T) {
	// startup nil -> manual CleanupOvpnOverlayNamespace fallback.
	uc3OvpnNsSwapExec(t, uc3OvpnNsAllTrue)
	w := &WebSocketAgent{}
	r := w.ovpnOverlayDeactivateCommand(map[string]interface{}{
		"exit_name": "uc3deact", "exit_id": float64(2), "remove_autostart": true,
	})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
}

func TestUc3OvpnNsCleanupNamespaceDirect(t *testing.T) {
	uc3OvpnNsSwapExec(t, uc3OvpnNsAllTrue)
	if err := CleanupOvpnOverlayNamespace("uc3-cleanup-nopid", 21); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

// ============================================================================
// ovpnOverlayListCommand + GetRunningOvpnOverlayNamespaces
// ============================================================================

func TestUc3OvpnNsListSuccessEmpty(t *testing.T) {
	uc3OvpnNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvpnNsEcho("") // no namespaces
	})
	w := &WebSocketAgent{}
	r := w.ovpnOverlayListCommand(map[string]interface{}{})
	if !r.Success {
		t.Fatalf("expected success, got %+v", r)
	}
	m := r.Result.(map[string]interface{})
	if m["count"].(int) != 0 {
		t.Fatalf("expected count 0, got %v", m["count"])
	}
}

func TestUc3OvpnNsListError(t *testing.T) {
	uc3OvpnNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvpnNsFalse() // netns list fails
	})
	w := &WebSocketAgent{}
	r := w.ovpnOverlayListCommand(map[string]interface{}{})
	if r.Success {
		t.Fatalf("expected failure when netns list errors")
	}
}

func TestUc3OvpnNsGetRunningNamespaces(t *testing.T) {
	// namespaces listed but no matching pid files -> filtered out.
	uc3OvpnNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvpnNsEcho("ns-uc3none1\nns-uc3none2\n")
	})
	res, err := GetRunningOvpnOverlayNamespaces()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 0 {
		t.Fatalf("expected empty (no pid files), got %v", res)
	}
}

func TestUc3OvpnNsGetRunningNamespacesError(t *testing.T) {
	uc3OvpnNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvpnNsFalse()
	})
	if _, err := GetRunningOvpnOverlayNamespaces(); err == nil {
		t.Fatalf("expected error")
	}
}

// ============================================================================
// IsOvpnOverlayNamespaceRunning / IsOpenVPNRunningInNamespace / GetOvpnOverlayStatus
// ============================================================================

func TestUc3OvpnNsIsNamespaceRunning(t *testing.T) {
	uc3OvpnNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvpnNsEcho("ns-uc3runner")
	})
	if !IsOvpnOverlayNamespaceRunning("uc3runner") {
		t.Fatalf("expected true")
	}
	if IsOvpnOverlayNamespaceRunning("uc3-not-there") {
		t.Fatalf("expected false for absent namespace")
	}
}

func TestUc3OvpnNsIsNamespaceRunningError(t *testing.T) {
	uc3OvpnNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvpnNsFalse()
	})
	if IsOvpnOverlayNamespaceRunning("anything") {
		t.Fatalf("expected false on list error")
	}
}

func TestUc3OvpnNsIsOpenVPNRunningNoPid(t *testing.T) {
	if IsOpenVPNRunningInNamespace("uc3-nopid-abcxyz") {
		t.Fatalf("expected false when pid file absent")
	}
}

func TestUc3OvpnNsGetOverlayStatusNotRunning(t *testing.T) {
	uc3OvpnNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvpnNsEcho("") // namespace not present
	})
	st := GetOvpnOverlayStatus("uc3-status-none")
	if st["namespace_exists"].(bool) {
		t.Fatalf("expected namespace_exists=false")
	}
}

// ============================================================================
// ovpnOverlayConfigSyncCommand (error branches)
// ============================================================================

func TestUc3OvpnNsConfigSyncErrors(t *testing.T) {
	w := &WebSocketAgent{}

	if r := w.ovpnOverlayConfigSyncCommand(map[string]interface{}{}); r.Success {
		t.Fatalf("expected failure for missing exits")
	}
	if r := w.ovpnOverlayConfigSyncCommand(map[string]interface{}{"exits": "notarray"}); r.Success {
		t.Fatalf("expected failure for non-array exits")
	}
	// valid array but nil state
	r := w.ovpnOverlayConfigSyncCommand(map[string]interface{}{"exits": []interface{}{}})
	if r.Success || !strings.Contains(r.Error, "state not initialized") {
		t.Fatalf("expected state-not-initialized failure, got %+v", r)
	}
}

// ============================================================================
// ovpnOverlayActivateCommand (validation branches)
// ============================================================================

func TestUc3OvpnNsActivateValidation(t *testing.T) {
	w := &WebSocketAgent{}

	if r := w.ovpnOverlayActivateCommand(map[string]interface{}{}); r.Success {
		t.Fatalf("expected failure for missing exit_name/config")
	}
	if r := w.ovpnOverlayActivateCommand(map[string]interface{}{"exit_name": "foo"}); r.Success {
		t.Fatalf("expected failure for missing config_content")
	}
	r := w.ovpnOverlayActivateCommand(map[string]interface{}{
		"exit_name": "bad name!", "config_content": "client\n",
	})
	if r.Success || !strings.Contains(r.Error, "invalid exit_name") {
		t.Fatalf("expected invalid exit_name failure, got %+v", r)
	}
}

// ============================================================================
// ovpnOverlayRenameCommand
// ============================================================================

func TestUc3OvpnNsRenameValidation(t *testing.T) {
	w := &WebSocketAgent{}

	cases := []map[string]interface{}{
		{},                      // exit_id 0
		{"exit_id": float64(1)}, // old missing
		{"exit_id": float64(1), "old_exit_name": "a"},                            // new missing
		{"exit_id": float64(1), "old_exit_name": "a", "new_exit_name": "a"},      // same
		{"exit_id": float64(1), "old_exit_name": "a", "new_exit_name": "bad !x"}, // invalid new
	}
	for i, args := range cases {
		if r := w.ovpnOverlayRenameCommand(args); r.Success {
			t.Fatalf("case %d: expected failure, got success", i)
		}
	}
}

func TestUc3OvpnNsRenameTargetExists(t *testing.T) {
	uc3OvpnNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		// netns list reports the target namespace already present
		return uc3OvpnNsEcho("ns-uc3new")
	})
	w := &WebSocketAgent{}
	r := w.ovpnOverlayRenameCommand(map[string]interface{}{
		"exit_id": float64(3), "old_exit_name": "uc3old", "new_exit_name": "uc3new",
	})
	if r.Success || !strings.Contains(r.Error, "already exists") {
		t.Fatalf("expected 'already exists' failure, got %+v", r)
	}
}

func TestUc3OvpnNsRenameNothingToRename(t *testing.T) {
	// netns list empty -> target absent (proceed) AND old namespace not running.
	uc3OvpnNsSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc3OvpnNsEcho("")
	})
	st := NewOvpnOverlayState("uc3-agent")
	w := &WebSocketAgent{ovpnOverlayState: st}
	r := w.ovpnOverlayRenameCommand(map[string]interface{}{
		"exit_id":       float64(4),
		"old_exit_name": "uc3oldabsent",
		"new_exit_name": "uc3newname",
		"veth_subnet":   "10.201.4.0/30",
		"autostart":     true,
	})
	if r.Success || !strings.Contains(r.Error, "nothing to rename") {
		t.Fatalf("expected 'nothing to rename' failure, got %+v", r)
	}
	// state should now hold the new entry (inactive)
	if e, ok := st.GetExit("uc3newname"); !ok || e.Status != "inactive" {
		t.Fatalf("expected new inactive state entry, got %+v ok=%v", e, ok)
	}
}

// silence unused file-noop helper if a future edit drops its callers
var _ = uc3OvpnNsSwapFileNoops
