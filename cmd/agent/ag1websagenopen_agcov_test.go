package main

import (
	"os/exec"
	"strings"
	"testing"
)

// Tests for cmd/agent/websocket_agent_openvpn.go

// ---------------------------------------------------------------------------
// sendOpenVPNActivityEvent (PURE - guarded on nil conn, no network I/O)
// ---------------------------------------------------------------------------

func TestAG1WebsAgenOpen_sendOpenVPNActivityEvent_NilConn(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	// conn is nil -> function must log and return without panicking.
	w.sendOpenVPNActivityEvent("openvpn_started", "if0", map[string]interface{}{"pid": 123})
}

// ---------------------------------------------------------------------------
// startOpenVPNInterfaceCommand (PURE) - missing-arg fast path (no exec calls)
// ---------------------------------------------------------------------------

func TestAG1WebsAgenOpen_startOpenVPNInterfaceCommand_MissingName(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	res := w.startOpenVPNInterfaceCommand(map[string]interface{}{})
	if res.Success {
		t.Fatalf("expected failure when interface_name missing")
	}
	if !strings.Contains(res.Error, "interface_name is required") {
		t.Fatalf("unexpected error: %q", res.Error)
	}
}

// startOpenVPNInterfaceCommand success path: swap execCommand so systemctl
// start/is-active succeed deterministically, table-100 route setup and
// config introspection see empty output, and no real system is touched.
func TestAG1WebsAgenOpen_startOpenVPNInterfaceCommand_Success(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	routeNoSudoThroughExecCommand(t)
	execCommand = func(name string, args ...string) *exec.Cmd {
		for _, a := range args {
			if a == "is-active" {
				// #nosec G204 -- constant, canned test output
				return exec.Command("printf", "%s", "active")
			}
		}
		// #nosec G204 -- constant, no-op success stub
		return exec.Command("true")
	}

	w := &WebSocketAgent{}
	res := w.startOpenVPNInterfaceCommand(map[string]interface{}{"interface_name": "ovtest0"})
	if !res.Success {
		t.Fatalf("expected success, got error=%q", res.Error)
	}
	m, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map result, got %T", res.Result)
	}
	if m["status"] != "active" {
		t.Errorf("expected status=active, got %v", m["status"])
	}
}

// ---------------------------------------------------------------------------
// restartOpenVPNInterfaceCommand (EXEC)
// ---------------------------------------------------------------------------

func TestAG1WebsAgenOpen_restartOpenVPNInterfaceCommand_MissingName(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	res := w.restartOpenVPNInterfaceCommand(map[string]interface{}{})
	if res.Success {
		t.Fatalf("expected failure when interface_name missing")
	}
}

func TestAG1WebsAgenOpen_restartOpenVPNInterfaceCommand_RestartFails(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	routeNoSudoThroughExecCommand(t)
	execCommand = func(name string, args ...string) *exec.Cmd {
		for _, a := range args {
			if a == "restart" {
				// #nosec G204 -- constant, forces failure branch
				return exec.Command("false")
			}
		}
		// #nosec G204 -- constant, no-op success stub
		return exec.Command("true")
	}

	w := &WebSocketAgent{}
	res := w.restartOpenVPNInterfaceCommand(map[string]interface{}{"interface_name": "ovtest0"})
	if res.Success {
		t.Fatalf("expected failure when systemctl restart fails")
	}
	if !strings.Contains(res.Error, "failed to restart") {
		t.Fatalf("unexpected error: %q", res.Error)
	}
}

func TestAG1WebsAgenOpen_restartOpenVPNInterfaceCommand_Success(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	routeNoSudoThroughExecCommand(t)
	execCommand = func(name string, args ...string) *exec.Cmd {
		for _, a := range args {
			if a == "is-active" {
				// #nosec G204 -- constant, canned test output
				return exec.Command("printf", "%s", "active")
			}
		}
		// #nosec G204 -- constant, no-op success stub
		return exec.Command("true")
	}

	w := &WebSocketAgent{}
	res := w.restartOpenVPNInterfaceCommand(map[string]interface{}{"interface_name": "ovtest0"})
	if !res.Success {
		t.Fatalf("expected success, got error=%q", res.Error)
	}
}

// ---------------------------------------------------------------------------
// getOpenVPNPKIDataCommand (EXEC) - not-found fast path, no exec swap needed
// ---------------------------------------------------------------------------

func TestAG1WebsAgenOpen_getOpenVPNPKIDataCommand_MissingName(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	res := w.getOpenVPNPKIDataCommand(map[string]interface{}{})
	if res.Success {
		t.Fatalf("expected failure when interface_name missing")
	}
}

func TestAG1WebsAgenOpen_getOpenVPNPKIDataCommand_PKINotFound(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	// A random, never-provisioned interface name: /etc/openvpn/pki/<name>
	// will not exist, so this hits the deterministic "not found" branch on
	// every machine without touching any real PKI state.
	res := w.getOpenVPNPKIDataCommand(map[string]interface{}{"interface_name": "ag1cov-nonexistent-iface-zzz"})
	if res.Success {
		t.Fatalf("expected failure for nonexistent PKI directory")
	}
	if !strings.Contains(res.Error, "PKI directory not found") {
		t.Fatalf("unexpected error: %q", res.Error)
	}
}

// ---------------------------------------------------------------------------
// createOpenVPNInterfaceCommand (EXEC) - fast, safe branches only. Full PKI
// generation (RSA-4096 + openssl dhparam) is intentionally not exercised
// here: it is slow and, more importantly, use_existing_ca=false would
// generate real key material via Go crypto that has nothing left to swap.
// ---------------------------------------------------------------------------

func TestAG1WebsAgenOpen_createOpenVPNInterfaceCommand_MissingName(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	res := w.createOpenVPNInterfaceCommand(map[string]interface{}{})
	if res.Success {
		t.Fatalf("expected failure when interface_name missing")
	}
}

func TestAG1WebsAgenOpen_createOpenVPNInterfaceCommand_InvalidName(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	res := w.createOpenVPNInterfaceCommand(map[string]interface{}{"interface_name": "bad name!"})
	if res.Success {
		t.Fatalf("expected failure for invalid interface name")
	}
	if !strings.Contains(res.Error, "invalid interface name") {
		t.Fatalf("unexpected error: %q", res.Error)
	}
}
