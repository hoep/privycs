package main

import (
	"os/exec"
	"testing"
)

// Tests for cmd/agent/websocket_agent_dns.go
//
// handleDNSConfigSyncMessage / handleDNSConfigSync (PURE): exercised via the
// early-return validation branches only ("failed to unmarshal config" and "no
// upstream servers configured"). Both trigger before w.coreDNSManager is ever
// touched, so no CoreDNS/system state is required. sendDNSConfigAck's
// w.sendMessage call hits a nil w.prioritySendCh, which the select's default
// case turns into a harmless logged error (never a panic/block).
//
// collectAndSendDNSMetrics / collectDNSMetrics (EXEC): CoreDNSManager is
// defined in this same package, so its unexported fields (isRunning, config)
// can be set directly in a test-constructed literal without needing the real
// CoreDNS installer/config-apply path. execCommand is swapped to control both
// the metrics-fetch ("curl .../metrics") and IsHealthy's health-check curl
// deterministically.

// ---------------------------------------------------------------------------
// handleDNSConfigSync -- unmarshal failure branch
// ---------------------------------------------------------------------------

func TestAG2WebsAgenDns_HandleDNSConfigSync_UnmarshalFailure(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "ag2-agent"}}

	// config_version expects an int; a string value forces json.Unmarshal to
	// fail when decoding into CoreDNSConfig, exercising the "failed to
	// unmarshal DNS config" branch before coreDNSManager is ever touched.
	msg := &GatewayMessage{
		Type: DNSMessageTypeConfigSync,
		Data: map[string]interface{}{
			"config_version": "not-a-number",
		},
	}

	w.handleDNSConfigSync(msg)

	if w.coreDNSManager != nil {
		t.Errorf("expected coreDNSManager to remain nil on unmarshal failure, got %+v", w.coreDNSManager)
	}
}

// ---------------------------------------------------------------------------
// handleDNSConfigSyncMessage -- wrapper delegates to handleDNSConfigSync;
// an empty upstream list is accepted; in tests the host apply is disabled,
// so nothing (not even the CoreDNS manager) is touched.
// ---------------------------------------------------------------------------

func TestAG2WebsAgenDns_HandleDNSConfigSyncMessage_NoUpstreamServers(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "ag2-agent"}}

	msg := GatewayMessage{
		Type: DNSMessageTypeConfigSync,
		Data: map[string]interface{}{
			"config_version":   3,
			"upstream_servers": []string{},
		},
	}

	w.handleDNSConfigSyncMessage(msg)

	if w.coreDNSManager != nil {
		t.Errorf("a test must not reach the host apply of a DNS sync, got coreDNSManager %+v", w.coreDNSManager)
	}
}

// ---------------------------------------------------------------------------
// collectDNSMetrics -- EXEC error branch: curl fails, metrics must be nil.
// ---------------------------------------------------------------------------

func TestAG2WebsAgenDns_CollectDNSMetrics_CurlError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	w := &WebSocketAgent{
		agentID: "ag2-agent",
		coreDNSManager: &CoreDNSManager{
			config: &CoreDNSConfig{PrometheusPort: 9153},
		},
	}

	metrics := w.collectDNSMetrics()
	if metrics != nil {
		t.Fatalf("expected nil metrics when the metrics curl fails, got %v", metrics)
	}
}

// ---------------------------------------------------------------------------
// collectDNSMetrics -- EXEC success branch: canned curl output is parsed and
// enriched with agent_id / recorded_at / coredns_healthy.
// ---------------------------------------------------------------------------

func TestAG2WebsAgenDns_CollectDNSMetrics_Success(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		// Every execCommand call in this path (the metrics curl, and
		// IsHealthy's health-check curl) gets the same canned stdout. "200"
		// satisfies IsHealthy's exact-match check; it does not match any of
		// the specific coredns_* prometheus line patterns, so metrics keeps
		// its zero-value defaults, which is fine for this assertion.
		return exec.Command("printf", "%s", "200")
	}

	w := &WebSocketAgent{
		agentID: "ag2-agent",
		coreDNSManager: &CoreDNSManager{
			isRunning: true,
			config:    &CoreDNSConfig{PrometheusPort: 9153},
		},
	}

	metrics := w.collectDNSMetrics()
	if metrics == nil {
		t.Fatal("expected non-nil metrics on successful curl")
	}
	if metrics["agent_id"] != "ag2-agent" {
		t.Errorf("expected agent_id to be set, got %v", metrics["agent_id"])
	}
	if _, ok := metrics["recorded_at"]; !ok {
		t.Error("expected recorded_at to be set")
	}
	healthy, ok := metrics["coredns_healthy"].(bool)
	if !ok || !healthy {
		t.Errorf("expected coredns_healthy=true, got %v", metrics["coredns_healthy"])
	}
}

// ---------------------------------------------------------------------------
// collectAndSendDNSMetrics -- full flow: coreDNSManager is running and
// collectDNSMetrics succeeds, so a dns_metrics message is built and handed to
// sendMessage. w.prioritySendCh is nil, so sendMessage's select falls through
// to its default branch (channel-full error), which is only logged.
// ---------------------------------------------------------------------------

func TestAG2WebsAgenDns_CollectAndSendDNSMetrics_FullFlow(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "200")
	}

	w := &WebSocketAgent{
		config:  &GatewayClientConfig{AgentID: "ag2-agent"},
		agentID: "ag2-agent",
		coreDNSManager: &CoreDNSManager{
			isRunning: true,
			config:    &CoreDNSConfig{PrometheusPort: 9153},
		},
	}

	// Must not panic even though w.conn/prioritySendCh are unset.
	w.collectAndSendDNSMetrics()
}
