package main

import (
	"os/exec"
	"strings"
	"testing"
)

// This file drives the shell-out / command-output branches of
// cmd/agent/ipsec_overlay_commands.go that the existing UcAgIpsecCmd* tests
// deliberately skipped. It works by swapping the package-level execCommand var
// (defined in exec_helper.go) so the command functions -- and the
// IPSecNamespaceManager methods they delegate to -- observe canned stdout /
// exit codes instead of touching the real system.
//
// NONE of these tests may call t.Parallel(): they mutate a shared global.
// Every swap is restored via t.Cleanup. All top-level identifiers are prefixed
// with Uc2IpsecCmd for collision-free merge with sibling *_ultracov_test.go
// files.

// Uc2IpsecCmdAgent builds a zero-value WebSocketAgent; the overlay command
// functions never dereference agent state before delegating to the manager.
func Uc2IpsecCmdAgent() *WebSocketAgent { return &WebSocketAgent{} }

// Uc2IpsecCmdField extracts a field from a CommandResult's Result map (which is
// typed interface{} but always populated with a map[string]interface{} here).
func Uc2IpsecCmdField(res *CommandResult, key string) interface{} {
	m, _ := res.Result.(map[string]interface{})
	return m[key]
}

// Uc2IpsecCmdSwap swaps execCommand for the duration of the test and restores
// it on cleanup.
func Uc2IpsecCmdSwap(t *testing.T, fn func(string, ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// Uc2IpsecCmdOut returns a swap producing the given stdout with exit 0 for every
// invocation (works for .Output(), .CombinedOutput() and .Run()).
func Uc2IpsecCmdOut(stdout string) func(string, ...string) *exec.Cmd {
	return func(_ string, _ ...string) *exec.Cmd {
		return exec.Command("printf", "%s", stdout)
	}
}

// Uc2IpsecCmdOK is a swap where every command succeeds with empty output.
func Uc2IpsecCmdOK() func(string, ...string) *exec.Cmd {
	return func(_ string, _ ...string) *exec.Cmd { return exec.Command("true") }
}

// Uc2IpsecCmdFail is a swap where every command exits non-zero.
func Uc2IpsecCmdFail() func(string, ...string) *exec.Cmd {
	return func(_ string, _ ...string) *exec.Cmd { return exec.Command("false") }
}

// ---------------------------------------------------------------------------
// ipsecOverlayStartCommand
// ---------------------------------------------------------------------------

func TestUc2IpsecCmdStartSuccess(t *testing.T) {
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdOK())
	w := Uc2IpsecCmdAgent()

	res := w.ipsecOverlayStartCommand(map[string]interface{}{
		"exit_name":       "eps",
		"connection_name": "custom-conn",
		"timeout":         float64(10),
	})
	if !res.Success {
		t.Fatalf("expected success, got err=%q", res.Error)
	}
	if Uc2IpsecCmdField(res, "connection_name") != "custom-conn" {
		t.Errorf("connection_name = %v, want custom-conn", Uc2IpsecCmdField(res, "connection_name"))
	}
	if Uc2IpsecCmdField(res, "message") != "tunnel started" {
		t.Errorf("message = %v", Uc2IpsecCmdField(res, "message"))
	}
}

func TestUc2IpsecCmdStartDefaultConnectionName(t *testing.T) {
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdOK())
	w := Uc2IpsecCmdAgent()

	// No connection_name -> defaults to "overlay-<exit>". timeout 0 skips the
	// --timeout append branch.
	res := w.ipsecOverlayStartCommand(map[string]interface{}{
		"exit_name": "eps",
		"timeout":   float64(0),
	})
	if !res.Success {
		t.Fatalf("expected success, got err=%q", res.Error)
	}
	if Uc2IpsecCmdField(res, "connection_name") != "overlay-eps" {
		t.Errorf("connection_name = %v, want overlay-eps", Uc2IpsecCmdField(res, "connection_name"))
	}
}

func TestUc2IpsecCmdStartInitiateFailure(t *testing.T) {
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdFail())
	w := Uc2IpsecCmdAgent()

	res := w.ipsecOverlayStartCommand(map[string]interface{}{"exit_name": "eps"})
	if res.Success {
		t.Fatal("expected failure when initiate returns non-zero")
	}
	if !strings.Contains(res.Error, "failed to initiate connection") {
		t.Errorf("Error = %q, want it to mention initiate failure", res.Error)
	}
}

// ---------------------------------------------------------------------------
// ipsecOverlayStopCommand (always reports success; terminate failure only warns)
// ---------------------------------------------------------------------------

func TestUc2IpsecCmdStopSuccessWithForce(t *testing.T) {
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdOK())
	w := Uc2IpsecCmdAgent()

	res := w.ipsecOverlayStopCommand(map[string]interface{}{
		"exit_name":       "eps",
		"connection_name": "conn-1",
		"force":           true,
	})
	if !res.Success {
		t.Fatalf("expected success, got err=%q", res.Error)
	}
	if Uc2IpsecCmdField(res, "connection_name") != "conn-1" {
		t.Errorf("connection_name = %v", Uc2IpsecCmdField(res, "connection_name"))
	}
}

func TestUc2IpsecCmdStopTerminateFailureStillSucceeds(t *testing.T) {
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdFail())
	w := Uc2IpsecCmdAgent()

	// terminate returns non-zero -> only a warning; command still succeeds and
	// falls back to the default connection name.
	res := w.ipsecOverlayStopCommand(map[string]interface{}{"exit_name": "eps"})
	if !res.Success {
		t.Fatalf("expected success despite terminate failure, got err=%q", res.Error)
	}
	if Uc2IpsecCmdField(res, "connection_name") != "overlay-eps" {
		t.Errorf("connection_name = %v, want overlay-eps", Uc2IpsecCmdField(res, "connection_name"))
	}
}

// ---------------------------------------------------------------------------
// ipsecOverlayListCommand -> ListNamespaces parser
// ---------------------------------------------------------------------------

func TestUc2IpsecCmdListSuccess(t *testing.T) {
	// Mixed output: two ns-ipsec- entries and one unrelated namespace line.
	listing := "ns-ipsec-foo (id: 0)\nother-namespace\nns-ipsec-bar (id: 1)\n\n"
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdOut(listing))
	w := Uc2IpsecCmdAgent()

	res := w.ipsecOverlayListCommand(map[string]interface{}{})
	if !res.Success {
		t.Fatalf("expected success, got err=%q", res.Error)
	}
	if Uc2IpsecCmdField(res, "count") != 2 {
		t.Errorf("count = %v, want 2", Uc2IpsecCmdField(res, "count"))
	}
	names, ok := Uc2IpsecCmdField(res, "namespaces").([]string)
	if !ok {
		t.Fatalf("namespaces not []string: %T", Uc2IpsecCmdField(res, "namespaces"))
	}
	if len(names) != 2 || names[0] != "ns-ipsec-foo" || names[1] != "ns-ipsec-bar" {
		t.Errorf("namespaces = %v, want [ns-ipsec-foo ns-ipsec-bar]", names)
	}
}

func TestUc2IpsecCmdListError(t *testing.T) {
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdFail())
	w := Uc2IpsecCmdAgent()

	res := w.ipsecOverlayListCommand(map[string]interface{}{})
	if res.Success {
		t.Fatal("expected failure when `ip netns list` errors")
	}
	if !strings.Contains(res.Error, "failed to list namespaces") {
		t.Errorf("Error = %q", res.Error)
	}
}

// ---------------------------------------------------------------------------
// ipsecOverlayHealthCheckCommand -> CheckNamespaceHealth + GetExternalIP
// ---------------------------------------------------------------------------

func TestUc2IpsecCmdHealthCheckUnhealthy(t *testing.T) {
	// Empty listing -> namespace not found -> unhealthy, GetExternalIP skipped.
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdOut(""))
	w := Uc2IpsecCmdAgent()

	res := w.ipsecOverlayHealthCheckCommand(map[string]interface{}{"exit_name": "eps"})
	if !res.Success {
		t.Fatalf("expected success wrapper, got err=%q", res.Error)
	}
	if Uc2IpsecCmdField(res, "healthy") != false {
		t.Errorf("healthy = %v, want false", Uc2IpsecCmdField(res, "healthy"))
	}
	if Uc2IpsecCmdField(res, "health_msg") != "namespace does not exist" {
		t.Errorf("health_msg = %v", Uc2IpsecCmdField(res, "health_msg"))
	}
	if Uc2IpsecCmdField(res, "external_ip") != "" {
		t.Errorf("external_ip = %v, want empty", Uc2IpsecCmdField(res, "external_ip"))
	}
}

func TestUc2IpsecCmdHealthCheckHealthy(t *testing.T) {
	// Output contains both the namespace token (namespaceExists) and ESTABLISHED
	// (active SA). ping/charon .Run() exit 0. GetExternalIP then runs but the
	// same output is not a valid IP, so external_ip stays empty.
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdOut("ns-ipsec-eps ESTABLISHED"))
	w := Uc2IpsecCmdAgent()

	res := w.ipsecOverlayHealthCheckCommand(map[string]interface{}{"exit_name": "eps"})
	if !res.Success {
		t.Fatalf("expected success, got err=%q", res.Error)
	}
	if Uc2IpsecCmdField(res, "healthy") != true {
		t.Errorf("healthy = %v, want true (msg=%v)", Uc2IpsecCmdField(res, "healthy"), Uc2IpsecCmdField(res, "health_msg"))
	}
	if Uc2IpsecCmdField(res, "health_msg") != "healthy" {
		t.Errorf("health_msg = %v, want healthy", Uc2IpsecCmdField(res, "health_msg"))
	}
}

// ---------------------------------------------------------------------------
// ipsecOverlayStatusCommand
// ---------------------------------------------------------------------------

func TestUc2IpsecCmdStatusNotCreated(t *testing.T) {
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdOut(""))
	w := Uc2IpsecCmdAgent()

	res := w.ipsecOverlayStatusCommand(map[string]interface{}{"exit_name": "eps"})
	if !res.Success {
		t.Fatalf("expected success, got err=%q", res.Error)
	}
	if Uc2IpsecCmdField(res, "exists") != false {
		t.Errorf("exists = %v, want false", Uc2IpsecCmdField(res, "exists"))
	}
	if Uc2IpsecCmdField(res, "status") != "not_created" {
		t.Errorf("status = %v, want not_created", Uc2IpsecCmdField(res, "status"))
	}
}

func TestUc2IpsecCmdStatusExists(t *testing.T) {
	// Namespace token present + ESTABLISHED -> exists=true, healthy=true.
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdOut("ns-ipsec-eps ESTABLISHED"))
	w := Uc2IpsecCmdAgent()

	res := w.ipsecOverlayStatusCommand(map[string]interface{}{
		"exit_name": "eps",
		"exit_id":   float64(3),
	})
	if !res.Success {
		t.Fatalf("expected success, got err=%q", res.Error)
	}
	if Uc2IpsecCmdField(res, "exists") != true {
		t.Errorf("exists = %v, want true", Uc2IpsecCmdField(res, "exists"))
	}
	if Uc2IpsecCmdField(res, "namespace") != "ns-ipsec-eps" {
		t.Errorf("namespace = %v, want ns-ipsec-eps", Uc2IpsecCmdField(res, "namespace"))
	}
	if Uc2IpsecCmdField(res, "healthy") != true {
		t.Errorf("healthy = %v, want true", Uc2IpsecCmdField(res, "healthy"))
	}
	if !strings.Contains(Uc2IpsecCmdField(res, "sa_status").(string), "ESTABLISHED") {
		t.Errorf("sa_status = %v, want it to contain ESTABLISHED", Uc2IpsecCmdField(res, "sa_status"))
	}
}

// ---------------------------------------------------------------------------
// ipsecOverlaySetupRoutingCommand
// ---------------------------------------------------------------------------

func TestUc2IpsecCmdSetupRoutingWithEndpoint(t *testing.T) {
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdOK())
	w := Uc2IpsecCmdAgent()

	res := w.ipsecOverlaySetupRoutingCommand(map[string]interface{}{
		"exit_name":    "eps",
		"exit_id":      float64(4),
		"vpn_endpoint": "203.0.113.5",
	})
	if !res.Success {
		t.Fatalf("expected success, got err=%q", res.Error)
	}
	if Uc2IpsecCmdField(res, "vpn_endpoint") != "203.0.113.5" {
		t.Errorf("vpn_endpoint = %v", Uc2IpsecCmdField(res, "vpn_endpoint"))
	}
	if Uc2IpsecCmdField(res, "message") != "routing and firewall configured" {
		t.Errorf("message = %v", Uc2IpsecCmdField(res, "message"))
	}
}

func TestUc2IpsecCmdSetupRoutingNoEndpoint(t *testing.T) {
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdOK())
	w := Uc2IpsecCmdAgent()

	// No vpn_endpoint -> skips the ExecInNamespace route-add branch.
	res := w.ipsecOverlaySetupRoutingCommand(map[string]interface{}{
		"exit_name": "eps",
		"exit_id":   float64(4),
	})
	if !res.Success {
		t.Fatalf("expected success, got err=%q", res.Error)
	}
	if Uc2IpsecCmdField(res, "vpn_endpoint") != "" {
		t.Errorf("vpn_endpoint = %v, want empty", Uc2IpsecCmdField(res, "vpn_endpoint"))
	}
}

// ---------------------------------------------------------------------------
// ipsecOverlayDeleteCommand -> stop + DeleteConfig + DeleteNamespace
// ---------------------------------------------------------------------------

func TestUc2IpsecCmdDeleteSuccess(t *testing.T) {
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdOK())
	w := Uc2IpsecCmdAgent()

	res := w.ipsecOverlayDeleteCommand(map[string]interface{}{
		"exit_name": "eps",
		"exit_id":   float64(5),
	})
	if !res.Success {
		t.Fatalf("expected success, got err=%q", res.Error)
	}
	if Uc2IpsecCmdField(res, "message") != "namespace deleted" {
		t.Errorf("message = %v", Uc2IpsecCmdField(res, "message"))
	}
}

func TestUc2IpsecCmdDeleteNamespaceError(t *testing.T) {
	// Every command fails -> DeleteNamespace's final `ip netns delete` errors,
	// so the delete command reports failure.
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdFail())
	w := Uc2IpsecCmdAgent()

	res := w.ipsecOverlayDeleteCommand(map[string]interface{}{
		"exit_name": "eps",
		"exit_id":   float64(5),
	})
	if res.Success {
		t.Fatal("expected failure when `ip netns delete` errors")
	}
	if !strings.Contains(res.Error, "failed to delete namespace") {
		t.Errorf("Error = %q", res.Error)
	}
}

// ---------------------------------------------------------------------------
// ipsecOverlayDeactivateCommand
// ---------------------------------------------------------------------------

func TestUc2IpsecCmdDeactivateKeepNamespace(t *testing.T) {
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdOK())
	w := Uc2IpsecCmdAgent()

	res := w.ipsecOverlayDeactivateCommand(map[string]interface{}{"exit_name": "eps"})
	if !res.Success {
		t.Fatalf("expected success, got err=%q", res.Error)
	}
	if Uc2IpsecCmdField(res, "status") != "deactivated" {
		t.Errorf("status = %v, want deactivated", Uc2IpsecCmdField(res, "status"))
	}
}

func TestUc2IpsecCmdDeactivateWithDelete(t *testing.T) {
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdOK())
	w := Uc2IpsecCmdAgent()

	// delete_namespace=true routes into ipsecOverlayDeleteCommand.
	res := w.ipsecOverlayDeactivateCommand(map[string]interface{}{
		"exit_name":        "eps",
		"exit_id":          float64(6),
		"delete_namespace": true,
	})
	if !res.Success {
		t.Fatalf("expected success, got err=%q", res.Error)
	}
	if Uc2IpsecCmdField(res, "message") != "namespace deleted" {
		t.Errorf("message = %v, want namespace deleted", Uc2IpsecCmdField(res, "message"))
	}
}

// ---------------------------------------------------------------------------
// ipsecOverlayCreateCommand
// ---------------------------------------------------------------------------

func TestUc2IpsecCmdCreateAlreadyExists(t *testing.T) {
	// namespaceExists sees the token -> CreateNamespace short-circuits to
	// getNamespaceInfo and returns the existing info.
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdOut("ns-ipsec-eps (id: 1)"))
	w := Uc2IpsecCmdAgent()

	res := w.ipsecOverlayCreateCommand(map[string]interface{}{
		"exit_name": "eps",
		"exit_id":   float64(1),
	})
	if !res.Success {
		t.Fatalf("expected success, got err=%q", res.Error)
	}
	if Uc2IpsecCmdField(res, "namespace") != "ns-ipsec-eps" {
		t.Errorf("namespace = %v, want ns-ipsec-eps", Uc2IpsecCmdField(res, "namespace"))
	}
	if Uc2IpsecCmdField(res, "exit_name") != "eps" {
		t.Errorf("exit_name = %v", Uc2IpsecCmdField(res, "exit_name"))
	}
}

func TestUc2IpsecCmdCreateInvalidName(t *testing.T) {
	// A space is not a valid namespace char -> CreateNamespace rejects before
	// any shell-out.
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdOK())
	w := Uc2IpsecCmdAgent()

	res := w.ipsecOverlayCreateCommand(map[string]interface{}{
		"exit_name": "bad name",
		"exit_id":   float64(9),
	})
	if res.Success {
		t.Fatal("expected failure for invalid namespace name")
	}
	if !strings.Contains(res.Error, "failed to create namespace") {
		t.Errorf("Error = %q", res.Error)
	}
}

// ---------------------------------------------------------------------------
// ipsecOverlayActivateCommand (create-namespace failure branch)
// ---------------------------------------------------------------------------

func TestUc2IpsecCmdActivateCreateFailure(t *testing.T) {
	// Passes the required-arg gate (exit_name/exit_id/server_hostname set) and
	// exercises the authMethod/localID defaulting, then fails at CreateNamespace
	// due to the invalid name -- no config file is written.
	Uc2IpsecCmdSwap(t, Uc2IpsecCmdOK())
	w := Uc2IpsecCmdAgent()

	res := w.ipsecOverlayActivateCommand(map[string]interface{}{
		"exit_name":       "bad name",
		"exit_id":         float64(7),
		"server_hostname": "vpn.example.com",
	})
	if res.Success {
		t.Fatal("expected failure at CreateNamespace")
	}
	if !strings.Contains(res.Error, "failed to create namespace") {
		t.Errorf("Error = %q", res.Error)
	}
}
