package entities

import (
	"encoding/json"
	"time"
)

// ServerMetric represents a single real-time server metric entry
// Optimized for dashboard visualization and time-series storage
type ServerMetric struct {
	// Primary identifiers
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
	ServerID  string    `json:"server_id" db:"server_id"`
	Hostname  string    `json:"hostname" db:"hostname"`
	AgentID   string    `json:"agent_id" db:"agent_id"`

	// CPU Metrics
	CPUUsagePercent float64 `json:"cpu_usage_percent" db:"cpu_usage_percent"`
	CPUCores        int     `json:"cpu_cores" db:"cpu_cores"`
	CPULoadAvg1m    float64 `json:"cpu_load_avg_1m" db:"cpu_load_avg_1m"`
	CPULoadAvg5m    float64 `json:"cpu_load_avg_5m" db:"cpu_load_avg_5m"`
	CPULoadAvg15m   float64 `json:"cpu_load_avg_15m" db:"cpu_load_avg_15m"`

	// Memory Metrics (in MB for dashboard display)
	MemoryUsagePercent float64 `json:"memory_usage_percent" db:"memory_usage_percent"`
	MemoryTotalMB      int64   `json:"memory_total_mb" db:"memory_total_mb"`
	MemoryUsedMB       int64   `json:"memory_used_mb" db:"memory_used_mb"`
	MemoryAvailableMB  int64   `json:"memory_available_mb" db:"memory_available_mb"`
	MemoryFreeMB       int64   `json:"memory_free_mb" db:"memory_free_mb"`
	MemoryCachedMB     int64   `json:"memory_cached_mb" db:"memory_cached_mb"`
	MemoryBuffersMB    int64   `json:"memory_buffers_mb" db:"memory_buffers_mb"`

	// Disk Metrics (in GB for dashboard display)
	DiskUsagePercent    float64 `json:"disk_usage_percent" db:"disk_usage_percent"`
	DiskTotalGB         int64   `json:"disk_total_gb" db:"disk_total_gb"`
	DiskUsedGB          int64   `json:"disk_used_gb" db:"disk_used_gb"`
	DiskAvailableGB     int64   `json:"disk_available_gb" db:"disk_available_gb"`
	DiskIOReadMBPerSec  float64 `json:"disk_io_read_mb_per_sec" db:"disk_io_read_mb_per_sec"`
	DiskIOWriteMBPerSec float64 `json:"disk_io_write_mb_per_sec" db:"disk_io_write_mb_per_sec"`

	// Network Metrics
	NetworkRXMBPerSec             float64 `json:"network_rx_mb_per_sec" db:"network_rx_mb_per_sec"`
	NetworkTXMBPerSec             float64 `json:"network_tx_mb_per_sec" db:"network_tx_mb_per_sec"`
	NetworkTotalConnections       int     `json:"network_total_connections" db:"network_total_connections"`
	NetworkEstablishedConnections int     `json:"network_established_connections" db:"network_established_connections"`

	// System Process Metrics
	ProcessesTotal      int   `json:"processes_total" db:"processes_total"`
	ProcessesRunning    int   `json:"processes_running" db:"processes_running"`
	ProcessesSleeping   int   `json:"processes_sleeping" db:"processes_sleeping"`
	SystemUptimeSeconds int64 `json:"system_uptime_seconds" db:"system_uptime_seconds"`

	// VPN Metrics (if applicable)
	VPNActiveConnections  int     `json:"vpn_active_connections" db:"vpn_active_connections"`
	VPNTotalPeers         int     `json:"vpn_total_peers" db:"vpn_total_peers"`
	VPNThroughputMBPerSec float64 `json:"vpn_throughput_mb_per_sec" db:"vpn_throughput_mb_per_sec"`
	VPNLatencyMS          float64 `json:"vpn_latency_ms" db:"vpn_latency_ms"`

	// Metadata
	CollectionSource string  `json:"collection_source" db:"collection_source"`
	DataQualityScore float64 `json:"data_quality_score" db:"data_quality_score"`
}

// ServerMetricSummary provides aggregated metrics for dashboard overview
type ServerMetricSummary struct {
	ServerID             string    `json:"server_id"`
	Hostname             string    `json:"hostname"`
	LastUpdate           time.Time `json:"last_update"`
	CPUUsagePercent      float64   `json:"cpu_usage_percent"`
	MemoryUsagePercent   float64   `json:"memory_usage_percent"`
	DiskUsagePercent     float64   `json:"disk_usage_percent"`
	NetworkTotalMBPerSec float64   `json:"network_total_mb_per_sec"`
	VPNActiveConnections int       `json:"vpn_active_connections"`
	SystemUptimeHours    float64   `json:"system_uptime_hours"`
	DataQualityScore     float64   `json:"data_quality_score"`
}

// ServerMetricPoint represents a single metric data point for charts
type ServerMetricPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
	Unit      string    `json:"unit"`
}

// ServerMetricSeries represents time-series data for dashboard charts
type ServerMetricSeries struct {
	ServerID   string              `json:"server_id"`
	MetricName string              `json:"metric_name"`
	Unit       string              `json:"unit"`
	DataPoints []ServerMetricPoint `json:"data_points"`
	StartTime  time.Time           `json:"start_time"`
	EndTime    time.Time           `json:"end_time"`
	Interval   string              `json:"interval"`
}

// DashboardMetricsPayload represents real-time metrics for WebSocket streaming
type DashboardMetricsPayload struct {
	ServerID       string          `json:"server_id"`
	Hostname       string          `json:"hostname"`
	Timestamp      time.Time       `json:"timestamp"`
	SystemMetrics  SystemMetrics   `json:"system"`
	NetworkMetrics NetworkMetrics  `json:"network"`
	VPNMetrics     VPNMetrics      `json:"vpn"`
	Metadata       MetricsMetadata `json:"metadata"`
}

// SystemMetrics contains core system performance metrics
type SystemMetrics struct {
	CPUUsagePercent    float64 `json:"cpu_usage_percent"`
	MemoryUsagePercent float64 `json:"memory_usage_percent"`
	DiskUsagePercent   float64 `json:"disk_usage_percent"`
	LoadAverage1m      float64 `json:"load_average_1m"`
	ProcessesTotal     int     `json:"processes_total"`
	UptimeSeconds      int64   `json:"uptime_seconds"`
}

// NetworkMetrics contains network performance data
type NetworkMetrics struct {
	RXMBPerSec             float64 `json:"rx_mb_per_sec"`
	TXMBPerSec             float64 `json:"tx_mb_per_sec"`
	TotalMBPerSec          float64 `json:"total_mb_per_sec"`
	TotalConnections       int     `json:"total_connections"`
	EstablishedConnections int     `json:"established_connections"`
}

// VPNMetrics contains VPN-specific performance data
type VPNMetrics struct {
	ActiveConnections  int     `json:"active_connections"`
	TotalPeers         int     `json:"total_peers"`
	ThroughputMBPerSec float64 `json:"throughput_mb_per_sec"`
	LatencyMS          float64 `json:"latency_ms"`
}

// MetricsMetadata contains collection metadata
type MetricsMetadata struct {
	CollectionSource string    `json:"collection_source"`
	DataQuality      float64   `json:"data_quality"`
	CollectionTime   time.Time `json:"collection_time"`
}

// ServerMetricRepository interface for data persistence
type ServerMetricRepository interface {
	// Insert new metric entry
	Insert(metric *ServerMetric) error
	InsertBatch(metrics []*ServerMetric) error

	// Query methods
	GetLatest(serverID string) (*ServerMetric, error)
	GetLatestForAllServers() ([]*ServerMetricSummary, error)
	GetTimeSeries(serverID string, metricName string, startTime, endTime time.Time) (*ServerMetricSeries, error)
	GetTimeSeriesBatch(serverID string, metricNames []string, startTime, endTime time.Time) ([]*ServerMetricSeries, error)

	// Dashboard-specific queries
	GetDashboardMetrics(serverID string, duration time.Duration) ([]*ServerMetric, error)
	GetCPUMemoryHistory(serverID string, duration time.Duration, interval string) ([]*ServerMetricPoint, []*ServerMetricPoint, error)

	// Maintenance
	CleanupOldMetrics(retentionDays int) (int, error)
	GetDataQualityReport(serverID string, duration time.Duration) (map[string]float64, error)
}

// Validation methods
func (sm *ServerMetric) Validate() error {
	if sm.ServerID == "" {
		return NewValidationError("server_id cannot be empty")
	}
	if sm.AgentID == "" {
		return NewValidationError("agent_id cannot be empty")
	}
	if sm.CPUUsagePercent < 0 || sm.CPUUsagePercent > 100 {
		return NewValidationError("cpu_usage_percent must be between 0 and 100")
	}
	if sm.MemoryUsagePercent < 0 || sm.MemoryUsagePercent > 100 {
		return NewValidationError("memory_usage_percent must be between 0 and 100")
	}
	if sm.DiskUsagePercent < 0 || sm.DiskUsagePercent > 100 {
		return NewValidationError("disk_usage_percent must be between 0 and 100")
	}
	return nil
}

// Helper methods for dashboard data transformation
func (sm *ServerMetric) ToSummary() *ServerMetricSummary {
	return &ServerMetricSummary{
		ServerID:             sm.ServerID,
		Hostname:             sm.Hostname,
		LastUpdate:           sm.Timestamp,
		CPUUsagePercent:      sm.CPUUsagePercent,
		MemoryUsagePercent:   sm.MemoryUsagePercent,
		DiskUsagePercent:     sm.DiskUsagePercent,
		NetworkTotalMBPerSec: sm.NetworkRXMBPerSec + sm.NetworkTXMBPerSec,
		VPNActiveConnections: sm.VPNActiveConnections,
		SystemUptimeHours:    float64(sm.SystemUptimeSeconds) / 3600,
		DataQualityScore:     sm.DataQualityScore,
	}
}

func (sm *ServerMetric) ToDashboardPayload() *DashboardMetricsPayload {
	return &DashboardMetricsPayload{
		ServerID:  sm.ServerID,
		Hostname:  sm.Hostname,
		Timestamp: sm.Timestamp,
		SystemMetrics: SystemMetrics{
			CPUUsagePercent:    sm.CPUUsagePercent,
			MemoryUsagePercent: sm.MemoryUsagePercent,
			DiskUsagePercent:   sm.DiskUsagePercent,
			LoadAverage1m:      sm.CPULoadAvg1m,
			ProcessesTotal:     sm.ProcessesTotal,
			UptimeSeconds:      sm.SystemUptimeSeconds,
		},
		NetworkMetrics: NetworkMetrics{
			RXMBPerSec:             sm.NetworkRXMBPerSec,
			TXMBPerSec:             sm.NetworkTXMBPerSec,
			TotalMBPerSec:          sm.NetworkRXMBPerSec + sm.NetworkTXMBPerSec,
			TotalConnections:       sm.NetworkTotalConnections,
			EstablishedConnections: sm.NetworkEstablishedConnections,
		},
		VPNMetrics: VPNMetrics{
			ActiveConnections:  sm.VPNActiveConnections,
			TotalPeers:         sm.VPNTotalPeers,
			ThroughputMBPerSec: sm.VPNThroughputMBPerSec,
			LatencyMS:          sm.VPNLatencyMS,
		},
		Metadata: MetricsMetadata{
			CollectionSource: sm.CollectionSource,
			DataQuality:      sm.DataQualityScore,
			CollectionTime:   sm.Timestamp,
		},
	}
}

// JSON marshaling with proper time format
func (sm *ServerMetric) MarshalJSON() ([]byte, error) {
	type Alias ServerMetric
	return json.Marshal(&struct {
		Timestamp string `json:"timestamp"`
		*Alias
	}{
		Timestamp: sm.Timestamp.Format(time.RFC3339),
		Alias:     (*Alias)(sm),
	})
}

// ValidationError for domain-specific validation errors
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func NewValidationError(message string) *ValidationError {
	return &ValidationError{Message: message}
}

// Constants for metric collection
const (
	DefaultCollectionInterval = 5 * time.Second
	DefaultRetentionDays      = 30
	MaxMetricsBatchSize       = 1000

	// Metric names for time-series queries
	MetricCPUUsage      = "cpu_usage_percent"
	MetricMemoryUsage   = "memory_usage_percent"
	MetricDiskUsage     = "disk_usage_percent"
	MetricNetworkRX     = "network_rx_mb_per_sec"
	MetricNetworkTX     = "network_tx_mb_per_sec"
	MetricVPNThroughput = "vpn_throughput_mb_per_sec"
	MetricVPNLatency    = "vpn_latency_ms"
)
