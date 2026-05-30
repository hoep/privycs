package main

// Coverage tests for unified_routing_api.go (Phase F-170).
//
// Covers the early-return validation branches of the handlers:
//   HandleUnifiedRoutingSelect    -- bad JSON + missing peer_id
//   HandleGetExitsByProtocol      -- missing path vars + bad protocol
//   HandleGetExitSummary          -- missing agent_id
//
// The happy path needs a full Gateway with DB + routing engine and
// is covered by integration tests.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gorilla/mux"
)

// ============================================================================
// HandleUnifiedRoutingSelect
// ============================================================================

func TestHandleUnifiedRoutingSelect_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("{not json"))
	w := httptest.NewRecorder()
	g.HandleUnifiedRoutingSelect(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on bad JSON, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid request") {
		t.Errorf("body must mention invalid request, got %s", w.Body.String())
	}
}

func TestHandleUnifiedRoutingSelect_MissingPeerID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleUnifiedRoutingSelect(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on missing peer_id, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "client_peer_id is required") {
		t.Errorf("body must mention required field, got %s", w.Body.String())
	}
}

// ============================================================================
// HandleGetExitsByProtocol
// ============================================================================

func TestHandleGetExitsByProtocol_MissingPathVars_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "", "protocol": ""})
	w := httptest.NewRecorder()
	g.HandleGetExitsByProtocol(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: only "wireguard" and "openvpn" are accepted. The
// existing IPSec enum value is NOT supported in this handler --
// silently letting "ipsec" through would crash the engine call.
func TestHandleGetExitsByProtocol_BadProtocol_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1", "protocol": "shadowsocks"})
	w := httptest.NewRecorder()
	g.HandleGetExitsByProtocol(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on bad protocol, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "must be 'wireguard' or 'openvpn'") {
		t.Errorf("body must list valid protocols, got %s", w.Body.String())
	}
}

// ============================================================================
// HandleGetExitSummary
// ============================================================================

func TestHandleGetExitSummary_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	g.HandleGetExitSummary(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ============================================================================
// F-191: more validation gates
// ============================================================================

func TestHandleGetUnifiedExits_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	g.HandleGetUnifiedExits(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetUnifiedExitsForUI_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	g.HandleGetUnifiedExitsForUI(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleSetUnifiedRoutingPolicy_BadPeerID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"peer_id": "abc"})
	w := httptest.NewRecorder()
	g.HandleSetUnifiedRoutingPolicy(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCrossProtocolSelectExit_BadProtocol_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "shadowsocks", "id": "1"})
	w := httptest.NewRecorder()
	g.HandleCrossProtocolSelectExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid client protocol") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

func TestHandleCrossProtocolSelectExit_BadClientID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "abc"})
	w := httptest.NewRecorder()
	g.HandleCrossProtocolSelectExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ============================================================================
// F-192: more cross-protocol validation
// ============================================================================

func TestHandleCrossProtocolUpdatePolicy_BadProtocol_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "shadowsocks", "id": "1"})
	w := httptest.NewRecorder()
	g.HandleCrossProtocolUpdatePolicy(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCrossProtocolUpdatePolicy_BadClientID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "abc"})
	w := httptest.NewRecorder()
	g.HandleCrossProtocolUpdatePolicy(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCrossProtocolGetAssignment_BadProtocol_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "rogue", "id": "1"})
	w := httptest.NewRecorder()
	g.HandleCrossProtocolGetAssignment(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCrossProtocolGetAssignment_BadClientID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard", "id": "abc"})
	w := httptest.NewRecorder()
	g.HandleCrossProtocolGetAssignment(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCrossProtocolApplyRouting_BadProtocol_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"protocol": "rogue", "id": "1"})
	w := httptest.NewRecorder()
	g.HandleCrossProtocolApplyRouting(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ============================================================================
// HandleApplyUnifiedRouting -- bad JSON guard
// ============================================================================

func TestHandleApplyUnifiedRouting_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleApplyUnifiedRouting(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 on bad JSON, got %d", w.Code)
	}
}
