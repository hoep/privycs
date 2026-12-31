package main

// Coverage tests for the "rich" handlers in gateway_handlers.go that
// gateway_handlers_test.go explicitly left out of scope (HandleStatus,
// HandleMetrics, HandleCommand, HandleAgentList, HandleHealth,
// HandleDashboardStats, HandleServers, HandleInterfaces). Each is driven via
// httptest against a *Gateway backed by a sqlmock *sql.DB -- no real
// database, network, or agent connections. Helper/test names use the
// "GWCov" prefix to avoid colliding with existing test helpers in package
// main.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// gwcovDBManager builds a *DatabaseManager whose metricsWriter/metricsReader
// are real (non-nil) but backed by a sqlmock *sql.DB. With no expectations
// registered, any query against it errors out -- exercising the handler's
// error branch -- while leaving room for individual tests to register their
// own expectations for the happy path.
func gwcovDBManager(t *testing.T) (*DatabaseManager, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	return &DatabaseManager{
		connectionPool: pool,
		metricsWriter:  NewDatabaseMetricsWriter(pool),
		metricsReader:  NewDatabaseMetricsReader(pool),
	}, mock
}

// gwcovGateway builds a minimal *Gateway with an empty (non-nil) agents map
// and the given DatabaseManager, ready to be handed to NewAPIHandlers.
func gwcovGateway(dbm *DatabaseManager) *Gateway {
	return &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
		dbManager:   dbm,
		config:      &GatewayConfig{},
	}
}

// ============================================================================
// HandleHealth
// ============================================================================

func TestGWCov_HandleHealth_ReturnsHealthy(t *testing.T) {
	t.Parallel()
	h := NewAPIHandlers(&Gateway{dbManager: newSQLMockDBManager(t)})
	r := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	w := httptest.NewRecorder()
	h.HandleHealth(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("code = %d want 200", w.Code)
	}
	var got map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["status"] != "healthy" {
		t.Errorf("status = %v want healthy", got["status"])
	}
	if got["service"] != "privycs-gateway" {
		t.Errorf("service = %v want privycs-gateway", got["service"])
	}
}

// ============================================================================
// HandleAgentList
// ============================================================================

func TestGWCov_HandleAgentList_Empty(t *testing.T) {
	t.Parallel()
	gw := gwcovGateway(nil)
	h := NewAPIHandlers(gw)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/agents", nil)
	w := httptest.NewRecorder()
	h.HandleAgentList(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("code = %d want 200", w.Code)
	}
	var got []interface{}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty agent list, got %v", got)
	}
}

// ============================================================================
// HandleCommand -- method-not-allowed / bad JSON / agent-not-found branches
// ============================================================================

func TestGWCov_HandleCommand_MethodNotAllowed(t *testing.T) {
	t.Parallel()
	h := NewAPIHandlers(nil) // 405 branch returns before touching gateway
	r := httptest.NewRequest(http.MethodGet, "/api/v1/command", nil)
	w := httptest.NewRecorder()
	h.HandleCommand(w, r)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("code = %d want 405", w.Code)
	}
}

func TestGWCov_HandleCommand_BadJSON(t *testing.T) {
	t.Parallel()
	h := NewAPIHandlers(nil) // bad-JSON branch returns before touching gateway
	r := httptest.NewRequest(http.MethodPost, "/api/v1/command", bytes.NewBufferString("{not json"))
	w := httptest.NewRecorder()
	h.HandleCommand(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("code = %d want 400", w.Code)
	}
}

func TestGWCov_HandleCommand_AgentNotFound(t *testing.T) {
	t.Parallel()
	gw := gwcovGateway(nil)
	h := NewAPIHandlers(gw)
	body, _ := json.Marshal(map[string]interface{}{
		"agent_id": "does-not-exist",
		"command":  map[string]interface{}{"action": "ping"},
	})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/command", bytes.NewReader(body))
	w := httptest.NewRecorder()
	h.HandleCommand(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("code = %d want 400 (agent not found)", w.Code)
	}
	var got map[string]string
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["error"] == "" {
		t.Error("expected error message for unknown agent")
	}
}

// ============================================================================
// HandleStatus -- needs a dbManager (HealthCheck) + agents
// ============================================================================

func TestGWCov_HandleStatus_Happy(t *testing.T) {
	t.Parallel()
	dbm, _ := gwcovDBManager(t)
	gw := gwcovGateway(dbm)
	h := NewAPIHandlers(gw)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/status", nil)
	w := httptest.NewRecorder()
	h.HandleStatus(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("code = %d want 200", w.Code)
	}
	var got map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["gateway_status"] != "operational" {
		t.Errorf("gateway_status = %v", got["gateway_status"])
	}
	if got["agents_count"] != float64(0) {
		t.Errorf("agents_count = %v want 0", got["agents_count"])
	}
	// sqlmock does not monitor pings by default, so HealthCheck() -> Ping()
	// succeeds and database status is true.
	if got["database"] != true {
		t.Errorf("database = %v want true", got["database"])
	}
}

// ============================================================================
// HandleMetrics -- DB error branch (no expectations) + happy path (mocked rows)
// ============================================================================

func TestGWCov_HandleMetrics_DBError_500(t *testing.T) {
	t.Parallel()
	dbm, _ := gwcovDBManager(t)
	gw := gwcovGateway(dbm)
	h := NewAPIHandlers(gw)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/metrics?agent_id=agent-1&limit=5", nil)
	w := httptest.NewRecorder()
	h.HandleMetrics(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("code = %d want 500 (unmocked query errors)", w.Code)
	}
}

func TestGWCov_HandleMetrics_Happy(t *testing.T) {
	t.Parallel()
	dbm, mock := gwcovDBManager(t)
	gw := gwcovGateway(dbm)
	h := NewAPIHandlers(gw)

	rows := sqlmock.NewRows([]string{
		"timestamp", "server_id", "cpu_usage", "memory_usage", "memory_total",
		"disk_usage", "disk_total", "load_average", "process_count", "uptime_seconds",
	}).AddRow(time.Now(), "agent-1", 12.5, 33.3, int64(1000), 20.1, int64(2000), 0.5, 42, int64(3600))
	mock.ExpectQuery(`FROM system_metrics_timeseries`).WillReturnRows(rows)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/metrics?agent_id=agent-1&limit=10", nil)
	w := httptest.NewRecorder()
	h.HandleMetrics(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("code = %d want 200 (body=%s)", w.Code, w.Body.String())
	}
	var got []map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 metric row, got %d", len(got))
	}
	if got[0]["server_id"] != "agent-1" {
		t.Errorf("server_id = %v want agent-1", got[0]["server_id"])
	}
}

func TestGWCov_HandleMetrics_InvalidLimitFallsBackToDefault(t *testing.T) {
	t.Parallel()
	dbm, _ := gwcovDBManager(t)
	gw := gwcovGateway(dbm)
	h := NewAPIHandlers(gw)
	// Non-numeric limit must not panic; it falls back to the default (100)
	// and still reaches the (unmocked, erroring) DB call.
	r := httptest.NewRequest(http.MethodGet, "/api/v1/metrics?limit=not-a-number", nil)
	w := httptest.NewRecorder()
	h.HandleMetrics(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("code = %d want 500", w.Code)
	}
}

// ============================================================================
// HandleDashboardStats -- needs dbManager.HealthCheck() + agents
// ============================================================================

func TestGWCov_HandleDashboardStats_Happy(t *testing.T) {
	t.Parallel()
	dbm, _ := gwcovDBManager(t)
	gw := gwcovGateway(dbm)
	h := NewAPIHandlers(gw)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/stats", nil)
	w := httptest.NewRecorder()
	h.HandleDashboardStats(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("code = %d want 200", w.Code)
	}
	var got map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got["gateway_status"] != "operational" {
		t.Errorf("gateway_status = %v", got["gateway_status"])
	}
	if got["database_status"] != true {
		t.Errorf("database_status = %v want true", got["database_status"])
	}
}

// ============================================================================
// HandleServers -- getConfiguredAgentsFromDB falls back to GetConnectedAgents
// on unmocked query error, yielding an empty production-agent list.
// ============================================================================

func TestGWCov_HandleServers_EmptyOnDBError(t *testing.T) {
	t.Parallel()
	dbm, _ := gwcovDBManager(t)
	gw := gwcovGateway(dbm)
	h := NewAPIHandlers(gw)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/servers", nil)
	w := httptest.NewRecorder()
	h.HandleServers(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("code = %d want 200", w.Code)
	}
	var got []interface{}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty server list, got %v", got)
	}
}

// ============================================================================
// HandleInterfaces -- unmocked query error yields an empty interface list.
// ============================================================================

func TestGWCov_HandleInterfaces_EmptyOnDBError(t *testing.T) {
	t.Parallel()
	dbm, _ := gwcovDBManager(t)
	gw := gwcovGateway(dbm)
	h := NewAPIHandlers(gw)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/interfaces", nil)
	w := httptest.NewRecorder()
	h.HandleInterfaces(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("code = %d want 200", w.Code)
	}
	var got []interface{}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty interfaces list, got %v", got)
	}
}

func TestGWCov_HandleInterfaces_NilDBManager(t *testing.T) {
	t.Parallel()
	gw := gwcovGateway(nil)
	h := NewAPIHandlers(gw)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/interfaces", nil)
	w := httptest.NewRecorder()
	h.HandleInterfaces(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("code = %d want 200", w.Code)
	}
	var got []interface{}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty interfaces list, got %v", got)
	}
}
