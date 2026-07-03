package main

// Coverage for cmd/gateway/openvpn_clients_lifecycle.go.
//
// HTTP: HandleDeleteOpenVPNClient, HandleDisconnectOpenVPNClient,
// HandleRegenerateOpenVPNClientCert
//
// Driven via httptest + a no-expectations sqlmock DB manager. Only branches
// reachable before/at the first DB call are exercised: invalid path
// parameter (400) and the generic DB-error path (500) when the client
// lookup query errors against the unmocked DB.

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func p3OpenClieLifeGateway(t *testing.T) *Gateway {
	t.Helper()
	dm := newSQLMockDBManager(t)
	return &Gateway{
		dbManager:      dm,
		connectionPool: dm.connectionPool,
		agents:         map[string]*AgentConnection{},
	}
}

func p3OpenClieLifeReqWithID(method, target, id string) *http.Request {
	r := httptest.NewRequest(method, target, nil)
	return mux.SetURLVars(r, map[string]string{"id": id})
}

// ===========================================================================
// HandleDeleteOpenVPNClient
// ===========================================================================

func TestP3OpenClieLifeDelete_InvalidID(t *testing.T) {
	g := p3OpenClieLifeGateway(t)
	req := p3OpenClieLifeReqWithID(http.MethodDelete, "/api/v1/openvpn/clients/abc", "abc")
	w := httptest.NewRecorder()

	g.HandleDeleteOpenVPNClient(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid client ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3OpenClieLifeDelete_DBErrorReturns500(t *testing.T) {
	g := p3OpenClieLifeGateway(t)
	req := p3OpenClieLifeReqWithID(http.MethodDelete, "/api/v1/openvpn/clients/5", "5")
	w := httptest.NewRecorder()

	g.HandleDeleteOpenVPNClient(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on client-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDisconnectOpenVPNClient
// ===========================================================================

func TestP3OpenClieLifeDisconnect_InvalidID(t *testing.T) {
	g := p3OpenClieLifeGateway(t)
	req := p3OpenClieLifeReqWithID(http.MethodPost, "/api/v1/openvpn/clients/abc/disconnect", "abc")
	w := httptest.NewRecorder()

	g.HandleDisconnectOpenVPNClient(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid client ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3OpenClieLifeDisconnect_DBErrorReturns500(t *testing.T) {
	g := p3OpenClieLifeGateway(t)
	req := p3OpenClieLifeReqWithID(http.MethodPost, "/api/v1/openvpn/clients/5/disconnect", "5")
	w := httptest.NewRecorder()

	g.HandleDisconnectOpenVPNClient(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on client-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleRegenerateOpenVPNClientCert
// ===========================================================================

func TestP3OpenClieLifeRegenerateCert_InvalidID(t *testing.T) {
	g := p3OpenClieLifeGateway(t)
	req := p3OpenClieLifeReqWithID(http.MethodPost, "/api/v1/openvpn/clients/abc/regenerate-cert", "abc")
	w := httptest.NewRecorder()

	g.HandleRegenerateOpenVPNClientCert(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid client ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3OpenClieLifeRegenerateCert_DBErrorReturns500(t *testing.T) {
	g := p3OpenClieLifeGateway(t)
	req := p3OpenClieLifeReqWithID(http.MethodPost, "/api/v1/openvpn/clients/5/regenerate-cert", "5")
	w := httptest.NewRecorder()

	g.HandleRegenerateOpenVPNClientCert(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on client-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}
