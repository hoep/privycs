package entities

import (
	"time"
)

// HeartbeatID represents a unique identifier for a heartbeat record
type HeartbeatID string

// HeartbeatStatus represents the status of a heartbeat
type HeartbeatStatus string

const (
	HeartbeatStatusReceived HeartbeatStatus = "received"
	HeartbeatStatusMissed   HeartbeatStatus = "missed"
	HeartbeatStatusLate     HeartbeatStatus = "late"
	HeartbeatStatusFailed   HeartbeatStatus = "failed"
)

// HealthMetrics contains system and application metrics
type HealthMetrics struct {
	// System metrics
	CPUUsage    float64 `json:"cpu_usage_percent" validate:"min=0,max=100"`
	MemoryUsage float64 `json:"memory_usage_percent" validate:"min=0,max=100"`
	DiskUsage   float64 `json:"disk_usage_percent" validate:"min=0,max=100"`
	NetworkRx   int64   `json:"network_rx_bytes"`
	NetworkTx   int64   `json:"network_tx_bytes"`
	LoadAverage float64 `json:"load_average"`

	// VPN specific metrics
	ActiveConnections int   `json:"active_connections" validate:"min=0"`
	TotalConnections  int64 `json:"total_connections" validate:"min=0"`
	DataTransferred   int64 `json:"data_transferred_bytes" validate:"min=0"`
	PacketsProcessed  int64 `json:"packets_processed" validate:"min=0"`
	PacketsDropped    int64 `json:"packets_dropped" validate:"min=0"`

	// Service metrics
	UptimeSeconds   int64 `json:"uptime_seconds" validate:"min=0"`
	ServiceRestarts int   `json:"service_restarts" validate:"min=0"`
	ErrorCount      int64 `json:"error_count" validate:"min=0"`
	WarningCount    int64 `json:"warning_count" validate:"min=0"`

	// Performance metrics
	ResponseTime float64 `json:"response_time_ms" validate:"min=0"`
	Throughput   float64 `json:"throughput_mbps" validate:"min=0"`
	Latency      float64 `json:"latency_ms" validate:"min=0"`

	// Custom metrics
	CustomMetrics map[string]interface{} `json:"custom_metrics,omitempty"`
}

// SystemMetrics is an alias for HealthMetrics for backward compatibility and clearer semantics
type SystemMetrics = HealthMetrics

// NetworkDiagnostics represents network diagnostic information
type NetworkDiagnostics struct {
	PublicIP          string             `json:"public_ip"`
	PrivateIP         string             `json:"private_ip"`
	Gateway           string             `json:"gateway"`
	DNSServers        []string           `json:"dns_servers"`
	Interfaces        []InterfaceStatus  `json:"interfaces"`
	Routes            []Route            `json:"routes"`
	ConnectivityTests []ConnectivityTest `json:"connectivity_tests"`
}

// InterfaceStatus represents the status of a network interface
type InterfaceStatus struct {
	Name      string   `json:"name"`
	Status    string   `json:"status"`
	IPAddress string   `json:"ip_address"`
	Netmask   string   `json:"netmask"`
	MTU       int      `json:"mtu"`
	RxBytes   int64    `json:"rx_bytes"`
	TxBytes   int64    `json:"tx_bytes"`
	RxPackets int64    `json:"rx_packets"`
	TxPackets int64    `json:"tx_packets"`
	Errors    []string `json:"errors,omitempty"`
}

// Route represents a network route
type Route struct {
	Destination string `json:"destination"`
	Gateway     string `json:"gateway"`
	Interface   string `json:"interface"`
	Metric      int    `json:"metric"`
}

// ConnectivityTest represents a connectivity test result
type ConnectivityTest struct {
	Target    string    `json:"target"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	Latency   float64   `json:"latency_ms"`
	Message   string    `json:"message,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// ServiceStatus represents the status of various services
type ServiceStatus struct {
	VPNService         ServiceHealthCheck   `json:"vpn_service"`
	AuthService        ServiceHealthCheck   `json:"auth_service"`
	DNSService         ServiceHealthCheck   `json:"dns_service"`
	LogService         ServiceHealthCheck   `json:"log_service"`
	MonitoringService  ServiceHealthCheck   `json:"monitoring_service"`
	WebServer          ServiceHealthCheck   `json:"web_server"`
	DatabaseConnection ServiceHealthCheck   `json:"database_connection"`
	ExternalServices   []ServiceHealthCheck `json:"external_services,omitempty"`
}

// ServiceHealthCheck represents a service health check
type ServiceHealthCheck struct {
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	Message   string    `json:"message,omitempty"`
	LastCheck time.Time `json:"last_check"`
	Response  float64   `json:"response_time_ms"`
}

// HeartbeatRecord represents a heartbeat record from an agent
type HeartbeatRecord struct {
	ID      HeartbeatID     `json:"id" validate:"required"`
	AgentID AgentID         `json:"agent_id" validate:"required"`
	Status  HeartbeatStatus `json:"status" validate:"required"`

	// Timing information
	Timestamp   time.Time `json:"timestamp"`
	ReceivedAt  time.Time `json:"received_at"`
	ExpectedAt  time.Time `json:"expected_at,omitempty"`
	ProcessedAt time.Time `json:"processed_at"`

	// Health and metrics data
	Metrics            HealthMetrics      `json:"metrics"`
	NetworkDiagnostics NetworkDiagnostics `json:"network_diagnostics"`
	ServiceStatus      ServiceStatus      `json:"service_status"`

	// Agent state
	AgentVersion string            `json:"agent_version"`
	ConfigHash   string            `json:"config_hash,omitempty"`
	Uptime       int64             `json:"uptime_seconds"`
	Environment  map[string]string `json:"environment,omitempty"`

	// Health scoring
	HealthScore     float64  `json:"health_score" validate:"min=0,max=100"`
	AnomalyFlags    []string `json:"anomaly_flags,omitempty"`
	AlertsTriggered []string `json:"alerts_triggered,omitempty"`

	// Communication metadata
	SequenceNumber int    `json:"sequence_number"`
	RetryCount     int    `json:"retry_count"`
	PayloadSize    int    `json:"payload_size_bytes"`
	Compression    string `json:"compression,omitempty"`

	// Security information
	SecurityEvents []SecurityEvent `json:"security_events,omitempty"`
	ThreatLevel    string          `json:"threat_level,omitempty"`

	// Processing metadata
	ProcessingDuration time.Duration `json:"processing_duration"`
	ValidationErrors   []string      `json:"validation_errors,omitempty"`

	// Storage and retention
	TTL        time.Duration `json:"ttl"`
	Archived   bool          `json:"archived"`
	ArchivedAt *time.Time    `json:"archived_at,omitempty"`
}

// SecurityEvent represents a security-related event
type SecurityEvent struct {
	Type        string                 `json:"type"`
	Severity    string                 `json:"severity"`
	Description string                 `json:"description"`
	Source      string                 `json:"source"`
	Timestamp   time.Time              `json:"timestamp"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// NewHeartbeatRecord creates a new heartbeat record
func NewHeartbeatRecord(agentID AgentID) *HeartbeatRecord {
	now := time.Now()

	return &HeartbeatRecord{
		ID:          GenerateHeartbeatID(agentID),
		AgentID:     agentID,
		Status:      HeartbeatStatusReceived,
		Timestamp:   now,
		ReceivedAt:  now,
		ProcessedAt: now,

		// Initialize with default values
		HealthScore:    100.0,
		SequenceNumber: 1,
		RetryCount:     0,
		TTL:            24 * time.Hour, // 24 hours default retention

		// Initialize collections
		AnomalyFlags:     make([]string, 0),
		AlertsTriggered:  make([]string, 0),
		SecurityEvents:   make([]SecurityEvent, 0),
		ValidationErrors: make([]string, 0),
		Environment:      make(map[string]string),
	}
}

// GenerateHeartbeatID generates a unique heartbeat ID
func GenerateHeartbeatID(agentID AgentID) HeartbeatID {
	timestamp := time.Now().UnixNano()
	return HeartbeatID(string(agentID) + "-" + time.Now().Format("20060102150405") + "-" + string(rune(timestamp%10000)))
}

// IsHealthy returns true if the heartbeat indicates healthy status
func (h *HeartbeatRecord) IsHealthy() bool {
	return h.Status == HeartbeatStatusReceived && h.HealthScore >= 70.0
}

// IsLate returns true if the heartbeat was received late
func (h *HeartbeatRecord) IsLate() bool {
	return h.Status == HeartbeatStatusLate
}

// IsMissed returns true if the heartbeat was missed
func (h *HeartbeatRecord) IsMissed() bool {
	return h.Status == HeartbeatStatusMissed
}

// HasAnomalies returns true if any anomalies were detected
func (h *HeartbeatRecord) HasAnomalies() bool {
	return len(h.AnomalyFlags) > 0
}

// HasAlerts returns true if any alerts were triggered
func (h *HeartbeatRecord) HasAlerts() bool {
	return len(h.AlertsTriggered) > 0
}

// HasSecurityEvents returns true if any security events were reported
func (h *HeartbeatRecord) HasSecurityEvents() bool {
	return len(h.SecurityEvents) > 0
}

// AddAnomaly adds an anomaly flag to the heartbeat
func (h *HeartbeatRecord) AddAnomaly(flag string) {
	h.AnomalyFlags = append(h.AnomalyFlags, flag)
}

// AddAlert adds an alert to the heartbeat
func (h *HeartbeatRecord) AddAlert(alert string) {
	h.AlertsTriggered = append(h.AlertsTriggered, alert)
}

// AddSecurityEvent adds a security event to the heartbeat
func (h *HeartbeatRecord) AddSecurityEvent(event SecurityEvent) {
	h.SecurityEvents = append(h.SecurityEvents, event)
}

// UpdateHealthScore updates the health score based on metrics
func (h *HeartbeatRecord) UpdateHealthScore() {
	// Simple scoring algorithm based on key metrics
	score := 100.0

	// Reduce score based on high resource usage
	if h.Metrics.CPUUsage > 90 {
		score -= 20
	} else if h.Metrics.CPUUsage > 75 {
		score -= 10
	}

	if h.Metrics.MemoryUsage > 90 {
		score -= 20
	} else if h.Metrics.MemoryUsage > 75 {
		score -= 10
	}

	if h.Metrics.DiskUsage > 95 {
		score -= 15
	} else if h.Metrics.DiskUsage > 85 {
		score -= 5
	}

	// Reduce score for high error counts
	if h.Metrics.ErrorCount > 100 {
		score -= 30
	} else if h.Metrics.ErrorCount > 10 {
		score -= 10
	}

	// Additional penalties for anomalies and alerts
	score -= float64(len(h.AnomalyFlags)) * 5
	score -= float64(len(h.AlertsTriggered)) * 10
	score -= float64(len(h.SecurityEvents)) * 15

	// Ensure score stays within bounds
	if score < 0 {
		score = 0
	}

	h.HealthScore = score
}

// Archive marks the heartbeat record as archived
func (h *HeartbeatRecord) Archive() {
	now := time.Now()
	h.Archived = true
	h.ArchivedAt = &now
}

// IsExpired returns true if the heartbeat record has exceeded its TTL
func (h *HeartbeatRecord) IsExpired() bool {
	return time.Since(h.Timestamp) > h.TTL
}
