package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// DatabaseManager handles all database operations using centralized connection pool
type DatabaseManager struct {
	connectionPool          *ConnectionPoolManager
	serverMetricsRepository *repository.ServerMetricsRepository
	metricsWriter           *DatabaseMetricsWriter
	metricsReader           *DatabaseMetricsReader
}

// AgentSummary represents aggregated summary data from database queries
type AgentSummary struct {
	TotalAgents               int
	VPNEndpoints              int
	RunningEndpoints          int // of VPNEndpoints
	ConnectedClients          int
	ConnectedPeers            int
	TotalPeers                int
	WireguardEndpoints        int
	OpenVPNEndpoints          int
	IPSecEndpoints            int // IPSec/IKEv2 interfaces count
	VPNProviderPeersConnected int
	VPNProviderPeersHealthy   int
	VPNProviderPeersTotal     int // Total number of VPN provider/exit point peers
	TotalUsers                int // Total number of user/client peers (excluding VPN providers)
	ConnectedUsers            int // Currently connected user/client peers
	TotalInterfaces           int
	// OpenVPN Client Statistics
	OpenVPNClientsConnected int // Connected OpenVPN clients (non-overlay)
	OpenVPNClientsTotal     int // Total OpenVPN clients (non-overlay)
	OpenVPNExitsConnected   int // Connected OpenVPN overlay provider clients
	OpenVPNExitsHealthy     int // Healthy OpenVPN overlay provider clients
	OpenVPNExitsTotal       int // Total OpenVPN overlay provider clients
	// IPSec Client Statistics
	IPSecConnectionsConnected int // Connected IPSec connections
	IPSecConnectionsTotal     int // Total IPSec connections
	IPSecExitsConnected       int // Connected IPSec overlay provider connections
	IPSecExitsHealthy         int // Healthy IPSec overlay provider connections
	IPSecExitsTotal           int // Total IPSec overlay provider connections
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
	serverMetricsRepo := repository.NewServerMetricsRepository(func() *sql.DB {
		return connectionPool.GetDB()
	})

	// Ensure server metrics table exists
	if err := serverMetricsRepo.EnsureTableExists(context.Background()); err != nil {
		logger.Warning("Failed to create server metrics table: %v", err)
	} else {
		logger.Info("Server metrics table ready")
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
	return dm.metricsReader.GetLatestMetrics(context.Background(), agentID, limit)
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

// StorePeerTrafficMetricsBatch stores many peer traffic metrics in one batched
// write (chunked multi-row INSERT under synchronous_commit=off).
func (dm *DatabaseManager) StorePeerTrafficMetricsBatch(agentID string, items []PeerTrafficData) error {
	return dm.metricsWriter.StorePeerTrafficMetricsBatch(agentID, items)
}

// Close closes the database connection pool
func (dm *DatabaseManager) Close() error {
	if dm.connectionPool != nil {
		return dm.connectionPool.Close()
	}
	return nil
}

// SetExitHealthChangeCallback sets the callback for VPN exit health status changes
func (dm *DatabaseManager) SetExitHealthChangeCallback(callback ExitHealthChangeCallback) {
	if dm.metricsWriter != nil {
		dm.metricsWriter.SetExitHealthChangeCallback(callback)
	}
}

// SetFragStatsCallback sets the callback for fragmentation stats updates from agents
func (dm *DatabaseManager) SetFragStatsCallback(callback func(agentID string, stats *AgentFragStats)) {
	if dm.metricsWriter != nil {
		dm.metricsWriter.SetFragStatsCallback(callback)
	}
}

// SetPeerStatusManager connects the centralized PeerStatusManager to the metrics writer
// This enables bulletproof health check handling with debouncing and batching
func (dm *DatabaseManager) SetPeerStatusManager(psm *PeerStatusManager) {
	if dm.metricsWriter != nil {
		dm.metricsWriter.SetPeerStatusManager(psm)
		logger.Info("[DatabaseManager] PeerStatusManager connected to metrics writer")
	}
}

// WriteServerMetrics writes server metrics using the new repository.ServerMetric structure
func (dm *DatabaseManager) WriteServerMetrics(metrics []*repository.ServerMetric) error {
	if dm.serverMetricsRepository == nil {
		return fmt.Errorf("server metrics repository not initialized")
	}

	if len(metrics) == 0 {
		return nil
	}

	if len(metrics) == 1 {
		return dm.serverMetricsRepository.Insert(context.Background(), metrics[0])
	}

	return dm.serverMetricsRepository.InsertBatch(context.Background(), metrics)
}

// GetServerMetricsHistory retrieves historical server metrics for dashboard
func (dm *DatabaseManager) GetServerMetricsHistory(serverID string, duration time.Duration) ([]*repository.ServerMetricPoint, []*repository.ServerMetricPoint, error) {
	if dm.serverMetricsRepository == nil {
		return nil, nil, fmt.Errorf("server metrics repository not initialized")
	}

	return dm.serverMetricsRepository.GetCPUMemoryHistory(context.Background(), serverID, duration, "5s")
}

// GetLatestServerMetric retrieves the latest server metric
func (dm *DatabaseManager) GetLatestServerMetric(serverID string) (*repository.ServerMetric, error) {
	if dm.serverMetricsRepository == nil {
		return nil, fmt.Errorf("server metrics repository not initialized")
	}

	return dm.serverMetricsRepository.GetLatest(context.Background(), serverID)
}

// GetServerMetricTimeSeries retrieves time-series data for a specific metric
func (dm *DatabaseManager) GetServerMetricTimeSeries(serverID string, metricName string, startTime, endTime time.Time) (*repository.ServerMetricSeries, error) {
	if dm.serverMetricsRepository == nil {
		return nil, fmt.Errorf("server metrics repository not initialized")
	}

	return dm.serverMetricsRepository.GetTimeSeries(context.Background(), serverID, metricName, startTime, endTime)
}

// GetAgentSummary returns aggregated count of active agents, VPN endpoints, connected clients
// with WireGuard/OpenVPN breakdown using the 2-minute active window
func (dm *DatabaseManager) GetAgentSummary() (*AgentSummary, error) {
	summary, err := dm.metricsReader.GetAgentSummary(context.Background())
	if err != nil {
		return nil, err
	}

	// Get VPN Provider Peer statistics (overlay exit points)
	vpnProviderStats, err := dm.GetVPNProviderPeerStats()
	if err != nil {
		// Log but don't fail - return summary with zero VPN provider stats
		logger.Warning("Failed to get VPN provider peer stats: %v", err)
	} else {
		summary.VPNProviderPeersConnected = vpnProviderStats.Connected
		summary.VPNProviderPeersHealthy = vpnProviderStats.Healthy
	}

	// ConnectedPeers = ConnectedClients (existing field)
	summary.ConnectedPeers = summary.ConnectedClients

	// TotalInterfaces = WG + OpenVPN + IPSec endpoints
	summary.TotalInterfaces = summary.WireguardEndpoints + summary.OpenVPNEndpoints + summary.IPSecEndpoints

	return summary, nil
}

// VPNProviderPeerStats represents statistics for VPN provider peers (overlay exit points)
type VPNProviderPeerStats struct {
	Connected int
	Healthy   int
}

// GetVPNProviderPeerStats returns statistics for VPN provider peers from overlay provider interfaces
func (dm *DatabaseManager) GetVPNProviderPeerStats() (*VPNProviderPeerStats, error) {
	var stats VPNProviderPeerStats
	err := repository.NewVPNProviderStatsSQL(dm.connectionPool.GetDB()).
		GetVPNProviderPeerStatsRow(context.Background()).Scan(
		&stats.Connected,
		&stats.Healthy,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get VPN provider peer stats: %w", err)
	}

	return &stats, nil
}

// GetVPNAggregatedMetrics returns aggregated VPN metrics across all active agents
// including total bandwidth, traffic, and average latency for the last 2 minutes
func (dm *DatabaseManager) GetVPNAggregatedMetrics() (*VPNAggregatedMetrics, error) {
	return dm.metricsReader.GetVPNAggregatedMetrics(context.Background())
}

// GetAgentStatusBreakdown returns per-agent status with individual metrics
// for all agents that have been active in the last 2 minutes
func (dm *DatabaseManager) GetAgentStatusBreakdown() ([]AgentStatusInfo, error) {
	return dm.metricsReader.GetAgentStatusBreakdown(context.Background())
}

// GetLastVPNMetricTime returns the timestamp of the last VPN metric entry
func (dm *DatabaseManager) GetLastVPNMetricTime() (time.Time, error) {
	return dm.metricsReader.GetLastVPNMetricTime(context.Background())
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

// GetDB returns the database connection from the connection pool for backward compatibility.
//
// Nil-safe on the receiver as well as on the pool. The pool check was already
// here; the receiver check was not, so a caller holding a Gateway whose
// dbManager is unset crashed with a segfault instead of taking its no-database
// path. renderCurrentErrorPage (web_access_error_pages.go:51) is the case that
// exposed it: it promises to "always return usable HTML" so a 404 is never
// served empty, and a panic is the one outcome that breaks that promise
// completely. Every caller already handles a nil *sql.DB, so answering nil is
// strictly better than dereferencing.
func (dm *DatabaseManager) GetDB() *sql.DB {
	if dm == nil || dm.connectionPool == nil {
		return nil
	}
	return dm.connectionPool.GetDB()
}
