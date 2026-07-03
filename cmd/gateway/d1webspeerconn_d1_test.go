package main

// Tests for cmd/gateway/websocket_peer_connected_handler.go
//
// Strategy: construct a *Gateway backed by newSQLMockDBManager(t) (no
// expectations registered) so the first DB query in each function errors
// out and the function returns via its documented error path.

import (
	"context"
	"testing"
)

func D1WebsPeerConn_newGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
	}
}

func TestD1WebsPeerConn_SyncBypassTableIfRoutingInterface_DBError(t *testing.T) {
	t.Parallel()
	g := D1WebsPeerConn_newGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	// No expectation registered -> GetInterfaceRoleByNameAndAgent errors ->
	// function logs and returns.
	g.syncBypassTableIfRoutingInterface(agent, "wgRouter1")
}

func TestD1WebsPeerConn_ProcessAutoRouting_DBError(t *testing.T) {
	t.Parallel()
	g := D1WebsPeerConn_newGateway(t)
	// No expectation registered -> GetPeerForAutoRoutingRow errors (generic,
	// not sql.ErrNoRows) -> function logs and returns.
	g.processAutoRouting("agent-1", "wgShield1", "abcdefghijklmnopqrstuvwxyz0123456789ABCD=", "1.2.3.4:51820")
}

func TestD1WebsPeerConn_LogAutoRoutingEvent_DBError(t *testing.T) {
	t.Parallel()
	g := D1WebsPeerConn_newGateway(t)
	ctx := context.Background()
	// No expectation registered -> InsertWireGuardAutoRoutingEvent errors ->
	// function logs the failure and returns (no value).
	g.logAutoRoutingEvent(ctx, "agent-1", 1, 2, "lowest_latency", "1.2.3.4")
}

func TestD1WebsPeerConn_AutoCreateWireGuardRoutingRule_DBError(t *testing.T) {
	t.Parallel()
	g := D1WebsPeerConn_newGateway(t)
	ctx := context.Background()
	// No expectation registered -> GetInterfaceForAutoRoutingRow errors ->
	// function returns early (err != nil short-circuits before further work).
	g.autoCreateWireGuardRoutingRule(ctx, "agent-1", 1, "peer-1", 10, "1.2.3.4")
}

func TestD1WebsPeerConn_TriggerCrossProtocolRoutingForWGPeer_DBError(t *testing.T) {
	t.Parallel()
	g := D1WebsPeerConn_newGateway(t)
	ctx := context.Background()
	// getUnifiedRoutingEngine() always returns a non-nil engine; getExitByID
	// for "openvpn" then queries the DB, which errors with no expectation
	// registered -> function logs and returns.
	g.triggerCrossProtocolRoutingForWGPeer(ctx, "agent-1", 1, 2, "openvpn", 10)
}
