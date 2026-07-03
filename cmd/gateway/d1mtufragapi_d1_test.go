package main

// Tests for cmd/gateway/mtu_fragmentation_api.go
//
// Strategy: construct a *Gateway with connectionPool backed by a fresh
// sqlmock *sql.DB with no expectations registered, so every query errors
// and each function takes its documented "no-op on DB error" path.

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func D1MtuFragApi_newGateway(t *testing.T) (*Gateway, *sql.DB) {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	g := &Gateway{
		connectionPool: &ConnectionPoolManager{currentDB: db},
	}
	g.mtuFragHandler = NewMTUFragmentationHandler(g)
	return g, db
}

func TestD1MtuFragApi_EnrichOpenVPNMtuWarnings_DBError(t *testing.T) {
	t.Parallel()
	g, _ := D1MtuFragApi_newGateway(t)
	ctx := context.Background()
	clients := []OpenVPNClientResponse{{ID: 1, InterfaceID: 10}}
	// No expectation registered -> ListOpenVPNOverlayClientIfaceInfoRows
	// errors -> function returns immediately without touching clients.
	g.enrichOpenVPNMtuWarnings(ctx, clients)
	if clients[0].MtuWarning != nil {
		t.Errorf("expected no mtu_warning set on DB error, got %+v", clients[0].MtuWarning)
	}
}

func TestD1MtuFragApi_EnrichOpenVPNMtuWarnings_NilHandler(t *testing.T) {
	t.Parallel()
	g := &Gateway{connectionPool: &ConnectionPoolManager{}}
	ctx := context.Background()
	clients := []OpenVPNClientResponse{{ID: 1, InterfaceID: 10}}
	// mtuFragHandler is nil -> immediate return, no DB touched at all.
	g.enrichOpenVPNMtuWarnings(ctx, clients)
}

func TestD1MtuFragApi_EnrichIPSecConnectionMtuWarnings_DBError(t *testing.T) {
	t.Parallel()
	g, _ := D1MtuFragApi_newGateway(t)
	ctx := context.Background()
	conns := []IPSecConnectionResponse{{ID: 1, InterfaceID: 10}}
	// No expectation registered -> ListIPSecOverlayClientIfaceInfoRows
	// errors -> function returns immediately without touching conns.
	g.enrichIPSecConnectionMtuWarnings(ctx, conns)
	if conns[0].MtuWarning != nil {
		t.Errorf("expected no mtu_warning set on DB error, got %+v", conns[0].MtuWarning)
	}
}

func TestD1MtuFragApi_EnrichIPSecConnectionMtuWarnings_NilHandler(t *testing.T) {
	t.Parallel()
	g := &Gateway{connectionPool: &ConnectionPoolManager{}}
	ctx := context.Background()
	conns := []IPSecConnectionResponse{{ID: 1, InterfaceID: 10}}
	g.enrichIPSecConnectionMtuWarnings(ctx, conns)
}

func TestD1MtuFragApi_WriteFragmentationTimeseries_DBError_GlobalStats(t *testing.T) {
	t.Parallel()
	g, _ := D1MtuFragApi_newGateway(t)
	stats := &AgentFragStats{
		IPFragFails:   5,
		IPFragCreates: 2,
		IPReasmFails:  1,
	}
	// No per-interface data and no expectations registered -> both the
	// tun-device-map query and the global upsert error out; function logs
	// and returns without panicking.
	g.writeFragmentationTimeseries("agent-1", stats)
}

func TestD1MtuFragApi_WriteFragmentationTimeseries_DBError_PerInterface(t *testing.T) {
	t.Parallel()
	g, _ := D1MtuFragApi_newGateway(t)
	stats := &AgentFragStats{
		IPFragFails: 1,
		PerInterface: map[string]*InterfaceFragStat{
			"tun0": {InterfaceName: "tun0", TxErrors: 3, MTU: 1500},
		},
	}
	g.writeFragmentationTimeseries("agent-1", stats)
}

func TestD1MtuFragApi_WriteFragmentationTimeseries_NilConnectionPool(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	// connectionPool is nil -> immediate return, no DB touched.
	g.writeFragmentationTimeseries("agent-1", &AgentFragStats{})
}

func TestD1MtuFragApi_BuildTunDeviceNameMap_DBError(t *testing.T) {
	t.Parallel()
	g, db := D1MtuFragApi_newGateway(t)
	ctx := context.Background()
	result := g.buildTunDeviceNameMap(ctx, db, "agent-1")
	if len(result) != 0 {
		t.Errorf("expected empty map on DB error, got %v", result)
	}
}
