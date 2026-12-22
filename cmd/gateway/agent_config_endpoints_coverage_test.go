package main

// Coverage tests for the previously-untested agent endpoint-config HTTP
// handlers in agent_config_endpoints.go.
//
// All handlers are driven via httptest + sqlmock; no real database, network,
// or live agent is touched. The handlers under test only reach DB queries and
// in-memory agent-map lookups (a non-connected agent returns ErrAgentNotFound
// without any shell-out), so they are safe to exercise here. Branches covered:
//   - 400 invalid JSON body (handleUpdatePublicEndpoints, handleAgentReportPublicEndpoints)
//   - 403 gateway-managed config rejects agent self-report
//   - 404 no endpoint config row (handleGetEndpointConfig)
//   - 500 DB error on the config lookup (handleGetEndpointConfig)
//   - 200 desired-state passthrough (handleGetEndpointConfig)
//   - handleTriggerIPDetection with no connected agent (success=false body)
//
// Helper/test names use the `ace` prefix to stay distinct from shared helpers.

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// aceNewGateway builds a Gateway whose dbManager/connectionPool resolve to the
// same mocked *sql.DB and whose agents map is empty.
func aceNewGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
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

// aceReqWithAgent builds a request whose mux var "agent_id" resolves.
func aceReqWithAgent(method, body, agentID string) *http.Request {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, "/", nil)
	} else {
		r = httptest.NewRequest(method, "/", strings.NewReader(body))
	}
	return mux.SetURLVars(r, map[string]string{"agent_id": agentID})
}

// aceDecode returns the decoded JSON body.
func aceDecode(t *testing.T, body []byte) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("response not JSON: %v -- body=%s", err, body)
	}
	return m
}

// ---------------------------------------------------------------------------
// handleUpdatePublicEndpoints -- 400 on malformed JSON.
// ---------------------------------------------------------------------------

func TestAce_UpdatePublicEndpoints_BadJSON(t *testing.T) {
	g, _ := aceNewGateway(t)
	req := aceReqWithAgent(http.MethodPost, "{not-json", "agent-1")
	rec := httptest.NewRecorder()
	g.handleUpdatePublicEndpoints(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// handleAgentReportPublicEndpoints -- 400 on malformed JSON.
// ---------------------------------------------------------------------------

func TestAce_AgentReportPublicEndpoints_BadJSON(t *testing.T) {
	g, _ := aceNewGateway(t)
	req := aceReqWithAgent(http.MethodPost, "{not-json", "agent-1")
	rec := httptest.NewRecorder()
	g.handleAgentReportPublicEndpoints(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// handleAgentReportPublicEndpoints -- 403 when a gateway-managed config exists.
// ---------------------------------------------------------------------------

func TestAce_AgentReportPublicEndpoints_ManagedRejected(t *testing.T) {
	g, mock := aceNewGateway(t)
	managed := `{"managed_by_gateway":true}`
	mock.ExpectQuery("FROM agent_config_modules").
		WillReturnRows(sqlmock.NewRows([]string{"desired_state"}).AddRow(managed))

	req := aceReqWithAgent(http.MethodPost, `{"public_ipv4":"1.2.3.4"}`, "agent-1")
	rec := httptest.NewRecorder()
	g.handleAgentReportPublicEndpoints(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("got %d, want 403 -- body=%s", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// handleGetEndpointConfig -- 404 when there is no endpoint config row.
// ---------------------------------------------------------------------------

func TestAce_GetEndpointConfig_NotFound(t *testing.T) {
	g, mock := aceNewGateway(t)
	mock.ExpectQuery("FROM agent_config_modules").WillReturnError(sql.ErrNoRows)

	req := aceReqWithAgent(http.MethodGet, "", "agent-1")
	rec := httptest.NewRecorder()
	g.handleGetEndpointConfig(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("got %d, want 404", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// handleGetEndpointConfig -- 500 on a generic DB error.
// ---------------------------------------------------------------------------

func TestAce_GetEndpointConfig_DBError(t *testing.T) {
	g, mock := aceNewGateway(t)
	mock.ExpectQuery("FROM agent_config_modules").WillReturnError(sql.ErrConnDone)

	req := aceReqWithAgent(http.MethodGet, "", "agent-1")
	rec := httptest.NewRecorder()
	g.handleGetEndpointConfig(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got %d, want 500", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// handleGetEndpointConfig -- 200 returns the desired_state JSON verbatim.
// ---------------------------------------------------------------------------

func TestAce_GetEndpointConfig_OK(t *testing.T) {
	g, mock := aceNewGateway(t)
	desired := `{"public_ipv4":"203.0.113.7","managed_by_gateway":true}`
	mock.ExpectQuery("FROM agent_config_modules").
		WillReturnRows(sqlmock.NewRows([]string{"desired_state"}).AddRow(desired))

	req := aceReqWithAgent(http.MethodGet, "", "agent-1")
	rec := httptest.NewRecorder()
	g.handleGetEndpointConfig(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want 200", rec.Code)
	}
	m := aceDecode(t, rec.Body.Bytes())
	if m["public_ipv4"] != "203.0.113.7" {
		t.Fatalf("expected desired_state passthrough, got %v", m)
	}
}

// ---------------------------------------------------------------------------
// handleTriggerIPDetection -- no connected agent yields a success=false body.
// ---------------------------------------------------------------------------

func TestAce_TriggerIPDetection_AgentNotConnected(t *testing.T) {
	g, mock := aceNewGateway(t)
	mock.ExpectExec(`UPDATE agent_config_modules\s+SET desired_state = jsonb_set\(desired_state, '\{managed_by_gateway\}', 'false'::jsonb, true\)`).
		WithArgs("agent-unknown").WillReturnResult(sqlmock.NewResult(0, 1))
	req := aceReqWithAgent(http.MethodPost, "", "agent-unknown")
	rec := httptest.NewRecorder()
	g.handleTriggerIPDetection(rec, req)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("the admin lock was not released before asking the site: %v", err)
	}

	// respondJSON does not set an explicit status code, so a 200 with a
	// success=false body is the documented "agent not connected" response.
	m := aceDecode(t, rec.Body.Bytes())
	if ok, _ := m["success"].(bool); ok {
		t.Fatalf("expected success=false for a disconnected agent, got %v", m)
	}
}

// "Reset to Agent Values" must not ask the site when the admin lock could not
// be released: its report would be dropped again.
func TestAce_TriggerIPDetection_LockReleaseFails(t *testing.T) {
	g, mock := aceNewGateway(t)
	mock.ExpectExec(`UPDATE agent_config_modules`).WithArgs("agent-1").WillReturnError(sql.ErrConnDone)
	rec := httptest.NewRecorder()
	g.handleTriggerIPDetection(rec, aceReqWithAgent(http.MethodPost, "", "agent-1"))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// After the lock is released (flag false) the site's report counts again.
func TestAce_EndpointLockFalseIsNotManaged(t *testing.T) {
	g, mock := aceNewGateway(t)
	mock.ExpectQuery(`SELECT desired_state`).WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"desired_state"}).AddRow(`{"public_ipv4":"203.0.113.5","managed_by_gateway":false}`))
	repo := repository.NewAgentConfigEndpointsSQL(g.dbManager.GetDB())
	if endpointConfigManagedByAdmin(repo, context.Background(), "agent-1") {
		t.Fatal("a released lock still counts as managed")
	}
}
