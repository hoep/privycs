package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestConvertRawAlertToStruct_CompleteData tests conversion with all fields
func TestConvertRawAlertToStruct_CompleteData(t *testing.T) {
	gateway := &Gateway{}
	agentID := "test-agent-001"

	createdTime := time.Now()
	startTime := createdTime.Add(-10 * time.Second)
	stopTime := createdTime

	rawAlert := map[string]interface{}{
		"uuid":         "550e8400-e29b-41d4-a716-446655440000",
		"scenario":     "crowdsecurity/ssh-bf",
		"message":      "SSH brute force detected",
		"events_count": 10.0,
		"capacity":     5.0,
		"leakspeed":    "10s",
		"simulated":    false,
		"created_at":   createdTime.Format(time.RFC3339),
		"start_at":     startTime.Format(time.RFC3339),
		"stop_at":      stopTime.Format(time.RFC3339),
		"source": map[string]interface{}{
			"ip":    "192.168.1.100",
			"scope": "ip",
			"value": "192.168.1.100",
		},
		"decisions": []map[string]interface{}{
			{
				"type":     "ban",
				"duration": "4h",
				"scope":    "ip",
				"value":    "192.168.1.100",
			},
		},
		"meta": map[string]interface{}{
			"user": "admin",
			"port": "22",
		},
		"events": []map[string]interface{}{
			{
				"timestamp": createdTime.Format(time.RFC3339),
				"meta": map[string]interface{}{
					"source_ip": "192.168.1.100",
				},
			},
		},
	}

	alert := gateway.convertRawAlertToStruct(agentID, rawAlert)

	assert.Equal(t, agentID, alert.AgentID)
	assert.NotNil(t, alert.AlertID)
	assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", *alert.AlertID)
	assert.Equal(t, "crowdsecurity/ssh-bf", alert.Scenario)
	assert.Equal(t, "SSH brute force detected", alert.Message)
	assert.Equal(t, 10, alert.EventsCount)
	assert.NotNil(t, alert.Capacity)
	assert.Equal(t, 5, *alert.Capacity)
	assert.NotNil(t, alert.Leakspeed)
	assert.Equal(t, "10s", *alert.Leakspeed)
	assert.False(t, alert.Simulated)
	assert.NotNil(t, alert.IPAddress)
	assert.Equal(t, "192.168.1.100", alert.IPAddress.String())
	assert.NotNil(t, alert.StartsAt)
	assert.NotNil(t, alert.StopsAt)
	assert.NotNil(t, alert.Decisions)
	assert.NotNil(t, alert.Metadata)
}

// TestConvertRawAlertToStruct_MinimalData tests conversion with minimal fields
func TestConvertRawAlertToStruct_MinimalData(t *testing.T) {
	gateway := &Gateway{}
	agentID := "test-agent-002"

	rawAlert := map[string]interface{}{
		"scenario": "minimal-scenario",
		"message":  "Minimal alert",
	}

	alert := gateway.convertRawAlertToStruct(agentID, rawAlert)

	assert.Equal(t, agentID, alert.AgentID)
	assert.Equal(t, "minimal-scenario", alert.Scenario)
	assert.Equal(t, "Minimal alert", alert.Message)
	assert.Equal(t, 0, alert.EventsCount)
	assert.Nil(t, alert.AlertID)
	assert.Nil(t, alert.Capacity)
	assert.Nil(t, alert.Leakspeed)
	assert.False(t, alert.Simulated)
	assert.Nil(t, alert.IPAddress)
	assert.Nil(t, alert.StartsAt)
	assert.Nil(t, alert.StopsAt)
}

// TestConvertRawAlertToStruct_InvalidIPAddress tests invalid IP handling
func TestConvertRawAlertToStruct_InvalidIPAddress(t *testing.T) {
	gateway := &Gateway{}
	agentID := "test-agent-003"

	rawAlert := map[string]interface{}{
		"scenario": "test-scenario",
		"message":  "Test",
		"source": map[string]interface{}{
			"ip": "invalid-ip-address",
		},
	}

	alert := gateway.convertRawAlertToStruct(agentID, rawAlert)

	assert.Nil(t, alert.IPAddress, "Invalid IP should result in nil IPAddress")
}

// TestConvertRawAlertToStruct_InvalidTimestamps tests invalid timestamp handling
func TestConvertRawAlertToStruct_InvalidTimestamps(t *testing.T) {
	gateway := &Gateway{}
	agentID := "test-agent-004"

	rawAlert := map[string]interface{}{
		"scenario":   "test-scenario",
		"message":    "Test",
		"created_at": "invalid-timestamp",
		"start_at":   "also-invalid",
		"stop_at":    "not-a-date",
	}

	alert := gateway.convertRawAlertToStruct(agentID, rawAlert)

	// Invalid timestamps should be skipped, resulting in zero time or nil
	assert.Nil(t, alert.StartsAt)
	assert.Nil(t, alert.StopsAt)
}

// TestConvertRawAlertToStruct_WithMetadata tests metadata extraction
func TestConvertRawAlertToStruct_WithMetadata(t *testing.T) {
	gateway := &Gateway{}
	agentID := "test-agent-005"

	rawAlert := map[string]interface{}{
		"scenario": "test-scenario",
		"message":  "Test",
		"meta": map[string]interface{}{
			"user":   "admin",
			"action": "login",
		},
		"source": map[string]interface{}{
			"ip": "10.0.0.1",
		},
		"events": []map[string]interface{}{
			{"timestamp": "2024-01-01T00:00:00Z"},
		},
	}

	alert := gateway.convertRawAlertToStruct(agentID, rawAlert)

	assert.NotNil(t, alert.Metadata)

	var metadata map[string]interface{}
	err := json.Unmarshal(alert.Metadata, &metadata)
	require.NoError(t, err)

	assert.Contains(t, metadata, "meta")
	assert.Contains(t, metadata, "source")
	assert.Contains(t, metadata, "events")
}

// TestConvertRawAlertToStruct_WithDecisions tests decisions extraction
func TestConvertRawAlertToStruct_WithDecisions(t *testing.T) {
	gateway := &Gateway{}
	agentID := "test-agent-006"

	rawAlert := map[string]interface{}{
		"scenario": "test-scenario",
		"message":  "Test",
		"decisions": []map[string]interface{}{
			{
				"type":     "ban",
				"duration": "4h",
				"scope":    "ip",
				"value":    "192.168.1.100",
			},
			{
				"type":     "captcha",
				"duration": "1h",
				"scope":    "ip",
				"value":    "192.168.1.101",
			},
		},
	}

	alert := gateway.convertRawAlertToStruct(agentID, rawAlert)

	assert.NotNil(t, alert.Decisions)

	var decisions []map[string]interface{}
	err := json.Unmarshal(alert.Decisions, &decisions)
	require.NoError(t, err)

	assert.Len(t, decisions, 2)
	assert.Equal(t, "ban", decisions[0]["type"])
	assert.Equal(t, "captcha", decisions[1]["type"])
}

// TestHandleReportCrowdSecDecision_Success tests successful decision reporting
func TestHandleReportCrowdSecDecision_Success(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A (needs DB / system mock; Phase F rewrites with sqlmock)")
	}
	gateway, mock, cleanup := setupTestGateway(t)
	defer cleanup()

	agentID := "test-agent-001"
	ipAddress := net.ParseIP("192.168.1.100")
	duration := 4 * time.Hour
	expiresAt := time.Now().Add(duration)

	decisionData := CrowdSecDecision{
		DecisionID:   strPtrAgent("dec-12345"),
		IPAddress:    ipAddress,
		DecisionType: "ban",
		Origin:       "crowdsec",
		Scenario:     strPtrAgent("crowdsecurity/ssh-bf"),
		Scope:        strPtrAgent("ip"),
		Value:        strPtrAgent("192.168.1.100"),
		Duration:     &duration,
		ExpiresAt:    &expiresAt,
		IsActive:     true,
		Reason:       strPtrAgent("SSH brute force detected"),
	}

	// Mock database insert with RETURNING id, created_at, updated_at
	mock.ExpectQuery("INSERT INTO crowdsec_decisions").
		WithArgs(
			agentID,
			sqlmock.AnyArg(), // decision_id
			sqlmock.AnyArg(), // ip_address
			"ban",
			"crowdsec",
			sqlmock.AnyArg(), // scenario
			sqlmock.AnyArg(), // scope
			sqlmock.AnyArg(), // value
			sqlmock.AnyArg(), // duration
			sqlmock.AnyArg(), // expires_at
			sqlmock.AnyArg(), // reason
			sqlmock.AnyArg(), // metadata
			sqlmock.AnyArg(), // created_by
		).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(int64(456), time.Now(), time.Now()))

	body, err := json.Marshal(decisionData)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/test-agent-001/crowdsec/decisions", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": agentID})
	w := httptest.NewRecorder()

	gateway.handleReportCrowdSecDecision(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err = json.NewDecoder(w.Body).Decode(&response)
	require.NoError(t, err)

	assert.True(t, response["success"].(bool))
	assert.Equal(t, "Decision recorded successfully", response["message"])
	assert.NotNil(t, response["decision_id"])

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestHandleReportCrowdSecDecision_InvalidJSON tests decision with invalid JSON
func TestHandleReportCrowdSecDecision_InvalidJSON(t *testing.T) {
	gateway, _, cleanup := setupTestGateway(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/test-agent-001/crowdsec/decisions", bytes.NewReader([]byte("not valid json")))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "test-agent-001"})
	w := httptest.NewRecorder()

	gateway.handleReportCrowdSecDecision(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Invalid request body")
}

// TestHandleReportCrowdSecDecision_MinimalData tests decision with minimal required fields
func TestHandleReportCrowdSecDecision_MinimalData(t *testing.T) {
	gateway, mock, cleanup := setupTestGateway(t)
	defer cleanup()

	agentID := "test-agent-002"
	ipAddress := net.ParseIP("10.0.0.1")

	decisionData := CrowdSecDecision{
		IPAddress:    ipAddress,
		DecisionType: "ban",
		Origin:       "manual",
		IsActive:     true,
	}

	// Mock database insert with RETURNING id, created_at, updated_at
	mock.ExpectQuery("INSERT INTO crowdsec_decisions").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(int64(789), time.Now(), time.Now()))

	body, err := json.Marshal(decisionData)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/test-agent-002/crowdsec/decisions", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": agentID})
	w := httptest.NewRecorder()

	gateway.handleReportCrowdSecDecision(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestHandleReportCrowdSecDecision_DatabaseError tests database failure handling
func TestHandleReportCrowdSecDecision_DatabaseError(t *testing.T) {
	gateway, mock, cleanup := setupTestGateway(t)
	defer cleanup()

	agentID := "test-agent-003"
	ipAddress := net.ParseIP("172.16.0.1")

	decisionData := CrowdSecDecision{
		IPAddress:    ipAddress,
		DecisionType: "ban",
		Origin:       "crowdsec",
		IsActive:     true,
	}

	// Mock database error
	mock.ExpectQuery("INSERT INTO crowdsec_decisions").
		WillReturnError(sql.ErrConnDone)

	body, err := json.Marshal(decisionData)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/test-agent-003/crowdsec/decisions", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": agentID})
	w := httptest.NewRecorder()

	gateway.handleReportCrowdSecDecision(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "Failed to create decision")

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestHandleReportCrowdSecDecision_AgentIDOverride tests that agent_id from URL overrides payload
func TestHandleReportCrowdSecDecision_AgentIDOverride(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A (needs DB / system mock; Phase F rewrites with sqlmock)")
	}
	gateway, mock, cleanup := setupTestGateway(t)
	defer cleanup()

	urlAgentID := "url-agent-id"
	payloadAgentID := "payload-agent-id"
	ipAddress := net.ParseIP("192.168.1.50")

	decisionData := CrowdSecDecision{
		AgentID:      payloadAgentID, // This should be overridden
		IPAddress:    ipAddress,
		DecisionType: "ban",
		Origin:       "crowdsec",
		IsActive:     true,
	}

	// Mock database insert - expecting URL agent_id with RETURNING id, created_at, updated_at
	mock.ExpectQuery("INSERT INTO crowdsec_decisions").
		WithArgs(
			urlAgentID, // Should use URL agent_id, not payload
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			"ban",
			"crowdsec",
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
		).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(int64(999), time.Now(), time.Now()))

	body, err := json.Marshal(decisionData)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/"+urlAgentID+"/crowdsec/decisions", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": urlAgentID})
	w := httptest.NewRecorder()

	gateway.handleReportCrowdSecDecision(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestConvertRawAlertToStruct_SimulatedFlag tests simulated flag parsing
func TestConvertRawAlertToStruct_SimulatedFlag(t *testing.T) {
	gateway := &Gateway{}

	testCases := []struct {
		name      string
		simulated interface{}
		expected  bool
	}{
		{"simulated_true", true, true},
		{"simulated_false", false, false},
		{"simulated_missing", nil, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			rawAlert := map[string]interface{}{
				"scenario": "test",
				"message":  "test",
			}
			if tc.simulated != nil {
				rawAlert["simulated"] = tc.simulated
			}

			alert := gateway.convertRawAlertToStruct("test-agent", rawAlert)
			assert.Equal(t, tc.expected, alert.Simulated)
		})
	}
}

// TestConvertRawAlertToStruct_TypeConversions tests type conversion edge cases
func TestConvertRawAlertToStruct_TypeConversions(t *testing.T) {
	gateway := &Gateway{}

	rawAlert := map[string]interface{}{
		"scenario":     "test-scenario",
		"message":      "test message",
		"events_count": 42.7, // Float should be converted to int
		"capacity":     10.3, // Float should be converted to int
		"leakspeed":    "5s",
	}

	alert := gateway.convertRawAlertToStruct("test-agent", rawAlert)

	assert.Equal(t, 42, alert.EventsCount)
	assert.NotNil(t, alert.Capacity)
	assert.Equal(t, 10, *alert.Capacity)
	assert.NotNil(t, alert.Leakspeed)
	assert.Equal(t, "5s", *alert.Leakspeed)
}

// Helper function to create string pointer for agent tests
func strPtrAgent(s string) *string {
	return &s
}
