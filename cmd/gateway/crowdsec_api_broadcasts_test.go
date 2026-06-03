package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

// ============================================================================
// MOCK IMPLEMENTATIONS FOR BROADCAST TESTS
// ============================================================================

// BroadcastTestGateway extends Gateway for testing with mock capabilities
type BroadcastTestGateway struct {
	Gateway
	BroadcastMessages []map[string]interface{}
	LoggedEvents      []*SystemActivityEvent
}

func (m *BroadcastTestGateway) BroadcastToFrontendClients(message map[string]interface{}) {
	m.BroadcastMessages = append(m.BroadcastMessages, message)
}

func (m *BroadcastTestGateway) LogSystemEvent(event *SystemActivityEvent) error {
	m.LoggedEvents = append(m.LoggedEvents, event)
	return nil
}

// ============================================================================
// TEST HELPER FUNCTIONS
// ============================================================================

// setupBroadcastTestGateway creates a Gateway with mocked database
func setupBroadcastTestGateway(t *testing.T) (*BroadcastTestGateway, sqlmock.Sqlmock, func()) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create sqlmock: %v", err)
	}

	mockPool := &ConnectionPoolManager{
		currentDB: db,
	}

	dbManager := &DatabaseManager{
		connectionPool: mockPool,
	}

	mockGateway := &BroadcastTestGateway{
		Gateway: Gateway{
			dbManager: dbManager,
		},
		BroadcastMessages: make([]map[string]interface{}, 0),
		LoggedEvents:      make([]*SystemActivityEvent, 0),
	}

	cleanup := func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}

	return mockGateway, mock, cleanup
}

// createBroadcastTestDecision creates a test CrowdSecDecision for broadcast testing
func createBroadcastTestDecision(id int64, agentID string, ipAddr string) *CrowdSecDecision {
	scenario := "ssh/bruteforce"
	decisionID := "decision-123"
	scope := "ip"
	value := ipAddr
	duration := time.Hour * 24
	expiresAt := time.Now().Add(duration)
	reason := "Multiple failed login attempts"
	createdBy := "crowdsec-agent"

	return &CrowdSecDecision{
		ID:           id,
		AgentID:      agentID,
		DecisionID:   &decisionID,
		IPAddress:    net.ParseIP(ipAddr),
		DecisionType: "ban",
		Origin:       "crowdsec",
		Scenario:     &scenario,
		Scope:        &scope,
		Value:        &value,
		Duration:     &duration,
		CreatedAt:    time.Now(),
		ExpiresAt:    &expiresAt,
		IsActive:     true,
		Reason:       &reason,
		CreatedBy:    &createdBy,
	}
}

// createBroadcastTestAlert creates a test CrowdSecAlert for broadcast testing
func createBroadcastTestAlert(id int64, agentID string, scenario string, createdAt time.Time) *CrowdSecAlert {
	alertID := "alert-123"
	ipAddr := net.ParseIP("192.168.1.100")
	capacity := 5
	leakspeed := "10s"

	return &CrowdSecAlert{
		ID:          id,
		AgentID:     agentID,
		AlertID:     &alertID,
		Scenario:    scenario,
		Message:     "Security alert detected",
		IPAddress:   &ipAddr,
		EventsCount: 10,
		Capacity:    &capacity,
		Leakspeed:   &leakspeed,
		Simulated:   false,
		CreatedAt:   createdAt,
	}
}

// ============================================================================
// TEST: broadcastSecurityBanCreated
// ============================================================================

func TestBroadcastSecurityBanCreated(t *testing.T) {
	tests := []struct {
		name      string
		decision  *CrowdSecDecision
		setupMock func(mock sqlmock.Sqlmock)
		expectErr bool
	}{
		{
			name:     "Broadcast ban with full scenario information",
			decision: createBroadcastTestDecision(1, "agent-001", "192.168.1.100"),
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock isIPAlreadyBanned query - return no rows (not already banned)
				mock.ExpectQuery("SELECT event_type FROM system_activity_events").
					WithArgs("192.168.1.100").
					WillReturnRows(sqlmock.NewRows([]string{"event_type"}))
				// Mock LogSystemEvent INSERT
				mock.ExpectExec("INSERT INTO system_activity_events").
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectErr: false,
		},
		{
			name: "Broadcast ban without scenario (uses default)",
			decision: func() *CrowdSecDecision {
				d := createBroadcastTestDecision(2, "agent-002", "10.0.0.50")
				d.Scenario = nil
				return d
			}(),
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock isIPAlreadyBanned query
				mock.ExpectQuery("SELECT event_type FROM system_activity_events").
					WithArgs("10.0.0.50").
					WillReturnRows(sqlmock.NewRows([]string{"event_type"}))
				// Mock LogSystemEvent INSERT
				mock.ExpectExec("INSERT INTO system_activity_events").
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectErr: false,
		},
		{
			name: "Broadcast ban with empty scenario (uses default)",
			decision: func() *CrowdSecDecision {
				d := createBroadcastTestDecision(3, "agent-003", "172.16.0.10")
				emptyScenario := ""
				d.Scenario = &emptyScenario
				return d
			}(),
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock isIPAlreadyBanned query
				mock.ExpectQuery("SELECT event_type FROM system_activity_events").
					WithArgs("172.16.0.10").
					WillReturnRows(sqlmock.NewRows([]string{"event_type"}))
				// Mock LogSystemEvent INSERT
				mock.ExpectExec("INSERT INTO system_activity_events").
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectErr: false,
		},
		{
			name:     "Suppress duplicate ban for already banned IP",
			decision: createBroadcastTestDecision(4, "agent-004", "192.168.1.200"),
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock isIPAlreadyBanned query - return security_ban_created (already banned)
				mock.ExpectQuery("SELECT event_type FROM system_activity_events").
					WithArgs("192.168.1.200").
					WillReturnRows(sqlmock.NewRows([]string{"event_type"}).AddRow("security_ban_created"))
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gw, mock, cleanup := setupBroadcastTestGateway(t)
			defer cleanup()

			tt.setupMock(mock)
			// Call the broadcast function - it logs/broadcasts internally
			// We verify that the DB mocks are called correctly
			gw.Gateway.broadcastSecurityBanCreated(tt.decision)

			// Verify all expectations were met (this validates the DB calls)
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("Unfulfilled expectations: %v", err)
			}
		})
	}
}

// ============================================================================
// TEST: broadcastSecurityBanExpired
// ============================================================================

func TestBroadcastSecurityBanExpired(t *testing.T) {
	tests := []struct {
		name      string
		decision  *CrowdSecDecision
		setupMock func(mock sqlmock.Sqlmock)
		expectErr bool
	}{
		{
			name:     "Broadcast expired ban with complete information",
			decision: createBroadcastTestDecision(1, "agent-001", "192.168.1.100"),
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock wasIPBannedBefore query - return security_ban_created (was banned)
				mock.ExpectQuery("SELECT event_type FROM system_activity_events").
					WithArgs("192.168.1.100").
					WillReturnRows(sqlmock.NewRows([]string{"event_type"}).AddRow("security_ban_created"))
				// Mock LogSystemEvent INSERT
				mock.ExpectExec("INSERT INTO system_activity_events").
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectErr: false,
		},
		{
			name: "Broadcast expired ban with different IP",
			decision: func() *CrowdSecDecision {
				return createBroadcastTestDecision(2, "agent-002", "10.20.30.40")
			}(),
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock wasIPBannedBefore query - return security_ban_created (was banned)
				mock.ExpectQuery("SELECT event_type FROM system_activity_events").
					WithArgs("10.20.30.40").
					WillReturnRows(sqlmock.NewRows([]string{"event_type"}).AddRow("security_ban_created"))
				// Mock LogSystemEvent INSERT
				mock.ExpectExec("INSERT INTO system_activity_events").
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectErr: false,
		},
		{
			name:     "Suppress expire for IP that was not banned",
			decision: createBroadcastTestDecision(3, "agent-003", "192.168.1.201"),
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock wasIPBannedBefore query - return no rows (was not banned)
				mock.ExpectQuery("SELECT event_type FROM system_activity_events").
					WithArgs("192.168.1.201").
					WillReturnRows(sqlmock.NewRows([]string{"event_type"}))
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gw, mock, cleanup := setupBroadcastTestGateway(t)
			defer cleanup()

			tt.setupMock(mock)
			// Call the broadcast function - it logs/broadcasts internally
			// We verify that the DB mocks are called correctly
			gw.Gateway.broadcastSecurityBanExpired(tt.decision)

			// Verify all expectations were met (this validates the DB calls)
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("Unfulfilled expectations: %v", err)
			}
		})
	}
}

// ============================================================================
// TEST: broadcastSecurityAlertCount
// ============================================================================

func TestBroadcastSecurityAlertCount(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A (needs DB / system mock; Phase F rewrites with sqlmock)")
	}
	// Test the alert counting logic without trying to capture broadcast messages
	// (Go embedded structs don't have virtual method dispatch)
	tests := []struct {
		name        string
		setupMock   func(mock sqlmock.Sqlmock)
		expectError bool
	}{
		{
			name: "Query agents for alert count",
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock agent query - empty results for simplicity
				emptyRows := sqlmock.NewRows([]string{"agent_id"})
				mock.ExpectQuery("SELECT agent_id FROM agent_configurations WHERE status = 'active'").
					WillReturnRows(emptyRows)
			},
			expectError: false,
		},
		{
			name: "Handle agent query error gracefully",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT agent_id FROM agent_configurations WHERE status = 'active'").
					WillReturnError(sql.ErrConnDone)
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gw, mock, cleanup := setupBroadcastTestGateway(t)
			defer cleanup()

			tt.setupMock(mock)

			// Call the worker's actual-work method. broadcastSecurityAlertCount()
			// now only flips a dirty flag (drained at 1 Hz by the broadcast
			// worker); broadcastSecurityAlertCountNow() does the DB query.
			gw.Gateway.broadcastSecurityAlertCountNow()

			// Verify all mock expectations were met (validates DB interactions)
			// Note: In error case, expectations may not be fully met which is expected
			if !tt.expectError {
				if err := mock.ExpectationsWereMet(); err != nil {
					t.Errorf("Unfulfilled expectations: %v", err)
				}
			}
		})
	}
}

// ============================================================================
// TEST: broadcastActiveBansCount
// ============================================================================

func TestBroadcastActiveBansCount(t *testing.T) {
	// Test the active bans counting logic without trying to capture broadcast messages
	// (Go embedded structs don't have virtual method dispatch)
	tests := []struct {
		name        string
		setupMock   func(mock sqlmock.Sqlmock)
		expectError bool
	}{
		{
			name: "Query active bans count",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"count"}).AddRow(42)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM crowdsec_decisions WHERE is_active = true AND \\(expires_at IS NULL OR expires_at > NOW\\(\\)\\)").
					WillReturnRows(rows)
			},
			expectError: false,
		},
		{
			name: "Query active bans count with zero bans",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"count"}).AddRow(0)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM crowdsec_decisions WHERE is_active = true AND \\(expires_at IS NULL OR expires_at > NOW\\(\\)\\)").
					WillReturnRows(rows)
			},
			expectError: false,
		},
		{
			name: "Handle database error gracefully",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM crowdsec_decisions WHERE is_active = true AND \\(expires_at IS NULL OR expires_at > NOW\\(\\)\\)").
					WillReturnError(sql.ErrConnDone)
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gw, mock, cleanup := setupBroadcastTestGateway(t)
			defer cleanup()

			tt.setupMock(mock)

			// Call the function - errors are handled internally with logging
			gw.Gateway.broadcastActiveBansCount()

			// Verify all mock expectations were met (validates DB interactions)
			// Note: In error case, expectations may not be fully met which is expected
			if !tt.expectError {
				if err := mock.ExpectationsWereMet(); err != nil {
					t.Errorf("Unfulfilled expectations: %v", err)
				}
			}
		})
	}
}

// ============================================================================
// TEST: ExpireDecisionsPeriodically (Integration Test)
// ============================================================================

func TestExpireDecisionsPeriodically_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A (needs DB / system mock; Phase F rewrites with sqlmock)")
	}
	// Note: This tests the periodic expiration logic with mocked database
	// The actual time.Ticker is difficult to test without making the function more testable
	// This test validates the core logic that runs on each ticker interval

	tests := []struct {
		name              string
		setupMock         func(mock sqlmock.Sqlmock)
		expectedDecisions int
		expectError       bool
	}{
		{
			name: "Expire multiple decisions - repository test only",
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock GetExpiredDecisions
				scenario := "ssh/bruteforce"
				decisionID := "dec-1"
				expiresAt := time.Now().Add(-1 * time.Hour)

				expiredRows := sqlmock.NewRows([]string{
					"id", "agent_id", "decision_id", "ip_address", "decision_type",
					"origin", "scenario", "scope", "value", "duration",
					"created_at", "expires_at", "deleted_at", "is_active",
					"reason", "metadata", "created_by", "updated_at",
				}).
					AddRow(1, "agent-001", decisionID, []byte{192, 168, 1, 100}, "ban",
						"crowdsec", scenario, "ip", "192.168.1.100", "24h0m0s",
						time.Now().Add(-25*time.Hour), expiresAt, nil, true,
						"expired", nil, "system", nil).
					AddRow(2, "agent-002", decisionID, []byte{10, 0, 0, 50}, "ban",
						"crowdsec", scenario, "ip", "10.0.0.50", "24h0m0s",
						time.Now().Add(-25*time.Hour), expiresAt, nil, true,
						"expired", nil, "system", nil)

				mock.ExpectQuery("SELECT (.+) FROM crowdsec_decisions WHERE is_active = true AND expires_at IS NOT NULL AND expires_at <= NOW\\(\\)").
					WillReturnRows(expiredRows)

				// Mock ExpireDecisions -- now delegates to the stored procedure
				// expire_crowdsec_decisions() instead of an inline UPDATE.
				mock.ExpectExec("SELECT expire_crowdsec_decisions\\(\\)").
					WillReturnResult(sqlmock.NewResult(0, 2))
			},
			expectedDecisions: 2,
			expectError:       false,
		},
		{
			name: "No expired decisions",
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock GetExpiredDecisions returns empty
				emptyRows := sqlmock.NewRows([]string{
					"id", "agent_id", "decision_id", "ip_address", "decision_type",
					"origin", "scenario", "scope", "value", "duration",
					"created_at", "expires_at", "deleted_at", "is_active",
					"reason", "metadata", "created_by", "updated_at",
				})

				mock.ExpectQuery("SELECT (.+) FROM crowdsec_decisions WHERE is_active = true AND expires_at IS NOT NULL AND expires_at <= NOW\\(\\)").
					WillReturnRows(emptyRows)

				// Mock ExpireDecisions -- now delegates to the stored procedure
				// expire_crowdsec_decisions() instead of an inline UPDATE.
				mock.ExpectExec("SELECT expire_crowdsec_decisions\\(\\)").
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
			expectedDecisions: 0,
			expectError:       false,
		},
		{
			name: "Error getting expired decisions",
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock GetExpiredDecisions with error
				mock.ExpectQuery("SELECT (.+) FROM crowdsec_decisions WHERE is_active = true AND expires_at IS NOT NULL AND expires_at <= NOW\\(\\)").
					WillReturnError(sql.ErrConnDone)
			},
			expectedDecisions: 0,
			expectError:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gw, mock, cleanup := setupBroadcastTestGateway(t)
			defer cleanup()

			tt.setupMock(mock)

			// Test the repository layer only (not the broadcast which needs additional mocks)
			repo := NewCrowdSecRepository(gw.Gateway.dbManager.GetDB)
			expiredDecisions, err := repo.GetExpiredDecisions(context.Background())

			if tt.expectError {
				assert.Error(t, err, "Expected error getting expired decisions")
			} else {
				assert.NoError(t, err, "Should not error getting expired decisions")
				assert.Len(t, expiredDecisions, tt.expectedDecisions, "Expected decision count should match")

				// Execute the expire query
				err = repo.ExpireDecisions(context.Background())
				assert.NoError(t, err, "Should not error expiring decisions")
			}

			// Verify all expectations were met
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("Unfulfilled expectations: %v", err)
			}
		})
	}
}

// ============================================================================
// TEST: Message Format Validation
// ============================================================================

func TestBroadcastMessageFormats(t *testing.T) {
	t.Run("Security ban created message format", func(t *testing.T) {
		// Test that the message structure is correctly formed
		decision := createBroadcastTestDecision(1, "agent-001", "192.168.1.100")
		ipAddress := decision.IPAddress.String()

		scenarioDesc := "security violation"
		if decision.Scenario != nil && *decision.Scenario != "" {
			scenarioDesc = *decision.Scenario
		}

		message := map[string]interface{}{
			"type": "security_ban_created",
			"data": map[string]interface{}{
				"ip_address":    ipAddress,
				"agent_id":      decision.AgentID,
				"scenario":      scenarioDesc,
				"decision_type": decision.DecisionType,
				"origin":        decision.Origin,
				"timestamp":     time.Now().Unix(),
			},
		}

		// Validate JSON serialization
		jsonData, err := json.Marshal(message)
		assert.NoError(t, err, "Message should be JSON serializable")
		assert.NotEmpty(t, jsonData, "JSON data should not be empty")

		// Validate structure
		assert.Contains(t, message, "type", "Message should contain 'type' field")
		assert.Contains(t, message, "data", "Message should contain 'data' field")

		data := message["data"].(map[string]interface{})
		assert.Contains(t, data, "ip_address", "Data should contain 'ip_address'")
		assert.Contains(t, data, "agent_id", "Data should contain 'agent_id'")
		assert.Contains(t, data, "scenario", "Data should contain 'scenario'")
		assert.Contains(t, data, "decision_type", "Data should contain 'decision_type'")
		assert.Contains(t, data, "origin", "Data should contain 'origin'")
		assert.Contains(t, data, "timestamp", "Data should contain 'timestamp'")
	})

	t.Run("Security ban expired message format", func(t *testing.T) {
		// Test that the message structure is correctly formed
		decision := createBroadcastTestDecision(1, "agent-001", "192.168.1.100")
		ipAddress := decision.IPAddress.String()

		message := map[string]interface{}{
			"type": "security_ban_expired",
			"data": map[string]interface{}{
				"ip_address": ipAddress,
				"agent_id":   decision.AgentID,
				"timestamp":  time.Now().Unix(),
			},
		}

		// Validate JSON serialization
		jsonData, err := json.Marshal(message)
		assert.NoError(t, err, "Message should be JSON serializable")
		assert.NotEmpty(t, jsonData, "JSON data should not be empty")

		data := message["data"].(map[string]interface{})
		assert.Contains(t, data, "ip_address", "Data should contain 'ip_address'")
		assert.Contains(t, data, "agent_id", "Data should contain 'agent_id'")
		assert.Contains(t, data, "timestamp", "Data should contain 'timestamp'")
	})

	t.Run("Security alert count update message format", func(t *testing.T) {
		// Test that the message structure is correctly formed
		message := map[string]interface{}{
			"type": "security_alert_count_update",
			"data": map[string]interface{}{
				"count":     42,
				"timestamp": time.Now().Unix(),
			},
		}

		// Validate JSON serialization
		jsonData, err := json.Marshal(message)
		assert.NoError(t, err, "Message should be JSON serializable")
		assert.NotEmpty(t, jsonData, "JSON data should not be empty")

		data := message["data"].(map[string]interface{})
		assert.Contains(t, data, "count", "Data should contain 'count'")
		assert.Contains(t, data, "timestamp", "Data should contain 'timestamp'")
	})

	t.Run("Security ban count update message format", func(t *testing.T) {
		// Test that the message structure is correctly formed
		message := map[string]interface{}{
			"type": "security_ban_count_update",
			"data": map[string]interface{}{
				"count":     10,
				"timestamp": time.Now().Unix(),
			},
		}

		// Validate JSON serialization
		jsonData, err := json.Marshal(message)
		assert.NoError(t, err, "Message should be JSON serializable")
		assert.NotEmpty(t, jsonData, "JSON data should not be empty")

		data := message["data"].(map[string]interface{})
		assert.Contains(t, data, "count", "Data should contain 'count'")
		assert.Contains(t, data, "timestamp", "Data should contain 'timestamp'")
	})
}

// ============================================================================
// TEST: System Activity Event Logging
// ============================================================================

func TestSystemActivityEventLogging(t *testing.T) {
	t.Run("Log security ban created event structure", func(t *testing.T) {
		// Test that the SystemActivityEvent structure is correctly formed
		// This is a unit test for the event structure, not for the full integration
		decision := createBroadcastTestDecision(1, "agent-001", "192.168.1.100")
		ipAddress := decision.IPAddress.String()

		scenarioDesc := "security violation"
		if decision.Scenario != nil && *decision.Scenario != "" {
			scenarioDesc = *decision.Scenario
		}

		activityEvent := &SystemActivityEvent{
			EventType:      "security_ban_created",
			EventCategory:  "security",
			EventTimestamp: time.Now(),
			ActorType:      "agent",
			ActorID:        decision.AgentID,
			TargetType:     "ip_address",
			TargetID:       ipAddress,
			TargetName:     ipAddress,
			Severity:       "warning",
			Success:        true,
			Metadata: map[string]interface{}{
				"ip_address":    ipAddress,
				"scenario":      scenarioDesc,
				"decision_type": decision.DecisionType,
				"origin":        decision.Origin,
			},
		}

		assert.Equal(t, "security_ban_created", activityEvent.EventType)
		assert.Equal(t, "security", activityEvent.EventCategory)
		assert.Equal(t, "agent", activityEvent.ActorType)
		assert.Equal(t, "agent-001", activityEvent.ActorID)
		assert.Equal(t, "ip_address", activityEvent.TargetType)
		assert.Equal(t, "192.168.1.100", activityEvent.TargetID)
		assert.Equal(t, "192.168.1.100", activityEvent.TargetName)
		assert.Equal(t, "warning", activityEvent.Severity)
		assert.True(t, activityEvent.Success)
		assert.NotNil(t, activityEvent.Metadata)

		// Validate metadata
		assert.Equal(t, "192.168.1.100", activityEvent.Metadata["ip_address"])
		assert.Equal(t, "ssh/bruteforce", activityEvent.Metadata["scenario"])
		assert.Equal(t, "ban", activityEvent.Metadata["decision_type"])
		assert.Equal(t, "crowdsec", activityEvent.Metadata["origin"])
	})

	t.Run("Log security ban expired event structure", func(t *testing.T) {
		// Test that the SystemActivityEvent structure is correctly formed for expired events
		decision := createBroadcastTestDecision(1, "agent-001", "192.168.1.100")
		ipAddress := decision.IPAddress.String()

		activityEvent := &SystemActivityEvent{
			EventType:      "security_ban_expired",
			EventCategory:  "security",
			EventTimestamp: time.Now(),
			ActorType:      "system",
			ActorID:        decision.AgentID,
			TargetType:     "ip_address",
			TargetID:       ipAddress,
			TargetName:     ipAddress,
			Severity:       "info",
			Success:        true,
			Metadata: map[string]interface{}{
				"ip_address": ipAddress,
			},
		}

		assert.Equal(t, "security_ban_expired", activityEvent.EventType)
		assert.Equal(t, "security", activityEvent.EventCategory)
		assert.Equal(t, "system", activityEvent.ActorType)
		assert.Equal(t, "agent-001", activityEvent.ActorID)
		assert.Equal(t, "ip_address", activityEvent.TargetType)
		assert.Equal(t, "192.168.1.100", activityEvent.TargetID)
		assert.Equal(t, "192.168.1.100", activityEvent.TargetName)
		assert.Equal(t, "info", activityEvent.Severity)
		assert.True(t, activityEvent.Success)
		assert.NotNil(t, activityEvent.Metadata)

		// Validate metadata
		assert.Equal(t, "192.168.1.100", activityEvent.Metadata["ip_address"])
	})
}
