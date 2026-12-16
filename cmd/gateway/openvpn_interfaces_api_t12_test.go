package main

// Coverage additions for cmd/gateway/openvpn_interfaces_api.go (batch T12C).
//
// Covers two branches not reached by the existing suites
// (ucovifaces_ultracov_test.go, ldap_ovpnif_gwcov_test.go,
// openvpn_interfaces_api_validation_test.go):
//
//   - HandleCreateOpenVPNInterface: the "interface with this name already
//     exists" 409 conflict, reached when an agent is connected AND
//     repo.GetByName returns an existing row.
//   - HandleDeleteOpenVPNInterface: the full 200 success path (agent not
//     connected -> the async agent-notify branch is skipped; repo.Delete
//     succeeds).
//
// The digital-twin guard is short-circuited via WithTwinEngineWriter so
// these tests only need to satisfy the interface-lookup/delete queries, not
// the interface_twins bookkeeping queries.
//
// Reuses openvpnInterfaceFullRow / openvpnInterfaceCols
// (openvpn_interfaces_repository_create_test.go) -- not redeclared here.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

func t12OvIfacesGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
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

// ===========================================================================
// HandleCreateOpenVPNInterface -- name conflict 409
// ===========================================================================

func TestT12C2HandleCreateOpenVPNInterface_NameConflict_409(t *testing.T) {
	g, mock := t12OvIfacesGateway(t)
	g.agents["agent-1"] = &AgentConnection{ID: "agent-1"}

	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WillReturnRows(openvpnInterfaceFullRow(1))

	body := `{"agent_id":"agent-1","interface_name":"tun0"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleCreateOpenVPNInterface(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "already exists") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleDeleteOpenVPNInterface -- success 200 (agent offline)
// ===========================================================================

func TestT12C2HandleDeleteOpenVPNInterface_Success_200(t *testing.T) {
	g, mock := t12OvIfacesGateway(t)
	// No agent registered for "agent-1": the site is offline, so the delete
	// goes through only with ?force=true (console-only removal).
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WillReturnRows(openvpnInterfaceFullRow(7))
	mock.ExpectExec(`DELETE FROM openvpn_interfaces`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/openvpn/interfaces/7?force=true", nil)
	req = req.WithContext(WithTwinEngineWriter(req.Context()))
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()

	g.HandleDeleteOpenVPNInterface(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":true`) {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}
