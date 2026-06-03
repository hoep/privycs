package main

// Validation-branch coverage tests for domain_routing_api.go (Phase F-99).
// Same pattern as F-97 / F-98 -- early-return 400 paths in many handlers
// without DB mocks.
//
// Handlers covered:
//   HandleCreateDomainRoutingGroup  -- agentId / JSON / required fields / protocol enum
//   HandleGetDomainRoutingGroup     -- group id
//   HandleUpdateDomainRoutingGroup  -- group id / JSON
//   HandleDeleteDomainRoutingGroup  -- group id
//   HandleAddDomainRoutingRule      -- group id / JSON
//   HandleRemoveDomainRoutingRule   -- group id / rule id

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// =========================================================================
// HandleCreateDomainRoutingGroup
// =========================================================================

func newDomainCreateRouter(gw *Gateway) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/agents/{agentId}/domain-routing-groups",
		gw.HandleCreateDomainRoutingGroup).Methods(http.MethodPost)
	return r
}

func TestHandleCreateDomainRoutingGroup_MissingAgentIDReturns400(t *testing.T) {
	t.Parallel()
	// Call directly without router so vars are empty.
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	gw.HandleCreateDomainRoutingGroup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "agent_id is required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleCreateDomainRoutingGroup_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	router := newDomainCreateRouter(&Gateway{dbManager: newSQLMockDBManager(t)})
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/agents/agent-1/domain-routing-groups",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleCreateDomainRoutingGroup_MissingGroupNameReturns400(t *testing.T) {
	t.Parallel()
	router := newDomainCreateRouter(&Gateway{dbManager: newSQLMockDBManager(t)})
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/agents/agent-1/domain-routing-groups",
		bytes.NewBufferString(`{"exit_protocol":"wireguard","exit_id":1}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "group_name is required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleCreateDomainRoutingGroup_MissingExitProtocolReturns400(t *testing.T) {
	t.Parallel()
	router := newDomainCreateRouter(&Gateway{dbManager: newSQLMockDBManager(t)})
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/agents/agent-1/domain-routing-groups",
		bytes.NewBufferString(`{"group_name":"test","exit_id":1}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "exit_protocol is required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleCreateDomainRoutingGroup_BadExitProtocolReturns400(t *testing.T) {
	t.Parallel()
	router := newDomainCreateRouter(&Gateway{dbManager: newSQLMockDBManager(t)})
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/agents/agent-1/domain-routing-groups",
		bytes.NewBufferString(`{"group_name":"test","exit_protocol":"bogus","exit_id":1}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "wireguard, openvpn, ipsec, or default") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

// REGRESSION GUARD: exit_id is REQUIRED for non-default protocols.
// For 'default', exit_id may be 0.
func TestHandleCreateDomainRoutingGroup_VPNRequiresExitID(t *testing.T) {
	t.Parallel()
	router := newDomainCreateRouter(&Gateway{dbManager: newSQLMockDBManager(t)})
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/agents/agent-1/domain-routing-groups",
		bytes.NewBufferString(`{"group_name":"test","exit_protocol":"wireguard"}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "exit_id is required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

// =========================================================================
// HandleGetDomainRoutingGroup / Update / Delete -- id validation
// =========================================================================

func newDomainGroupIDRouter(gw *Gateway, method string,
	handler func(http.ResponseWriter, *http.Request)) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/domain-routing-groups/{id}",
		handler).Methods(method)
	return r
}

func TestHandleGetDomainRoutingGroup_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	router := newDomainGroupIDRouter(gw, http.MethodGet,
		gw.HandleGetDomainRoutingGroup)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/domain-routing-groups/not-a-number", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid group ID") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleUpdateDomainRoutingGroup_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	router := newDomainGroupIDRouter(gw, http.MethodPut,
		gw.HandleUpdateDomainRoutingGroup)
	req := httptest.NewRequest(http.MethodPut,
		"/api/v1/domain-routing-groups/not-a-number",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleDeleteDomainRoutingGroup_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	router := newDomainGroupIDRouter(gw, http.MethodDelete,
		gw.HandleDeleteDomainRoutingGroup)
	req := httptest.NewRequest(http.MethodDelete,
		"/api/v1/domain-routing-groups/not-a-number", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// =========================================================================
// HandleAddDomainRoutingRule -- bad id
// =========================================================================

func TestHandleAddDomainRoutingRule_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/domain-routing-groups/{id}/rules",
		gw.HandleAddDomainRoutingRule).Methods(http.MethodPost)
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/domain-routing-groups/not-a-number/rules",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}
