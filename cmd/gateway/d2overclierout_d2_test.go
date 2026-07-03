package main

import (
	"context"
	"testing"
)

// D2OverClieRout_newGateway builds a *Gateway backed by a sqlmock DB with no
// expectations registered, so the first query issued by any DB-backed method
// under test fails and the documented error-handling path executes.
func D2OverClieRout_newGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func TestD2OverClieRout_TriggerRoutingUpdate_DBError(t *testing.T) {
	g := D2OverClieRout_newGateway(t)
	ctx := context.Background()

	// GetInterfaceAgentID fails against the unmocked DB -> logs and returns.
	g.triggerRoutingUpdate(ctx, 1, 2, 3)
}

func TestD2OverClieRout_TriggerBypassNetworkUpdate_DBError(t *testing.T) {
	g := D2OverClieRout_newGateway(t)
	ctx := context.Background()

	g.triggerBypassNetworkUpdate(ctx, 1)
}

func TestD2OverClieRout_TriggerPeerBypassNetworkUpdate_DBError(t *testing.T) {
	g := D2OverClieRout_newGateway(t)
	ctx := context.Background()

	// DetectClientType fails to find a matching client type on every count
	// query against the unmocked DB, so exists=false and the function
	// returns early.
	g.triggerPeerBypassNetworkUpdate(ctx, 1)
}

func TestD2OverClieRout_TriggerExcludedNetworkCCDUpdate_DBError(t *testing.T) {
	g := D2OverClieRout_newGateway(t)
	ctx := context.Background()

	g.triggerExcludedNetworkCCDUpdate(ctx, 1)
}
