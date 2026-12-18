package main

import (
	"os/exec"
	"testing"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// UcAgWsHandlersTestUpdateLogLevel verifies the string->logger.LogLevel mapping
// in updateLogLevel, including the case-insensitive handling and the default
// fallback to INFO for unrecognized levels. It restores the global level after
// each case so the test leaves no side effect on other tests.
func TestUcAgWsHandlersUpdateLogLevel(t *testing.T) {
	// The global logger is a no-op until initialized; init so Set/GetGlobalLevel
	// are observable. This is process-global but harmless (a working logger).
	logger.InitGlobalLogger("ucagwshandlers-test", logger.INFO)
	orig := logger.GetGlobalLevel()
	defer logger.SetGlobalLevel(orig)

	cases := []struct {
		in   string
		want logger.LogLevel
	}{
		{"debug", logger.DEBUG},
		{"DEBUG", logger.DEBUG},
		{"info", logger.INFO},
		{"Info", logger.INFO},
		{"warning", logger.WARNING},
		{"warn", logger.WARNING},
		{"error", logger.ERROR},
		{"ERROR", logger.ERROR},
		{"nonsense", logger.INFO},
		{"", logger.INFO},
	}

	w := &WebSocketAgent{}
	for _, c := range cases {
		w.updateLogLevel(c.in)
		if got := logger.GetGlobalLevel(); got != c.want {
			t.Errorf("updateLogLevel(%q): global level = %v, want %v", c.in, got, c.want)
		}
	}
}

// UcAgWsHandlersTestHandleConfig verifies the priority rules of handleConfig:
// an explicit log_level always wins and enable_debug is only consulted when no
// explicit level is present. handleConfig only routes into updateLogLevel, so we
// observe the effect through the global logger level.
func TestUcAgWsHandlersHandleConfig(t *testing.T) {
	logger.InitGlobalLogger("ucagwshandlers-test", logger.INFO)
	orig := logger.GetGlobalLevel()
	defer logger.SetGlobalLevel(orig)

	w := &WebSocketAgent{}

	// Explicit log_level takes priority even when enable_debug disagrees.
	logger.SetGlobalLevel(logger.INFO)
	w.handleConfig(GatewayMessage{Data: map[string]interface{}{
		"log_level":    "error",
		"enable_debug": true,
	}})
	if got := logger.GetGlobalLevel(); got != logger.ERROR {
		t.Errorf("explicit log_level: got %v, want ERROR", got)
	}

	// enable_debug true -> debug when no explicit level.
	logger.SetGlobalLevel(logger.INFO)
	w.handleConfig(GatewayMessage{Data: map[string]interface{}{"enable_debug": true}})
	if got := logger.GetGlobalLevel(); got != logger.DEBUG {
		t.Errorf("enable_debug=true: got %v, want DEBUG", got)
	}

	// enable_debug false -> info.
	logger.SetGlobalLevel(logger.ERROR)
	w.handleConfig(GatewayMessage{Data: map[string]interface{}{"enable_debug": false}})
	if got := logger.GetGlobalLevel(); got != logger.INFO {
		t.Errorf("enable_debug=false: got %v, want INFO", got)
	}

	// Empty data -> no change (must not panic).
	logger.SetGlobalLevel(logger.WARNING)
	w.handleConfig(GatewayMessage{Data: map[string]interface{}{}})
	if got := logger.GetGlobalLevel(); got != logger.WARNING {
		t.Errorf("empty data: level changed to %v, want unchanged WARNING", got)
	}
}

// UcAgWsHandlersTestHandleHeartbeat asserts handleHeartbeat is an inert no-op
// (it deliberately does not respond, to avoid a ping-pong loop) and never
// panics even with a completely empty message.
func TestUcAgWsHandlersHandleHeartbeat(t *testing.T) {
	w := &WebSocketAgent{}
	w.handleHeartbeat(GatewayMessage{})
	w.handleHeartbeat(GatewayMessage{Type: "heartbeat", Data: map[string]interface{}{"x": 1}})
}

// UcAgWsHandlersTestHandleEncryptionKey verifies handleEncryptionKey stores a
// valid key in memory and rejects an empty/missing key without mutating state.
// notifyEncryptionKeyAvailable only logs, so the valid path is side-effect free.
func TestUcAgWsHandlersHandleEncryptionKey(t *testing.T) {
	// Valid key is stored.
	w := &WebSocketAgent{}
	w.handleEncryptionKey(GatewayMessage{Data: map[string]interface{}{
		"encryption_key": "s3cr3t-key-material",
	}})
	if got := w.GetEncryptionKey(); got != "s3cr3t-key-material" {
		t.Errorf("valid key: GetEncryptionKey()=%q, want stored key", got)
	}
	if !w.HasEncryptionKey() {
		t.Error("HasEncryptionKey() = false after storing a valid key")
	}

	// Empty key is rejected: existing key must be left untouched.
	w.handleEncryptionKey(GatewayMessage{Data: map[string]interface{}{"encryption_key": ""}})
	if got := w.GetEncryptionKey(); got != "s3cr3t-key-material" {
		t.Errorf("empty key wiped stored key: got %q", got)
	}

	// Missing key field on a fresh agent leaves it empty.
	fresh := &WebSocketAgent{}
	fresh.handleEncryptionKey(GatewayMessage{Data: map[string]interface{}{}})
	if fresh.HasEncryptionKey() {
		t.Error("missing key field: HasEncryptionKey() = true, want false")
	}
}

// UcAgWsHandlersTestHandleEndpointConfigUpdate verifies that endpoint config
// fields are copied into the agent's EndpointConfig map so auto-detection is
// suppressed. It also confirms the map is lazily allocated when nil.
func TestUcAgWsHandlersHandleEndpointConfigUpdate(t *testing.T) {
	w := &WebSocketAgent{config: &GatewayClientConfig{}}
	w.handleEndpointConfigUpdate(map[string]interface{}{
		"public_ipv4":         "203.0.113.7",
		"public_ipv6":         "2001:db8::7",
		"public_fqdn":         "edge.example.net",
		"endpoint_preference": "ipv4",
		"managed_by_gateway":  true,
	})

	ec := w.config.EndpointConfig
	if ec == nil {
		t.Fatal("EndpointConfig was not allocated")
	}
	if ec["public_ipv4"] != "203.0.113.7" {
		t.Errorf("public_ipv4 = %v", ec["public_ipv4"])
	}
	if ec["public_ipv6"] != "2001:db8::7" {
		t.Errorf("public_ipv6 = %v", ec["public_ipv6"])
	}
	if ec["public_fqdn"] != "edge.example.net" {
		t.Errorf("public_fqdn = %v", ec["public_fqdn"])
	}
	if ec["endpoint_preference"] != "ipv4" {
		t.Errorf("endpoint_preference = %v", ec["endpoint_preference"])
	}
	if ec["managed_by_gateway"] != true {
		t.Errorf("managed_by_gateway = %v", ec["managed_by_gateway"])
	}

	// Missing/wrong-typed fields default to zero values without panic.
	w2 := &WebSocketAgent{config: &GatewayClientConfig{}}
	w2.handleEndpointConfigUpdate(map[string]interface{}{"public_ipv4": 123})
	if w2.config.EndpointConfig["public_ipv4"] != "" {
		t.Errorf("wrong-typed public_ipv4 should default to empty string, got %v",
			w2.config.EndpointConfig["public_ipv4"])
	}
	if w2.config.EndpointConfig["managed_by_gateway"] != false {
		t.Errorf("missing managed_by_gateway should default to false, got %v",
			w2.config.EndpointConfig["managed_by_gateway"])
	}
}

// UcAgWsHandlersTestHandleConfigUpdate exercises the module dispatch of
// handleConfigUpdate: the "endpoint" module routes into
// handleEndpointConfigUpdate, while missing module, missing config, and unknown
// modules are guarded early-return paths that must not mutate endpoint state.
func TestUcAgWsHandlersHandleConfigUpdate(t *testing.T) {
	// endpoint module applies config.
	w := &WebSocketAgent{config: &GatewayClientConfig{}}
	w.handleConfigUpdate(GatewayMessage{Data: map[string]interface{}{
		"module": "endpoint",
		"config": map[string]interface{}{"public_fqdn": "n1.example.org"},
	}})
	if w.config.EndpointConfig == nil || w.config.EndpointConfig["public_fqdn"] != "n1.example.org" {
		t.Errorf("endpoint module did not apply config: %+v", w.config.EndpointConfig)
	}

	// Missing module -> guarded, no endpoint config touched.
	w2 := &WebSocketAgent{config: &GatewayClientConfig{}}
	w2.handleConfigUpdate(GatewayMessage{Data: map[string]interface{}{
		"config": map[string]interface{}{"public_fqdn": "x"},
	}})
	if w2.config.EndpointConfig != nil {
		t.Errorf("missing module should not apply config, got %+v", w2.config.EndpointConfig)
	}

	// Missing config -> guarded.
	w3 := &WebSocketAgent{config: &GatewayClientConfig{}}
	w3.handleConfigUpdate(GatewayMessage{Data: map[string]interface{}{"module": "endpoint"}})
	if w3.config.EndpointConfig != nil {
		t.Errorf("missing config should not apply, got %+v", w3.config.EndpointConfig)
	}

	// Unknown module -> guarded (no endpoint mutation, no panic).
	w4 := &WebSocketAgent{config: &GatewayClientConfig{}}
	w4.handleConfigUpdate(GatewayMessage{Data: map[string]interface{}{
		"module": "unknown_module",
		"config": map[string]interface{}{"foo": "bar"},
	}})
	if w4.config.EndpointConfig != nil {
		t.Errorf("unknown module should not touch endpoint config, got %+v", w4.config.EndpointConfig)
	}
}

// UcAgWsHandlersTestHandleAuthFailure exercises the authenticated=false branch
// of handleAuth: it must clear the authenticated flag and forward the result to
// the buffered auth-response channel. The false branch never spawns the
// autostart goroutine, keeping the test free of system side effects.
func TestUcAgWsHandlersHandleAuthFailure(t *testing.T) {
	w := &WebSocketAgent{
		authenticated:  true,
		authResponseCh: make(chan bool, 1),
	}
	w.handleAuth(GatewayMessage{Data: map[string]interface{}{"authenticated": false}})

	if w.authenticated {
		t.Error("handleAuth(false) should clear authenticated flag")
	}
	select {
	case got := <-w.authResponseCh:
		if got {
			t.Errorf("authResponseCh received %v, want false", got)
		}
	case <-time.After(time.Second):
		t.Fatal("handleAuth did not forward result to authResponseCh")
	}

	// Missing/invalid authenticated field is treated as false.
	w2 := &WebSocketAgent{authResponseCh: make(chan bool, 1)}
	w2.handleAuth(GatewayMessage{Data: map[string]interface{}{}})
	if w2.authenticated {
		t.Error("missing authenticated field should leave flag false")
	}
	select {
	case got := <-w2.authResponseCh:
		if got {
			t.Errorf("authResponseCh received %v, want false", got)
		}
	case <-time.After(time.Second):
		t.Fatal("handleAuth did not forward result for missing field")
	}
}

// UcAgWsHandlersTestHandleCommandEnterpriseNilHandler covers the Enterprise C&C
// dispatch guard in handleCommand: when a command_id is present but no
// CommandHandler is wired, the handler logs and returns early without attempting
// to build or send a response (which would require a live connection).
func TestUcAgWsHandlersHandleCommandEnterpriseNilHandler(t *testing.T) {
	w := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "agent-1"}}
	// commandHandler is nil; command_id non-empty routes into the C&C branch
	// which returns before any sendMessage call.
	w.handleCommand(GatewayMessage{
		RequestID: "req-1",
		Data: map[string]interface{}{
			"command_id":   "cmd-123",
			"command_type": "noop",
		},
	})
	// No observable state to assert beyond "did not panic / did not send"; the
	// early return is the contract being verified.
}

// UcAgWsHandlersTestHandleOverlayConfigUpdate covers the two goroutine-free
// branches of handleOverlayConfigUpdate: an empty base subnet still applies the
// dns_networks and returns, and an unchanged config (matching the current global
// overlay config) returns without triggering a rebuild.
func TestUcAgWsHandlersHandleOverlayConfigUpdate(t *testing.T) {
	// Empty base subnet: dns_networks applied, then early return.
	w := &WebSocketAgent{}
	w.handleOverlayConfigUpdate(GatewayMessage{Data: map[string]interface{}{
		"overlay_veth_base_subnet": "",
		"dns_networks":             []interface{}{"10.100.10.0/24", "10.100.11.0/24"},
	}})
	got := w.GetDNSNetworks()
	if len(got) != 2 || got[0] != "10.100.10.0/24" || got[1] != "10.100.11.0/24" {
		t.Errorf("dns_networks not applied on empty-subnet path: %v", got)
	}

	// Unchanged config: seed the global config, then send the identical values.
	SetOverlayNetworkConfig("10.222.0.0/16", 30)
	base, prefix := GetOverlayNetworkConfig()
	w2 := &WebSocketAgent{}
	w2.handleOverlayConfigUpdate(GatewayMessage{Data: map[string]interface{}{
		"overlay_veth_base_subnet":   base,
		"overlay_veth_prefix_length": float64(prefix),
	}})
	// Config must be unchanged (no rebuild path taken).
	gotBase, gotPrefix := GetOverlayNetworkConfig()
	if gotBase != base || gotPrefix != prefix {
		t.Errorf("unchanged path mutated overlay config: got %s/%d, want %s/%d",
			gotBase, gotPrefix, base, prefix)
	}
}

// A changed overlay config is only recorded for exits created later; the
// existing exit namespaces are not touched (no teardown, no rebuild). With an
// overlay state present, the handler must neither change nor reload it.
func TestHandleOverlayConfigUpdate_ChangeDoesNotTouchExistingExits(t *testing.T) {
	SetOverlayNetworkConfig("10.222.0.0/16", 30)
	t.Cleanup(func() { SetOverlayNetworkConfig("10.222.0.0/16", 30) })
	origE := execCommand
	t.Cleanup(func() { execCommand = origE })
	execCommand = func(name string, args ...string) *exec.Cmd {
		t.Errorf("overlay config change ran a host command: %s %v", name, args)
		return exec.Command("true")
	}
	w := &WebSocketAgent{}
	w.handleOverlayConfigUpdate(GatewayMessage{Data: map[string]interface{}{
		"overlay_veth_base_subnet":   "10.230.0.0/16",
		"overlay_veth_prefix_length": float64(29),
	}})
	if base, prefix := GetOverlayNetworkConfig(); base != "10.230.0.0/16" || prefix != 29 {
		t.Errorf("new config not recorded: %s/%d", base, prefix)
	}
}
