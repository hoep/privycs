package main

// Coverage for cmd/gateway/ipsec_overlay_api.go.
//
// HTTP: HandleCreateIPSecOverlayExit, HandleConnectIPSecOverlayExit,
// HandleDisconnectIPSecOverlayExit
//
// Driven via httptest + a no-expectations sqlmock DB manager. Only branches
// reachable before/at the first DB call are exercised: bad JSON body,
// validation failures, invalid path parameter, and the generic DB-error
// path when the provider/exit lookup query errors against the unmocked DB.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func p3IpseOverApiGateway(t *testing.T) *Gateway {
	t.Helper()
	dm := newSQLMockDBManager(t)
	return &Gateway{
		dbManager:      dm,
		connectionPool: dm.connectionPool,
		agents:         map[string]*AgentConnection{},
	}
}

func p3IpseOverApiReqWithID(method, target, id string) *http.Request {
	r := httptest.NewRequest(method, target, nil)
	return mux.SetURLVars(r, map[string]string{"id": id})
}

// ===========================================================================
// HandleCreateIPSecOverlayExit
// ===========================================================================

func TestP3IpseOverApiCreateExit_BadJSON(t *testing.T) {
	g := p3IpseOverApiGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/overlay/exits", strings.NewReader(`{bad`))
	w := httptest.NewRecorder()

	g.HandleCreateIPSecOverlayExit(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on malformed JSON, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseOverApiCreateExit_ValidationFailure(t *testing.T) {
	g := p3IpseOverApiGateway(t)
	// Missing required fields (provider_id, exit_name, server_hostname).
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/overlay/exits", strings.NewReader(`{}`))
	w := httptest.NewRecorder()

	g.HandleCreateIPSecOverlayExit(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on validation failure, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseOverApiCreateExit_ProviderLoadDBErrorReturns500(t *testing.T) {
	g := p3IpseOverApiGateway(t)
	body := `{"provider_id":1,"exit_name":"exit0","server_hostname":"vpn.example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/overlay/exits", strings.NewReader(body))
	w := httptest.NewRecorder()

	g.HandleCreateIPSecOverlayExit(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on provider-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleConnectIPSecOverlayExit
// ===========================================================================

func TestP3IpseOverApiConnectExit_InvalidID(t *testing.T) {
	g := p3IpseOverApiGateway(t)
	req := p3IpseOverApiReqWithID(http.MethodPost, "/api/v1/ipsec/overlay/exits/abc/connect", "abc")
	w := httptest.NewRecorder()

	g.HandleConnectIPSecOverlayExit(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid exit ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseOverApiConnectExit_DBErrorReturns500(t *testing.T) {
	g := p3IpseOverApiGateway(t)
	req := p3IpseOverApiReqWithID(http.MethodPost, "/api/v1/ipsec/overlay/exits/5/connect", "5")
	w := httptest.NewRecorder()

	g.HandleConnectIPSecOverlayExit(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on exit-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDisconnectIPSecOverlayExit
// ===========================================================================

func TestP3IpseOverApiDisconnectExit_InvalidID(t *testing.T) {
	g := p3IpseOverApiGateway(t)
	req := p3IpseOverApiReqWithID(http.MethodPost, "/api/v1/ipsec/overlay/exits/abc/disconnect", "abc")
	w := httptest.NewRecorder()

	g.HandleDisconnectIPSecOverlayExit(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid exit ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseOverApiDisconnectExit_DBErrorReturns500(t *testing.T) {
	g := p3IpseOverApiGateway(t)
	req := p3IpseOverApiReqWithID(http.MethodPost, "/api/v1/ipsec/overlay/exits/5/disconnect", "5")
	w := httptest.NewRecorder()

	g.HandleDisconnectIPSecOverlayExit(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on exit-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}
