package main

import (
	"context"
	"testing"
)

// Tests in this file cover websocket_peer_connected_handler.go DB-backed
// functions using Strategy 1 (DB-error path): a sqlmock-backed
// *DatabaseManager with no expectations registered means the first query
// fails. All covered functions are void and return early on error, so a
// passing test asserts the call completes without panicking.

func D2WebsPeerConnNewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
}

func TestD2WebsPeerConnProcessAutoRoutingNoPanic(t *testing.T) {
	g := D2WebsPeerConnNewGateway(t)
	// GetPeerForAutoRoutingRow fails on the errored mock -> logs and returns.
	g.processAutoRouting("agent-1", "wg0", "peer-public-key-1234567890", "203.0.113.5")
}

func TestD2WebsPeerConnAutoCreateWireGuardRoutingRuleNoPanic(t *testing.T) {
	g := D2WebsPeerConnNewGateway(t)
	// GetInterfaceForAutoRoutingRow fails -> function logs and returns.
	g.autoCreateWireGuardRoutingRule(context.Background(), "agent-1", 1, "peer-1", 2, "203.0.113.5")
}

func TestD2WebsPeerConnTriggerCrossProtocolRoutingForWGPeerNoPanic(t *testing.T) {
	g := D2WebsPeerConnNewGateway(t)
	// getUnifiedRoutingEngine lazily creates an engine backed by the errored
	// mock; getExitByID then fails and the function logs and returns.
	g.triggerCrossProtocolRoutingForWGPeer(context.Background(), "agent-1", 1, 2, "openvpn", 3)
}
