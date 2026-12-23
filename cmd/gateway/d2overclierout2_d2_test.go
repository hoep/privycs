package main

import (
	"context"
	"testing"
)

// Tests in this file cover overlay_client_routing.go DB-backed methods on
// *OverlayClientRoutingManager using Strategy 1 (DB-error path): a
// sqlmock-backed *DatabaseManager with no expectations registered means the
// first query fails, exercising the error-handling code paths.

func D2OverClieRout2NewManager(t *testing.T) *OverlayClientRoutingManager {
	t.Helper()
	gw := &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
	return NewOverlayClientRoutingManager(gw)
}

func TestD2OverClieRout2SelectGeoExitFailsOnDBError(t *testing.T) {
	m := D2OverClieRout2NewManager(t)
	exit, err := m.selectGeoExit(context.Background(), 1, 2, "ipsec")
	if err == nil {
		t.Fatal("expected error from selectGeoExit with no DB expectations, got nil")
	}
	if exit != nil {
		t.Fatalf("expected nil exit on error, got %+v", exit)
	}
}

func TestD2OverClieRout2SelectRoundRobinExitFailsOnDBError(t *testing.T) {
	m := D2OverClieRout2NewManager(t)
	exit, err := m.selectRoundRobinExit(context.Background(), 1, 2)
	if err == nil {
		t.Fatal("expected error from selectRoundRobinExit with no DB expectations, got nil")
	}
	if exit != nil {
		t.Fatalf("expected nil exit on error, got %+v", exit)
	}
}

func TestD2OverClieRout2GetExitsFromInterfacePoolFailsOnDBError(t *testing.T) {
	m := D2OverClieRout2NewManager(t)
	exits, err := m.getExitsFromInterfacePool(context.Background(), 1, "wireguard")
	if err == nil {
		t.Fatal("expected error from getExitsFromInterfacePool with no DB expectations, got nil")
	}
	if exits != nil {
		t.Fatalf("expected nil exits on error, got %+v", exits)
	}
}
