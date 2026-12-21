package main

// Characterization tests for cmd/gateway/agent_lifecycle_api.go.
// Pin the HTTP status + key body facts of the decommission/delete handlers via
// sqlmock: 404 (missing agent), 409 (still owns interfaces), and the happy
// paths. Default sqlmock matcher is regexp; patterns are SQL substrings.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

func newAgentLifecycleTestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:    map[string]*AgentConnection{},
	}, mock
}

func lifecycleBodyContains(w *httptest.ResponseRecorder, substr string) bool {
	return bytes.Contains(w.Body.Bytes(), []byte(substr))
}

// expectInterfaceCounts queues the three sequential count queries.
func expectInterfaceCounts(mock sqlmock.Sqlmock, agentID string, wg, ovpn, ipsec int) {
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs(agentID).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(wg))
	mock.ExpectQuery("FROM openvpn_interfaces").WithArgs(agentID).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(ovpn))
	mock.ExpectQuery("FROM ipsec_interfaces").WithArgs(agentID).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(ipsec))
}

// ---------------------------------------------------------------------------
// handleDecommissionAgent
// ---------------------------------------------------------------------------

func TestDecommissionAgent_NotFound_404(t *testing.T) {
	g, mock := newAgentLifecycleTestGateway(t)
	mock.ExpectExec("UPDATE agent_configurations").WithArgs("ghost").
		WillReturnResult(sqlmock.NewResult(0, 0)) // 0 rows -> not found

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/agents/ghost/decommission", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "ghost"})
	w := httptest.NewRecorder()

	g.handleDecommissionAgent(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestDecommissionAgent_Success_200(t *testing.T) {
	g, mock := newAgentLifecycleTestGateway(t)
	mock.ExpectExec("UPDATE agent_configurations").WithArgs("a1").
		WillReturnResult(sqlmock.NewResult(0, 1)) // 1 row updated
	// The credentials are revoked, so the agent cannot reconnect.
	mock.ExpectExec(`UPDATE agent_credentials SET is_revoked = true`).WithArgs("a1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectInterfaceCounts(mock, "a1", 0, 0, 0)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/agents/a1/decommission", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1"})
	w := httptest.NewRecorder()

	g.handleDecommissionAgent(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !lifecycleBodyContains(w, "decommissioned") {
		t.Errorf("expected body to mention 'decommissioned', got %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// handleDeleteAgent
// ---------------------------------------------------------------------------

func TestDeleteAgent_NotFound_404(t *testing.T) {
	g, mock := newAgentLifecycleTestGateway(t)
	mock.ExpectQuery("SELECT EXISTS").WithArgs("ghost").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/agents/ghost", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "ghost"})
	w := httptest.NewRecorder()

	g.handleDeleteAgent(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestDeleteAgent_OwnsInterfaces_409(t *testing.T) {
	g, mock := newAgentLifecycleTestGateway(t)
	mock.ExpectQuery("SELECT EXISTS").WithArgs("a1").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	expectInterfaceCounts(mock, "a1", 2, 0, 0) // owns 2 wireguard interfaces

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/agents/a1", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1"})
	w := httptest.NewRecorder()

	g.handleDeleteAgent(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !lifecycleBodyContains(w, "remove them before deleting") {
		t.Errorf("expected 409 body to explain the interface guard, got %s", w.Body.String())
	}
}

func TestDeleteAgent_Success_200(t *testing.T) {
	g, mock := newAgentLifecycleTestGateway(t)
	mock.ExpectQuery("SELECT EXISTS").WithArgs("a1").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	expectInterfaceCounts(mock, "a1", 0, 0, 0) // owns nothing -> deletable
	// purgeAgentData deletes the config row first, then lists agent-scoped tables and
	// sweeps each. Return an empty table set so the sweep is a no-op for this unit test.
	mock.ExpectExec("DELETE FROM agent_configurations").WithArgs("a1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT c.table_name FROM information_schema").
		WillReturnRows(sqlmock.NewRows([]string{"table_name"}))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/agents/a1", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1"})
	w := httptest.NewRecorder()

	g.handleDeleteAgent(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !lifecycleBodyContains(w, "\"deleted\":true") {
		t.Errorf("expected body to confirm deleted=true, got %s", w.Body.String())
	}
}
