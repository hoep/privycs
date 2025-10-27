package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

// ============================================================================
// SECURITY METRICS REPOSITORY TESTS
// ============================================================================
//
// This file tests the SecurityMetricsRepository for database operations.
//
// COMPLIANCE: CLAUDE.md
// - 80%+ coverage requirement
// - Tests for all public methods
// - Error case testing
// - Edge case testing

func setupSecurityMetricsTestDB(t *testing.T) (*sql.DB, func()) {
	// Use test database
	connStr := "host=localhost port=5432 user=privycs password=privycs dbname=privycs_test sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		t.Skipf("Skipping database tests: %v", err)
		return nil, nil
	}

	if err := db.Ping(); err != nil {
		t.Skipf("Skipping database tests (no connection): %v", err)
		return nil, nil
	}

	// Create test tables
	_, _ = db.Exec(`DROP TABLE IF EXISTS security_metrics_common CASCADE`)
	_, _ = db.Exec(`DROP TABLE IF EXISTS security_metrics_source_specific CASCADE`)

	_, err = db.Exec(`
		CREATE TABLE security_metrics_common (
			id BIGSERIAL PRIMARY KEY,
			timestamp TIMESTAMPTZ NOT NULL,
			agent_id TEXT NOT NULL,
			source TEXT NOT NULL,
			alerts_generated INTEGER DEFAULT 0,
			events_processed_total BIGINT DEFAULT 0,
			events_processed_ok BIGINT DEFAULT 0,
			events_processed_failed BIGINT DEFAULT 0,
			processing_success_rate NUMERIC(5,2),
			memory_usage_mb INTEGER,
			cpu_usage_percent NUMERIC(5,2),
			active_threats INTEGER DEFAULT 0,
			block_decisions_total INTEGER DEFAULT 0,
			collection_duration_ms INTEGER,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			CONSTRAINT unique_common_metric UNIQUE (timestamp, agent_id, source)
		)
	`)
	if err != nil {
		t.Fatalf("Failed to create test table: %v", err)
	}

	_, err = db.Exec(`
		CREATE TABLE security_metrics_source_specific (
			id BIGSERIAL PRIMARY KEY,
			timestamp TIMESTAMPTZ NOT NULL,
			agent_id TEXT NOT NULL,
			source TEXT NOT NULL,
			metrics_data JSONB NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			CONSTRAINT unique_source_metric UNIQUE (timestamp, agent_id, source)
		)
	`)
	if err != nil {
		t.Fatalf("Failed to create test table: %v", err)
	}

	cleanup := func() {
		_, _ = db.Exec(`DROP TABLE IF EXISTS security_metrics_common CASCADE`)
		_, _ = db.Exec(`DROP TABLE IF EXISTS security_metrics_source_specific CASCADE`)
		_ = db.Close()
	}

	return db, cleanup
}

func TestStoreCommonMetrics(t *testing.T) {
	db, cleanup := setupSecurityMetricsTestDB(t)
	if db == nil {
		return
	}
	defer cleanup()

	repo := NewSecurityMetricsRepository(func() *sql.DB { return db })

	metrics := &SecurityMetricsCommon{
		Timestamp:             time.Now().Truncate(time.Second),
		AgentID:               "test-agent-1",
		Source:                "crowdsec",
		AlertsGenerated:       42,
		EventsProcessedTotal:  10000,
		EventsProcessedOK:     9500,
		EventsProcessedFailed: 500,
		ProcessingSuccessRate: 95.0,
		MemoryUsageMB:         256,
		CPUUsagePercent:       15.5,
		ActiveThreats:         5,
		BlockDecisionsTotal:   10,
		CollectionDurationMS:  150,
	}

	ctx := context.Background()
	err := repo.StoreCommonMetrics(ctx, metrics)
	if err != nil {
		t.Fatalf("StoreCommonMetrics failed: %v", err)
	}

	// Verify stored data
	retrieved, err := repo.GetLatestCommonMetrics(ctx, "test-agent-1", "crowdsec")
	if err != nil {
		t.Fatalf("GetLatestCommonMetrics failed: %v", err)
	}

	if retrieved == nil {
		t.Fatal("Expected metrics to be retrieved, got nil")
	}

	if retrieved.AlertsGenerated != 42 {
		t.Errorf("Expected alerts_generated=42, got %d", retrieved.AlertsGenerated)
	}
	if retrieved.ProcessingSuccessRate != 95.0 {
		t.Errorf("Expected processing_success_rate=95.0, got %f", retrieved.ProcessingSuccessRate)
	}
}

func TestStoreCommonMetrics_NilMetrics(t *testing.T) {
	db, cleanup := setupSecurityMetricsTestDB(t)
	if db == nil {
		return
	}
	defer cleanup()

	repo := NewSecurityMetricsRepository(func() *sql.DB { return db })

	ctx := context.Background()
	err := repo.StoreCommonMetrics(ctx, nil)
	if err == nil {
		t.Fatal("Expected error for nil metrics, got nil")
	}
}

func TestStoreCommonMetrics_MissingAgentID(t *testing.T) {
	db, cleanup := setupSecurityMetricsTestDB(t)
	if db == nil {
		return
	}
	defer cleanup()

	repo := NewSecurityMetricsRepository(func() *sql.DB { return db })

	metrics := &SecurityMetricsCommon{
		Timestamp: time.Now(),
		Source:    "crowdsec",
	}

	ctx := context.Background()
	err := repo.StoreCommonMetrics(ctx, metrics)
	if err == nil {
		t.Fatal("Expected error for missing agent_id, got nil")
	}
}

func TestStoreSourceSpecificMetrics(t *testing.T) {
	db, cleanup := setupSecurityMetricsTestDB(t)
	if db == nil {
		return
	}
	defer cleanup()

	repo := NewSecurityMetricsRepository(func() *sql.DB { return db })

	metricsData := json.RawMessage(`{"cs_buckets": 15, "cs_bucket_overflowed_total": 42}`)

	ctx := context.Background()
	err := repo.StoreSourceSpecificMetrics(
		ctx,
		time.Now().Truncate(time.Second),
		"test-agent-1",
		"crowdsec",
		metricsData,
	)
	if err != nil {
		t.Fatalf("StoreSourceSpecificMetrics failed: %v", err)
	}
}

func TestGetCommonMetricsHistory(t *testing.T) {
	db, cleanup := setupSecurityMetricsTestDB(t)
	if db == nil {
		return
	}
	defer cleanup()

	repo := NewSecurityMetricsRepository(func() *sql.DB { return db })

	now := time.Now().Truncate(time.Second)

	// Store 3 metrics at different times
	for i := 0; i < 3; i++ {
		metrics := &SecurityMetricsCommon{
			Timestamp:            now.Add(time.Duration(i) * time.Minute),
			AgentID:              "test-agent-1",
			Source:               "crowdsec",
			AlertsGenerated:      i * 10,
			EventsProcessedTotal: int64(i * 1000),
		}

		ctx := context.Background()
		err := repo.StoreCommonMetrics(ctx, metrics)
		if err != nil {
			t.Fatalf("StoreCommonMetrics failed: %v", err)
		}
	}

	// Query history
	ctx := context.Background()
	history, err := repo.GetCommonMetricsHistory(
		ctx,
		"test-agent-1",
		"crowdsec",
		now.Add(-1*time.Hour),
		now.Add(1*time.Hour),
	)
	if err != nil {
		t.Fatalf("GetCommonMetricsHistory failed: %v", err)
	}

	if len(history) != 3 {
		t.Errorf("Expected 3 metrics, got %d", len(history))
	}

	// Verify ordering (ASC by timestamp)
	if history[0].AlertsGenerated != 0 {
		t.Errorf("Expected first metric alerts=0, got %d", history[0].AlertsGenerated)
	}
	if history[2].AlertsGenerated != 20 {
		t.Errorf("Expected last metric alerts=20, got %d", history[2].AlertsGenerated)
	}
}

func TestGetLatestCommonMetrics_NotFound(t *testing.T) {
	db, cleanup := setupSecurityMetricsTestDB(t)
	if db == nil {
		return
	}
	defer cleanup()

	repo := NewSecurityMetricsRepository(func() *sql.DB { return db })

	ctx := context.Background()
	metrics, err := repo.GetLatestCommonMetrics(ctx, "non-existent-agent", "crowdsec")
	if err != nil {
		t.Fatalf("Expected nil error for not found, got: %v", err)
	}
	if metrics != nil {
		t.Errorf("Expected nil metrics for not found, got: %+v", metrics)
	}
}

func TestGetSourceSpecificMetrics(t *testing.T) {
	db, cleanup := setupSecurityMetricsTestDB(t)
	if db == nil {
		return
	}
	defer cleanup()

	repo := NewSecurityMetricsRepository(func() *sql.DB { return db })

	now := time.Now().Truncate(time.Second)
	metricsData := json.RawMessage(`{"test": "data"}`)

	ctx := context.Background()
	err := repo.StoreSourceSpecificMetrics(ctx, now, "test-agent-1", "suricata", metricsData)
	if err != nil {
		t.Fatalf("StoreSourceSpecificMetrics failed: %v", err)
	}

	// Retrieve
	results, err := repo.GetSourceSpecificMetrics(
		ctx,
		"test-agent-1",
		"suricata",
		now.Add(-1*time.Hour),
		now.Add(1*time.Hour),
	)
	if err != nil {
		t.Fatalf("GetSourceSpecificMetrics failed: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}

	if string(results[0].MetricsData) != `{"test": "data"}` {
		t.Errorf("Expected metrics_data to match, got: %s", results[0].MetricsData)
	}
}
