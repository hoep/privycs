package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"
)

// DatabaseManager handles all database operations using centralized connection pool
type DatabaseManager struct {
	connectionPool          *ConnectionPoolManager
	serverMetricsRepository *ServerMetricsRepository
	metricsWriter           *DatabaseMetricsWriter
	metricsReader           *DatabaseMetricsReader
}

// AgentSummary represents aggregated summary data from database queries
type AgentSummary struct {
	TotalAgents        int
	VPNEndpoints       int
	ConnectedClients   int
	TotalPeers         int
	WireguardEndpoints int
	OpenVPNEndpoints   int
}

// VPNAggregatedMetrics represents aggregated VPN metrics from database queries
type VPNAggregatedMetrics struct {
	BandwidthMbps    float64
	TrafficBytes     int64
	TrafficFormatted string
	AvgLatencyMs     float64
	AvgPacketLoss    float64
}

// AgentStatusInfo represents per-agent status information from database queries
type AgentStatusInfo struct {
	AgentID          string
	Status           string
	VPNEndpoints     int
	ConnectedClients int
	BandwidthMbps    float64
	TrafficFormatted string
	LastSeen         time.Time
}

// NewDatabaseManager creates a new database manager using ConnectionPoolManager
func NewDatabaseManager(connectionPool *ConnectionPoolManager) (*DatabaseManager, error) {
	if connectionPool == nil {
		return nil, fmt.Errorf("connection pool manager cannot be nil")
	}

	// Get database connection from pool for initialization
	db := connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection from pool")
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database via connection pool: %w", err)
	}

	// Initialize server metrics repository with connection pool
	serverMetricsRepo := NewServerMetricsRepository(func() *sql.DB {
		return connectionPool.GetDB()
	})

	// Ensure server metrics table exists
	if err := serverMetricsRepo.EnsureTableExists(); err != nil {
		log.Printf("WARNING: Failed to create server metrics table: %v", err)
	} else {
		log.Printf("SUCCESS: Server metrics table ready")
	}

	// Initialize modular components
	metricsWriter := NewDatabaseMetricsWriter(connectionPool)
	metricsReader := NewDatabaseMetricsReader(connectionPool)

	return &DatabaseManager{
		connectionPool:          connectionPool,
		serverMetricsRepository: serverMetricsRepo,
		metricsWriter:           metricsWriter,
		metricsReader:           metricsReader,
	}, nil
}

// WriteNetworkMetrics writes network metrics to network_metrics_timeseries table
func (dm *DatabaseManager) WriteNetworkMetrics(agentID string, metrics []GatewayMessage) error {
	return dm.metricsWriter.WriteNetworkMetrics(agentID, metrics)
}

// WriteSystemMetrics writes system metrics to system_metrics_timeseries table
func (dm *DatabaseManager) WriteSystemMetrics(agentID string, metrics []GatewayMessage) error {
	return dm.metricsWriter.WriteSystemMetrics(agentID, metrics)
}

// WriteVPNMetrics writes VPN metrics to wireguard_metrics_timeseries table
func (dm *DatabaseManager) WriteVPNMetrics(agentID string, metrics []GatewayMessage) error {
	return dm.metricsWriter.WriteVPNMetrics(agentID, metrics)
}

// WriteHealthStatus writes agent health status to agent_health_status table
func (dm *DatabaseManager) WriteHealthStatus(agentID string, metrics []GatewayMessage) error {
	return dm.metricsWriter.WriteHealthStatus(agentID, metrics)
}

// GetLatestMetrics retrieves latest metrics from database
func (dm *DatabaseManager) GetLatestMetrics(agentID string, limit int) ([]map[string]interface{}, error) {
	return dm.metricsReader.GetLatestMetrics(agentID, limit)
}

// StoreAgentLog stores agent log messages
func (dm *DatabaseManager) StoreAgentLog(agentID string, level string, message string) error {
	return dm.metricsWriter.StoreAgentLog(agentID, level, message)
}

// StorePeerTrafficMetrics stores peer traffic metrics for timestamp-based analysis
func (dm *DatabaseManager) StorePeerTrafficMetrics(
	agentID string,
	interfaceName string,
	peerPublicKey string,
	rxBytes int64,
	txBytes int64,
	connectedIP string,
	lastHandshake *time.Time,
	isConnected bool,
	timestamp time.Time,
) error {
	return dm.metricsWriter.StorePeerTrafficMetrics(agentID, interfaceName, peerPublicKey, rxBytes, txBytes, connectedIP, lastHandshake, isConnected, timestamp)
}

// Close closes the database connection pool
func (dm *DatabaseManager) Close() error {
	if dm.connectionPool != nil {
		return dm.connectionPool.Close()
	}
	return nil
}

// WriteServerMetrics writes server metrics using the new ServerMetric structure
func (dm *DatabaseManager) WriteServerMetrics(metrics []*ServerMetric) error {
	if dm.serverMetricsRepository == nil {
		return fmt.Errorf("server metrics repository not initialized")
	}

	if len(metrics) == 0 {
		return nil
	}

	if len(metrics) == 1 {
		return dm.serverMetricsRepository.Insert(metrics[0])
	}

	return dm.serverMetricsRepository.InsertBatch(metrics)
}

// GetServerMetricsHistory retrieves historical server metrics for dashboard
func (dm *DatabaseManager) GetServerMetricsHistory(serverID string, duration time.Duration) ([]*ServerMetricPoint, []*ServerMetricPoint, error) {
	if dm.serverMetricsRepository == nil {
		return nil, nil, fmt.Errorf("server metrics repository not initialized")
	}

	return dm.serverMetricsRepository.GetCPUMemoryHistory(serverID, duration, "5s")
}

// GetLatestServerMetric retrieves the latest server metric
func (dm *DatabaseManager) GetLatestServerMetric(serverID string) (*ServerMetric, error) {
	if dm.serverMetricsRepository == nil {
		return nil, fmt.Errorf("server metrics repository not initialized")
	}

	return dm.serverMetricsRepository.GetLatest(serverID)
}

// GetServerMetricTimeSeries retrieves time-series data for a specific metric
func (dm *DatabaseManager) GetServerMetricTimeSeries(serverID string, metricName string, startTime, endTime time.Time) (*ServerMetricSeries, error) {
	if dm.serverMetricsRepository == nil {
		return nil, fmt.Errorf("server metrics repository not initialized")
	}

	return dm.serverMetricsRepository.GetTimeSeries(serverID, metricName, startTime, endTime)
}

// GetAgentSummary returns aggregated count of active agents, VPN endpoints, connected clients
// with WireGuard/OpenVPN breakdown using the 2-minute active window
func (dm *DatabaseManager) GetAgentSummary() (*AgentSummary, error) {
	return dm.metricsReader.GetAgentSummary()
}

// GetVPNAggregatedMetrics returns aggregated VPN metrics across all active agents
// including total bandwidth, traffic, and average latency for the last 2 minutes
func (dm *DatabaseManager) GetVPNAggregatedMetrics() (*VPNAggregatedMetrics, error) {
	return dm.metricsReader.GetVPNAggregatedMetrics()
}

// GetAgentStatusBreakdown returns per-agent status with individual metrics
// for all agents that have been active in the last 2 minutes
func (dm *DatabaseManager) GetAgentStatusBreakdown() ([]AgentStatusInfo, error) {
	return dm.metricsReader.GetAgentStatusBreakdown()
}

// GetLastVPNMetricTime returns the timestamp of the last VPN metric entry
func (dm *DatabaseManager) GetLastVPNMetricTime() (time.Time, error) {
	return dm.metricsReader.GetLastVPNMetricTime()
}

// HealthCheck performs a database health check
func (dm *DatabaseManager) HealthCheck() bool {
	if dm.connectionPool == nil {
		return false
	}
	db := dm.connectionPool.GetDB()
	if db == nil {
		return false
	}
	return db.Ping() == nil
}

// GetDB returns the database connection from the connection pool for backward compatibility
func (dm *DatabaseManager) GetDB() *sql.DB {
	if dm.connectionPool == nil {
		return nil
	}
	return dm.connectionPool.GetDB()
}
