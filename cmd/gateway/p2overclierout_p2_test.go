package main

// Coverage tests for cmd/gateway/overlay_client_routing_bypass_geo_api.go
// (Phase P2 batch). Prefix: P2OverClieRout
//
// Focuses on: bad-ID 400 branches (no DB touch), and the deterministic
// branches reachable with an unconfigured sqlmock DB (every query errors,
// driving the handlers' documented error/not-found paths).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestP2OverClieRout_HandleDeleteBypassNetwork_BadNetworkID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"networkId": "not-a-number"})
	w := httptest.NewRecorder()
	g.HandleDeleteBypassNetwork(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP2OverClieRout_HandleDeleteBypassNetwork_MockDBError_500(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"networkId": "42"})
	w := httptest.NewRecorder()
	g.HandleDeleteBypassNetwork(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500 (delete fails against mocked DB), got %d: %s", w.Code, w.Body.String())
	}
}

func TestP2OverClieRout_HandleListPeerBypassNetworks_BadPeerID_400(t *testing.T) {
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

// With an unconfigured sqlmock DB, DetectClientType fails every lookup and
// returns ("", false), so GetPeerBypassNetworks returns sql.ErrNoRows --
// the handler's documented "empty list" 200 branch, not an error.
func TestP2OverClieRout_HandleListPeerBypassNetworks_UnknownClientReturnsEmptyList200(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"peerId": "42"})
	w := httptest.NewRecorder()
	g.HandleListPeerBypassNetworks(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"count":0`) {
		t.Errorf("expected empty result set, got: %s", w.Body.String())
	}
}

func TestP2OverClieRout_HandleListPeerBypassNetworks_ExcludedNetworkType(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/x?network_type=excluded", nil)
	req = mux.SetURLVars(req, map[string]string{"peerId": "42"})
	w := httptest.NewRecorder()
	g.HandleListPeerBypassNetworks(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"network_type":"excluded"`) {
		t.Errorf("expected network_type=excluded to be echoed back, got: %s", w.Body.String())
	}
}

func TestP2OverClieRout_HandleAddPeerBypassNetwork_BadPeerID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"peerId": "abc"})
	w := httptest.NewRecorder()
	g.HandleAddPeerBypassNetwork(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP2OverClieRout_HandleAddPeerBypassNetwork_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"peerId": "1"})
	w := httptest.NewRecorder()
	g.HandleAddPeerBypassNetwork(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestP2OverClieRout_HandleAddPeerBypassNetwork_MissingNetwork_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"network_type":"bypass"}`))
	req = mux.SetURLVars(req, map[string]string{"peerId": "1"})
	w := httptest.NewRecorder()
	g.HandleAddPeerBypassNetwork(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "network is required") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

func TestP2OverClieRout_HandleDeletePeerBypassNetwork_BadPeerID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"peerId": "abc"})
	w := httptest.NewRecorder()
	g.HandleDeletePeerBypassNetwork(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP2OverClieRout_HandleDeletePeerBypassNetwork_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodDelete, "/x", bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"peerId": "1"})
	w := httptest.NewRecorder()
	g.HandleDeletePeerBypassNetwork(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestP2OverClieRout_HandleDeletePeerBypassNetwork_MissingNetwork_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodDelete, "/x", bytes.NewBufferString(`{"network_type":"excluded"}`))
	req = mux.SetURLVars(req, map[string]string{"peerId": "1"})
	w := httptest.NewRecorder()
	g.HandleDeletePeerBypassNetwork(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "network is required") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}
