package main

import (
	"context"
	"testing"
	"time"
)

// D1WebsOpenClie tests cover the DB-backed functions in
// websocket_openvpn_client_connected_handler.go. All exercised via
// Strategy 1 (DB-error path): a sqlmock-backed Gateway with no
// expectations registered means every query fails, so we assert that
// the exported behaviour degrades gracefully (no panic, correct
// zero-value / error returns) rather than matching exact SQL.

func d1WebsOpenClieNewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func TestD1WebsOpenClieProcessOpenVPNAutoRouting(t *testing.T) {
	g := d1WebsOpenClieNewGateway(t)
	// First DB query fails -> function logs and returns early. No panic
	// is the assertion here since this is a void method.
	g.processOpenVPNAutoRouting("agent-1", "wg0", "cn-1", "10.0.0.1:51820", "10.8.0.2")
}

func TestD1WebsOpenClieProcessOpenVPNAutoRoutingByCommonName(t *testing.T) {
	g := d1WebsOpenClieNewGateway(t)
	g.processOpenVPNAutoRoutingByCommonName("agent-1", "cn-1", "10.0.0.1:51820", "10.8.0.2")
}

func TestD1WebsOpenClieGetOpenVPNClientBypassNetworks(t *testing.T) {
	g := d1WebsOpenClieNewGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	networks := g.getOpenVPNClientBypassNetworks(ctx, 1, 2)
	if len(networks) != 0 {
		t.Errorf("expected empty bypass networks on DB error, got %v", networks)
	}
}

func TestD1WebsOpenClieStoreOpenVPNClientEvent(t *testing.T) {
	g := d1WebsOpenClieNewGateway(t)
	// eventType other than connected/disconnected skips the dedup lookup
	// and goes straight to the insert, which fails against the mock DB.
	err := g.storeOpenVPNClientEvent("client_error", "cn-1", "10.0.0.1", "10.8.0.2", "wg0", "agent-1")
	if err == nil {
		t.Error("expected error from storeOpenVPNClientEvent against mock DB")
	}
}

func TestD1WebsOpenClieLogOpenVPNRoutingEvent(t *testing.T) {
	g := d1WebsOpenClieNewGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// Void method; error is logged internally. Just ensure no panic.
	g.logOpenVPNRoutingEvent(ctx, "agent-1", 1, 2, "wireguard", "lowest_latency", "10.0.0.1", true, "")
	g.logOpenVPNRoutingEvent(ctx, "agent-1", 1, 2, "wireguard", "lowest_latency", "10.0.0.1", false, "boom")
}

func TestD1WebsOpenClieRerouteUnhealthyClient(t *testing.T) {
	g := d1WebsOpenClieNewGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	engine := g.getUnifiedRoutingEngine()
	if engine == nil {
		t.Fatal("expected non-nil routing engine")
	}

	client := &UnhealthyExitClient{
		ClientProtocol:      ClientProtocolOpenVPN,
		ClientID:            1,
		ClientName:          "test-client",
		ClientNetwork:       "10.8.0.2/32",
		AgentID:             "agent-1",
		CurrentExitProtocol: "wireguard",
		CurrentExitID:       1,
		CurrentExitName:     "exit-1",
		RoutingPolicy:       "lowest_latency",
	}

	err := g.rerouteUnhealthyClient(ctx, engine, client)
	if err == nil {
		t.Error("expected error from rerouteUnhealthyClient against mock DB (exit selection should fail)")
	}
}

func TestD1WebsOpenClieTriggerMissingOpenVPNRouting(t *testing.T) {
	g := d1WebsOpenClieNewGateway(t)
	count, err := g.TriggerMissingOpenVPNRouting()
	if err == nil {
		t.Error("expected error from TriggerMissingOpenVPNRouting against mock DB")
	}
	if count != 0 {
		t.Errorf("expected 0 triggered, got %d", count)
	}
}

func TestD1WebsOpenClieRepairEmptyOpenVPNRoutingTables(t *testing.T) {
	g := d1WebsOpenClieNewGateway(t)
	count, err := g.RepairEmptyOpenVPNRoutingTables()
	if err == nil {
		t.Error("expected error from RepairEmptyOpenVPNRoutingTables against mock DB")
	}
	if count != 0 {
		t.Errorf("expected 0 repaired, got %d", count)
	}
}
