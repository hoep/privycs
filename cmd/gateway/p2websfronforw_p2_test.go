package main

// Coverage tests for cmd/gateway/websocket_frontend_forwarder.go
// (Phase P2 batch). Prefix: P2WebsFronForw
//
// hasVPNPeerData and shouldForwardVPNMetrics are pure predicate functions
// over a map[string]interface{}. forwardVPNMetricsToFrontend is exercised
// for its early-return ("system-only data, skip") branch, which requires
// no DB and only touches g.calculateFrontendMetrics/g.BroadcastToFrontendClients
// when it actually forwards -- we keep the positive-forward case as a
// smoke test with nil browser/frontend client maps (safe: ranging over a
// nil map is a no-op in Go).

import (
	"testing"
)

func TestP2WebsFronForw_HasVPNPeerData_RootLevelConnectedPeers(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	data := map[string]interface{}{"connected_peers": []interface{}{"peer1"}}
	if !g.hasVPNPeerData(data) {
		t.Error("expected true when connected_peers present at root level")
	}
}

func TestP2WebsFronForw_HasVPNPeerData_RootLevelVPNInterfaces(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	data := map[string]interface{}{"vpn_interfaces": []interface{}{"wg0"}}
	if !g.hasVPNPeerData(data) {
		t.Error("expected true when vpn_interfaces present at root level")
	}
}

func TestP2WebsFronForw_HasVPNPeerData_NestedUnderData(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	data := map[string]interface{}{
		"data": map[string]interface{}{
			"connected_peers": []interface{}{"peer1"},
		},
	}
	if !g.hasVPNPeerData(data) {
		t.Error("expected true when connected_peers present nested under data")
	}
}

func TestP2WebsFronForw_HasVPNPeerData_NoVPNDataReturnsFalse(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	data := map[string]interface{}{"system": map[string]interface{}{"cpu": 10.0}}
	if g.hasVPNPeerData(data) {
		t.Error("expected false for system-only metrics")
	}
}

func TestP2WebsFronForw_HasVPNPeerData_NilValuesDoNotCount(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	data := map[string]interface{}{"connected_peers": nil, "vpn_interfaces": nil}
	if g.hasVPNPeerData(data) {
		t.Error("expected false when connected_peers/vpn_interfaces keys exist but are nil")
	}
}

func TestP2WebsFronForw_HasVPNPeerData_EmptyMapReturnsFalse(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	if g.hasVPNPeerData(map[string]interface{}{}) {
		t.Error("expected false for an empty map")
	}
}

func TestP2WebsFronForw_ShouldForwardVPNMetrics_RootLevelBothPresent(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	data := map[string]interface{}{
		"connected_peers": []interface{}{"peer1"},
		"vpn_interfaces":  []interface{}{"wg0"},
	}
	if !g.shouldForwardVPNMetrics(data) {
		t.Error("expected true when both connected_peers and vpn_interfaces present at root")
	}
}

func TestP2WebsFronForw_ShouldForwardVPNMetrics_NestedBothPresent(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	data := map[string]interface{}{
		"data": map[string]interface{}{
			"connected_peers": []interface{}{"peer1"},
			"vpn_interfaces":  []interface{}{"wg0"},
		},
	}
	if !g.shouldForwardVPNMetrics(data) {
		t.Error("expected true when both keys present nested under data")
	}
}

func TestP2WebsFronForw_ShouldForwardVPNMetrics_OnlyOnePresentReturnsFalse(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	data := map[string]interface{}{"connected_peers": []interface{}{"peer1"}}
	if g.shouldForwardVPNMetrics(data) {
		t.Error("expected false when only connected_peers is present (vpn_interfaces missing)")
	}
}

func TestP2WebsFronForw_ShouldForwardVPNMetrics_EmptyMapReturnsFalse(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	if g.shouldForwardVPNMetrics(map[string]interface{}{}) {
		t.Error("expected false for an empty map")
	}
}

func TestP2WebsFronForw_ForwardVPNMetricsToFrontend_SystemOnlySkipsSilently(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	// No connected_peers/vpn_interfaces/latency/packet_loss/throughput
	// anywhere -- forwardVPNMetricsToFrontend must return before ever
	// touching g.BroadcastToFrontendClients (whose browserClients map is
	// nil here and would be safe to range over anyway).
	g.forwardVPNMetricsToFrontend("agent-1", map[string]interface{}{
		"system": map[string]interface{}{"cpu_percent": 12.5},
	})
}

func TestP2WebsFronForw_ForwardVPNMetricsToFrontend_WithVPNDataBroadcasts(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	// Has connected_peers data -> takes the forward path, which calls
	// g.BroadcastToFrontendClients with a nil frontendConnections map
	// (safe: iterating a nil map is a no-op).
	g.forwardVPNMetricsToFrontend("agent-1", map[string]interface{}{
		"connected_peers": []interface{}{"peer1"},
		"timestamp":       "2026-01-01T00:00:00Z",
	})
}
