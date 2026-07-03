package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func p3InteAutoApiRouter(method, path string, handler http.HandlerFunc) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc(path, handler).Methods(method)
	return r
}

func TestP3InteAutoApiHandleSetInterfaceAutostart_NonNumericID(t *testing.T) {
	gw := &Gateway{}
	router := p3InteAutoApiRouter(http.MethodPut, "/api/v1/interfaces/{id}/autostart", gw.HandleSetInterfaceAutostart)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/interfaces/not-a-number/autostart",
		bytes.NewBufferString(`{"autostart":true}`))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3InteAutoApiHandleSetInterfaceAutostart_InvalidBody(t *testing.T) {
	gw := &Gateway{}
	router := p3InteAutoApiRouter(http.MethodPut, "/api/v1/interfaces/{id}/autostart", gw.HandleSetInterfaceAutostart)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/interfaces/1/autostart",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3InteAutoApiHandleSetInterfaceAutostart_DBError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	router := p3InteAutoApiRouter(http.MethodPut, "/api/v1/interfaces/{id}/autostart", gw.HandleSetInterfaceAutostart)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/interfaces/1/autostart",
		bytes.NewBufferString(`{"autostart":true}`))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3InteAutoApiHandleGetAutostartInterfaces_MissingAgentID(t *testing.T) {
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/interfaces/autostart", nil)
	w := httptest.NewRecorder()

	gw.HandleGetAutostartInterfaces(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3InteAutoApiHandleGetAutostartInterfaces_DBError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/interfaces/autostart?agent_id=agent-1", nil)
	w := httptest.NewRecorder()

	gw.HandleGetAutostartInterfaces(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}

// handleGetAutostartOverlayPeers is a WebSocket-command handler with no HTTP
// surface: drive it directly with a DB that errors on every query and an
// AgentConnection whose Conn is nil, so SendMessage short-circuits to
// ErrAgentNotFound instead of touching a real network connection. The goal
// is simply to exercise the function end-to-end without panicking.
func TestP3InteAutoApiHandleGetAutostartOverlayPeers_DBErrorNoPanic(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{Type: "get_autostart_overlay_peers", AgentID: "agent-1", RequestID: "req-1"}

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("handleGetAutostartOverlayPeers panicked: %v", r)
		}
	}()

	gw.handleGetAutostartOverlayPeers(agent, msg)
}
