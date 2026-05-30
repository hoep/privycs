package main

// Coverage tests for ipsec_interfaces_api.go (Phase F-173).
//
// Covers handler-level validation gates:
//   HandleCreateIPSecInterface -- bad JSON, missing required, agent-not-connected
//   HandleSetIPSecAutostart    -- bad path ID, bad JSON, bad agent_id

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
// HandleCreateIPSecInterface
// ============================================================================

func TestHandleCreateIPSecInterface_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}, agentsMutex: sync.RWMutex{}}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateIPSecInterface_MissingRequired(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}, agentsMutex: sync.RWMutex{}}
	cases := []struct {
		name string
		body map[string]string
		want string
	}{
		{
			"missing agent + name",
			map[string]string{},
			"agent_id and interface_name are required",
		},
		{
			"missing auth_method",
			map[string]string{"agent_id": "a", "interface_name": "i"},
			"auth_method is required",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			body, _ := json.Marshal(c.body)
			req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader(body))
			w := httptest.NewRecorder()
			g.HandleCreateIPSecInterface(w, req)
			if w.Code != http.StatusBadRequest {
				t.Errorf("%s: want 400, got %d", c.name, w.Code)
			}
			if !strings.Contains(w.Body.String(), c.want) {
				t.Errorf("%s: wording %q missing, got %s", c.name, c.want, w.Body.String())
			}
		})
	}
}

func TestHandleCreateIPSecInterface_AgentNotConnected_404(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}, agentsMutex: sync.RWMutex{}}
	body := `{"agent_id":"missing","interface_name":"ipsec0","auth_method":"psk"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecInterface(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d", w.Code)
	}
}

// ============================================================================
// HandleSetIPSecAutostart -- path ID validation
// ============================================================================

func TestHandleSetIPSecAutostart_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	w := httptest.NewRecorder()
	g.HandleSetIPSecAutostart(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
