package main

// Coverage tests for agent_dns_enforcement_api.go (Phase F-229).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestHandleGetAgentDNSEnforcement_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	g.handleGetAgentDNSEnforcement(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateAgentDNSEnforcement_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	g.handleUpdateAgentDNSEnforcement(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateAgentDNSEnforcement_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleUpdateAgentDNSEnforcement(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: the mode allow-list is the only thing between
// admin input and the agent's iptables config; pinning the 3
// valid values catches drift here before it reaches production.
func TestHandleUpdateAgentDNSEnforcement_BadMode_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{"dns_enforcement_mode":"rogue"}`))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleUpdateAgentDNSEnforcement(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "off, block_bypass, force_via_redirect") {
		t.Errorf("wording must list the allowed modes: %s", w.Body.String())
	}
}
