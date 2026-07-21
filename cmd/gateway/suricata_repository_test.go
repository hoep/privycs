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

// setupSuricataTestDB creates a test database connection for integration tests
// In production, use a dedicated test database or mock
func setupSuricataTestDB(t *testing.T) *sql.DB {
	// Connect to test database
	// NOTE: Requires PostgreSQL with TimescaleDB extension installed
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

// TestSuricataRepository_RecordStatus tests persisting status snapshots
func TestSuricataRepository_RecordStatus(t *testing.T) {
	db := setupSuricataTestDB(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	repo := NewSuricataRepository(func() *sql.DB { return db })
	ctx := context.Background()

	status := &SuricataStatus{
		AgentID:          "test-agent-123",
		Installed:        true,
		ServiceRunning:   true,
		Version:          "7.0.0",
		Interface:        "eth0",
		HomeNet:          "10.8.0.0/24",
		Mode:             "ids",
		PacketsPerSecond: 1000,
		DropRate:         0.5,
		CPUUsage:         15.3,
		MemoryUsageMB:    512,
		RulesLoaded:      25000,
		RulesEnabled:     24500,
		AlertsCritical:   5,
		AlertsHigh:       12,
		AlertsMedium:     45,
		AlertsLow:        120,
		Timestamp:        time.Now(),
	}

	err := repo.RecordStatus(ctx, status)
	require.NoError(t, err)

	// Verify insertion by querying back
	var count int
	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM suricata_status WHERE agent_id = $1
	`, status.AgentID).Scan(&count)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, count, 1)
}

// TestSuricataRepository_GetLatestStatus tests retrieving the latest status
func TestSuricataRepository_GetLatestStatus(t *testing.T) {
	db := setupSuricataTestDB(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	repo := NewSuricataRepository(func() *sql.DB { return db })
	ctx := context.Background()

	// Insert test status
	status := &SuricataStatus{
		AgentID:          "test-agent-456",
		Installed:        true,
		ServiceRunning:   true,
		Version:          "7.0.0",
		Interface:        "wg0",
		HomeNet:          "10.8.0.0/24",
		Mode:             "ips",
		PacketsPerSecond: 2000,
		DropRate:         0.3,
		CPUUsage:         22.5,
		MemoryUsageMB:    768,
		RulesLoaded:      30000,
		RulesEnabled:     29000,
		AlertsCritical:   2,
		AlertsHigh:       8,
		AlertsMedium:     25,
		AlertsLow:        80,
		Timestamp:        time.Now(),
	}

	err := repo.RecordStatus(ctx, status)
	require.NoError(t, err)

	// Retrieve latest status
	result, err := repo.GetLatestStatus(ctx, "test-agent-456")
	require.NoError(t, err)
	assert.Equal(t, status.AgentID, result.AgentID)
	assert.Equal(t, status.Installed, result.Installed)
	assert.Equal(t, status.Version, result.Version)
}

// TestSuricataRepository_RecordAlert tests persisting alert events
func TestSuricataRepository_RecordAlert(t *testing.T) {
	db := setupSuricataTestDB(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	repo := NewSuricataRepository(func() *sql.DB { return db })
	ctx := context.Background()

	alert := &SuricataAlert{
		AlertID:       "alert-test-789",
		AgentID:       "test-agent-123",
		Timestamp:     time.Now(),
		FlowID:        123456789,
		InIface:       "eth0",
		EventType:     "alert",
		SrcIP:         "192.168.1.100",
		SrcPort:       54321,
		DestIP:        "10.0.0.50",
		DestPort:      80,
		Proto:         "TCP",
		Signature:     "ET MALWARE Suspicious HTTP Request",
		SignatureID:   2012345,
		Gid:           1,
		Rev:           5,
		Category:      "Malware Command and Control Activity Detected",
		Severity:      "critical",
		Action:        "alert",
		HTTPHostname:  "malicious.example.com",
		HTTPURL:       "/malware/payload.exe",
		HTTPMethod:    "GET",
		HTTPUserAgent: "BadBot/1.0",
		HTTPStatus:    200,
		Metadata:      `{"additional":"data"}`,
	}

	err := repo.RecordAlert(ctx, alert)
	require.NoError(t, err)

	// Verify insertion
	var count int
	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM suricata_alerts WHERE alert_id = $1
	`, alert.AlertID).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

// TestSuricataRepository_GetAlerts tests querying alerts with filters
func TestSuricataRepository_GetAlerts(t *testing.T) {
	db := setupSuricataTestDB(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	repo := NewSuricataRepository(func() *sql.DB { return db })
	ctx := context.Background()

	// Insert test alerts
	alert1 := &SuricataAlert{
		AlertID:     "alert-filter-1",
		AgentID:     "agent-filter-test",
		Timestamp:   time.Now(),
		FlowID:      111,
		SrcIP:       "1.1.1.1",
		DestIP:      "2.2.2.2",
		SrcPort:     1234,
		DestPort:    80,
		Proto:       "TCP",
		Signature:   "Test Critical Alert",
		SignatureID: 1001,
		Severity:    "critical",
		Category:    "Test Category",
		EventType:   "alert",
		Action:      "alert",
	}

	alert2 := &SuricataAlert{
		AlertID:     "alert-filter-2",
		AgentID:     "agent-filter-test",
		Timestamp:   time.Now(),
		FlowID:      222,
		SrcIP:       "3.3.3.3",
		DestIP:      "4.4.4.4",
		SrcPort:     5678,
		DestPort:    443,
		Proto:       "TCP",
		Signature:   "Test High Alert",
		SignatureID: 1002,
		Severity:    "high",
		Category:    "Test Category",
		EventType:   "alert",
		Action:      "alert",
	}

	err := repo.RecordAlert(ctx, alert1)
	require.NoError(t, err)
	err = repo.RecordAlert(ctx, alert2)
	require.NoError(t, err)

	// Test query with filters
	filters := &AlertFilters{
		Severity: "critical",
		Limit:    10,
	}

	results, err := repo.GetAlerts(ctx, "agent-filter-test", filters)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(results), 1)

	// Verify critical alert is in results
	foundCritical := false
	for _, alert := range results {
		if alert.Severity == "critical" {
			foundCritical = true
			break
		}
	}
	assert.True(t, foundCritical, "Critical alert should be in filtered results")
}

// TestSuricataRepository_UpdateAlertAutoBan tests marking alerts as auto-banned
func TestSuricataRepository_UpdateAlertAutoBan(t *testing.T) {
	db := setupSuricataTestDB(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	repo := NewSuricataRepository(func() *sql.DB { return db })
	ctx := context.Background()

	// Insert test alert
	alert := &SuricataAlert{
		AlertID:     "alert-autoban-test",
		AgentID:     "test-agent-autoban",
		Timestamp:   time.Now(),
		FlowID:      999,
		SrcIP:       "5.5.5.5",
		DestIP:      "6.6.6.6",
		SrcPort:     9999,
		DestPort:    22,
		Proto:       "TCP",
		Signature:   "Test SSH Brute Force",
		SignatureID: 2002,
		Severity:    "critical",
		Category:    "Brute Force",
		EventType:   "alert",
		Action:      "alert",
	}

	err := repo.RecordAlert(ctx, alert)
	require.NoError(t, err)

	// Update with auto-ban
	decisionID := 12345
	err = repo.UpdateAlertAutoBan(ctx, alert.AlertID, decisionID)
	require.NoError(t, err)

	// Verify update
	var autoBanTriggered bool
	var crowdsecDecisionID int
	err = db.QueryRowContext(ctx, `
		SELECT auto_ban_triggered, crowdsec_decision_id
		FROM suricata_alerts
		WHERE alert_id = $1
	`, alert.AlertID).Scan(&autoBanTriggered, &crowdsecDecisionID)
	require.NoError(t, err)
	assert.True(t, autoBanTriggered)
	assert.Equal(t, decisionID, crowdsecDecisionID)
}

// TestSuricataRepository_RecordAutoBan tests persisting auto-ban audit records
func TestSuricataRepository_RecordAutoBan(t *testing.T) {
	db := setupSuricataTestDB(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	repo := NewSuricataRepository(func() *sql.DB { return db })
	ctx := context.Background()

	decisionID1 := 54321
	ban := &SuricataAutoBan{
		AlertID:            "alert-ban-001",
		AgentID:            "test-agent-ban",
		IPAddress:          "7.7.7.7",
		BanDuration:        "48h",
		Severity:           "critical",
		Signature:          "Test Malware Detection",
		SignatureID:        3001,
		Category:           "Malware",
		AlertTimestamp:     time.Now(),
		SrcPort:            8080,
		DestIP:             "8.8.8.8",
		DestPort:           443,
		Protocol:           "TCP",
		Payload:            "malicious payload data",
		BanTimestamp:       time.Now(),
		CrowdSecDecisionID: &decisionID1,
	}

	err := repo.RecordAutoBan(ctx, ban)
	require.NoError(t, err)

	// Verify insertion
	var count int
	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM suricata_auto_bans WHERE alert_id = $1
	`, ban.AlertID).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

// TestSuricataRepository_GetAutoBans tests retrieving auto-ban history
func TestSuricataRepository_GetAutoBans(t *testing.T) {
	db := setupSuricataTestDB(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	repo := NewSuricataRepository(func() *sql.DB { return db })
	ctx := context.Background()

	// Insert test ban
	decisionID2 := 67890
	ban := &SuricataAutoBan{
		AlertID:            "alert-ban-002",
		AgentID:            "test-agent-history",
		IPAddress:          "9.9.9.9",
		BanDuration:        "24h",
		Severity:           "high",
		Signature:          "Test Scanning Activity",
		SignatureID:        3002,
		Category:           "Recon",
		AlertTimestamp:     time.Now(),
		SrcPort:            22222,
		DestIP:             "10.10.10.10",
		DestPort:           22,
		Protocol:           "TCP",
		Payload:            "scan payload",
		BanTimestamp:       time.Now(),
		CrowdSecDecisionID: &decisionID2,
	}

	err := repo.RecordAutoBan(ctx, ban)
	require.NoError(t, err)

	// Retrieve bans
	results, err := repo.GetAutoBans(ctx, "test-agent-history", 10)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(results), 1)
}

// TestSuricataRepository_UpsertConfig tests configuration upsert
func TestSuricataRepository_UpsertConfig(t *testing.T) {
	db := setupSuricataTestDB(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	repo := NewSuricataRepository(func() *sql.DB { return db })
	ctx := context.Background()

	config := &SuricataConfig{
		AgentID:                  "test-agent-config",
		Interface:                "eth0",
		HomeNet:                  "10.8.0.0/24",
		ExternalNet:              "!10.8.0.0/24",
		Mode:                     "ids",
		Threads:                  4,
		RingSize:                 4096,
		UseMmap:                  true,
		AutoBanEnabled:           true,
		AutoBanCritical:          true,
		AutoBanHigh:              true,
		AutoBanMedium:            false,
		AutoBanLow:               false,
		BanDurationCritical:      "48h",
		BanDurationHigh:          "24h",
		BanDurationMedium:        "12h",
		BanDurationLow:           "6h",
		AutoBanCategories:        `["malware","botnet"]`,
		RespectCrowdSecWhitelist: true,
		EnableETOpen:             true,
		EnableETPro:              false,
		EnableCustomRules:        true,
		EveLogPath:               "/var/log/suricata/eve.json",
	}

	err := repo.UpsertConfig(ctx, config)
	require.NoError(t, err)

	// Verify insertion
	result, err := repo.GetConfig(ctx, "test-agent-config")
	require.NoError(t, err)
	assert.Equal(t, config.Interface, result.Interface)
	assert.Equal(t, config.AutoBanEnabled, result.AutoBanEnabled)
}

// TestSuricataRepository_GetStatistics tests statistics aggregation
func TestSuricataRepository_GetStatistics(t *testing.T) {
	db := setupSuricataTestDB(t)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	repo := NewSuricataRepository(func() *sql.DB { return db })
	ctx := context.Background()

	// Get statistics (may be empty for new test agent)
	stats, err := repo.GetStatistics(ctx, "test-agent-stats", "24h")
	require.NoError(t, err)
	assert.NotNil(t, stats)
	assert.GreaterOrEqual(t, stats.TotalAlerts, int64(0))
}

// The mapping is what keeps an accepted token from reaching PostgreSQL as
// invalid interval syntax: "all" is a valid request meaning "no bound", and
// emitting INTERVAL 'all' for it would fail the query outright.
func TestSuricataTimeRangeInterval(t *testing.T) {
	bounded := map[string]string{
		"1h": "1h", "24h": "24h", "7d": "7d", "30d": "30d", "1y": "1y",
	}
	for token, want := range bounded {
		got, ok := suricataTimeRangeInterval(token)
		if !ok {
			t.Errorf("suricataTimeRangeInterval(%q): expected a time bound", token)
			continue
		}
		// Byte-identical to the literal these queries emitted before the mapping
		// existed -- the sqlmock expectations in this package pin that text.
		if got != want {
			t.Errorf("suricataTimeRangeInterval(%q) = %q, want %q", token, got, want)
		}
	}
	for _, token := range []string{"", "all", "nonsense"} {
		if _, ok := suricataTimeRangeInterval(token); ok {
			t.Errorf("suricataTimeRangeInterval(%q): expected no time bound", token)
		}
	}
}
