package main

// Coverage for cmd/gateway/ipsec_connections_api.go focused on the branches
// that return before/at the first DB call:
//   - invalid path-param ID -> 400
//   - malformed JSON body -> 400 (Update)
//   - connection-load DB error (mocked, no-expectation DB) -> 500
//
// Uses the shared newSQLMockDBManager(t) helper (no expectations => every
// query errors => the documented error path is taken). No live agent
// WebSocket, no goroutines.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func p4IpseConnApiGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
}

func p4IpseConnApiReqWithID(method, target, id, body string) *http.Request {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, target, nil)
	} else {
		r = httptest.NewRequest(method, target, strings.NewReader(body))
	}
	return mux.SetURLVars(r, map[string]string{"id": id})
}

// ---------------------------------------------------------------------------
// HandleDeleteIPSecConnection
// ---------------------------------------------------------------------------

func TestP4IpseConnApiDelete_InvalidIDReturns400(t *testing.T) {
	g := p4IpseConnApiGateway(t)
	req := p4IpseConnApiReqWithID(http.MethodDelete, "/api/v1/ipsec/connections/abc", "abc", "")
	w := httptest.NewRecorder()

	g.HandleDeleteIPSecConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4IpseConnApiDelete_DBErrorReturns500(t *testing.T) {
	g := p4IpseConnApiGateway(t)
	req := p4IpseConnApiReqWithID(http.MethodDelete, "/api/v1/ipsec/connections/5", "5", "")
	w := httptest.NewRecorder()

	g.HandleDeleteIPSecConnection(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on connection-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleUpdateIPSecConnection
// ---------------------------------------------------------------------------

func TestP4IpseConnApiUpdate_InvalidIDReturns400(t *testing.T) {
	g := p4IpseConnApiGateway(t)
	req := p4IpseConnApiReqWithID(http.MethodPut, "/api/v1/ipsec/connections/abc", "abc", `{}`)
	w := httptest.NewRecorder()

	g.HandleUpdateIPSecConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4IpseConnApiUpdate_BadJSONReturns400(t *testing.T) {
	g := p4IpseConnApiGateway(t)
	req := p4IpseConnApiReqWithID(http.MethodPut, "/api/v1/ipsec/connections/5", "5", `{not-json`)
	w := httptest.NewRecorder()

	g.HandleUpdateIPSecConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on malformed JSON, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4IpseConnApiUpdate_DBErrorReturns500(t *testing.T) {
	g := p4IpseConnApiGateway(t)
	req := p4IpseConnApiReqWithID(http.MethodPut, "/api/v1/ipsec/connections/5", "5", `{}`)
	w := httptest.NewRecorder()

	g.HandleUpdateIPSecConnection(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on connection-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleInitiateIPSecConnection
// ---------------------------------------------------------------------------

func TestP4IpseConnApiInitiate_InvalidIDReturns400(t *testing.T) {
	g := p4IpseConnApiGateway(t)
	req := p4IpseConnApiReqWithID(http.MethodPost, "/api/v1/ipsec/connections/abc/initiate", "abc", "")
	w := httptest.NewRecorder()

	g.HandleInitiateIPSecConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4IpseConnApiInitiate_DBErrorReturns500(t *testing.T) {
	g := p4IpseConnApiGateway(t)
	req := p4IpseConnApiReqWithID(http.MethodPost, "/api/v1/ipsec/connections/5/initiate", "5", "")
	w := httptest.NewRecorder()

	g.HandleInitiateIPSecConnection(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on connection-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleTerminateIPSecConnection
// ---------------------------------------------------------------------------

func TestP4IpseConnApiTerminate_InvalidIDReturns400(t *testing.T) {
	g := p4IpseConnApiGateway(t)
	req := p4IpseConnApiReqWithID(http.MethodPost, "/api/v1/ipsec/connections/abc/terminate", "abc", "")
	w := httptest.NewRecorder()

	g.HandleTerminateIPSecConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4IpseConnApiTerminate_DBErrorReturns500(t *testing.T) {
	g := p4IpseConnApiGateway(t)
	req := p4IpseConnApiReqWithID(http.MethodPost, "/api/v1/ipsec/connections/5/terminate", "5", "")
	w := httptest.NewRecorder()

	g.HandleTerminateIPSecConnection(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on connection-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}
