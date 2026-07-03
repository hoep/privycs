package main

// Coverage for cmd/gateway/ipsec_connections_api.go HTTP handlers:
// HandleCreateIPSecConnection, HandleDeleteIPSecConnection,
// HandleUpdateIPSecConnection, HandleInitiateIPSecConnection,
// HandleTerminateIPSecConnection.
//
// Only the branches that return before/at the first DB call are
// exercised: bad path params, malformed JSON, validation failures, and
// the DB-error path (mocked DB with no expectations => every query
// errors with a generic, non sql.ErrNoRows error => 500).

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// p3IpseConnApiGateway builds a Gateway with a mocked DB (no registered
// expectations => all queries error) and an empty agents map.
func p3IpseConnApiGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
}

func p3IpseConnApiReqWithID(method, target, id, body string) *http.Request {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, target, nil)
	} else {
		r = httptest.NewRequest(method, target, strings.NewReader(body))
	}
	return mux.SetURLVars(r, map[string]string{"id": id})
}

// ---------------------------------------------------------------------------
// HandleCreateIPSecConnection
// ---------------------------------------------------------------------------

func TestP3IpseConnApiCreate_InvalidInterfaceID(t *testing.T) {
	g := p3IpseConnApiGateway(t)
	req := p3IpseConnApiReqWithID(http.MethodPost, "/api/v1/ipsec/interfaces/abc/connections", "abc", "")
	w := httptest.NewRecorder()

	g.HandleCreateIPSecConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for non-numeric interface id, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseConnApiCreate_BadJSON(t *testing.T) {
	g := p3IpseConnApiGateway(t)
	req := p3IpseConnApiReqWithID(http.MethodPost, "/api/v1/ipsec/interfaces/5/connections", "5", `{not-json`)
	w := httptest.NewRecorder()

	g.HandleCreateIPSecConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for malformed JSON, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseConnApiCreate_MissingConnectionName(t *testing.T) {
	g := p3IpseConnApiGateway(t)
	req := p3IpseConnApiReqWithID(http.MethodPost, "/api/v1/ipsec/interfaces/5/connections", "5", `{"connection_name":""}`)
	w := httptest.NewRecorder()

	g.HandleCreateIPSecConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for missing connection_name, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseConnApiCreate_InterfaceLookupDBError(t *testing.T) {
	g := p3IpseConnApiGateway(t)
	req := p3IpseConnApiReqWithID(http.MethodPost, "/api/v1/ipsec/interfaces/5/connections", "5", `{"connection_name":"conn1"}`)
	w := httptest.NewRecorder()

	g.HandleCreateIPSecConnection(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on interface-lookup DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleDeleteIPSecConnection
// ---------------------------------------------------------------------------

func TestP3IpseConnApiDelete_InvalidID(t *testing.T) {
	g := p3IpseConnApiGateway(t)
	req := p3IpseConnApiReqWithID(http.MethodDelete, "/api/v1/ipsec/connections/xyz", "xyz", "")
	w := httptest.NewRecorder()

	g.HandleDeleteIPSecConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for non-numeric id, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseConnApiDelete_LookupDBError(t *testing.T) {
	g := p3IpseConnApiGateway(t)
	req := p3IpseConnApiReqWithID(http.MethodDelete, "/api/v1/ipsec/connections/5", "5", "")
	w := httptest.NewRecorder()

	g.HandleDeleteIPSecConnection(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on connection-lookup DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleUpdateIPSecConnection
// ---------------------------------------------------------------------------

func TestP3IpseConnApiUpdate_InvalidID(t *testing.T) {
	g := p3IpseConnApiGateway(t)
	req := p3IpseConnApiReqWithID(http.MethodPut, "/api/v1/ipsec/connections/xyz", "xyz", "")
	w := httptest.NewRecorder()

	g.HandleUpdateIPSecConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for non-numeric id, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseConnApiUpdate_BadJSON(t *testing.T) {
	g := p3IpseConnApiGateway(t)
	req := p3IpseConnApiReqWithID(http.MethodPut, "/api/v1/ipsec/connections/5", "5", `{not-json`)
	w := httptest.NewRecorder()

	g.HandleUpdateIPSecConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for malformed JSON, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseConnApiUpdate_LookupDBError(t *testing.T) {
	g := p3IpseConnApiGateway(t)
	req := p3IpseConnApiReqWithID(http.MethodPut, "/api/v1/ipsec/connections/5", "5", `{"device_type":"mobile"}`)
	w := httptest.NewRecorder()

	g.HandleUpdateIPSecConnection(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on connection-lookup DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleInitiateIPSecConnection
// ---------------------------------------------------------------------------

func TestP3IpseConnApiInitiate_InvalidID(t *testing.T) {
	g := p3IpseConnApiGateway(t)
	req := p3IpseConnApiReqWithID(http.MethodPost, "/api/v1/ipsec/connections/xyz/initiate", "xyz", "")
	w := httptest.NewRecorder()

	g.HandleInitiateIPSecConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for non-numeric id, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseConnApiInitiate_LookupDBError(t *testing.T) {
	g := p3IpseConnApiGateway(t)
	req := p3IpseConnApiReqWithID(http.MethodPost, "/api/v1/ipsec/connections/5/initiate", "5", "")
	w := httptest.NewRecorder()

	g.HandleInitiateIPSecConnection(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on connection-lookup DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleTerminateIPSecConnection
// ---------------------------------------------------------------------------

func TestP3IpseConnApiTerminate_InvalidID(t *testing.T) {
	g := p3IpseConnApiGateway(t)
	req := p3IpseConnApiReqWithID(http.MethodPost, "/api/v1/ipsec/connections/xyz/terminate", "xyz", "")
	w := httptest.NewRecorder()

	g.HandleTerminateIPSecConnection(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for non-numeric id, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseConnApiTerminate_LookupDBError(t *testing.T) {
	g := p3IpseConnApiGateway(t)
	req := p3IpseConnApiReqWithID(http.MethodPost, "/api/v1/ipsec/connections/5/terminate", "5", "")
	w := httptest.NewRecorder()

	g.HandleTerminateIPSecConnection(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on connection-lookup DB error, got %d body=%s", w.Code, w.Body.String())
	}
}
