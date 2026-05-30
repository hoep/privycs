package main

// Coverage tests for overlay_client_routing_api.go handler
// validation branches (Phase F-215).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestHandleSetPeerExit_BadPeerID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"peerId": "abc"})
	w := httptest.NewRecorder()
	g.HandleSetPeerExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleSetPeerExit_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"peerId": "1"})
	w := httptest.NewRecorder()
	g.HandleSetPeerExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleSetPeerExit_MissingExitPeerID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"server_interface_id":1}`))
	req = mux.SetURLVars(req, map[string]string{"peerId": "1"})
	w := httptest.NewRecorder()
	g.HandleSetPeerExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "exit_peer_id is required") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

func TestHandleSetPeerExit_MissingServerInterfaceID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"exit_peer_id":1}`))
	req = mux.SetURLVars(req, map[string]string{"peerId": "1"})
	w := httptest.NewRecorder()
	g.HandleSetPeerExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "server_interface_id is required") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

func TestHandleGetPeerExit_BadPeerID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"peerId": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetPeerExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetPeerRouting_BadPeerID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"peerId": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetPeerRouting(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleSetRoundRobin_BadPeerID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"peerId": "abc"})
	w := httptest.NewRecorder()
	g.HandleSetRoundRobin(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ============================================================================
// F-219: peer bypass network handlers
// ============================================================================

func TestHandleListPeerBypassNetworks_BadPeerID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"peerId": "abc"})
	w := httptest.NewRecorder()
	g.HandleListPeerBypassNetworks(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ============================================================================
// F-218: more handlers bad-ID
// ============================================================================

func TestHandleListBypassNetworks_BadInterfaceID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"interfaceId": "abc"})
	w := httptest.NewRecorder()
	g.HandleListBypassNetworks(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleDeleteBypassNetwork_BadNetworkID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"networkId": "abc"})
	w := httptest.NewRecorder()
	g.HandleDeleteBypassNetwork(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetPeerGeoInfo_BadPeerID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"peerId": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetPeerGeoInfo(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdatePeerGeoInfo_BadPeerID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"peerId": "abc"})
	w := httptest.NewRecorder()
	g.HandleUpdatePeerGeoInfo(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleSetRoundRobin_MissingServerInterfaceID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"peerId": "1"})
	w := httptest.NewRecorder()
	g.HandleSetRoundRobin(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "server_interface_id is required") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

func TestHandleAddBypassNetwork_BadInterfaceID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"interfaceId": "abc"})
	w := httptest.NewRecorder()
	g.HandleAddBypassNetwork(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
