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

func p4OpenClieLifeGateway(t *testing.T) *Gateway {
	t.Helper()
	dm := newSQLMockDBManager(t)
	return &Gateway{
		dbManager:      dm,
		connectionPool: dm.connectionPool,
		agents:         map[string]*AgentConnection{},
	}
}

func p4OpenClieLifeReqWithID(method, target, id string) *http.Request {
	r := httptest.NewRequest(method, target, nil)
	return mux.SetURLVars(r, map[string]string{"id": id})
}

// ===========================================================================
// HandleDeleteOpenVPNClient
// ===========================================================================

func TestP4OpenClieLifeDelete_InvalidIDReturns400(t *testing.T) {
	g := p4OpenClieLifeGateway(t)
	req := p4OpenClieLifeReqWithID(http.MethodDelete, "/api/v1/openvpn/clients/abc", "abc")
	w := httptest.NewRecorder()

	g.HandleDeleteOpenVPNClient(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid client ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4OpenClieLifeDelete_DBErrorReturns500(t *testing.T) {
	g := p4OpenClieLifeGateway(t)
	req := p4OpenClieLifeReqWithID(http.MethodDelete, "/api/v1/openvpn/clients/5", "5")
	w := httptest.NewRecorder()

	g.HandleDeleteOpenVPNClient(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on client-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDisconnectOpenVPNClient
// ===========================================================================

func TestP4OpenClieLifeDisconnect_InvalidIDReturns400(t *testing.T) {
	g := p4OpenClieLifeGateway(t)
	req := p4OpenClieLifeReqWithID(http.MethodPost, "/api/v1/openvpn/clients/abc/disconnect", "abc")
	w := httptest.NewRecorder()

	g.HandleDisconnectOpenVPNClient(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid client ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4OpenClieLifeDisconnect_DBErrorReturns500(t *testing.T) {
	g := p4OpenClieLifeGateway(t)
	req := p4OpenClieLifeReqWithID(http.MethodPost, "/api/v1/openvpn/clients/5/disconnect", "5")
	w := httptest.NewRecorder()

	g.HandleDisconnectOpenVPNClient(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on client-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleRegenerateOpenVPNClientCert
// ===========================================================================

func TestP4OpenClieLifeRegenerateCert_InvalidIDReturns400(t *testing.T) {
	g := p4OpenClieLifeGateway(t)
	req := p4OpenClieLifeReqWithID(http.MethodPost, "/api/v1/openvpn/clients/abc/regenerate-cert", "abc")
	w := httptest.NewRecorder()

	g.HandleRegenerateOpenVPNClientCert(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid client ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4OpenClieLifeRegenerateCert_DBErrorReturns500(t *testing.T) {
	g := p4OpenClieLifeGateway(t)
	req := p4OpenClieLifeReqWithID(http.MethodPost, "/api/v1/openvpn/clients/5/regenerate-cert", "5")
	w := httptest.NewRecorder()

	g.HandleRegenerateOpenVPNClientCert(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on client-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}
