package main

// Coverage tests for nat_traversal_api.go input-validation branches
// that return BEFORE any DB call (Phase F-232).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// ---------------------------------------------------------------------------
// HandleUpdateNATTraversalConfig
// ---------------------------------------------------------------------------

func TestHandleUpdateNATTraversalConfig_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleUpdateNATTraversalConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateNATTraversalConfig_BadSTUNPort_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"stun_port": 70000}`
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleUpdateNATTraversalConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "STUN port") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

func TestHandleUpdateNATTraversalConfig_RelayPortMinGteMax_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	// min == max -> rejected
	body := `{"turn_relay_port_min": 50000, "turn_relay_port_max": 50000}`
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleUpdateNATTraversalConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateNATTraversalConfig_MaxAllocationsZero_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"turn_max_allocations": 0}`
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleUpdateNATTraversalConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleGenerateTURNCredential
// ---------------------------------------------------------------------------

func TestHandleGenerateTURNCredential_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleGenerateTURNCredential(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGenerateTURNCredential_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleGenerateTURNCredential(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "agent_id") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleDeleteNATTraversalSession
// ---------------------------------------------------------------------------

func TestHandleDeleteNATTraversalSession_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleDeleteNATTraversalSession(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleUpdateAgentTCPTunnelConfig
// ---------------------------------------------------------------------------

func TestHandleUpdateAgentTCPTunnelConfig_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.HandleUpdateAgentTCPTunnelConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleCreateTCPTunnel
// ---------------------------------------------------------------------------

func TestHandleCreateTCPTunnel_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.HandleCreateTCPTunnel(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateTCPTunnel_MissingInterfaceID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.HandleCreateTCPTunnel(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "interface_id") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleUpdateTCPTunnel
// ---------------------------------------------------------------------------

func TestHandleUpdateTCPTunnel_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateTCPTunnel(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateTCPTunnel_BadTCPPort_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"tcp_port": 70000}`
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateTCPTunnel(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "TCP port") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}
