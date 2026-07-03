package main

import (
	"os/exec"
	"strings"
	"testing"
)

// Tests for cmd/agent/websocket_agent_openvpn.go

// ---------------------------------------------------------------------------
// sendOpenVPNActivityEvent (PURE) - guarded on nil conn, no network I/O.
// ---------------------------------------------------------------------------

func TestAG2WebsAgenOpen_SendOpenVPNActivityEvent_NilConn(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	// conn is nil -> function must log and return without panicking.
	w.sendOpenVPNActivityEvent("openvpn_stopped", "if1", nil)
}

func TestAG2WebsAgenOpen_SendOpenVPNActivityEvent_NilConnWithMetadata(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	w.sendOpenVPNActivityEvent("openvpn_restarted", "if2", map[string]interface{}{"reason": "config_change"})
}

// ---------------------------------------------------------------------------
// getOpenVPNPKIDataCommand (EXEC) - fast, deterministic error branches.
// ---------------------------------------------------------------------------

func TestAG2WebsAgenOpen_GetOpenVPNPKIDataCommand_MissingName(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	res := w.getOpenVPNPKIDataCommand(map[string]interface{}{})
	if res.Success {
		t.Fatal("expected failure when interface_name is missing")
	}
	if !strings.Contains(res.Error, "interface_name is required") {
		t.Errorf("unexpected error: %q", res.Error)
	}
}

func TestAG2WebsAgenOpen_GetOpenVPNPKIDataCommand_PKINotFound(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	// A random, never-provisioned interface name: /etc/openvpn/pki/<name>
	// will not exist on any machine running this test.
	res := w.getOpenVPNPKIDataCommand(map[string]interface{}{"interface_name": "ag2cov-nonexistent-iface-zzz"})
	if res.Success {
		t.Fatal("expected failure for nonexistent PKI directory")
	}
	if !strings.Contains(res.Error, "PKI directory not found") {
		t.Errorf("unexpected error: %q", res.Error)
	}
}

// ---------------------------------------------------------------------------
// createOpenVPNInterfaceCommand (EXEC)
// ---------------------------------------------------------------------------

func TestAG2WebsAgenOpen_CreateOpenVPNInterfaceCommand_MissingName(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	res := w.createOpenVPNInterfaceCommand(map[string]interface{}{})
	if res.Success {
		t.Fatal("expected failure when interface_name is missing")
	}
	if !strings.Contains(res.Error, "interface_name is required") {
		t.Errorf("unexpected error: %q", res.Error)
	}
}

func TestAG2WebsAgenOpen_CreateOpenVPNInterfaceCommand_InvalidName(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	res := w.createOpenVPNInterfaceCommand(map[string]interface{}{"interface_name": "bad name!"})
	if res.Success {
		t.Fatal("expected failure for an invalid interface name")
	}
	if !strings.Contains(res.Error, "invalid interface name") {
		t.Errorf("unexpected error: %q", res.Error)
	}
}

// createOpenVPNInterfaceCommand -- config-directory creation failure. A
// valid name plus a valid role/mode combination (defaults to server/server,
// which requires listen_port) gets past validation and into the first
// execCommand("mkdir", ...) call; swapping execCommand to always fail
// exercises the "failed to create config directory" branch deterministically
// without ever touching real PKI generation or the filesystem.
func TestAG2WebsAgenOpen_CreateOpenVPNInterfaceCommand_MkdirFails(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	w := &WebSocketAgent{}
	res := w.createOpenVPNInterfaceCommand(map[string]interface{}{
		"interface_name": "ag2cov-iface",
		"listen_port":    float64(1194),
	})
	if res.Success {
		t.Fatal("expected failure when mkdir fails")
	}
	if !strings.Contains(res.Error, "failed to create config directory") {
		t.Errorf("unexpected error: %q", res.Error)
	}
}
