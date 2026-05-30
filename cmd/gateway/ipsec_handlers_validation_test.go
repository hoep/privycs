package main

// Coverage tests for early-return validation branches in IPSec
// handlers (Phase F-172).
//
// Bundle:
//   HandleCreateIPSecOverlayProvider -- 4 validation branches
//   HandleUpdateIPSecOverlayProvider -- bad path ID
//   HandleCreateIPSecConnection      -- bad path ID, bad JSON,
//                                       missing required field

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
// HandleCreateIPSecOverlayProvider
// ============================================================================

func TestHandleCreateIPSecOverlayProvider_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}, agentsMutex: sync.RWMutex{}}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecOverlayProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateIPSecOverlayProvider_MissingFields(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}, agentsMutex: sync.RWMutex{}}
	cases := []struct {
		body     map[string]string
		wantSubs string
	}{
		{map[string]string{}, "agent_id and name are required"},
		{map[string]string{"agent_id": "a", "name": "n"}, "provider_type is required"},
		{map[string]string{"agent_id": "a", "name": "n", "provider_type": "custom"}, "auth_method is required"},
	}
	for _, c := range cases {
		body, _ := json.Marshal(c.body)
		req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader(body))
		w := httptest.NewRecorder()
		g.HandleCreateIPSecOverlayProvider(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%v: want 400, got %d", c.body, w.Code)
		}
		if !strings.Contains(w.Body.String(), c.wantSubs) {
			t.Errorf("%v: wording %q missing, got %s", c.body, c.wantSubs, w.Body.String())
		}
	}
}

func TestHandleCreateIPSecOverlayProvider_AgentNotConnected_404(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}, agentsMutex: sync.RWMutex{}}
	body := `{"agent_id":"missing","name":"n","provider_type":"custom","auth_method":"psk"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecOverlayProvider(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d", w.Code)
	}
}

// ============================================================================
// HandleUpdateIPSecOverlayProvider -- bad ID
// ============================================================================

func TestHandleUpdateIPSecOverlayProvider_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	w := httptest.NewRecorder()
	g.HandleUpdateIPSecOverlayProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ============================================================================
// HandleCreateIPSecOverlayExit -- F-195
// ============================================================================

func TestHandleCreateIPSecOverlayExit_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}, agentsMutex: sync.RWMutex{}}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateIPSecOverlayExit_MissingProviderID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}, agentsMutex: sync.RWMutex{}}
	body := `{"exit_name":"x","server_hostname":"vpn.example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "provider_id is required") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

func TestHandleCreateIPSecOverlayExit_MissingNameOrHostname_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}, agentsMutex: sync.RWMutex{}}
	for _, body := range []string{
		`{"provider_id":1,"exit_name":"","server_hostname":"x"}`,
		`{"provider_id":1,"exit_name":"x","server_hostname":""}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		g.HandleCreateIPSecOverlayExit(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("body=%s: want 400, got %d", body, w.Code)
		}
	}
}

// ============================================================================
// HandleCreateIPSecConnection -- bad ID
// ============================================================================

func TestHandleCreateIPSecConnection_BadInterfaceID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleCreateIPSecConnection(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid interface ID") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

// ============================================================================
// F-216: ipsec_overlay connect/disconnect bad-ID
// ============================================================================

func TestHandleConnectIPSecOverlayExit_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleConnectIPSecOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleDisconnectIPSecOverlayExit_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleDisconnectIPSecOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
