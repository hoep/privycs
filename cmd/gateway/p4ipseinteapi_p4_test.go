package main

// Coverage for cmd/gateway/ipsec_interfaces_api.go focused on:
//   - deployIPSecInterfaceToAgent (PURE-ish, callable directly): DB-error
//     and agent-not-connected error paths.
//   - HandleCreateIPSecInterface: bad JSON / missing required fields (400).
//   - HandleUpdateIPSecInterface: invalid ID (400) / DB error (500).
//   - HandleDeleteIPSecInterface: invalid ID (400) / DB error (500).
//   - HandleStartIPSecInterface: invalid ID (400) / DB error (500).
//   - HandleRestartIPSecInterface: invalid ID (400) / DB error (500).
//
// All handlers are exercised with a mocked (no-expectation) sqlmock DB via
// the shared newSQLMockDBManager(t) helper, so every DB query errors and
// the documented error path is taken. No live agent WebSocket, no
// goroutines.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func p4IpseInteApiGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
}

func p4IpseInteApiReqWithID(method, target, id, body string) *http.Request {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, target, nil)
	} else {
		r = httptest.NewRequest(method, target, strings.NewReader(body))
	}
	return mux.SetURLVars(r, map[string]string{"id": id})
}

// ---------------------------------------------------------------------------
// deployIPSecInterfaceToAgent
// ---------------------------------------------------------------------------

func TestP4IpseInteApiDeployToAgent_DBErrorWrapsLoadFailure(t *testing.T) {
	g := p4IpseInteApiGateway(t)

	err := g.deployIPSecInterfaceToAgent(context.Background(), 42)
	if err == nil {
		t.Fatal("expected error when interface load fails, got nil")
	}
	if !strings.Contains(err.Error(), "load ipsec interface 42") {
		t.Errorf("error = %v, want it to mention 'load ipsec interface 42'", err)
	}
}

// ---------------------------------------------------------------------------
// HandleCreateIPSecInterface
// ---------------------------------------------------------------------------

func TestP4IpseInteApiCreate_BadJSONReturns400(t *testing.T) {
	g := p4IpseInteApiGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces", strings.NewReader(`{not-json`))
	w := httptest.NewRecorder()

	g.HandleCreateIPSecInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on malformed JSON, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4IpseInteApiCreate_MissingRequiredFieldsReturns400(t *testing.T) {
	g := p4IpseInteApiGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces", strings.NewReader(`{}`))
	w := httptest.NewRecorder()

	g.HandleCreateIPSecInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on missing required fields, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4IpseInteApiCreate_AgentNotConnectedReturns404(t *testing.T) {
	g := p4IpseInteApiGateway(t)
	body := `{"agent_id":"agent-nope","interface_name":"ipsec0","auth_method":"psk"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces", strings.NewReader(body))
	w := httptest.NewRecorder()

	g.HandleCreateIPSecInterface(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404 when agent not connected, got %d body=%s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleUpdateIPSecInterface
// ---------------------------------------------------------------------------

func TestP4IpseInteApiUpdate_InvalidIDReturns400(t *testing.T) {
	g := p4IpseInteApiGateway(t)
	req := p4IpseInteApiReqWithID(http.MethodPut, "/api/v1/ipsec/interfaces/abc", "abc", `{}`)
	w := httptest.NewRecorder()

	g.HandleUpdateIPSecInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4IpseInteApiUpdate_DBErrorReturns500(t *testing.T) {
	g := p4IpseInteApiGateway(t)
	req := p4IpseInteApiReqWithID(http.MethodPut, "/api/v1/ipsec/interfaces/5", "5", `{}`)
	w := httptest.NewRecorder()

	g.HandleUpdateIPSecInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on interface-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleDeleteIPSecInterface
// ---------------------------------------------------------------------------

func TestP4IpseInteApiDelete_InvalidIDReturns400(t *testing.T) {
	g := p4IpseInteApiGateway(t)
	req := p4IpseInteApiReqWithID(http.MethodDelete, "/api/v1/ipsec/interfaces/abc", "abc", "")
	w := httptest.NewRecorder()

	g.HandleDeleteIPSecInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4IpseInteApiDelete_DBErrorReturns500(t *testing.T) {
	g := p4IpseInteApiGateway(t)
	req := p4IpseInteApiReqWithID(http.MethodDelete, "/api/v1/ipsec/interfaces/5", "5", "")
	w := httptest.NewRecorder()

	g.HandleDeleteIPSecInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on interface-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleStartIPSecInterface
// ---------------------------------------------------------------------------

func TestP4IpseInteApiStart_InvalidIDReturns400(t *testing.T) {
	g := p4IpseInteApiGateway(t)
	req := p4IpseInteApiReqWithID(http.MethodPost, "/api/v1/ipsec/interfaces/abc/start", "abc", "")
	w := httptest.NewRecorder()

	g.HandleStartIPSecInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4IpseInteApiStart_DBErrorReturns500(t *testing.T) {
	g := p4IpseInteApiGateway(t)
	req := p4IpseInteApiReqWithID(http.MethodPost, "/api/v1/ipsec/interfaces/5/start", "5", "")
	w := httptest.NewRecorder()

	g.HandleStartIPSecInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on interface-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleRestartIPSecInterface
// ---------------------------------------------------------------------------

func TestP4IpseInteApiRestart_InvalidIDReturns400(t *testing.T) {
	g := p4IpseInteApiGateway(t)
	req := p4IpseInteApiReqWithID(http.MethodPost, "/api/v1/ipsec/interfaces/abc/restart", "abc", "")
	w := httptest.NewRecorder()

	g.HandleRestartIPSecInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4IpseInteApiRestart_DBErrorReturns500(t *testing.T) {
	g := p4IpseInteApiGateway(t)
	req := p4IpseInteApiReqWithID(http.MethodPost, "/api/v1/ipsec/interfaces/5/restart", "5", "")
	w := httptest.NewRecorder()

	g.HandleRestartIPSecInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on interface-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}
