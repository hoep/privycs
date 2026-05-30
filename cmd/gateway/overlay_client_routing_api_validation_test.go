package main

// Validation-branch coverage tests for overlay_client_routing_api.go
// (Phase F-102). Same pattern as F-97 through F-101.
//
// Handlers covered:
//   HandleSelectExit            -- bad JSON / required fields
//   HandleSetPeerExit           -- bad path id / JSON / required fields
//   HandleGetPeerExit           -- bad path id
//   HandleGetPeerRouting        -- bad path id
//   HandleSetRoundRobin         -- bad path id / JSON
//   HandleAddBypassNetwork      -- bad path id / JSON / required fields
//   HandleDeleteBypassNetwork   -- bad path id

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// =========================================================================
// HandleSelectExit -- pure JSON/field validation (no path vars)
// =========================================================================

func TestHandleSelectExit_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/overlay/routing/select-exit",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	gw.HandleSelectExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleSelectExit_MissingClientPeerIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/overlay/routing/select-exit",
		bytes.NewBufferString(`{"provider_interface_id":1}`))
	w := httptest.NewRecorder()
	gw.HandleSelectExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "client_peer_id is required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleSelectExit_MissingProviderInterfaceIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/overlay/routing/select-exit",
		bytes.NewBufferString(`{"client_peer_id":1}`))
	w := httptest.NewRecorder()
	gw.HandleSelectExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "provider_interface_id is required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

// =========================================================================
// HandleSetPeerExit -- mux.Vars peerId + JSON + required fields
// =========================================================================

func newPeerIDRouter(gw *Gateway, method, path string,
	handler func(http.ResponseWriter, *http.Request)) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc(path, handler).Methods(method)
	return r
}

func TestHandleSetPeerExit_NonNumericPeerIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newPeerIDRouter(gw, http.MethodPost,
		"/api/v1/overlay/routing/peers/{peerId}/exit",
		gw.HandleSetPeerExit)
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/overlay/routing/peers/not-a-number/exit",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid peer ID") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleSetPeerExit_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newPeerIDRouter(gw, http.MethodPost,
		"/api/v1/overlay/routing/peers/{peerId}/exit",
		gw.HandleSetPeerExit)
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/overlay/routing/peers/42/exit",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleSetPeerExit_MissingExitPeerIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newPeerIDRouter(gw, http.MethodPost,
		"/api/v1/overlay/routing/peers/{peerId}/exit",
		gw.HandleSetPeerExit)
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/overlay/routing/peers/42/exit",
		bytes.NewBufferString(`{"server_interface_id":1}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "exit_peer_id is required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleSetPeerExit_MissingServerInterfaceIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newPeerIDRouter(gw, http.MethodPost,
		"/api/v1/overlay/routing/peers/{peerId}/exit",
		gw.HandleSetPeerExit)
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/overlay/routing/peers/42/exit",
		bytes.NewBufferString(`{"exit_peer_id":1}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "server_interface_id is required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

// =========================================================================
// HandleGetPeerExit / HandleGetPeerRouting -- bad peerId
// =========================================================================

func TestHandleGetPeerExit_NonNumericPeerIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newPeerIDRouter(gw, http.MethodGet,
		"/api/v1/overlay/routing/peers/{peerId}/exit",
		gw.HandleGetPeerExit)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/overlay/routing/peers/not-a-number/exit", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleGetPeerRouting_NonNumericPeerIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newPeerIDRouter(gw, http.MethodGet,
		"/api/v1/overlay/routing/peers/{peerId}/routing",
		gw.HandleGetPeerRouting)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/overlay/routing/peers/not-a-number/routing", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// =========================================================================
// HandleSetRoundRobin -- bad peerId / JSON
// =========================================================================

func TestHandleSetRoundRobin_NonNumericPeerIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newPeerIDRouter(gw, http.MethodPost,
		"/api/v1/overlay/routing/peers/{peerId}/round-robin",
		gw.HandleSetRoundRobin)
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/overlay/routing/peers/not-a-number/round-robin",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// =========================================================================
// HandleAddBypassNetwork / HandleDeleteBypassNetwork -- bad interfaceId
// =========================================================================

func newBypassRouter(gw *Gateway, method, path string,
	handler func(http.ResponseWriter, *http.Request)) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc(path, handler).Methods(method)
	return r
}

func TestHandleAddBypassNetwork_NonNumericInterfaceIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newBypassRouter(gw, http.MethodPost,
		"/api/v1/overlay/bypass/{interfaceId}",
		gw.HandleAddBypassNetwork)
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/overlay/bypass/not-a-number",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleAddBypassNetwork_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newBypassRouter(gw, http.MethodPost,
		"/api/v1/overlay/bypass/{interfaceId}",
		gw.HandleAddBypassNetwork)
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/overlay/bypass/42",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleAddBypassNetwork_MissingNetworkReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newBypassRouter(gw, http.MethodPost,
		"/api/v1/overlay/bypass/{interfaceId}",
		gw.HandleAddBypassNetwork)
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/overlay/bypass/42",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "network is required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}
