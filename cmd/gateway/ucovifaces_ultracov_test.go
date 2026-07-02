package main

// Additional coverage for the OpenVPN interface HTTP handlers in
// cmd/gateway/openvpn_interfaces_api.go. All top-level identifiers carry the
// UcOvIfaces prefix so this file can be merged alongside the existing
// openvpn_interfaces_api_validation_test.go / handler_coverage_ipsec_openvpn_test.go
// without any collision.
//
// The tests mirror the established pattern in this package: build a *Gateway
// whose dbManager/connectionPool point at a single go-sqlmock *sql.DB, drive the
// handler with httptest + gorilla/mux vars, and assert on the HTTP status.
// Queries are matched with loose regexes (sqlmock's default regexp matcher) so
// the exact SQL text never has to be reproduced byte-for-byte.

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// UcOvIfacesGateway builds a Gateway backed by a mocked *sql.DB and returns the
// mock so each test can register its own query expectations.
func UcOvIfacesGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
		agents:         map[string]*AgentConnection{},
	}, mock
}

// UcOvIfacesInterfaceColumns is a placeholder column set for the interface
// SELECT. No rows are ever added in the empty-list tests, so the scan code is
// never reached and the exact column names are irrelevant.
var UcOvIfacesInterfaceColumns = []string{"id"}

// ===========================================================================
// HandleGetOpenVPNInterfaces (list)
// ===========================================================================

func TestUcOvIfacesGetInterfaces_DBError_500(t *testing.T) {
	g, mock := UcOvIfacesGateway(t)
	// countInterfaces() runs first; failing it aborts GetAll -> 500.
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_interfaces`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/interfaces", nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNInterfaces(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUcOvIfacesGetInterfaces_EmptyList_200(t *testing.T) {
	g, mock := UcOvIfacesGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_interfaces`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WillReturnRows(sqlmock.NewRows(UcOvIfacesInterfaceColumns))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/interfaces", nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNInterfaces(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"total":0`) {
		t.Errorf("expected total:0 in body, got %s", w.Body.String())
	}
}

// Exercises the filter-building branches (agent_id, status, type) and the
// limit/offset parsing, then fails on the count query for a 500.
func TestUcOvIfacesGetInterfaces_WithFilters_DBError_500(t *testing.T) {
	g, mock := UcOvIfacesGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_interfaces`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/openvpn/interfaces?agent_id=agent-1&status=running&type=server&limit=25&offset=5",
		nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNInterfaces(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetOpenVPNInterface (single, id-bound)
// ===========================================================================

func TestUcOvIfacesGetInterface_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid interface ID") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestUcOvIfacesGetInterface_NotFound_404(t *testing.T) {
	g, mock := UcOvIfacesGateway(t)
	// scanInterface wraps sql.ErrNoRows with %w; the handler uses errors.Is.
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WithArgs(7).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/interfaces/7", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNInterface(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Interface not found") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestUcOvIfacesGetInterface_DBError_500(t *testing.T) {
	g, mock := UcOvIfacesGateway(t)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WithArgs(7).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/interfaces/7", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleCreateOpenVPNInterface
// ===========================================================================

func TestUcOvIfacesCreateInterface_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces",
		bytes.NewBufferString(`{not-json`))
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestUcOvIfacesCreateInterface_MissingRequiredFields_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces",
		bytes.NewBufferString(`{"agent_id":"a"}`)) // interface_name missing
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "agent_id and interface_name are required") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

// With both required fields present but no matching connected agent,
// GetAgentByID returns nil and the handler answers 404 before touching the DB.
func TestUcOvIfacesCreateInterface_AgentNotFound_404(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces",
		bytes.NewBufferString(`{"agent_id":"ghost","interface_name":"ovpn0"}`))
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNInterface(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Agent not found or not connected") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleUpdateOpenVPNInterface
//
// With a nil dbManager, enforceNotManagedTwinClone short-circuits to "allowed",
// so the id-parse / JSON-decode / role-mode validation branches are reachable
// without any DB mocking.
// ===========================================================================

func TestUcOvIfacesUpdateInterface_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid interface ID") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestUcOvIfacesUpdateInterface_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{} // nil dbManager -> twin guard allows
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/interfaces/3",
		bytes.NewBufferString(`{not-json`))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

// A role/mode pair that is individually valid but violates the mode-consistency
// rule (server mode with no listen_port) trips validateOpenVPNRoleModeCombination
// -> 400, before any repository lookup.
func TestUcOvIfacesUpdateInterface_InvalidRoleMode_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{} // nil dbManager -> twin guard allows
	body := `{"interface_role":"server","interface_mode":"server","listen_port":0}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/interfaces/3",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "listen_port") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleDeleteOpenVPNInterface
// ===========================================================================

func TestUcOvIfacesDeleteInterface_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	w := httptest.NewRecorder()
	g.HandleDeleteOpenVPNInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid interface ID") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}
