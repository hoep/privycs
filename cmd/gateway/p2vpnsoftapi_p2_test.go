package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// p2VpnSoftApiNewGateway builds a Gateway with an empty (but non-nil) agents
// map so GetAgentByID resolves to "not found" instead of panicking on a nil
// map, without needing a real agent connection or database.
func p2VpnSoftApiNewGateway() *Gateway {
	return &Gateway{
		agents: map[string]*AgentConnection{},
	}
}

func p2VpnSoftApiSetVars(req *http.Request, agentID string) *http.Request {
	return mux.SetURLVars(req, map[string]string{"agent-id": agentID})
}

func TestP2VpnSoftApiGetStatusMissingAgentIDReturns400(t *testing.T) {
	g := p2VpnSoftApiNewGateway()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/agent//vpn-software/status", nil)
	req = p2VpnSoftApiSetVars(req, "")
	w := httptest.NewRecorder()

	g.HandleGetVPNSoftwareStatus(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 for empty agent-id, got %d", w.Code)
	}
}

func TestP2VpnSoftApiGetStatusAgentNotConnectedReturns404(t *testing.T) {
	g := p2VpnSoftApiNewGateway()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/agent/ghost-agent/vpn-software/status", nil)
	req = p2VpnSoftApiSetVars(req, "ghost-agent")
	w := httptest.NewRecorder()

	g.HandleGetVPNSoftwareStatus(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404 for disconnected agent, got %d", w.Code)
	}
}

func TestP2VpnSoftApiInstallMissingAgentIDReturns400(t *testing.T) {
	g := p2VpnSoftApiNewGateway()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/agent//vpn-software/install", strings.NewReader(`{"software":"wireguard"}`))
	req = p2VpnSoftApiSetVars(req, "")
	w := httptest.NewRecorder()

	g.HandleInstallVPNSoftware(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 for empty agent-id, got %d", w.Code)
	}
}

func TestP2VpnSoftApiInstallInvalidJSONBodyReturns400(t *testing.T) {
	g := p2VpnSoftApiNewGateway()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/agent/agent-1/vpn-software/install", strings.NewReader(`{not-json`))
	req = p2VpnSoftApiSetVars(req, "agent-1")
	w := httptest.NewRecorder()

	g.HandleInstallVPNSoftware(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 for malformed JSON body, got %d", w.Code)
	}
}

func TestP2VpnSoftApiInstallMissingSoftwareReturns400(t *testing.T) {
	g := p2VpnSoftApiNewGateway()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/agent/agent-1/vpn-software/install", strings.NewReader(`{}`))
	req = p2VpnSoftApiSetVars(req, "agent-1")
	w := httptest.NewRecorder()

	g.HandleInstallVPNSoftware(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 for missing software field, got %d", w.Code)
	}
}

func TestP2VpnSoftApiInstallInvalidSoftwareNameReturns400(t *testing.T) {
	g := p2VpnSoftApiNewGateway()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/agent/agent-1/vpn-software/install", strings.NewReader(`{"software":"not-a-real-vpn"}`))
	req = p2VpnSoftApiSetVars(req, "agent-1")
	w := httptest.NewRecorder()

	g.HandleInstallVPNSoftware(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 for invalid software name, got %d", w.Code)
	}
}

func TestP2VpnSoftApiInstallAgentNotConnectedReturns404(t *testing.T) {
	g := p2VpnSoftApiNewGateway()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/agent/ghost-agent/vpn-software/install", strings.NewReader(`{"software":"openvpn"}`))
	req = p2VpnSoftApiSetVars(req, "ghost-agent")
	w := httptest.NewRecorder()

	g.HandleInstallVPNSoftware(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404 for disconnected agent, got %d", w.Code)
	}
}

func TestP2VpnSoftApiEnableMissingSoftwareReturns400(t *testing.T) {
	g := p2VpnSoftApiNewGateway()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/agent/agent-1/vpn-software/enable", strings.NewReader(`{}`))
	req = p2VpnSoftApiSetVars(req, "agent-1")
	w := httptest.NewRecorder()

	g.HandleEnableVPNSoftware(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 for missing software field, got %d", w.Code)
	}
}

func TestP2VpnSoftApiEnableAgentNotConnectedReturns404(t *testing.T) {
	g := p2VpnSoftApiNewGateway()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/agent/ghost-agent/vpn-software/enable", strings.NewReader(`{"software":"wireguard"}`))
	req = p2VpnSoftApiSetVars(req, "ghost-agent")
	w := httptest.NewRecorder()

	g.HandleEnableVPNSoftware(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404 for disconnected agent, got %d", w.Code)
	}
}

func TestP2VpnSoftApiDisableInvalidJSONBodyReturns400(t *testing.T) {
	g := p2VpnSoftApiNewGateway()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/agent/agent-1/vpn-software/disable", strings.NewReader(`not-json-at-all`))
	req = p2VpnSoftApiSetVars(req, "agent-1")
	w := httptest.NewRecorder()

	g.HandleDisableVPNSoftware(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 for malformed JSON body, got %d", w.Code)
	}
}

func TestP2VpnSoftApiDisableAgentNotConnectedReturns404(t *testing.T) {
	g := p2VpnSoftApiNewGateway()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/agent/ghost-agent/vpn-software/disable", strings.NewReader(`{"software":"strongswan"}`))
	req = p2VpnSoftApiSetVars(req, "ghost-agent")
	w := httptest.NewRecorder()

	g.HandleDisableVPNSoftware(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404 for disconnected agent, got %d", w.Code)
	}
}
