package main

import (
	"context"
	"database/sql"
	"testing"
)

// D2OverClieRout1_newManager builds an *OverlayClientRoutingManager whose
// gateway's DB manager is backed by a sqlmock DB with no expectations
// registered, so the first query issued by any DB-backed method under test
// fails and the documented error-handling path executes.
func D2OverClieRout1_newManager(t *testing.T) *OverlayClientRoutingManager {
	t.Helper()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	return NewOverlayClientRoutingManager(g)
}

func TestD2OverClieRout1_GetPeerBypassNetworks_ClientNotFound(t *testing.T) {
	m := D2OverClieRout1_newManager(t)
	ctx := context.Background()

	// DetectClientType fails every count query against the unmocked DB, so
	// exists=false -> sql.ErrNoRows is returned immediately.
	networks, err := m.GetPeerBypassNetworks(ctx, 1)
	if err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
	if networks != nil {
		t.Fatalf("expected nil networks, got %v", networks)
	}
}

func TestD2OverClieRout1_DeletePeerBypassNetwork_ClientNotFound(t *testing.T) {
	m := D2OverClieRout1_newManager(t)
	ctx := context.Background()

	err := m.DeletePeerBypassNetwork(ctx, 1, "10.0.0.0/24")
	if err == nil {
		t.Fatal("expected error when client type cannot be detected")
	}
}

func TestD2OverClieRout1_GetAllBypassNetworksForPeer_DBError(t *testing.T) {
	m := D2OverClieRout1_newManager(t)
	ctx := context.Background()

	networks, err := m.GetAllBypassNetworksForPeer(ctx, 1)
	if err == nil {
		t.Fatal("expected error when GetPeerInterfaceID fails against the unmocked DB")
	}
	if networks != nil {
		t.Fatalf("expected nil networks, got %v", networks)
	}
}
