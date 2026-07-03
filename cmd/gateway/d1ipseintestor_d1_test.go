package main

// Tests for cmd/gateway/ipsec_interfaces_store.go
//
// Strategy: construct a *Gateway backed by newSQLMockDBManager(t) (no
// expectations registered), so the first DB query/exec in each function
// errors out and the function returns its documented error (or, for
// ensureVPNNetwork, logs and returns with no value).

import (
	"context"
	"testing"
)

func D1IpseInteStor_newGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
	}
}

func TestD1IpseInteStor_CreateIPSecInterface_DBError(t *testing.T) {
	t.Parallel()
	g := D1IpseInteStor_newGateway(t)
	ctx := context.Background()
	req := &CreateIPSecInterfaceRequest{
		AgentID:       "agent-1",
		InterfaceName: "ipsShield1",
		InterfaceType: "overlay_clients",
		AuthMethod:    "pubkey",
		IKEVersion:    2,
		// PSK left nil and PQSafe left false so the function never touches
		// g.agentKeyManager (which is nil on this bare Gateway) before
		// reaching the INSERT, which errors with no expectation registered.
	}

	iface, err := g.createIPSecInterface(ctx, req)
	if err == nil {
		t.Fatal("expected error from DB with no expectations registered")
	}
	if iface != nil {
		t.Errorf("expected nil interface on error, got %+v", iface)
	}
}

func TestD1IpseInteStor_UpdateIPSecInterface_DBError(t *testing.T) {
	t.Parallel()
	g := D1IpseInteStor_newGateway(t)
	ctx := context.Background()
	req := &UpdateIPSecInterfaceRequest{}

	iface, err := g.updateIPSecInterface(ctx, 1, req)
	if err == nil {
		t.Fatal("expected error from DB with no expectations registered")
	}
	if iface != nil {
		t.Errorf("expected nil interface on error, got %+v", iface)
	}
}

func TestD1IpseInteStor_EnsureVPNNetwork_DBError(t *testing.T) {
	t.Parallel()
	g := D1IpseInteStor_newGateway(t)
	ctx := context.Background()
	// FindIDByCIDR errors with no expectation registered -> falls to the
	// insert branch, which also errors; the function logs both failures
	// and returns without a value or panic.
	g.ensureVPNNetwork(ctx, "IPSec", "ipsShield1", "10.100.126.0/24", "agent-1")
}

func TestD1IpseInteStor_EnsureVPNNetwork_EmptySubnet(t *testing.T) {
	t.Parallel()
	g := D1IpseInteStor_newGateway(t)
	ctx := context.Background()
	// Empty subnetCIDR short-circuits before touching the DB at all.
	g.ensureVPNNetwork(ctx, "IPSec", "ipsShield1", "", "agent-1")
}
