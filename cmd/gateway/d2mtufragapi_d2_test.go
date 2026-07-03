package main

import (
	"context"
	"testing"
)

// D2MtuFragApi_newGateway builds a *Gateway whose connection pool is backed
// by a sqlmock DB with no expectations registered, so the first query issued
// by any DB-backed method under test fails and the documented error-handling
// path executes.
func D2MtuFragApi_newGateway(t *testing.T) *Gateway {
	t.Helper()
	g := &Gateway{connectionPool: &ConnectionPoolManager{currentDB: newSQLMockDBManager(t).GetDB()}}
	g.mtuFragHandler = NewMTUFragmentationHandler(g)
	return g
}

func TestD2MtuFragApi_EnrichOpenVPNMtuWarnings_DBError(t *testing.T) {
	g := D2MtuFragApi_newGateway(t)
	ctx := context.Background()

	clients := []OpenVPNClientResponse{{ID: 1, InterfaceID: 10}}
	// ListOpenVPNOverlayClientIfaceInfoRows fails against the unmocked DB ->
	// function returns early without enriching. Must not panic.
	g.enrichOpenVPNMtuWarnings(ctx, clients)
	if clients[0].MtuWarning != nil {
		t.Fatalf("expected no mtu_warning to be set on DB error, got %v", clients[0].MtuWarning)
	}
}

func TestD2MtuFragApi_EnrichOpenVPNMtuWarnings_NilHandler(t *testing.T) {
	g := &Gateway{connectionPool: &ConnectionPoolManager{currentDB: newSQLMockDBManager(t).GetDB()}}
	ctx := context.Background()

	clients := []OpenVPNClientResponse{{ID: 1, InterfaceID: 10}}
	// g.mtuFragHandler is nil -> immediate no-op return.
	g.enrichOpenVPNMtuWarnings(ctx, clients)
}

func TestD2MtuFragApi_EnrichIPSecConnectionMtuWarnings_DBError(t *testing.T) {
	g := D2MtuFragApi_newGateway(t)
	ctx := context.Background()

	conns := []IPSecConnectionResponse{{ID: 1, InterfaceID: 10}}
	g.enrichIPSecConnectionMtuWarnings(ctx, conns)
	if conns[0].MtuWarning != nil {
		t.Fatalf("expected no mtu_warning to be set on DB error, got %v", conns[0].MtuWarning)
	}
}

func TestD2MtuFragApi_BuildTunDeviceNameMap_DBError(t *testing.T) {
	g := D2MtuFragApi_newGateway(t)
	ctx := context.Background()

	result := g.buildTunDeviceNameMap(ctx, g.connectionPool.GetDB(), "agent-1")
	if len(result) != 0 {
		t.Fatalf("expected empty map on DB error, got %v", result)
	}
}
