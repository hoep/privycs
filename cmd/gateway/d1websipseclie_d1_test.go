package main

// Tests for cmd/gateway/websocket_ipsec_client_connected_handler.go
//
// Strategy: construct a *Gateway backed by newSQLMockDBManager(t) (no
// expectations registered), so the first DB query in each function errors
// out. Every covered function here returns (no output) on a DB error, so
// these tests assert "no panic" and exercise the query-construction +
// error-handling code paths.

import (
	"context"
	"testing"
)

func D1WebsIpseClie_newGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
	}
}

func TestD1WebsIpseClie_HandleIPSecClientConnected_DBError(t *testing.T) {
	t.Parallel()
	g := D1WebsIpseClie_newGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Data: map[string]interface{}{
			"connection_name":   "ipsShield1",
			"remote_id":         "user@example.com",
			"client_virtual_ip": "10.100.126.5",
		},
	}
	// No DB expectations registered -> the connection-matching query errors
	// and the handler returns early. Just verify it doesn't panic.
	g.handleIPSecClientConnected(agent, msg)
}

func TestD1WebsIpseClie_HandleIPSecClientConnected_InvalidMessage(t *testing.T) {
	t.Parallel()
	g := D1WebsIpseClie_newGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	// Missing connection_name and client_virtual_ip -> handler returns
	// immediately without touching the DB.
	msg := GatewayMessage{Data: map[string]interface{}{}}
	g.handleIPSecClientConnected(agent, msg)
}

func TestD1WebsIpseClie_HandleIPSecClientDisconnected_DBError(t *testing.T) {
	t.Parallel()
	g := D1WebsIpseClie_newGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Data: map[string]interface{}{
			"connection_name":   "ipsShield1",
			"remote_id":         "user@example.com",
			"client_virtual_ip": "10.100.126.5",
		},
	}
	g.handleIPSecClientDisconnected(agent, msg)
}

func TestD1WebsIpseClie_HandleIPSecClientDisconnected_InvalidMessage(t *testing.T) {
	t.Parallel()
	g := D1WebsIpseClie_newGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{Data: map[string]interface{}{}}
	g.handleIPSecClientDisconnected(agent, msg)
}

func TestD1WebsIpseClie_ProcessIPSecAutoRouting_DBError(t *testing.T) {
	t.Parallel()
	g := D1WebsIpseClie_newGateway(t)
	ctx := context.Background()
	// No routing rule row expectation registered -> query errors (generic,
	// not sql.ErrNoRows) -> function logs and returns.
	g.processIPSecAutoRouting(ctx, "agent-1", 1, "10.100.126.5", "", "ipsShield1")
}

func TestD1WebsIpseClie_SetupIPSecRoutingViaWireGuardExit_DBError(t *testing.T) {
	t.Parallel()
	g := D1WebsIpseClie_newGateway(t)
	ctx := context.Background()
	g.setupIPSecRoutingViaWireGuardExit(ctx, "agent-1", 1, "10.100.126.5", "", 2, "ipsShield1")
}

func TestD1WebsIpseClie_SetupIPSecRoutingViaIPSecExit_DBError(t *testing.T) {
	t.Parallel()
	g := D1WebsIpseClie_newGateway(t)
	ctx := context.Background()
	g.setupIPSecRoutingViaIPSecExit(ctx, "agent-1", 1, "10.100.126.5", "", 3, "ipsShield1")
}

func TestD1WebsIpseClie_SetupIPSecRoutingViaOpenVPNExit_DBError(t *testing.T) {
	t.Parallel()
	g := D1WebsIpseClie_newGateway(t)
	ctx := context.Background()
	g.setupIPSecRoutingViaOpenVPNExit(ctx, "agent-1", 1, "10.100.126.5", "", 4, "ipsShield1")
}

func TestD1WebsIpseClie_ApplyDynamicIPSecRouting_DBError(t *testing.T) {
	t.Parallel()
	g := D1WebsIpseClie_newGateway(t)
	ctx := context.Background()
	g.applyDynamicIPSecRouting(ctx, "agent-1", 1, "10.100.126.5", "", "ipsShield1", "lowest_latency", 10)
}

func TestD1WebsIpseClie_AutoCreateIPSecRoutingRule_DBError(t *testing.T) {
	t.Parallel()
	g := D1WebsIpseClie_newGateway(t)
	ctx := context.Background()
	g.autoCreateIPSecRoutingRule(ctx, "agent-1", 1, "10.100.126.5", "", "ipsShield1")
}
