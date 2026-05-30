package main

// Coverage tests for ipsec_pki_api.go (Phase F-171).
//
// Covers handler-level validation branches that don't require
// full DB / agent / cert generation:
//   HandleCreateIPSecCA   -- bad JSON, missing fields, agent-not-connected
//   HandleDeleteIPSecCA   -- bad path ID
//
// Happy paths involve cert generation + agent deployment; covered
// by integration tests.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gorilla/mux"
)

// ============================================================================
// HandleCreateIPSecCA -- validation gates
// ============================================================================

func TestHandleCreateIPSecCA_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecCA(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: agent_id AND name are both required up-front. The
// error message lists both fields so the UI can highlight either.
func TestHandleCreateIPSecCA_MissingAgentIDOrName_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}
	cases := []map[string]interface{}{
		{"agent_id": "", "name": ""},
		{"agent_id": "a", "name": ""},
		{"agent_id": "", "name": "n"},
	}
	for _, c := range cases {
		body, _ := json.Marshal(c)
		req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader(body))
		w := httptest.NewRecorder()
		g.HandleCreateIPSecCA(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%v: want 400, got %d", c, w.Code)
		}
		if !strings.Contains(w.Body.String(), "agent_id and name are required") {
			t.Errorf("%v: wording missing, got %s", c, w.Body.String())
		}
	}
}

func TestHandleCreateIPSecCA_MissingCommonName_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}
	body := `{"agent_id":"a","name":"n","common_name":""}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecCA(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "common_name is required") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

// CONTRACT PIN: a request that names a non-connected agent MUST
// return 404 BEFORE attempting cert generation (which takes
// seconds for RSA-4096). Otherwise the UI would spin and then
// 500.
func TestHandleCreateIPSecCA_AgentNotConnected_404(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{}, // no agents
		agentsMutex: sync.RWMutex{},
	}
	body := `{"agent_id":"missing","name":"n","common_name":"CA"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecCA(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "not connected") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

// ============================================================================
// HandleDeleteIPSecCA -- bad ID
// ============================================================================

func TestHandleDeleteIPSecCA_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecCA(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid CA ID") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}
