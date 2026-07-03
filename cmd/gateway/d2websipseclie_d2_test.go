package main

import (
	"context"
	"testing"
)

// D2WebsIpseClie_newGateway builds a *Gateway backed by a sqlmock DB with no
// expectations registered, so the first query issued by any DB-backed method
// under test fails and the documented error-handling path executes.
func D2WebsIpseClie_newGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func TestD2WebsIpseClie_HandleIPSecClientConnected_DBError(t *testing.T) {
	g := D2WebsIpseClie_newGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Data: map[string]interface{}{
			"connection_name":   "ipsShield1",
			"remote_id":         "user@example.com",
			"client_virtual_ip": "10.50.0.2",
			"remote_address":    "203.0.113.5",
		},
	}

	// Should not panic; the first DB lookup fails with no expectations
	// registered, causing the handler to log and return early.
	g.handleIPSecClientConnected(agent, msg)
}

func TestD2WebsIpseClie_HandleIPSecClientConnected_MissingRequiredFields(t *testing.T) {
	g := D2WebsIpseClie_newGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{Data: map[string]interface{}{}}

	// connection_name and client_virtual_ip missing -> early return, no DB touch.
	g.handleIPSecClientConnected(agent, msg)
}

func TestD2WebsIpseClie_HandleIPSecClientDisconnected_DBError(t *testing.T) {
	g := D2WebsIpseClie_newGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Data: map[string]interface{}{
			"connection_name":   "ipsShield1",
			"remote_id":         "user@example.com",
			"client_virtual_ip": "10.50.0.2",
		},
	}

	g.handleIPSecClientDisconnected(agent, msg)
}

func TestD2WebsIpseClie_HandleIPSecClientDisconnected_MissingConnectionName(t *testing.T) {
	g := D2WebsIpseClie_newGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{Data: map[string]interface{}{}}

	g.handleIPSecClientDisconnected(agent, msg)
}

func TestD2WebsIpseClie_ProcessIPSecAutoRouting_DBError(t *testing.T) {
	g := D2WebsIpseClie_newGateway(t)
	ctx := context.Background()

	g.processIPSecAutoRouting(ctx, "agent-1", 1, "10.50.0.2", "", "ipsShield1")
}

func TestD2WebsIpseClie_SetupIPSecRoutingViaWireGuardExit_DBError(t *testing.T) {
	g := D2WebsIpseClie_newGateway(t)
	ctx := context.Background()

	g.setupIPSecRoutingViaWireGuardExit(ctx, "agent-1", 1, "10.50.0.2", "", 5, "ipsShield1")
}

func TestD2WebsIpseClie_SetupIPSecRoutingViaIPSecExit_DBError(t *testing.T) {
	g := D2WebsIpseClie_newGateway(t)
	ctx := context.Background()

	g.setupIPSecRoutingViaIPSecExit(ctx, "agent-1", 1, "10.50.0.2", "", 5, "ipsShield1")
}

func TestD2WebsIpseClie_SetupIPSecRoutingViaOpenVPNExit_DBError(t *testing.T) {
	g := D2WebsIpseClie_newGateway(t)
	ctx := context.Background()

	g.setupIPSecRoutingViaOpenVPNExit(ctx, "agent-1", 1, "10.50.0.2", "", 5, "ipsShield1")
}

func TestD2WebsIpseClie_ApplyDynamicIPSecRouting_DBError(t *testing.T) {
	g := D2WebsIpseClie_newGateway(t)
	ctx := context.Background()

	g.applyDynamicIPSecRouting(ctx, "agent-1", 1, "10.50.0.2", "", "ipsShield1", "lowest_latency", 10)
}

func TestD2WebsIpseClie_AutoCreateIPSecRoutingRule_DBError(t *testing.T) {
	g := D2WebsIpseClie_newGateway(t)
	ctx := context.Background()

	g.autoCreateIPSecRoutingRule(ctx, "agent-1", 1, "10.50.0.2", "", "ipsShield1")
}
