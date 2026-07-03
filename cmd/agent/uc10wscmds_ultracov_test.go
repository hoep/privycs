package main

import (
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

// TestUc10WsCmdsRestartService verifies restartService always reports success
// and echoes the requested service name into the result string.
func TestUc10WsCmdsRestartService(t *testing.T) {
	w := uc10WsCmdsNewAgent(true)

	res := w.restartService(map[string]interface{}{"service_name": "wg-quick@wg0"})
	if res == nil {
		t.Fatal("restartService returned nil")
	}
	if !res.Success {
		t.Fatalf("expected success, got failure: %q", res.Error)
	}
	str, ok := res.Result.(string)
	if !ok {
		t.Fatalf("expected string result, got %T", res.Result)
	}
	if str != "Service wg-quick@wg0 restarted" {
		t.Fatalf("unexpected result string: %q", str)
	}
}

// TestUc10WsCmdsRestartServiceMissingName covers the branch where service_name
// is absent (type assertion yields the empty string, but still succeeds).
func TestUc10WsCmdsRestartServiceMissingName(t *testing.T) {
	w := uc10WsCmdsNewAgent(false)

	// No service_name key at all.
	res := w.restartService(map[string]interface{}{})
	if res == nil || !res.Success {
		t.Fatalf("expected success on missing name, got %#v", res)
	}
	if res.Result.(string) != "Service  restarted" {
		t.Fatalf("unexpected result for empty name: %q", res.Result)
	}

	// Wrong type for service_name (int) also yields empty string via the
	// comma-ok assertion, without panicking.
	res2 := w.restartService(map[string]interface{}{"service_name": 42})
	if res2 == nil || !res2.Success {
		t.Fatalf("expected success on wrong-type name, got %#v", res2)
	}
	if res2.Result.(string) != "Service  restarted" {
		t.Fatalf("unexpected result for wrong-type name: %q", res2.Result)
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

// TestUc10WsCmdsUpdateConfig verifies the (currently stubbed) update handler
// reports success regardless of the args it receives.
func TestUc10WsCmdsUpdateConfig(t *testing.T) {
	w := uc10WsCmdsNewAgent(true)

	for _, args := range []map[string]interface{}{
		nil,
		{},
		{"key": "value", "n": 1},
	} {
		res := w.updateConfig(args)
		if res == nil || !res.Success {
			t.Fatalf("expected success, got %#v (args=%v)", res, args)
		}
		if res.Result.(string) != "Configuration updated" {
			t.Fatalf("unexpected result: %q", res.Result)
		}
	}
}

// TestUc10WsCmdsExecuteCommandBasic drives executeCommand for the handlers that
// do not shell out or spawn goroutines: restart_service, get_status,
// update_config.
func TestUc10WsCmdsExecuteCommandBasic(t *testing.T) {
	w := uc10WsCmdsNewAgent(true)

	restart := w.executeCommand("restart_service", map[string]interface{}{"service_name": "coredns"})
	if restart == nil || !restart.Success {
		t.Fatalf("restart_service dispatch failed: %#v", restart)
	}
	if restart.Result.(string) != "Service coredns restarted" {
		t.Fatalf("unexpected restart_service result: %q", restart.Result)
	}

	status := w.executeCommand("get_status", nil)
	if status == nil || !status.Success {
		t.Fatalf("get_status dispatch failed: %#v", status)
	}
	if _, ok := status.Result.(map[string]interface{}); !ok {
		t.Fatalf("expected map from get_status, got %T", status.Result)
	}

	upd := w.executeCommand("update_config", map[string]interface{}{"x": 1})
	if upd == nil || !upd.Success {
		t.Fatalf("update_config dispatch failed: %#v", upd)
	}
	if upd.Result.(string) != "Configuration updated" {
		t.Fatalf("unexpected update_config result: %q", upd.Result)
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
