package main

// Coverage for cmd/gateway/ipsec_interfaces_api.go.
//
// PURE: deployIPSecInterfaceToAgent — exercised via the load-error branch
// (no-expectation mock DB => getIPSecInterfaceByID fails) and the
// agent-not-connected branch is unreachable without a live DB row, so we
// only cover the error-wrapping path that is reachable without a real DB.
//
// HTTP: HandleCreateIPSecInterface, HandleUpdateIPSecInterface,
// HandleDeleteIPSecInterface, HandleStartIPSecInterface,
// HandleRestartIPSecInterface — driven with httptest, focusing on
// branches reachable before/at the first DB call (bad JSON, invalid ID,
// DB load error).

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// p3IpseInteApiGateway builds a Gateway with a mocked DB (no registered
// expectations => all queries error) and an empty agents map.
func p3IpseInteApiGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
}

func p3IpseInteApiReqWithID(method, target, id, body string) *http.Request {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, target, nil)
	} else {
		r = httptest.NewRequest(method, target, strings.NewReader(body))
	}
	return mux.SetURLVars(r, map[string]string{"id": id})
}

// ===========================================================================
// PURE: deployIPSecInterfaceToAgent
// ===========================================================================

func TestP3IpseInteApiDeployToAgent_LoadErrorWrapped(t *testing.T) {
	g := p3IpseInteApiGateway(t)

	err := g.deployIPSecInterfaceToAgent(context.Background(), 42)
	if err == nil {
		t.Fatal("expected error when interface load fails, got nil")
	}
	if !strings.Contains(err.Error(), "load ipsec interface 42") {
		t.Errorf("error = %q, want to contain 'load ipsec interface 42'", err.Error())
	}
}

// ===========================================================================
// HandleCreateIPSecInterface
// ===========================================================================

func TestP3IpseInteApiCreate_BadJSON(t *testing.T) {
	g := p3IpseInteApiGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces", strings.NewReader(`{bad`))
	w := httptest.NewRecorder()

	g.HandleCreateIPSecInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on malformed JSON, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseInteApiCreate_ValidationFailure(t *testing.T) {
	g := p3IpseInteApiGateway(t)
	// Missing required fields (agent_id, interface_name, auth_method) should
	// trip services.ValidateIPSecInterfaceCreate before any DB access.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces", strings.NewReader(`{}`))
	w := httptest.NewRecorder()

	g.HandleCreateIPSecInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on validation failure, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseInteApiCreate_AgentNotConnected(t *testing.T) {
	g := p3IpseInteApiGateway(t)
	body := `{"agent_id":"agent-1","interface_name":"ipsec0","auth_method":"psk"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces", strings.NewReader(body))
	w := httptest.NewRecorder()

	g.HandleCreateIPSecInterface(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404 when agent not connected, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleUpdateIPSecInterface
// ===========================================================================

func TestP3IpseInteApiUpdate_InvalidID(t *testing.T) {
	g := p3IpseInteApiGateway(t)
	req := p3IpseInteApiReqWithID(http.MethodPut, "/api/v1/ipsec/interfaces/abc", "abc", `{}`)
	w := httptest.NewRecorder()

	g.HandleUpdateIPSecInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid interface ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseInteApiUpdate_DBLoadErrorReturns500(t *testing.T) {
	g := p3IpseInteApiGateway(t)
	req := p3IpseInteApiReqWithID(http.MethodPut, "/api/v1/ipsec/interfaces/7", "7", `{}`)
	w := httptest.NewRecorder()

	g.HandleUpdateIPSecInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on interface-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDeleteIPSecInterface
// ===========================================================================

func TestP3IpseInteApiDelete_InvalidID(t *testing.T) {
	g := p3IpseInteApiGateway(t)
	req := p3IpseInteApiReqWithID(http.MethodDelete, "/api/v1/ipsec/interfaces/xyz", "xyz", "")
	w := httptest.NewRecorder()

	g.HandleDeleteIPSecInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid interface ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseInteApiDelete_DBLoadErrorReturns500(t *testing.T) {
	g := p3IpseInteApiGateway(t)
	req := p3IpseInteApiReqWithID(http.MethodDelete, "/api/v1/ipsec/interfaces/7", "7", "")
	w := httptest.NewRecorder()

	g.HandleDeleteIPSecInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on interface-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleStartIPSecInterface
// ===========================================================================

func TestP3IpseInteApiStart_InvalidID(t *testing.T) {
	g := p3IpseInteApiGateway(t)
	req := p3IpseInteApiReqWithID(http.MethodPost, "/api/v1/ipsec/interfaces/xyz/start", "xyz", "")
	w := httptest.NewRecorder()

	g.HandleStartIPSecInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid interface ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseInteApiStart_DBLoadErrorReturns500(t *testing.T) {
	g := p3IpseInteApiGateway(t)
	req := p3IpseInteApiReqWithID(http.MethodPost, "/api/v1/ipsec/interfaces/7/start", "7", "")
	w := httptest.NewRecorder()

	g.HandleStartIPSecInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on interface-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleRestartIPSecInterface
// ===========================================================================

func TestP3IpseInteApiRestart_InvalidID(t *testing.T) {
	g := p3IpseInteApiGateway(t)
	req := p3IpseInteApiReqWithID(http.MethodPost, "/api/v1/ipsec/interfaces/xyz/restart", "xyz", "")
	w := httptest.NewRecorder()

	g.HandleRestartIPSecInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid interface ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseInteApiRestart_DBLoadErrorReturns500(t *testing.T) {
	g := p3IpseInteApiGateway(t)
	req := p3IpseInteApiReqWithID(http.MethodPost, "/api/v1/ipsec/interfaces/7/restart", "7", "")
	w := httptest.NewRecorder()

	g.HandleRestartIPSecInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on interface-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}
