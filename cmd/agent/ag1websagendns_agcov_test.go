package main

import (
	"strings"
	"testing"
)

// Tests for cmd/agent/websocket_agent_dns.go

// ---------------------------------------------------------------------------
// handleDNSConfigSyncMessage / handleDNSConfigSync (PURE)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// collectAndSendDNSMetrics (PURE) - nil coreDNSManager short-circuit
// ---------------------------------------------------------------------------

func TestAG1WebsAgenDns_collectAndSendDNSMetrics_NilManager(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	w.collectAndSendDNSMetrics()
}

func TestAG1WebsAgenDns_collectAndSendDNSMetrics_NotRunning(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{coreDNSManager: NewCoreDNSManager()}
	// A freshly constructed manager is not running -> IsRunning() false ->
	// early return, no metrics collection attempted.
	w.collectAndSendDNSMetrics()
}

// ---------------------------------------------------------------------------
// collectDNSMetrics (EXEC) - nil config short-circuit (no execCommand call)
// ---------------------------------------------------------------------------

func TestAG1WebsAgenDns_collectDNSMetrics_NilConfig(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{coreDNSManager: NewCoreDNSManager()}
	metrics := w.collectDNSMetrics()
	if metrics != nil {
		t.Fatalf("expected nil metrics when CoreDNS config is unset, got %v", metrics)
	}
}

// ---------------------------------------------------------------------------
// Small parsing helpers exercised indirectly above; direct sanity checks.
// ---------------------------------------------------------------------------

func TestAG1WebsAgenDns_splitLinesAndContainsHelpers(t *testing.T) {
	t.Parallel()
	lines := splitLines("a\nb\nc")
	if len(lines) != 3 || lines[0] != "a" || lines[2] != "c" {
		t.Fatalf("unexpected splitLines result: %v", lines)
	}
	if !containsString("hello world", "wor") {
		t.Fatalf("expected containsString to find substring")
	}
	if strings.TrimSpace("  x  ") != trimSpace("  x  ") {
		t.Fatalf("trimSpace mismatch")
	}
}
