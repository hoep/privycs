package main

// Coverage for cmd/gateway/dns_websocket_handler.go PURE functions:
//   PushDNSConfigToAgent, PushDNSConfigToAllAgents, SendDNSTestToAgent.
//
// PushDNSConfigToAgent/PushDNSConfigToAllAgents both start by querying the
// DNS config repository; a sqlmock DB with no expectations registered makes
// that query fail immediately, so neither function ever reaches the agent
// WebSocket / real network path. SendDNSTestToAgent's very first check is
// "is this agent connected" against the in-memory agents map, so an empty
// map alone (no DB at all) exercises its "not connected" error branch.

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func p3DnsWebsHandNewGateway(t *testing.T) *Gateway {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
	}
}

// --- PushDNSConfigToAgent ---

func TestP3DnsWebsHandPushDNSConfigToAgentDBError(t *testing.T) {
	g := p3DnsWebsHandNewGateway(t)
	err := g.PushDNSConfigToAgent("agent-1")
	if err == nil {
		t.Fatal("expected error from unmocked DNS config query, got nil")
	}
}

// --- PushDNSConfigToAllAgents ---

func TestP3DnsWebsHandPushDNSConfigToAllAgentsDBError(t *testing.T) {
	g := p3DnsWebsHandNewGateway(t)
	// ListPendingSyncDNSConfigs fails against the unmocked DB; the function
	// logs the error and returns without panicking (void return).
	g.PushDNSConfigToAllAgents()
}

// --- SendDNSTestToAgent ---

func TestP3DnsWebsHandSendDNSTestToAgentNotConnected(t *testing.T) {
	g := &Gateway{}
	result, err := g.SendDNSTestToAgent("unknown-agent", "8.8.8.8", "example.com")
	if err == nil {
		t.Fatal("expected error for disconnected agent, got nil")
	}
	if result != nil {
		t.Errorf("expected nil result on error, got %+v", result)
	}
}
