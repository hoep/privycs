package main

import (
	"encoding/json"
	"testing"
	"time"
)

// Tests for cmd/agent/websocket_agent_types.go. All target functions operate on
// a bare &WebSocketAgent{} struct literal (NOT via a constructor) and only touch
// the in-memory runtimeConfig / collector-pointer / conn fields. No filesystem,
// no exec, no live WebSocket. Every identifier is prefixed "UcAgTypes".

// ---------------------------------------------------------------------------
// Collector setters: each assigns a pointer field. Passing nil exercises the
// assignment path; being same-package we read the unexported field back.
// ---------------------------------------------------------------------------

func UcAgTypesNewAgent() *WebSocketAgent { return &WebSocketAgent{} }

func UcAgTypesTestCollectorSetters(t *testing.T) {
	w := UcAgTypesNewAgent()

	w.SetCrowdSecReporter(nil)
	if w.crowdsecReporter != nil {
		t.Fatalf("SetCrowdSecReporter(nil): field not nil")
	}
	w.SetSecurityMetricsCollector(nil)
	if w.securityMetricsCollector != nil {
		t.Fatalf("SetSecurityMetricsCollector(nil): field not nil")
	}
	w.SetMetricsCollector(nil)
	if w.metricsCollector != nil {
		t.Fatalf("SetMetricsCollector(nil): field not nil")
	}
	w.SetShieldMetricsCollector(nil)
	if w.shieldMetricsCollector != nil {
		t.Fatalf("SetShieldMetricsCollector(nil): field not nil")
	}
	w.SetPostureCollector(nil)
	if w.postureCollector != nil {
		t.Fatalf("SetPostureCollector(nil): field not nil")
	}
	w.SetTrafficFlowCollector(nil)
	if w.trafficFlowCollector != nil {
		t.Fatalf("SetTrafficFlowCollector(nil): field not nil")
	}
}

// UpdateSecurityMetricsInterval must be a no-op (no panic) when the collector
// has not been set.
func UcAgTypesTestUpdateSecurityMetricsIntervalNilSafe(t *testing.T) {
	w := UcAgTypesNewAgent()
	w.UpdateSecurityMetricsInterval(30) // must not panic when collector is nil
}

// ---------------------------------------------------------------------------
// IsConnected: true only when conn != nil AND authenticated.
// ---------------------------------------------------------------------------

func UcAgTypesTestIsConnected(t *testing.T) {
	w := UcAgTypesNewAgent()
	if w.IsConnected() {
		t.Fatalf("fresh agent (nil conn, not authenticated) reported connected")
	}
	// authenticated but no conn -> still not connected
	w.authenticated = true
	if w.IsConnected() {
		t.Fatalf("authenticated but nil conn reported connected")
	}
}

// ---------------------------------------------------------------------------
// Overlay config: defaults when runtimeConfig is nil / unset, and round-trip
// after UpdateOverlayConfig. UpdateOverlayConfig also normalises empty/zero
// inputs to the documented defaults.
// ---------------------------------------------------------------------------

func UcAgTypesTestGetOverlayConfigDefaults(t *testing.T) {
	w := UcAgTypesNewAgent()
	base, prefix := w.GetOverlayConfig()
	if base != "10.200.0.0/16" || prefix != 28 {
		t.Fatalf("nil-config defaults = %q/%d, want 10.200.0.0/16/28", base, prefix)
	}

	// runtimeConfig present but empty -> still defaults
	w.runtimeConfig = &AgentRuntimeConfig{}
	base, prefix = w.GetOverlayConfig()
	if base != "10.200.0.0/16" || prefix != 28 {
		t.Fatalf("empty-config defaults = %q/%d, want 10.200.0.0/16/28", base, prefix)
	}
}

func UcAgTypesTestUpdateOverlayConfigRoundTrip(t *testing.T) {
	w := UcAgTypesNewAgent()

	// Explicit values are stored verbatim.
	w.UpdateOverlayConfig("10.210.0.0/16", 29)
	base, prefix := w.GetOverlayConfig()
	if base != "10.210.0.0/16" || prefix != 29 {
		t.Fatalf("after set = %q/%d, want 10.210.0.0/16/29", base, prefix)
	}

	// Empty/zero inputs are normalised to defaults (base 10.200.0.0/16, prefix 30).
	w2 := UcAgTypesNewAgent()
	w2.UpdateOverlayConfig("", 0)
	b2, p2 := w2.GetOverlayConfig()
	if b2 != "10.200.0.0/16" || p2 != 30 {
		t.Fatalf("normalised set = %q/%d, want 10.200.0.0/16/30", b2, p2)
	}
}

// ---------------------------------------------------------------------------
// DNS networks: empty slice when unset, round-trip after SetDNSNetworks.
// ---------------------------------------------------------------------------

func UcAgTypesTestDNSNetworks(t *testing.T) {
	w := UcAgTypesNewAgent()
	if got := w.GetDNSNetworks(); len(got) != 0 {
		t.Fatalf("nil-config GetDNSNetworks = %v, want empty", got)
	}

	want := []string{"10.100.10.0/24", "10.100.11.0/24"}
	w.SetDNSNetworks(want)
	got := w.GetDNSNetworks()
	if len(got) != len(want) {
		t.Fatalf("after set len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("after set [%d] = %q, want %q", i, got[i], want[i])
		}
	}

	// Setting an empty slice reverts GetDNSNetworks to the empty-return branch.
	w.SetDNSNetworks([]string{})
	if got := w.GetDNSNetworks(); len(got) != 0 {
		t.Fatalf("after empty set GetDNSNetworks = %v, want empty", got)
	}
}

// ---------------------------------------------------------------------------
// JSON round-trip invariants for the message/config value types.
// ---------------------------------------------------------------------------

func UcAgTypesTestGatewayMessageJSON(t *testing.T) {
	ts := time.Date(2026, 7, 3, 12, 0, 0, 0, time.UTC)
	orig := GatewayMessage{
		Type:      "system_metrics",
		AgentID:   "agent-123",
		Timestamp: ts,
		Data:      map[string]interface{}{"cpu": 42.0, "host": "node1"},
		RequestID: "req-9",
	}
	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("marshal GatewayMessage: %v", err)
	}
	var back GatewayMessage
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("unmarshal GatewayMessage: %v", err)
	}
	if back.Type != orig.Type || back.AgentID != orig.AgentID || back.RequestID != orig.RequestID {
		t.Fatalf("scalar mismatch: %+v", back)
	}
	if !back.Timestamp.Equal(orig.Timestamp) {
		t.Fatalf("timestamp mismatch: %v vs %v", back.Timestamp, orig.Timestamp)
	}
	if back.Data["host"] != "node1" {
		t.Fatalf("data mismatch: %v", back.Data)
	}

	// omitempty: RequestID absent when empty.
	nb, _ := json.Marshal(GatewayMessage{Type: "t"})
	if containsUcAg(string(nb), "request_id") {
		t.Fatalf("empty request_id should be omitted: %s", nb)
	}
}

func UcAgTypesTestCommandResultJSON(t *testing.T) {
	orig := CommandResult{Success: true, Result: "ok", Error: ""}
	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("marshal CommandResult: %v", err)
	}
	var back CommandResult
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("unmarshal CommandResult: %v", err)
	}
	if back.Success != true || back.Result != "ok" || back.Error != "" {
		t.Fatalf("CommandResult round-trip mismatch: %+v", back)
	}
}

func UcAgTypesTestGatewayClientConfigJSON(t *testing.T) {
	orig := GatewayClientConfig{
		GatewayURL:        "wss://gw.example/ws",
		AgentID:           "agent-77",
		Location:          "eu-central",
		Token:             "tok",
		SkipTLSVerify:     true,
		ReconnectInterval: 5 * time.Second,
		HeartbeatInterval: 30 * time.Second,
		EndpointConfig:    map[string]interface{}{"port": 8090.0},
	}
	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("marshal GatewayClientConfig: %v", err)
	}
	var back GatewayClientConfig
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("unmarshal GatewayClientConfig: %v", err)
	}
	if back.GatewayURL != orig.GatewayURL || back.AgentID != orig.AgentID ||
		back.SkipTLSVerify != orig.SkipTLSVerify || back.ReconnectInterval != orig.ReconnectInterval {
		t.Fatalf("GatewayClientConfig round-trip mismatch: %+v", back)
	}
	if back.EndpointConfig["port"] != 8090.0 {
		t.Fatalf("EndpointConfig mismatch: %v", back.EndpointConfig)
	}
}

func UcAgTypesTestAgentRuntimeConfigJSON(t *testing.T) {
	orig := AgentRuntimeConfig{
		MetricsCollectionInterval: 15 * time.Second,
		VPNMonitorInterval:        10 * time.Second,
		OverlayVethBaseSubnet:     "10.200.0.0/16",
		OverlayVethPrefixLength:   28,
		DNSNetworks:               []string{"10.100.10.0/24"},
	}
	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("marshal AgentRuntimeConfig: %v", err)
	}
	var back AgentRuntimeConfig
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("unmarshal AgentRuntimeConfig: %v", err)
	}
	if back.MetricsCollectionInterval != orig.MetricsCollectionInterval ||
		back.OverlayVethPrefixLength != orig.OverlayVethPrefixLength ||
		back.OverlayVethBaseSubnet != orig.OverlayVethBaseSubnet {
		t.Fatalf("AgentRuntimeConfig round-trip mismatch: %+v", back)
	}
	if len(back.DNSNetworks) != 1 || back.DNSNetworks[0] != "10.100.10.0/24" {
		t.Fatalf("DNSNetworks mismatch: %v", back.DNSNetworks)
	}
}

func containsUcAg(haystack, needle string) bool {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}

// UcAgTypesTestAll drives every sub-test under one go-test entry point so a
// single `go test -run UcAgTypes` invocation exercises all target functions.
func UcAgTypesTestAll(t *testing.T) {
	t.Run("CollectorSetters", UcAgTypesTestCollectorSetters)
	t.Run("UpdateSecurityMetricsIntervalNilSafe", UcAgTypesTestUpdateSecurityMetricsIntervalNilSafe)
	t.Run("IsConnected", UcAgTypesTestIsConnected)
	t.Run("GetOverlayConfigDefaults", UcAgTypesTestGetOverlayConfigDefaults)
	t.Run("UpdateOverlayConfigRoundTrip", UcAgTypesTestUpdateOverlayConfigRoundTrip)
	t.Run("DNSNetworks", UcAgTypesTestDNSNetworks)
	t.Run("GatewayMessageJSON", UcAgTypesTestGatewayMessageJSON)
	t.Run("CommandResultJSON", UcAgTypesTestCommandResultJSON)
	t.Run("GatewayClientConfigJSON", UcAgTypesTestGatewayClientConfigJSON)
	t.Run("AgentRuntimeConfigJSON", UcAgTypesTestAgentRuntimeConfigJSON)
}

// TestUcAgTypesEntry is the exported Go test entry point.
func TestUcAgTypesEntry(t *testing.T) {
	UcAgTypesTestAll(t)
}
