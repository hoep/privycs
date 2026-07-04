package main

// Coverage tests for HandleImportOpenVPNInterface (Phase T12, batch D).
//
// Covers the cheap validation guards (bad JSON, missing agent_id /
// interface_name) and the agent-not-found branch. The PKI-fetch and
// DB-create happy path require a live agent WebSocket connection and are
// left to integration tests.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestT12D_HandleImportOpenVPNInterface_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleImportOpenVPNInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestT12D_HandleImportOpenVPNInterface_MissingFields_400(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		body string
	}{
		{"empty body", `{}`},
		{"missing interface_name", `{"agent_id":"agent-1"}`},
		{"missing agent_id", `{"interface_name":"ovpn0"}`},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			g := &Gateway{}
			req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(c.body))
			w := httptest.NewRecorder()
			g.HandleImportOpenVPNInterface(w, req)
			if w.Code != http.StatusBadRequest {
				t.Errorf("%s: want 400, got %d", c.name, w.Code)
			}
		})
	}
}

func TestT12D_HandleImportOpenVPNInterface_AgentNotFound_404(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}
	body := `{"agent_id":"missing-agent","interface_name":"ovpn0"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleImportOpenVPNInterface(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d: %s", w.Code, w.Body.String())
	}
}
