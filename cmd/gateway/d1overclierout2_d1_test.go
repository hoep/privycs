package main

import (
	"context"
	"testing"
	"time"
)

// D1OverClieRout2 tests cover the DB-backed functions in
// overlay_client_routing_bypass.go via Strategy 1 (DB-error path): a
// sqlmock-backed OverlayClientRoutingManager with no expectations
// registered means every query fails (client type is never detected),
// so we assert the documented error-handling behaviour.

func d1OverClieRout2NewManager(t *testing.T) *OverlayClientRoutingManager {
	t.Helper()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	return NewOverlayClientRoutingManager(g)
}

func TestD1OverClieRout2GetAllBypassNetworksForPeer(t *testing.T) {
	m := d1OverClieRout2NewManager(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	networks, err := m.GetAllBypassNetworksForPeer(ctx, 1)
	if err == nil {
		t.Error("expected error when the peer's interface ID lookup fails (mock DB)")
	}
	if networks != nil {
		t.Errorf("expected nil networks on error, got %v", networks)
	}
}
