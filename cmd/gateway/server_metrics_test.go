package main

import (
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

// TestServerMetricValidation tests the validation logic
func TestServerMetricValidation(t *testing.T) {
	tests := []struct {
		name        string
		metric      *ServerMetric
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid metric",
			metric: &ServerMetric{
				ServerID:           "test-server",
				AgentID:            "test-agent",
				CPUUsagePercent:    50.0,
				MemoryUsagePercent: 60.0,
				DiskUsagePercent:   70.0,
			},
			expectError: false,
		},
		{
			name: "empty server ID",
			metric: &ServerMetric{
				ServerID: "",
				AgentID:  "test-agent",
			},
			expectError: true,
			errorMsg:    "server_id cannot be empty",
		},
		{
			name: "empty agent ID",
			metric: &ServerMetric{
				ServerID: "test-server",
				AgentID:  "",
			},
			expectError: true,
			errorMsg:    "agent_id cannot be empty",
		},
		{
			name: "CPU usage too high",
			metric: &ServerMetric{
				ServerID:        "test-server",
				AgentID:         "test-agent",
				CPUUsagePercent: 150.0,
			},
			expectError: true,
			errorMsg:    "cpu_usage_percent must be between 0 and 100",
		},
		{
			name: "Memory usage negative",
			metric: &ServerMetric{
				ServerID:           "test-server",
				AgentID:            "test-agent",
				MemoryUsagePercent: -10.0,
			},
			expectError: true,
			errorMsg:    "memory_usage_percent must be between 0 and 100",
		},
		{
			name: "Disk usage too high",
			metric: &ServerMetric{
				ServerID:         "test-server",
				AgentID:          "test-agent",
				DiskUsagePercent: 101.0,
			},
			expectError: true,
			errorMsg:    "disk_usage_percent must be between 0 and 100",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.metric.Validate()

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
					return
				}
				if err.Error() != tt.errorMsg {
					t.Errorf("Expected error message '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

// TestServerMetricToSummary tests the summary conversion
func TestServerMetricToSummary(t *testing.T) {
	metric := &ServerMetric{
		Timestamp:            time.Now(),
		ServerID:             "test-server",
		Hostname:             "test-host",
		CPUUsagePercent:      45.5,
		MemoryUsagePercent:   67.8,
		DiskUsagePercent:     78.5,
		NetworkRXMBPerSec:    25.7,
		NetworkTXMBPerSec:    18.9,
		VPNActiveConnections: 12,
		SystemUptimeSeconds:  3600 * 24, // 1 day
		DataQualityScore:     0.95,
	}

	summary := metric.ToSummary()

	if summary.ServerID != metric.ServerID {
		t.Errorf("Expected ServerID %s, got %s", metric.ServerID, summary.ServerID)
	}

	if summary.Hostname != metric.Hostname {
		t.Errorf("Expected Hostname %s, got %s", metric.Hostname, summary.Hostname)
	}

	if summary.CPUUsagePercent != metric.CPUUsagePercent {
		t.Errorf("Expected CPUUsagePercent %f, got %f", metric.CPUUsagePercent, summary.CPUUsagePercent)
	}

	expectedNetworkTotal := metric.NetworkRXMBPerSec + metric.NetworkTXMBPerSec
	if summary.NetworkTotalMBPerSec != expectedNetworkTotal {
		t.Errorf("Expected NetworkTotalMBPerSec %f, got %f", expectedNetworkTotal, summary.NetworkTotalMBPerSec)
	}

	expectedUptimeHours := float64(metric.SystemUptimeSeconds) / 3600
	if summary.SystemUptimeHours != expectedUptimeHours {
		t.Errorf("Expected SystemUptimeHours %f, got %f", expectedUptimeHours, summary.SystemUptimeHours)
	}
}

// TestServerMetricsRepository tests database operations (integration test)
func TestServerMetricsRepository(t *testing.T) {
	// Skip if no database URL provided
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://privycs:changeme@localhost:5432/privycs?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Skipf("Database not available: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Skipf("Database not accessible: %v", err)
	}

	repo := NewServerMetricsRepository(func() *sql.DB { return db })

	// Ensure table exists
	if err := repo.EnsureTableExists(); err != nil {
		t.Fatalf("Failed to create table: %v", err)
	}

	// Test data
	testMetric := &ServerMetric{
		Timestamp:            time.Now(),
		ServerID:             "test-server-repo",
		Hostname:             "test-hostname",
		AgentID:              "test-agent-repo",
		CPUUsagePercent:      45.2,
		CPUCores:             8,
		MemoryUsagePercent:   67.8,
		MemoryTotalMB:        16384,
		MemoryUsedMB:         11102,
		MemoryAvailableMB:    5282,
		DiskUsagePercent:     78.5,
		DiskTotalGB:          500,
		DiskUsedGB:           392,
		DiskAvailableGB:      108,
		NetworkRXMBPerSec:    25.7,
		NetworkTXMBPerSec:    18.9,
		VPNActiveConnections: 12,
		CollectionSource:     "test",
		DataQualityScore:     0.95,
	}

	// Test insertion
	err = repo.Insert(testMetric)
	if err != nil {
		t.Fatalf("Failed to insert metric: %v", err)
	}

	// Test retrieval
	retrieved, err := repo.GetLatest(testMetric.ServerID)
	if err != nil {
		t.Fatalf("Failed to get latest metric: %v", err)
	}

	if retrieved.ServerID != testMetric.ServerID {
		t.Errorf("Expected ServerID %s, got %s", testMetric.ServerID, retrieved.ServerID)
	}

	if retrieved.CPUUsagePercent != testMetric.CPUUsagePercent {
		t.Errorf("Expected CPUUsagePercent %f, got %f", testMetric.CPUUsagePercent, retrieved.CPUUsagePercent)
	}

	// Test batch insertion
	batchMetrics := []*ServerMetric{
		{
			Timestamp:          time.Now().Add(-time.Minute),
			ServerID:           "test-server-batch",
			Hostname:           "batch-host",
			AgentID:            "batch-agent",
			CPUUsagePercent:    30.0,
			MemoryUsagePercent: 40.0,
			DiskUsagePercent:   50.0,
			CollectionSource:   "batch-test",
			DataQualityScore:   1.0,
		},
		{
			Timestamp:          time.Now(),
			ServerID:           "test-server-batch",
			Hostname:           "batch-host",
			AgentID:            "batch-agent",
			CPUUsagePercent:    35.0,
			MemoryUsagePercent: 45.0,
			DiskUsagePercent:   55.0,
			CollectionSource:   "batch-test",
			DataQualityScore:   1.0,
		},
	}

	err = repo.InsertBatch(batchMetrics)
	if err != nil {
		t.Fatalf("Failed to insert batch metrics: %v", err)
	}

	// Test time series retrieval
	endTime := time.Now().Add(time.Minute)
	startTime := endTime.Add(-2 * time.Minute)

	series, err := repo.GetTimeSeries("test-server-batch", MetricCPUUsage, startTime, endTime)
	if err != nil {
		t.Fatalf("Failed to get time series: %v", err)
	}

	if series.ServerID != "test-server-batch" {
		t.Errorf("Expected ServerID %s, got %s", "test-server-batch", series.ServerID)
	}

	if len(series.DataPoints) != 2 {
		t.Errorf("Expected 2 data points, got %d", len(series.DataPoints))
	}

	// Test CPU/Memory history
	cpuPoints, memoryPoints, err := repo.GetCPUMemoryHistory("test-server-batch", 2*time.Minute, "5s")
	if err != nil {
		t.Fatalf("Failed to get CPU/Memory history: %v", err)
	}

	if len(cpuPoints) != 2 {
		t.Errorf("Expected 2 CPU points, got %d", len(cpuPoints))
	}

	if len(memoryPoints) != 2 {
		t.Errorf("Expected 2 Memory points, got %d", len(memoryPoints))
	}

	// Cleanup test data
	_, err = db.Exec("DELETE FROM server_metrics_timeseries WHERE server_id LIKE 'test-server-%'")
	if err != nil {
		t.Logf("Warning: Failed to cleanup test data: %v", err)
	}
}

// TestDatabaseManagerServerMetrics tests the DatabaseManager server metrics methods
func TestDatabaseManagerServerMetrics(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://privycs:changeme@localhost:5432/privycs?sslmode=disable"
	}

	// Create database config from URL
	dbConfig, err := extractDatabaseConfigFromURL(dbURL)
	if err != nil {
		t.Skipf("Failed to parse database URL: %v", err)
	}

	// Create connection pool manager first
	connectionPool, err := NewConnectionPoolManager(*dbConfig, "")
	if err != nil {
		t.Skipf("Database not available: %v", err)
	}
	defer connectionPool.Close()

	dbManager, err := NewDatabaseManager(connectionPool)
	if err != nil {
		t.Skipf("Database not available: %v", err)
	}
	defer dbManager.Close()

	// Test server metrics write
	testMetrics := []*ServerMetric{
		{
			Timestamp:          time.Now(),
			ServerID:           "test-dm-server",
			Hostname:           "dm-test-host",
			AgentID:            "dm-test-agent",
			CPUUsagePercent:    55.5,
			MemoryUsagePercent: 77.7,
			DiskUsagePercent:   88.8,
			CollectionSource:   "database-manager-test",
			DataQualityScore:   0.99,
		},
	}

	err = dbManager.WriteServerMetrics(testMetrics)
	if err != nil {
		t.Fatalf("Failed to write server metrics: %v", err)
	}

	// Test retrieval
	latest, err := dbManager.GetLatestServerMetric("test-dm-server")
	if err != nil {
		t.Fatalf("Failed to get latest server metric: %v", err)
	}

	if latest.ServerID != "test-dm-server" {
		t.Errorf("Expected ServerID %s, got %s", "test-dm-server", latest.ServerID)
	}

	if latest.CPUUsagePercent != 55.5 {
		t.Errorf("Expected CPUUsagePercent 55.5, got %f", latest.CPUUsagePercent)
	}

	// Test time series
	endTime := time.Now().Add(time.Minute)
	startTime := endTime.Add(-time.Hour)

	series, err := dbManager.GetServerMetricTimeSeries("test-dm-server", MetricCPUUsage, startTime, endTime)
	if err != nil {
		t.Fatalf("Failed to get server metric time series: %v", err)
	}

	if series.ServerID != "test-dm-server" {
		t.Errorf("Expected ServerID %s, got %s", "test-dm-server", series.ServerID)
	}

	// Cleanup
	if dbManager.connectionPool != nil {
		db := dbManager.connectionPool.GetDB()
		if db != nil {
			_, err = db.Exec("DELETE FROM server_metrics_timeseries WHERE server_id = 'test-dm-server'")
			if err != nil {
				t.Logf("Warning: Failed to cleanup test data: %v", err)
			}
		}
	}
}

// BenchmarkServerMetricValidation benchmarks the validation performance
func BenchmarkServerMetricValidation(b *testing.B) {
	metric := &ServerMetric{
		ServerID:           "bench-server",
		AgentID:            "bench-agent",
		CPUUsagePercent:    50.0,
		MemoryUsagePercent: 60.0,
		DiskUsagePercent:   70.0,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		metric.Validate()
	}
}

// BenchmarkServerMetricToSummary benchmarks the summary conversion
func BenchmarkServerMetricToSummary(b *testing.B) {
	metric := &ServerMetric{
		Timestamp:            time.Now(),
		ServerID:             "bench-server",
		Hostname:             "bench-host",
		CPUUsagePercent:      45.5,
		MemoryUsagePercent:   67.8,
		DiskUsagePercent:     78.5,
		NetworkRXMBPerSec:    25.7,
		NetworkTXMBPerSec:    18.9,
		VPNActiveConnections: 12,
		SystemUptimeSeconds:  3600 * 24,
		DataQualityScore:     0.95,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		metric.ToSummary()
	}
}
