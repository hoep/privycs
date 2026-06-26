package main

// Coverage tests for the unified-routing HTTP handlers in unified_routing_api.go.
//
// All requests run through httptest + sqlmock; no real database, agent
// WebSocket, or network is involved. The handlers are exercised on:
//   - their pure validation branches (bad method/body/param) that return before
//     any DB or engine work, and
//   - their first DB hit, driven to an error via sqlmock so the 404/500 path is
//     taken.
// Handlers that dispatch to a live agent (HandleCrossProtocolApplyRouting) or
// spawn a goroutine (HandleCrossProtocolHealthCheck) are exercised only on the
// branches that return before that work, or are skipped entirely.
//
// The shared newHandlerCovGateway helper (handler_coverage_ipsec_openvpn_test.go)
// builds the mocked Gateway; this file adds the urCov* prefix for its own
// helpers/tests so there is no symbol collision.

import (
	"database/sql/driver"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// urCovErr is the canonical mock DB failure used to drive 404/500 branches.
var urCovErr = errors.New("urcov: simulated db failure")

// urCovResult implements driver.Result so ExpectExec can return a controlled
// RowsAffected without sqlmock's NewResult helper.
type urCovResult struct{ affected int64 }

func (r urCovResult) LastInsertId() (int64, error) { return 0, nil }
func (r urCovResult) RowsAffected() (int64, error) { return r.affected, nil }

var _ driver.Result = urCovResult{}

// urCovReq builds a request with optional JSON body and mux vars.
func urCovReq(method, body string, vars map[string]string) *http.Request {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, "/", nil)
	} else {
		r = httptest.NewRequest(method, "/", strings.NewReader(body))
	}
	if vars != nil {
		r = mux.SetURLVars(r, vars)
	}
	return r
}

// === HandleUnifiedRoutingSelect ===========================================

func TestUrApi_Select_BadJSON(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleUnifiedRoutingSelect(rr, urCovReq(http.MethodPost, `{bad`, nil))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUrApi_Select_MissingPeerID(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleUnifiedRoutingSelect(rr, urCovReq(http.MethodPost, `{"client_peer_id":0}`, nil))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUrApi_Select_AgentLookupFails(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	// getAgentIDForPeer -> GetAgentIDByPeerID query errors -> 500.
	mock.ExpectQuery(`FROM wireguard_peers`).WillReturnError(urCovErr)
	rr := httptest.NewRecorder()
	g.HandleUnifiedRoutingSelect(rr, urCovReq(http.MethodPost, `{"client_peer_id":42}`, nil))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500 (body=%s)", rr.Code, rr.Body.String())
	}
}

// === HandleGetUnifiedExits / ForUI / Summary (agent_id required) ==========

func TestUrApi_GetUnifiedExits_MissingAgent(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleGetUnifiedExits(rr, urCovReq(http.MethodGet, "", map[string]string{"agent_id": ""}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUrApi_GetUnifiedExitsForUI_MissingAgent(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleGetUnifiedExitsForUI(rr, urCovReq(http.MethodGet, "", map[string]string{"agent_id": ""}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUrApi_GetExitSummary_MissingAgent(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleGetExitSummary(rr, urCovReq(http.MethodGet, "", map[string]string{"agent_id": ""}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUrApi_GetExitsByProtocol_MissingParams(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleGetExitsByProtocol(rr, urCovReq(http.MethodGet, "", map[string]string{"agent_id": "", "protocol": ""}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUrApi_GetExitsByProtocol_BadProtocol(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleGetExitsByProtocol(rr, urCovReq(http.MethodGet, "", map[string]string{"agent_id": "a1", "protocol": "ipsec"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (invalid protocol)", rr.Code)
	}
}

// === HandleSetUnifiedRoutingPolicy ========================================

func TestUrApi_SetPolicy_BadPeerID(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleSetUnifiedRoutingPolicy(rr, urCovReq(http.MethodPost, `{}`, map[string]string{"peer_id": "abc"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUrApi_SetPolicy_BadJSON(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleSetUnifiedRoutingPolicy(rr, urCovReq(http.MethodPost, `{bad`, map[string]string{"peer_id": "5"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUrApi_SetPolicy_PeerNotFound(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	// GetPeerInterfaceID query errors -> "Peer not found" 404.
	mock.ExpectQuery(`SELECT interface_id FROM wireguard_peers`).WillReturnError(urCovErr)
	rr := httptest.NewRecorder()
	g.HandleSetUnifiedRoutingPolicy(rr, urCovReq(http.MethodPost, `{"policy":"manual"}`, map[string]string{"peer_id": "5"}))
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 (body=%s)", rr.Code, rr.Body.String())
	}
}

// === HandleGetUnifiedRoutingAssignment ====================================

func TestUrApi_GetAssignment_BadPeerID(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleGetUnifiedRoutingAssignment(rr, urCovReq(http.MethodGet, "", map[string]string{"peer_id": "nope"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

// === Cross-protocol: protocol validation + ID parsing =====================

func TestUrApi_CrossSelect_BadProtocol(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleCrossProtocolSelectExit(rr, urCovReq(http.MethodPost, "", map[string]string{"protocol": "ipsec", "id": "1"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUrApi_CrossSelect_BadID(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleCrossProtocolSelectExit(rr, urCovReq(http.MethodPost, "", map[string]string{"protocol": "wireguard", "id": "x"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUrApi_CrossUpdatePolicy_BadProtocol(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleCrossProtocolUpdatePolicy(rr, urCovReq(http.MethodPut, `{}`, map[string]string{"protocol": "foo", "id": "1"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUrApi_CrossUpdatePolicy_BadID(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleCrossProtocolUpdatePolicy(rr, urCovReq(http.MethodPut, `{}`, map[string]string{"protocol": "openvpn", "id": "bad"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUrApi_CrossUpdatePolicy_BadJSON(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleCrossProtocolUpdatePolicy(rr, urCovReq(http.MethodPut, `{bad`, map[string]string{"protocol": "wireguard", "id": "1"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUrApi_CrossUpdatePolicy_EmptyPolicy(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleCrossProtocolUpdatePolicy(rr, urCovReq(http.MethodPut, `{"policy":""}`, map[string]string{"protocol": "wireguard", "id": "1"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (policy required)", rr.Code)
	}
}

func TestUrApi_CrossUpdatePolicy_NotFound(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	// UpdateRoutingPolicyByPeerID affects 0 rows -> 404.
	mock.ExpectExec(`UPDATE`).WillReturnResult(urCovResult{affected: 0})
	rr := httptest.NewRecorder()
	g.HandleCrossProtocolUpdatePolicy(rr, urCovReq(http.MethodPut, `{"policy":"lowest_latency"}`, map[string]string{"protocol": "wireguard", "id": "9"}))
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 (body=%s)", rr.Code, rr.Body.String())
	}
}

func TestUrApi_CrossGetAssignment_BadProtocol(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleCrossProtocolGetAssignment(rr, urCovReq(http.MethodGet, "", map[string]string{"protocol": "x", "id": "1"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUrApi_CrossGetAssignment_BadID(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleCrossProtocolGetAssignment(rr, urCovReq(http.MethodGet, "", map[string]string{"protocol": "wireguard", "id": "zz"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUrApi_CrossApplyRouting_BadProtocol(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleCrossProtocolApplyRouting(rr, urCovReq(http.MethodPost, `{}`, map[string]string{"protocol": "x", "id": "1"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUrApi_CrossApplyRouting_BadID(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleCrossProtocolApplyRouting(rr, urCovReq(http.MethodPost, `{}`, map[string]string{"protocol": "openvpn", "id": "bad"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUrApi_CrossApplyRouting_BadJSON(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleCrossProtocolApplyRouting(rr, urCovReq(http.MethodPost, `{bad`, map[string]string{"protocol": "wireguard", "id": "1"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestUrApi_CrossApplyRouting_MissingFields(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	// exit_id == 0 -> 400 before any client lookup / agent dispatch.
	rr := httptest.NewRecorder()
	g.HandleCrossProtocolApplyRouting(rr, urCovReq(http.MethodPost, `{"exit_id":0,"exit_protocol":""}`, map[string]string{"protocol": "wireguard", "id": "1"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (missing fields)", rr.Code)
	}
}

// === HandleCrossProtocolAgentStats ========================================

func TestUrApi_CrossAgentStats_MissingAgent(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	rr := httptest.NewRecorder()
	g.HandleCrossProtocolAgentStats(rr, urCovReq(http.MethodGet, "", map[string]string{"agent_id": ""}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}
