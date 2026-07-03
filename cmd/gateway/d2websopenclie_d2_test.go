package main

import (
	"context"
	"testing"
)

// D2WebsOpenClie_newGateway builds a *Gateway backed by a sqlmock DB with no
// expectations registered, so the first query issued by any DB-backed method
// under test fails and the documented error-handling path executes.
func D2WebsOpenClie_newGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func TestD2WebsOpenClie_ProcessOpenVPNAutoRouting_DBError(t *testing.T) {
	g := D2WebsOpenClie_newGateway(t)

	// GetClientForAutoRoutingRow fails against the unmocked DB -> the
	// function logs and returns early. Must not panic.
	g.processOpenVPNAutoRouting("agent-1", "ovnShield1", "client-cn", "udp:203.0.113.5:51820", "10.60.0.2")
}

func TestD2WebsOpenClie_RerouteUnhealthyClient_NoHealthyExits(t *testing.T) {
	g := D2WebsOpenClie_newGateway(t)
	ctx := context.Background()
	engine := NewUnifiedRoutingEngine(g.dbManager.GetDB)

	client := &UnhealthyExitClient{
		ClientProtocol:      ClientProtocolOpenVPN,
		ClientID:            1,
		ClientName:          "test-client",
		ClientNetwork:       "10.60.0.2/32",
		AgentID:             "agent-1",
		CurrentExitProtocol: "wireguard",
		CurrentExitID:       5,
		CurrentExitName:     "old-exit",
		RoutingPolicy:       "lowest_latency",
	}

	err := g.rerouteUnhealthyClient(ctx, engine, client)
	if err == nil {
		t.Fatal("expected error selecting a healthy exit with no DB data available")
	}
}

func TestD2WebsOpenClie_TriggerMissingOpenVPNRouting_DBError(t *testing.T) {
	g := D2WebsOpenClie_newGateway(t)

	count, err := g.TriggerMissingOpenVPNRouting()
	if err == nil {
		t.Fatal("expected error when the connected-clients query fails")
	}
	if count != 0 {
		t.Fatalf("expected 0 triggered, got %d", count)
	}
}

func TestD2WebsOpenClie_RepairEmptyOpenVPNRoutingTables_DBError(t *testing.T) {
	g := D2WebsOpenClie_newGateway(t)

	count, err := g.RepairEmptyOpenVPNRoutingTables()
	if err == nil {
		t.Fatal("expected error when the connected-clients query fails")
	}
	if count != 0 {
		t.Fatalf("expected 0 repaired, got %d", count)
	}
}
