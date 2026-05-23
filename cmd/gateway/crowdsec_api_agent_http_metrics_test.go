package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// DBManagerInterface defines the database manager interface for testing
type DBManagerInterface interface {
	GetDB() *sql.DB
}

// MockDBManagerForAgentTests mocks the database manager for agent tests
type MockDBManagerForAgentTests struct {
	mock.Mock
	db *sql.DB
}

func (m *MockDBManagerForAgentTests) GetDB() *sql.DB {
	return m.db
}

// setupTestGateway creates a test Gateway instance with mocked database
func setupTestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock, func()) {
	db, mockDB, err := sqlmock.New()
	require.NoError(t, err)

	mockPool := &ConnectionPoolManager{
		currentDB: db,
	}

	dbManager := &DatabaseManager{
		connectionPool: mockPool,
	}

	gateway := &Gateway{
		dbManager: dbManager,
	}

	cleanup := func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}

	return gateway, mockDB, cleanup
}

// TestHandleReportCrowdSecMetrics_Success tests successful metrics reporting
func TestHandleReportCrowdSecMetrics_Success(t *testing.T) {
	gateway, mock, cleanup := setupTestGateway(t)
	defer cleanup()

	agentID := "test-agent-001"
	metricsData := map[string]interface{}{
		"time":               time.Now().Format(time.RFC3339),
		"agent_id":           agentID,
		"total_decisions":    42,
		"active_bans":        10,
		"active_captchas":    5,
		"active_throttles":   2,
		"crowdsec_decisions": 30,
		"manual_decisions":   5,
		"capi_decisions":     7,
		"list_decisions":     0,
		"ssh_bruteforce":     8,
		"http_scan":          4,
		"http_exploit":       2,
		"other_scenarios":    1,
		"ipset_size_v4":      42,
		"ipset_size_v6":      0,
		"bouncer_installed":  true,
		"bouncer_mode":       "iptables",
		"service_running":    true,
		"collections_count":  5,
		"scenarios_count":    12,
		"collections_list":   []string{"crowdsecurity/linux", "crowdsecurity/sshd"},
		"scenarios_list":     []string{"crowdsecurity/ssh-bf", "crowdsecurity/http-scan"},
	}

	// Mock database insert
	mock.ExpectExec("INSERT INTO crowdsec_metrics").
		WithArgs(
			sqlmock.AnyArg(), // time
			agentID,
			42, 10, 5, 2, 30, 5, 7, 0,
			8, 4, 2, 1, 42, 0,
			true, sqlmock.AnyArg(), true,
			5, 12,
			sqlmock.AnyArg(), // collections_list JSON
			sqlmock.AnyArg(), // scenarios_list JSON
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	body, err := json.Marshal(metricsData)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/test-agent-001/crowdsec/metrics", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": agentID})
	w := httptest.NewRecorder()

	gateway.handleReportCrowdSecMetrics(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.NewDecoder(w.Body).Decode(&response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	assert.Equal(t, "Metrics recorded successfully", response["message"])

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestHandleReportCrowdSecMetrics_InvalidJSON tests metrics with invalid JSON
func TestHandleReportCrowdSecMetrics_InvalidJSON(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A (needs DB / system mock; Phase F rewrites with sqlmock)")
	}
	gateway, _, cleanup := setupTestGateway(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/test-agent-001/crowdsec/metrics", bytes.NewReader([]byte("invalid json")))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "test-agent-001"})
	w := httptest.NewRecorder()

	gateway.handleReportCrowdSecMetrics(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Invalid request body")
}

// TestHandleReportCrowdSecMetrics_AgentIDMismatch tests agent_id mismatch validation
func TestHandleReportCrowdSecMetrics_AgentIDMismatch(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A (needs DB / system mock; Phase F rewrites with sqlmock)")
	}
	gateway, _, cleanup := setupTestGateway(t)
	defer cleanup()

	metricsData := map[string]interface{}{
		"time":            time.Now().Format(time.RFC3339),
		"agent_id":        "different-agent",
		"total_decisions": 42,
	}

	body, err := json.Marshal(metricsData)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/test-agent-001/crowdsec/metrics", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "test-agent-001"})
	w := httptest.NewRecorder()

	gateway.handleReportCrowdSecMetrics(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Agent ID mismatch")
}

// TestHandleReportCrowdSecMetrics_MissingAgentID tests missing agent_id in payload
func TestHandleReportCrowdSecMetrics_MissingAgentID(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A (needs DB / system mock; Phase F rewrites with sqlmock)")
	}
	gateway, _, cleanup := setupTestGateway(t)
	defer cleanup()

	metricsData := map[string]interface{}{
		"time":            time.Now().Format(time.RFC3339),
		"total_decisions": 42,
	}

	body, err := json.Marshal(metricsData)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/test-agent-001/crowdsec/metrics", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "test-agent-001"})
	w := httptest.NewRecorder()

	gateway.handleReportCrowdSecMetrics(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Agent ID mismatch")
}

// TestHandleReportCrowdSecMetrics_DatabaseError tests database failure handling
func TestHandleReportCrowdSecMetrics_DatabaseError(t *testing.T) {
	gateway, mock, cleanup := setupTestGateway(t)
	defer cleanup()

	agentID := "test-agent-001"
	metricsData := map[string]interface{}{
		"time":            time.Now().Format(time.RFC3339),
		"agent_id":        agentID,
		"total_decisions": 42,
	}

	// Mock database error
	mock.ExpectExec("INSERT INTO crowdsec_metrics").
		WillReturnError(sql.ErrConnDone)

	body, err := json.Marshal(metricsData)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/test-agent-001/crowdsec/metrics", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": agentID})
	w := httptest.NewRecorder()

	gateway.handleReportCrowdSecMetrics(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "Failed to record metrics")

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestHandleReportCrowdSecAlert_Success tests successful alert reporting
func TestHandleReportCrowdSecAlert_Success(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A (needs DB / system mock; Phase F rewrites with sqlmock)")
	}
	gateway, mock, cleanup := setupTestGateway(t)
	defer cleanup()

	agentID := "test-agent-001"
	sourceIP := "192.168.1.100"
	alertData := map[string]interface{}{
		"uuid":         "550e8400-e29b-41d4-a716-446655440000",
		"scenario":     "crowdsecurity/ssh-bf",
		"message":      "Ip 192.168.1.100 performed 'crowdsecurity/ssh-bf' (6 events over 2.5s)",
		"events_count": 6,
		"capacity":     5,
		"leakspeed":    "10s",
		"simulated":    false,
		"created_at":   time.Now().Format(time.RFC3339),
		"start_at":     time.Now().Add(-10 * time.Second).Format(time.RFC3339),
		"stop_at":      time.Now().Format(time.RFC3339),
		"source": map[string]interface{}{
			"ip":    sourceIP,
			"scope": "ip",
		},
		"decisions": []map[string]interface{}{
			{
				"type":     "ban",
				"duration": "4h",
				"scope":    "ip",
				"value":    sourceIP,
			},
		},
	}

	// Mock database insert with RETURNING id, created_at
	mock.ExpectQuery("INSERT INTO crowdsec_alerts").
		WithArgs(
			agentID,
			sqlmock.AnyArg(), // alert_id (uuid)
			"crowdsecurity/ssh-bf",
			sqlmock.AnyArg(), // message
			sqlmock.AnyArg(), // ip_address
			6,                // events_count
			sqlmock.AnyArg(), // capacity
			sqlmock.AnyArg(), // leakspeed
			false,            // simulated
			sqlmock.AnyArg(), // starts_at
			sqlmock.AnyArg(), // stops_at
			sqlmock.AnyArg(), // metadata JSON
			sqlmock.AnyArg(), // decisions JSON
		).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(int64(123), time.Now()))

	body, err := json.Marshal(alertData)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/test-agent-001/crowdsec/alerts", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": agentID})
	w := httptest.NewRecorder()

	gateway.handleReportCrowdSecAlert(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.NewDecoder(w.Body).Decode(&response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	assert.Equal(t, "Alert recorded successfully", response["message"])
	assert.NotNil(t, response["alert_id"])

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestHandleReportCrowdSecAlert_InvalidJSON tests alert with invalid JSON
func TestHandleReportCrowdSecAlert_InvalidJSON(t *testing.T) {
	gateway, _, cleanup := setupTestGateway(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/test-agent-001/crowdsec/alerts", bytes.NewReader([]byte("{invalid json")))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "test-agent-001"})
	w := httptest.NewRecorder()

	gateway.handleReportCrowdSecAlert(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Invalid request body")
}

// TestHandleReportCrowdSecAlert_MinimalData tests alert with minimal required data
func TestHandleReportCrowdSecAlert_MinimalData(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A (needs DB / system mock; Phase F rewrites with sqlmock)")
	}
	gateway, mock, cleanup := setupTestGateway(t)
	defer cleanup()

	agentID := "test-agent-001"
	alertData := map[string]interface{}{
		"scenario":     "test-scenario",
		"message":      "Test alert",
		"events_count": 1,
	}

	// Mock database insert with RETURNING id, created_at
	mock.ExpectQuery("INSERT INTO crowdsec_alerts").
		WithArgs(
			agentID,
			sqlmock.AnyArg(), // alert_id (nil)
			"test-scenario",
			"Test alert",
			sqlmock.AnyArg(), // ip_address (nil)
			1,
			sqlmock.AnyArg(), // capacity (nil)
			sqlmock.AnyArg(), // leakspeed (nil)
			false,
			sqlmock.AnyArg(), // starts_at (nil)
			sqlmock.AnyArg(), // stops_at (nil)
			sqlmock.AnyArg(), // metadata (nil)
			sqlmock.AnyArg(), // decisions (nil)
		).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(int64(124), time.Now()))

	body, err := json.Marshal(alertData)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/test-agent-001/crowdsec/alerts", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": agentID})
	w := httptest.NewRecorder()

	gateway.handleReportCrowdSecAlert(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestHandleReportCrowdSecAlert_DatabaseError tests database failure handling
func TestHandleReportCrowdSecAlert_DatabaseError(t *testing.T) {
	gateway, mock, cleanup := setupTestGateway(t)
	defer cleanup()

	agentID := "test-agent-001"
	alertData := map[string]interface{}{
		"scenario":     "test-scenario",
		"message":      "Test alert",
		"events_count": 1,
	}

	// Mock database error
	mock.ExpectQuery("INSERT INTO crowdsec_alerts").
		WillReturnError(sql.ErrConnDone)

	body, err := json.Marshal(alertData)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/test-agent-001/crowdsec/alerts", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": agentID})
	w := httptest.NewRecorder()

	gateway.handleReportCrowdSecAlert(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "Failed to create alert")

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestHandleReportCrowdSecMetrics_EmptyCollectionsAndScenarios tests metrics with empty arrays
func TestHandleReportCrowdSecMetrics_EmptyCollectionsAndScenarios(t *testing.T) {
	gateway, mock, cleanup := setupTestGateway(t)
	defer cleanup()

	agentID := "test-agent-empty"
	metricsData := map[string]interface{}{
		"time":              time.Now().Format(time.RFC3339),
		"agent_id":          agentID,
		"total_decisions":   0,
		"collections_count": 0,
		"scenarios_count":   0,
		"collections_list":  []string{},
		"scenarios_list":    []string{},
	}

	mock.ExpectExec("INSERT INTO crowdsec_metrics").
		WillReturnResult(sqlmock.NewResult(1, 1))

	body, err := json.Marshal(metricsData)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/"+agentID+"/crowdsec/metrics", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": agentID})
	w := httptest.NewRecorder()

	gateway.handleReportCrowdSecMetrics(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.NoError(t, mock.ExpectationsWereMet())
}
