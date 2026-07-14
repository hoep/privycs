package main

import (
	"strings"
	"testing"
)

// uc10WsCmdsNewAgent builds a minimal WebSocketAgent suitable for exercising
// the basic (non-shelling) command handlers in websocket_agent_commands.go.
func uc10WsCmdsNewAgent(authenticated bool) *WebSocketAgent {
	return &WebSocketAgent{
		config: &GatewayClientConfig{
			AgentID:    "uc10-agent",
			Location:   "uc10-location",
			GatewayURL: "wss://gw.example.invalid/ws",
		},
		authenticated: authenticated,
	}
}

// TestUc10WsCmdsRestartService verifies restartService REJECTS the command
// instead of reporting a restart it never performed.
//
// It previously returned Success:true with "Service <name> restarted" while
// never touching systemd. The command is admin-reachable via POST /api/command,
// so that success was a lie told straight to an operator.
func TestUc10WsCmdsRestartService(t *testing.T) {
	w := uc10WsCmdsNewAgent(true)

	res := w.restartService(map[string]interface{}{"service_name": "wg-quick@wg0"})
	if res == nil {
		t.Fatal("restartService returned nil")
	}
	if res.Success {
		t.Fatalf("restart_service reported success for a restart it did not perform: %#v", res.Result)
	}
	if res.Error == "" {
		t.Fatal("expected a caller-visible error explaining that nothing was restarted")
	}
	if !strings.Contains(res.Error, "not implemented") {
		t.Fatalf("error must say the command is unimplemented, got: %q", res.Error)
	}
	// The requested unit must be echoed so the operator can see what did NOT restart.
	if !strings.Contains(res.Error, "wg-quick@wg0") {
		t.Fatalf("error must name the requested service, got: %q", res.Error)
	}
}

// TestUc10WsCmdsRestartServiceMissingName covers the missing/ill-typed
// service_name branches. These used to be the worst case: with no service name
// at all the handler answered Success:true / "Service  restarted".
func TestUc10WsCmdsRestartServiceMissingName(t *testing.T) {
	w := uc10WsCmdsNewAgent(false)

	// No service_name key at all.
	res := w.restartService(map[string]interface{}{})
	if res == nil || res.Success {
		t.Fatalf("expected failure on missing name, got %#v", res)
	}

	// Wrong type for service_name (int) yields the empty string via the
	// comma-ok assertion; it must still fail, and must not panic.
	res2 := w.restartService(map[string]interface{}{"service_name": 42})
	if res2 == nil || res2.Success {
		t.Fatalf("expected failure on wrong-type name, got %#v", res2)
	}
}

// TestUc10WsCmdsGetStatus verifies getStatus reflects the agent config and
// authentication flag into the result map.
func TestUc10WsCmdsGetStatus(t *testing.T) {
	w := uc10WsCmdsNewAgent(true)

	res := w.getStatus()
	if res == nil || !res.Success {
		t.Fatalf("expected success, got %#v", res)
	}
	m, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map result, got %T", res.Result)
	}
	if m["agent_id"] != "uc10-agent" {
		t.Fatalf("unexpected agent_id: %v", m["agent_id"])
	}
	if m["location"] != "uc10-location" {
		t.Fatalf("unexpected location: %v", m["location"])
	}
	if m["authenticated"] != true {
		t.Fatalf("expected authenticated=true, got %v", m["authenticated"])
	}
	if _, ok := m["uptime"]; !ok {
		t.Fatal("expected uptime key in status map")
	}
}

// TestUc10WsCmdsGetStatusUnauthenticated covers the authenticated=false branch.
func TestUc10WsCmdsGetStatusUnauthenticated(t *testing.T) {
	w := uc10WsCmdsNewAgent(false)

	res := w.getStatus()
	if res == nil || !res.Success {
		t.Fatalf("expected success, got %#v", res)
	}
	m := res.Result.(map[string]interface{})
	if m["authenticated"] != false {
		t.Fatalf("expected authenticated=false, got %v", m["authenticated"])
	}
}

// TestUc10WsCmdsUpdateConfig verifies update_config is REJECTED rather than
// answered with "Configuration updated" for a config it never wrote.
//
// The tracked command path already refuses to delegate config.reload to this
// handler for exactly this reason (command_acknowledgment.go:281); the legacy
// switch must not keep exposing the same stub as a success.
func TestUc10WsCmdsUpdateConfig(t *testing.T) {
	w := uc10WsCmdsNewAgent(true)

	for _, args := range []map[string]interface{}{
		nil,
		{},
		{"key": "value", "n": 1},
	} {
		res := w.updateConfig(args)
		if res == nil || res.Success {
			t.Fatalf("update_config reported success for a config it never wrote: %#v (args=%v)", res, args)
		}
		if !strings.Contains(res.Error, "not implemented") {
			t.Fatalf("expected an unimplemented error, got: %q", res.Error)
		}
	}
}

// TestUc10WsCmdsExecuteCommandBasic drives executeCommand for the handlers that
// do not shell out or spawn goroutines: restart_service, get_status,
// update_config.
//
// restart_service and update_config are dispatched but unimplemented, so the
// dispatch must surface a FAILURE to the gateway. get_status is the only one of
// the three that does real work, and it must still succeed.
func TestUc10WsCmdsExecuteCommandBasic(t *testing.T) {
	w := uc10WsCmdsNewAgent(true)

	restart := w.executeCommand("restart_service", map[string]interface{}{"service_name": "coredns"})
	if restart == nil || restart.Success {
		t.Fatalf("restart_service must not report success for a restart it did not perform: %#v", restart)
	}

	status := w.executeCommand("get_status", nil)
	if status == nil || !status.Success {
		t.Fatalf("get_status dispatch failed: %#v", status)
	}
	if _, ok := status.Result.(map[string]interface{}); !ok {
		t.Fatalf("expected map from get_status, got %T", status.Result)
	}

	upd := w.executeCommand("update_config", map[string]interface{}{"x": 1})
	if upd == nil || upd.Success {
		t.Fatalf("update_config must not report success for a config it never wrote: %#v", upd)
	}
}

// TestUc10WsCmdsExecuteCommandUnknown covers the default branch of the command
// router: an unrecognized command must fail with an "Unknown command" error.
func TestUc10WsCmdsExecuteCommandUnknown(t *testing.T) {
	w := uc10WsCmdsNewAgent(true)

	res := w.executeCommand("this_is_not_a_real_command", nil)
	if res == nil {
		t.Fatal("executeCommand returned nil for unknown command")
	}
	if res.Success {
		t.Fatalf("expected failure for unknown command, got success: %#v", res)
	}
	if res.Error != "Unknown command: this_is_not_a_real_command" {
		t.Fatalf("unexpected error string: %q", res.Error)
	}
}

// TestUc10WsCmdsExecuteCommandUnknownEmpty covers the default branch with an
// empty command string.
func TestUc10WsCmdsExecuteCommandUnknownEmpty(t *testing.T) {
	w := uc10WsCmdsNewAgent(false)

	res := w.executeCommand("", nil)
	if res == nil || res.Success {
		t.Fatalf("expected failure for empty command, got %#v", res)
	}
	if res.Error != "Unknown command: " {
		t.Fatalf("unexpected error string: %q", res.Error)
	}
}
