package main

import (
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
		name     string
		decision *CrowdSecDecision
		validate func(t *testing.T, gw *BroadcastTestGateway)
	}{
		{
			name:     "Broadcast ban with full scenario information",
			decision: createBroadcastTestDecision(1, "agent-001", "192.168.1.100"),
			validate: func(t *testing.T, gw *BroadcastTestGateway) {
				// Verify broadcast message was sent
				assert.Len(t, gw.BroadcastMessages, 1, "Expected 1 broadcast message")
				msg := gw.BroadcastMessages[0]

				// Verify message type
				assert.Equal(t, "security_ban_created", msg["type"], "Message type should be security_ban_created")

				// Verify message data
				data, ok := msg["data"].(map[string]interface{})
				assert.True(t, ok, "Message data should be a map")
				assert.Equal(t, "192.168.1.100", data["ip_address"], "IP address should match")
				assert.Equal(t, "agent-001", data["agent_id"], "Agent ID should match")
				assert.Equal(t, "ssh/bruteforce", data["scenario"], "Scenario should match")
				assert.Equal(t, "ban", data["decision_type"], "Decision type should match")
				assert.Equal(t, "crowdsec", data["origin"], "Origin should match")
				assert.NotNil(t, data["timestamp"], "Timestamp should be present")

				// Verify system activity event was logged
				assert.Len(t, gw.LoggedEvents, 1, "Expected 1 system activity event")
				event := gw.LoggedEvents[0]
				assert.Equal(t, "security_ban_created", event.EventType, "Event type should match")
				assert.Equal(t, "security", event.EventCategory, "Event category should match")
				assert.Equal(t, "agent", event.ActorType, "Actor type should be agent")
				assert.Equal(t, "agent-001", event.ActorID, "Actor ID should match")
				assert.Equal(t, "ip_address", event.TargetType, "Target type should be ip_address")
				assert.Equal(t, "192.168.1.100", event.TargetID, "Target ID should match")
				assert.Equal(t, "warning", event.Severity, "Severity should be warning")
				assert.True(t, event.Success, "Success should be true")
			},
		},
		{
			name: "Broadcast ban without scenario (uses default)",
			decision: func() *CrowdSecDecision {
				d := createBroadcastTestDecision(2, "agent-002", "10.0.0.50")
				d.Scenario = nil
				return d
			}(),
			validate: func(t *testing.T, gw *BroadcastTestGateway) {
				assert.Len(t, gw.BroadcastMessages, 1)
				msg := gw.BroadcastMessages[0]
				data := msg["data"].(map[string]interface{})
				assert.Equal(t, "security violation", data["scenario"], "Should use default scenario")
			},
		},
		{
			name: "Broadcast ban with empty scenario (uses default)",
			decision: func() *CrowdSecDecision {
				d := createBroadcastTestDecision(3, "agent-003", "172.16.0.10")
				emptyScenario := ""
				d.Scenario = &emptyScenario
				return d
			}(),
			validate: func(t *testing.T, gw *BroadcastTestGateway) {
				assert.Len(t, gw.BroadcastMessages, 1)
				msg := gw.BroadcastMessages[0]
				data := msg["data"].(map[string]interface{})
				assert.Equal(t, "security violation", data["scenario"], "Should use default scenario for empty string")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gw, _, cleanup := setupBroadcastTestGateway(t)
			defer cleanup()

			gw.broadcastSecurityBanCreated(tt.decision)
			tt.validate(t, gw)
		})
	}
}

// ============================================================================
// TEST: broadcastSecurityBanExpired
// ============================================================================

func TestBroadcastSecurityBanExpired(t *testing.T) {
	tests := []struct {
		name     string
		decision *CrowdSecDecision
		validate func(t *testing.T, gw *BroadcastTestGateway)
	}{
		{
			name:     "Broadcast expired ban with complete information",
			decision: createBroadcastTestDecision(1, "agent-001", "192.168.1.100"),
			validate: func(t *testing.T, gw *BroadcastTestGateway) {
				// Verify broadcast message was sent
				assert.Len(t, gw.BroadcastMessages, 1, "Expected 1 broadcast message")
				msg := gw.BroadcastMessages[0]

				// Verify message type
				assert.Equal(t, "security_ban_expired", msg["type"], "Message type should be security_ban_expired")

				// Verify message data
				data, ok := msg["data"].(map[string]interface{})
				assert.True(t, ok, "Message data should be a map")
				assert.Equal(t, "192.168.1.100", data["ip_address"], "IP address should match")
				assert.Equal(t, "agent-001", data["agent_id"], "Agent ID should match")
				assert.NotNil(t, data["timestamp"], "Timestamp should be present")

				// Verify system activity event was logged
				assert.Len(t, gw.LoggedEvents, 1, "Expected 1 system activity event")
				event := gw.LoggedEvents[0]
				assert.Equal(t, "security_ban_expired", event.EventType, "Event type should match")
				assert.Equal(t, "security", event.EventCategory, "Event category should match")
				assert.Equal(t, "system", event.ActorType, "Actor type should be system")
				assert.Equal(t, "agent-001", event.ActorID, "Actor ID should match")
				assert.Equal(t, "ip_address", event.TargetType, "Target type should be ip_address")
				assert.Equal(t, "192.168.1.100", event.TargetID, "Target ID should match")
				assert.Equal(t, "info", event.Severity, "Severity should be info")
				assert.True(t, event.Success, "Success should be true")

				// Verify metadata contains IP address
				assert.NotNil(t, event.Metadata, "Metadata should not be nil")
				assert.Equal(t, "192.168.1.100", event.Metadata["ip_address"], "Metadata should contain IP address")
			},
		},
		{
			name: "Broadcast expired ban with different IP",
			decision: func() *CrowdSecDecision {
				return createBroadcastTestDecision(2, "agent-002", "10.20.30.40")
			}(),
			validate: func(t *testing.T, gw *BroadcastTestGateway) {
				assert.Len(t, gw.BroadcastMessages, 1)
				msg := gw.BroadcastMessages[0]
				data := msg["data"].(map[string]interface{})
				assert.Equal(t, "10.20.30.40", data["ip_address"], "IP address should match")
				assert.Equal(t, "agent-002", data["agent_id"], "Agent ID should match")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gw, _, cleanup := setupBroadcastTestGateway(t)
			defer cleanup()

			gw.broadcastSecurityBanExpired(tt.decision)
			tt.validate(t, gw)
		})
	}
}

// ============================================================================
// TEST: broadcastSecurityAlertCount
// ============================================================================

func TestBroadcastSecurityAlertCount(t *testing.T) {
	tests := []struct {
		name          string
		setupMock     func(mock sqlmock.Sqlmock)
		expectedCount int
		expectError   bool
	}{
		{
			name: "Broadcast alert count with multiple agents and recent alerts",
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock agent query
				agentRows := sqlmock.NewRows([]string{"agent_id"}).
					AddRow("agent-001").
					AddRow("agent-002")
				mock.ExpectQuery("SELECT agent_id FROM agent_configurations WHERE status = 'active'").
					WillReturnRows(agentRows)

				// Mock alerts for agent-001 (2 recent alerts within last hour)
				twoHoursAgo := time.Now().Add(-2 * time.Hour)

				alertRows1 := sqlmock.NewRows([]string{
					"id", "agent_id", "alert_id", "scenario", "message", "ip_address",
					"events_count", "capacity", "leakspeed", "simulated", "created_at",
					"starts_at", "stops_at", "metadata", "decisions",
				}).
					AddRow(1, "agent-001", "alert-1", "ssh/bruteforce", "SSH attack", "192.168.1.100", 10, 5, "10s", false, time.Now().Add(-30*time.Minute), nil, nil, nil, nil).
					AddRow(2, "agent-001", "alert-2", "http/scan", "HTTP scan", "192.168.1.101", 5, 5, "10s", false, time.Now().Add(-45*time.Minute), nil, nil, nil, nil).
					AddRow(3, "agent-001", "alert-3", "http/exploit", "Exploit attempt", "192.168.1.102", 3, 5, "10s", false, twoHoursAgo, nil, nil, nil, nil)

				mock.ExpectQuery("SELECT (.+) FROM crowdsec_alerts WHERE agent_id = \\$1 ORDER BY created_at DESC LIMIT \\$2").
					WithArgs("agent-001", 100).
					WillReturnRows(alertRows1)

				// Mock alerts for agent-002 (1 recent alert)
				alertRows2 := sqlmock.NewRows([]string{
					"id", "agent_id", "alert_id", "scenario", "message", "ip_address",
					"events_count", "capacity", "leakspeed", "simulated", "created_at",
					"starts_at", "stops_at", "metadata", "decisions",
				}).
					AddRow(4, "agent-002", "alert-4", "ssh/bruteforce", "SSH attack", "10.0.0.50", 8, 5, "10s", false, time.Now().Add(-20*time.Minute), nil, nil, nil, nil)

				mock.ExpectQuery("SELECT (.+) FROM crowdsec_alerts WHERE agent_id = \\$1 ORDER BY created_at DESC LIMIT \\$2").
					WithArgs("agent-002", 100).
					WillReturnRows(alertRows2)
			},
			expectedCount: 3, // 2 from agent-001 + 1 from agent-002 (within last hour)
			expectError:   false,
		},
		{
			name: "Broadcast alert count with no active agents",
			setupMock: func(mock sqlmock.Sqlmock) {
				emptyRows := sqlmock.NewRows([]string{"agent_id"})
				mock.ExpectQuery("SELECT agent_id FROM agent_configurations WHERE status = 'active'").
					WillReturnRows(emptyRows)
			},
			expectedCount: 0,
			expectError:   false,
		},
		{
			name: "Broadcast alert count with agent query error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT agent_id FROM agent_configurations WHERE status = 'active'").
					WillReturnError(sql.ErrConnDone)
			},
			expectedCount: 0,
			expectError:   true,
		},
		{
			name: "Broadcast alert count with all old alerts",
			setupMock: func(mock sqlmock.Sqlmock) {
				agentRows := sqlmock.NewRows([]string{"agent_id"}).
					AddRow("agent-001")
				mock.ExpectQuery("SELECT agent_id FROM agent_configurations WHERE status = 'active'").
					WillReturnRows(agentRows)

				// All alerts are older than 1 hour
				twoHoursAgo := time.Now().Add(-2 * time.Hour)
				alertRows := sqlmock.NewRows([]string{
					"id", "agent_id", "alert_id", "scenario", "message", "ip_address",
					"events_count", "capacity", "leakspeed", "simulated", "created_at",
					"starts_at", "stops_at", "metadata", "decisions",
				}).
					AddRow(1, "agent-001", "alert-1", "ssh/bruteforce", "SSH attack", "192.168.1.100", 10, 5, "10s", false, twoHoursAgo, nil, nil, nil, nil)

				mock.ExpectQuery("SELECT (.+) FROM crowdsec_alerts WHERE agent_id = \\$1 ORDER BY created_at DESC LIMIT \\$2").
					WithArgs("agent-001", 100).
					WillReturnRows(alertRows)
			},
			expectedCount: 0,
			expectError:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gw, mock, cleanup := setupBroadcastTestGateway(t)
			defer cleanup()

			tt.setupMock(mock)

			gw.broadcastSecurityAlertCount()

			if !tt.expectError {
				// Verify broadcast message was sent (unless error expected)
				if tt.expectedCount >= 0 {
					assert.Len(t, gw.BroadcastMessages, 1, "Expected 1 broadcast message")
					msg := gw.BroadcastMessages[0]

					// Verify message type
					assert.Equal(t, "security_alert_count_update", msg["type"], "Message type should be security_alert_count_update")

					// Verify message data
					data, ok := msg["data"].(map[string]interface{})
					assert.True(t, ok, "Message data should be a map")
					assert.Equal(t, tt.expectedCount, data["count"], "Alert count should match expected")
					assert.NotNil(t, data["timestamp"], "Timestamp should be present")
				}
			} else {
				// Error case: no broadcast should occur
				assert.Len(t, gw.BroadcastMessages, 0, "No broadcast message expected on error")
			}

			// Verify all expectations were met
   if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("Unfulfilled expectations: %v", err)
			}
		})
	}
}

// ============================================================================
// TEST: broadcastActiveBansCount
// ============================================================================

func TestBroadcastActiveBansCount(t *testing.T) {
	tests := []struct {
		name          string
		setupMock     func(mock sqlmock.Sqlmock)
		expectedCount int
		expectError   bool
	}{
		{
			name: "Broadcast active bans count with multiple bans",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"count"}).AddRow(42)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM crowdsec_decisions WHERE is_active = true AND \\(expires_at IS NULL OR expires_at > NOW\\(\\)\\)").
					WillReturnRows(rows)
			},
			expectedCount: 42,
			expectError:   false,
		},
		{
			name: "Broadcast active bans count with zero bans",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"count"}).AddRow(0)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM crowdsec_decisions WHERE is_active = true AND \\(expires_at IS NULL OR expires_at > NOW\\(\\)\\)").
					WillReturnRows(rows)
			},
			expectedCount: 0,
			expectError:   false,
		},
		{
			name: "Broadcast active bans count with database error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM crowdsec_decisions WHERE is_active = true AND \\(expires_at IS NULL OR expires_at > NOW\\(\\)\\)").
					WillReturnError(sql.ErrConnDone)
			},
			expectedCount: 0,
			expectError:   true,
		},
		{
			name: "Broadcast active bans count with large number",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"count"}).AddRow(9999)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM crowdsec_decisions WHERE is_active = true AND \\(expires_at IS NULL OR expires_at > NOW\\(\\)\\)").
					WillReturnRows(rows)
			},
			expectedCount: 9999,
			expectError:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gw, mock, cleanup := setupBroadcastTestGateway(t)
			defer cleanup()

			tt.setupMock(mock)

			gw.broadcastActiveBansCount()

			if !tt.expectError {
				// Verify broadcast message was sent
				assert.Len(t, gw.BroadcastMessages, 1, "Expected 1 broadcast message")
				msg := gw.BroadcastMessages[0]

				// Verify message type
				assert.Equal(t, "security_ban_count_update", msg["type"], "Message type should be security_ban_count_update")

				// Verify message data
				data, ok := msg["data"].(map[string]interface{})
				assert.True(t, ok, "Message data should be a map")
				assert.Equal(t, tt.expectedCount, data["count"], "Ban count should match expected")
				assert.NotNil(t, data["timestamp"], "Timestamp should be present")
			} else {
				// Error case: no broadcast should occur
				assert.Len(t, gw.BroadcastMessages, 0, "No broadcast message expected on error")
			}

			// Verify all expectations were met
   if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("Unfulfilled expectations: %v", err)
			}
		})
	}
}

// ============================================================================
// TEST: ExpireDecisionsPeriodically (Integration Test)
// ============================================================================

func TestExpireDecisionsPeriodically_Integration(t *testing.T) {
	// Note: This tests the periodic expiration logic with mocked database
	// The actual time.Ticker is difficult to test without making the function more testable
	// This test validates the core logic that runs on each ticker interval

	tests := []struct {
		name              string
		setupMock         func(mock sqlmock.Sqlmock)
		expectedBroadcast int
		expectLogs        bool
	}{
		{
			name: "Expire multiple decisions and broadcast",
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

				// Mock ExpireDecisions
				mock.ExpectExec("UPDATE crowdsec_decisions SET is_active = false, deleted_at = NOW\\(\\), updated_at = NOW\\(\\) WHERE is_active = true AND expires_at IS NOT NULL AND expires_at <= NOW\\(\\)").
					WillReturnResult(sqlmock.NewResult(0, 2))

				// Mock active bans count query for broadcastActiveBansCount
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM crowdsec_decisions WHERE is_active = true AND \\(expires_at IS NULL OR expires_at > NOW\\(\\)\\)").
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(5))
			},
			expectedBroadcast: 3, // 2 expired bans + 1 active count update
			expectLogs:        true,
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

				// Mock ExpireDecisions
				mock.ExpectExec("UPDATE crowdsec_decisions SET is_active = false, deleted_at = NOW\\(\\), updated_at = NOW\\(\\) WHERE is_active = true AND expires_at IS NOT NULL AND expires_at <= NOW\\(\\)").
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
			expectedBroadcast: 0, // No broadcasts expected
			expectLogs:        false,
		},
		{
			name: "Error getting expired decisions",
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock GetExpiredDecisions with error
				mock.ExpectQuery("SELECT (.+) FROM crowdsec_decisions WHERE is_active = true AND expires_at IS NOT NULL AND expires_at <= NOW\\(\\)").
					WillReturnError(sql.ErrConnDone)

				// Mock ExpireDecisions still runs
				mock.ExpectExec("UPDATE crowdsec_decisions SET is_active = false, deleted_at = NOW\\(\\), updated_at = NOW\\(\\) WHERE is_active = true AND expires_at IS NOT NULL AND expires_at <= NOW\\(\\)").
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
			expectedBroadcast: 0,
			expectLogs:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gw, mock, cleanup := setupBroadcastTestGateway(t)
			defer cleanup()

			tt.setupMock(mock)

			// Simulate one iteration of the ticker logic
			repo := NewCrowdSecRepository(gw.dbManager.GetDB)
			expiredDecisions, err := repo.GetExpiredDecisions()
			if err == nil {
				if err := repo.ExpireDecisions(); err == nil {
					if expiredDecisions != nil && len(expiredDecisions) > 0 {
						for _, decision := range expiredDecisions {
							gw.broadcastSecurityBanExpired(&decision)
						}
						gw.broadcastActiveBansCount()
					}
				}
			}

			// Verify broadcasts
			assert.Len(t, gw.BroadcastMessages, tt.expectedBroadcast, "Expected broadcast count should match")

			// Verify system events logged
			if tt.expectLogs {
				assert.Greater(t, len(gw.LoggedEvents), 0, "Expected system events to be logged")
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
		gw, _, cleanup := setupBroadcastTestGateway(t)
		defer cleanup()

		decision := createBroadcastTestDecision(1, "agent-001", "192.168.1.100")
		gw.broadcastSecurityBanCreated(decision)

		assert.Len(t, gw.BroadcastMessages, 1)
		msg := gw.BroadcastMessages[0]

		// Validate JSON serialization
		jsonData, err := json.Marshal(msg)
		assert.NoError(t, err, "Message should be JSON serializable")
		assert.NotEmpty(t, jsonData, "JSON data should not be empty")

		// Validate structure
		assert.Contains(t, msg, "type", "Message should contain 'type' field")
		assert.Contains(t, msg, "data", "Message should contain 'data' field")

		data := msg["data"].(map[string]interface{})
		assert.Contains(t, data, "ip_address", "Data should contain 'ip_address'")
		assert.Contains(t, data, "agent_id", "Data should contain 'agent_id'")
		assert.Contains(t, data, "scenario", "Data should contain 'scenario'")
		assert.Contains(t, data, "decision_type", "Data should contain 'decision_type'")
		assert.Contains(t, data, "origin", "Data should contain 'origin'")
		assert.Contains(t, data, "timestamp", "Data should contain 'timestamp'")
	})

	t.Run("Security ban expired message format", func(t *testing.T) {
		gw, _, cleanup := setupBroadcastTestGateway(t)
		defer cleanup()

		decision := createBroadcastTestDecision(1, "agent-001", "192.168.1.100")
		gw.broadcastSecurityBanExpired(decision)

		assert.Len(t, gw.BroadcastMessages, 1)
		msg := gw.BroadcastMessages[0]

		// Validate JSON serialization
		jsonData, err := json.Marshal(msg)
		assert.NoError(t, err, "Message should be JSON serializable")
		assert.NotEmpty(t, jsonData, "JSON data should not be empty")

		data := msg["data"].(map[string]interface{})
		assert.Contains(t, data, "ip_address", "Data should contain 'ip_address'")
		assert.Contains(t, data, "agent_id", "Data should contain 'agent_id'")
		assert.Contains(t, data, "timestamp", "Data should contain 'timestamp'")
	})

	t.Run("Security alert count update message format", func(t *testing.T) {
		gw, mock, cleanup := setupBroadcastTestGateway(t)
		defer cleanup()

		agentRows := sqlmock.NewRows([]string{"agent_id"}).AddRow("agent-001")
		mock.ExpectQuery("SELECT agent_id FROM agent_configurations WHERE status = 'active'").
			WillReturnRows(agentRows)

		alertRows := sqlmock.NewRows([]string{
			"id", "agent_id", "alert_id", "scenario", "message", "ip_address",
			"events_count", "capacity", "leakspeed", "simulated", "created_at",
			"starts_at", "stops_at", "metadata", "decisions",
		}).AddRow(1, "agent-001", "alert-1", "ssh/bruteforce", "SSH attack", "192.168.1.100",
			10, 5, "10s", false, time.Now().Add(-30*time.Minute), nil, nil, nil, nil)

		mock.ExpectQuery("SELECT (.+) FROM crowdsec_alerts WHERE agent_id = \\$1 ORDER BY created_at DESC LIMIT \\$2").
			WithArgs("agent-001", 100).
			WillReturnRows(alertRows)

		gw.broadcastSecurityAlertCount()

		assert.Len(t, gw.BroadcastMessages, 1)
		msg := gw.BroadcastMessages[0]

		// Validate JSON serialization
		jsonData, err := json.Marshal(msg)
		assert.NoError(t, err, "Message should be JSON serializable")
		assert.NotEmpty(t, jsonData, "JSON data should not be empty")

		data := msg["data"].(map[string]interface{})
		assert.Contains(t, data, "count", "Data should contain 'count'")
		assert.Contains(t, data, "timestamp", "Data should contain 'timestamp'")
	})

	t.Run("Security ban count update message format", func(t *testing.T) {
		gw, mock, cleanup := setupBroadcastTestGateway(t)
		defer cleanup()

		rows := sqlmock.NewRows([]string{"count"}).AddRow(10)
		mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM crowdsec_decisions WHERE is_active = true AND \\(expires_at IS NULL OR expires_at > NOW\\(\\)\\)").
			WillReturnRows(rows)

		gw.broadcastActiveBansCount()

		assert.Len(t, gw.BroadcastMessages, 1)
		msg := gw.BroadcastMessages[0]

		// Validate JSON serialization
		jsonData, err := json.Marshal(msg)
		assert.NoError(t, err, "Message should be JSON serializable")
		assert.NotEmpty(t, jsonData, "JSON data should not be empty")

		data := msg["data"].(map[string]interface{})
		assert.Contains(t, data, "count", "Data should contain 'count'")
		assert.Contains(t, data, "timestamp", "Data should contain 'timestamp'")
	})
}

// ============================================================================
// TEST: System Activity Event Logging
// ============================================================================

func TestSystemActivityEventLogging(t *testing.T) {
	t.Run("Log security ban created event", func(t *testing.T) {
		gw, _, cleanup := setupBroadcastTestGateway(t)
		defer cleanup()

		decision := createBroadcastTestDecision(1, "agent-001", "192.168.1.100")
		gw.broadcastSecurityBanCreated(decision)

		assert.Len(t, gw.LoggedEvents, 1)
		event := gw.LoggedEvents[0]

		assert.Equal(t, "security_ban_created", event.EventType)
		assert.Equal(t, "security", event.EventCategory)
		assert.Equal(t, "agent", event.ActorType)
		assert.Equal(t, "agent-001", event.ActorID)
		assert.Equal(t, "ip_address", event.TargetType)
		assert.Equal(t, "192.168.1.100", event.TargetID)
		assert.Equal(t, "192.168.1.100", event.TargetName)
		assert.Equal(t, "warning", event.Severity)
		assert.True(t, event.Success)
		assert.NotNil(t, event.Metadata)

		// Validate metadata
		assert.Equal(t, "192.168.1.100", event.Metadata["ip_address"])
		assert.Equal(t, "ssh/bruteforce", event.Metadata["scenario"])
		assert.Equal(t, "ban", event.Metadata["decision_type"])
		assert.Equal(t, "crowdsec", event.Metadata["origin"])
	})

	t.Run("Log security ban expired event", func(t *testing.T) {
		gw, _, cleanup := setupBroadcastTestGateway(t)
		defer cleanup()

		decision := createBroadcastTestDecision(1, "agent-001", "192.168.1.100")
		gw.broadcastSecurityBanExpired(decision)

		assert.Len(t, gw.LoggedEvents, 1)
		event := gw.LoggedEvents[0]

		assert.Equal(t, "security_ban_expired", event.EventType)
		assert.Equal(t, "security", event.EventCategory)
		assert.Equal(t, "system", event.ActorType)
		assert.Equal(t, "agent-001", event.ActorID)
		assert.Equal(t, "ip_address", event.TargetType)
		assert.Equal(t, "192.168.1.100", event.TargetID)
		assert.Equal(t, "192.168.1.100", event.TargetName)
		assert.Equal(t, "info", event.Severity)
		assert.True(t, event.Success)
		assert.NotNil(t, event.Metadata)

		// Validate metadata
		assert.Equal(t, "192.168.1.100", event.Metadata["ip_address"])
	})
}
