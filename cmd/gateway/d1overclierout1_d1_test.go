package main

import (
	"context"
	"testing"
	"time"
)

// D1OverClieRout1 tests cover the DB-backed functions in
// overlay_client_routing_agent_triggers.go via Strategy 1 (DB-error
// path): a sqlmock-backed Gateway with no expectations registered means
// every query fails, so these void methods should log and return early
// without panicking.

func d1OverClieRout1NewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func TestD1OverClieRout1TriggerRoutingUpdate(t *testing.T) {
	g := d1OverClieRout1NewGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	g.triggerRoutingUpdate(ctx, 1, 2, 3)
}

func TestD1OverClieRout1TriggerBypassNetworkUpdate(t *testing.T) {
	g := d1OverClieRout1NewGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	g.triggerBypassNetworkUpdate(ctx, 1)
}

func TestD1OverClieRout1TriggerPeerBypassNetworkUpdate(t *testing.T) {
	g := d1OverClieRout1NewGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_ = g.triggerPeerBypassNetworkUpdate(ctx, ClientTypeOpenVPN, 1)
}

func TestD1OverClieRout1TriggerExcludedNetworkCCDUpdate(t *testing.T) {
	g := d1OverClieRout1NewGateway(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	g.triggerExcludedNetworkCCDUpdate(ctx, 1)
}
