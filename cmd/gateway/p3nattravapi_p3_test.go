package main

// Coverage for cmd/gateway/nat_traversal_api.go:
//   PURE: pushTCPTunnelConfigToAgent, pushTCPTunnelsToAgent
//   HTTP: HandleDeleteTCPTunnel
//
// pushTCPTunnelConfigToAgent / pushTCPTunnelsToAgent are void helpers
// whose only externally observable branch (without a live WebSocket
// agent) is the "agent not connected" early-return; both are exercised
// with an empty agents map to confirm they don't panic and return
// immediately. HandleDeleteTCPTunnel is driven through httptest with a
// mocked DB (no expectations => every query errors => 500).

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func p3NatTravApiGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
}

// ---------------------------------------------------------------------------
// pushTCPTunnelConfigToAgent
// ---------------------------------------------------------------------------

func TestP3NatTravApiPushTCPTunnelConfigToAgent_AgentNotConnected(t *testing.T) {
	g := p3NatTravApiGateway(t)
	cfg := &NATTraversalAgentConfig{AgentID: "agent-missing", TCPTunnelEnabled: true, TCPTunnelPort: 8443}

	// Should return without panicking when the agent is not connected.
	g.pushTCPTunnelConfigToAgent("agent-missing", cfg)
}

// ---------------------------------------------------------------------------
// pushTCPTunnelsToAgent
// ---------------------------------------------------------------------------

func TestP3NatTravApiPushTCPTunnelsToAgent_AgentNotConnected(t *testing.T) {
	g := p3NatTravApiGateway(t)

	// Should return without panicking when the agent is not connected.
	g.pushTCPTunnelsToAgent("agent-missing")
}

// ---------------------------------------------------------------------------
// HandleDeleteTCPTunnel
// ---------------------------------------------------------------------------

func TestP3NatTravApiHandleDeleteTCPTunnel_DBErrorReturns500(t *testing.T) {
	g := p3NatTravApiGateway(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/tcp-tunnels/5", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()

	g.HandleDeleteTCPTunnel(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on DeleteTCPTunnel DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3NatTravApiHandleDeleteTCPTunnel_NonNumericIDTreatedAsZero(t *testing.T) {
	// fmt.Sscan failure is ignored by the handler (id stays 0), so a
	// non-numeric id still reaches the DB layer and fails there -> 500,
	// rather than a 400. This documents the actual (lenient) behavior.
	g := p3NatTravApiGateway(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/tcp-tunnels/abc", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()

	g.HandleDeleteTCPTunnel(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 (DB error path) for non-numeric id, got %d body=%s", w.Code, w.Body.String())
	}
}
