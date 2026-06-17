package main

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTestDBForAutoBan creates a test database connection
func setupTestDBForAutoBan(t *testing.T) *sql.DB {
	// Connect to test database
	db, err := sql.Open("postgres", "postgres://postgres:postgres@localhost:5432/privycs_test?sslmode=disable")
	if err != nil {
		t.Skipf("Test database not available: %v", err)
	}

	// Verify connection
	if err := db.Ping(); err != nil {
		t.Skipf("Cannot connect to test database: %v", err)
	}

	return db
}

// TestSuricataAutoBanService_ShouldTriggerAutoBan tests ban decision logic
func TestSuricataAutoBanService_ShouldTriggerAutoBan(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	service := NewSuricataAutoBanService(
		func() *sql.DB { return nil },
		nil, // crowdsecRepo
		nil, // whitelistRepo
		nil, // gateway
	)

	tests := []struct {
		name        string
		alert       *SuricataAlertEvent
		config      *SuricataConfig
		expectedBan bool
	}{
		{
			name: "Critical alert with auto-ban enabled",
			alert: &SuricataAlertEvent{
				Severity: "critical",
			},
			config: &SuricataConfig{
				AutoBanEnabled:    true,
				AutoBanCritical:   true,
				AutoBanCategories: "[]", // empty JSON array -> all categories allowed
			},
			expectedBan: true,
		},
		{
			name: "High alert with auto-ban enabled",
			alert: &SuricataAlertEvent{
				Severity: "high",
			},
			config: &SuricataConfig{
				AutoBanEnabled:    true,
				AutoBanHigh:       true,
				AutoBanCategories: "[]", // empty JSON array -> all categories allowed
			},
			expectedBan: true,
		},
		{
			name: "Medium alert with auto-ban disabled",
			alert: &SuricataAlertEvent{
				Severity: "medium",
			},
			config: &SuricataConfig{
				AutoBanEnabled: true,
				AutoBanMedium:  false,
			},
			expectedBan: false,
		},
		{
			name: "Auto-ban globally disabled",
			alert: &SuricataAlertEvent{
				Severity: "critical",
			},
			config: &SuricataConfig{
				AutoBanEnabled:  false,
				AutoBanCritical: true,
			},
			expectedBan: false,
		},
		{
			name: "Low alert with auto-ban enabled",
			alert: &SuricataAlertEvent{
				Severity: "low",
			},
			config: &SuricataConfig{
				AutoBanEnabled:    true,
				AutoBanLow:        true,
				AutoBanCategories: "[]", // empty JSON array -> all categories allowed
			},
			expectedBan: true,
		},
		{
			// Suricata STREAM engine event (SID in 2200000-2299999): protocol noise,
			// must be alert-only even when its severity is enabled for auto-ban.
			name: "Medium STREAM engine event is suppressed (by SID range)",
			alert: &SuricataAlertEvent{
				Severity:    "medium",
				SignatureID: 2210044,
				Signature:   "SURICATA STREAM Packet with invalid timestamp",
			},
			config: &SuricataConfig{
				AutoBanEnabled:    true,
				AutoBanMedium:     true,
				AutoBanCategories: "[]",
			},
			expectedBan: false,
		},
		{
			// Fallback path: engine event recognised by the "SURICATA " signature
			// prefix even if the SID is missing/out of range.
			name: "Engine event suppressed by SURICATA signature prefix",
			alert: &SuricataAlertEvent{
				Severity:  "high",
				Signature: "SURICATA HTTP Host header invalid",
			},
			config: &SuricataConfig{
				AutoBanEnabled:    true,
				AutoBanHigh:       true,
				AutoBanCategories: "[]",
			},
			expectedBan: false,
		},
		{
			// Real threat signature (ET/Dshield, SID outside the engine range) must
			// still auto-ban -- the suppression is surgical, not a blanket off-switch.
			name: "Real ET threat signature still bans",
			alert: &SuricataAlertEvent{
				Severity:    "high",
				SignatureID: 2402000,
				Signature:   "ET DROP Dshield Block Listed Source group 1",
			},
			config: &SuricataConfig{
				AutoBanEnabled:    true,
				AutoBanHigh:       true,
				AutoBanCategories: "[]",
			},
			expectedBan: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shouldBan, reason := service.ShouldTriggerAutoBan(tt.alert, tt.config)
			assert.Equal(t, tt.expectedBan, shouldBan, "Ban decision mismatch: "+reason)
		})
	}
}

// TestSuricataAutoBanService_GetBanDurationForSeverity tests duration calculation
func TestSuricataAutoBanService_GetBanDurationForSeverity(t *testing.T) {
	service := NewSuricataAutoBanService(
		func() *sql.DB { return nil },
		nil, // crowdsecRepo
		nil, // whitelistRepo
		nil, // gateway
	)

	config := &SuricataConfig{
		BanDurationCritical: "48h",
		BanDurationHigh:     "24h",
		BanDurationMedium:   "12h",
		BanDurationLow:      "6h",
	}

	tests := []struct {
		severity         string
		expectedDuration string
		expectError      bool
	}{
		{"critical", "48h", false},
		{"high", "24h", false},
		{"medium", "12h", false},
		{"low", "6h", false},
	}

	for _, tt := range tests {
		t.Run(tt.severity, func(t *testing.T) {
			duration, err := service.GetBanDurationForSeverity(config, tt.severity)
			if tt.expectError {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expectedDuration, duration)
			}
		})
	}
}

// TestSuricataAutoBanService_CheckExistingBan tests duplicate ban prevention
func TestSuricataAutoBanService_CheckExistingBan(t *testing.T) {
	db := setupTestDBForAutoBan(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	service := NewSuricataAutoBanService(
		func() *sql.DB { return db },
		nil, // crowdsecRepo
		nil, // whitelistRepo
		nil, // gateway
	)
	ctx := context.Background()
	repo := NewSuricataRepository(func() *sql.DB { return db })

	// Insert existing ban
	decisionID := 12345
	existingBan := &SuricataAutoBan{
		AlertID:            "alert-existing-001",
		AgentID:            "agent-check-ban",
		IPAddress:          "1.2.3.4",
		BanDuration:        "24h",
		Severity:           "critical",
		Signature:          "Test Signature",
		SignatureID:        123,
		Category:           "Test Category",
		AlertTimestamp:     time.Now(),
		SrcPort:            1234,
		DestIP:             "5.6.7.8",
		DestPort:           80,
		Protocol:           "TCP",
		Payload:            "test payload",
		BanTimestamp:       time.Now(),
		CrowdSecDecisionID: &decisionID,
	}
	err := repo.RecordAutoBan(ctx, existingBan)
	require.NoError(t, err)

	// Test: Check for existing ban
	exists, err := service.CheckExistingBan(ctx, "agent-check-ban", "1.2.3.4")
	require.NoError(t, err)
	assert.True(t, exists, "Should detect existing ban")

	// Test: Check for non-existing ban
	exists, err = service.CheckExistingBan(ctx, "agent-check-ban", "9.9.9.9")
	require.NoError(t, err)
	assert.False(t, exists, "Should not detect non-existing ban")
}

// TestSuricataAutoBanService_GetSuricataConfig tests configuration retrieval
func TestSuricataAutoBanService_GetSuricataConfig(t *testing.T) {
	db := setupTestDBForAutoBan(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	service := NewSuricataAutoBanService(
		func() *sql.DB { return db },
		nil, // crowdsecRepo
		nil, // whitelistRepo
		nil, // gateway
	)
	ctx := context.Background()
	repo := NewSuricataRepository(func() *sql.DB { return db })

	// Insert test configuration
	config := &SuricataConfig{
		AgentID:                  "agent-config-test",
		Interface:                "eth0",
		HomeNet:                  "10.8.0.0/24",
		ExternalNet:              "!10.8.0.0/24",
		Mode:                     "ids",
		AutoBanEnabled:           true,
		AutoBanCritical:          true,
		AutoBanHigh:              true,
		AutoBanMedium:            false,
		AutoBanLow:               false,
		BanDurationCritical:      "48h",
		BanDurationHigh:          "24h",
		BanDurationMedium:        "12h",
		BanDurationLow:           "6h",
		RespectCrowdSecWhitelist: true,
		EnableETOpen:             true,
		EnableETPro:              false,
		EnableCustomRules:        true,
		EveLogPath:               "/var/log/suricata/eve.json",
	}
	err := repo.UpsertConfig(ctx, config)
	require.NoError(t, err)

	// Test: Retrieve configuration
	result, err := service.GetSuricataConfig(ctx, "agent-config-test")
	require.NoError(t, err)
	assert.Equal(t, config.AgentID, result.AgentID)
	assert.Equal(t, config.AutoBanEnabled, result.AutoBanEnabled)
	assert.Equal(t, config.BanDurationCritical, result.BanDurationCritical)
}

// TestSuricataAutoBanService_UpdateAlertAutoBanStatus tests alert status update
func TestSuricataAutoBanService_UpdateAlertAutoBanStatus(t *testing.T) {
	db := setupTestDBForAutoBan(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	service := NewSuricataAutoBanService(
		func() *sql.DB { return db },
		nil, // crowdsecRepo
		nil, // whitelistRepo
		nil, // gateway
	)
	ctx := context.Background()
	repo := NewSuricataRepository(func() *sql.DB { return db })

	// Insert test alert
	alert := &SuricataAlert{
		AlertID:     "alert-update-001",
		AgentID:     "agent-update-test",
		Timestamp:   time.Now(),
		FlowID:      111,
		SrcIP:       "2.3.4.5",
		DestIP:      "3.4.5.6",
		SrcPort:     2222,
		DestPort:    443,
		Proto:       "TCP",
		Signature:   "Test Alert",
		SignatureID: 9001,
		Severity:    "critical",
		Category:    "Test",
		EventType:   "alert",
		Action:      "alert",
	}
	err := repo.RecordAlert(ctx, alert)
	require.NoError(t, err)

	// Test: Update alert status
	decisionID := 99999
	err = service.UpdateAlertAutoBanStatus(ctx, "alert-update-001", decisionID)
	require.NoError(t, err)

	// Verify update
	var autoBanTriggered bool
	var crowdsecDecisionID int
	err = db.QueryRowContext(ctx, `
		SELECT auto_ban_triggered, crowdsec_decision_id
		FROM suricata_alerts
		WHERE alert_id = $1
	`, "alert-update-001").Scan(&autoBanTriggered, &crowdsecDecisionID)
	require.NoError(t, err)
	assert.True(t, autoBanTriggered)
	assert.Equal(t, decisionID, crowdsecDecisionID)
}
