package main

import (
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// SiteGatewayLatency represents latency measurement between an agent and a gateway server
// Used for intelligent server selection and load balancing
type SiteGatewayLatency struct {
	// Primary identifiers
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
	AgentID   string    `json:"agent_id" db:"agent_id"`
	GatewayID string    `json:"gateway_id" db:"gateway_id"`
	Hostname  string    `json:"hostname" db:"hostname"`

	// Latency Metrics
	LatencyMS    float64 `json:"latency_ms" db:"latency_ms"`
	MinLatencyMS float64 `json:"min_latency_ms,omitempty" db:"min_latency_ms"`
	MaxLatencyMS float64 `json:"max_latency_ms,omitempty" db:"max_latency_ms"`
	AvgLatencyMS float64 `json:"avg_latency_ms,omitempty" db:"avg_latency_ms"`
	JitterMS     float64 `json:"jitter_ms,omitempty" db:"jitter_ms"`

	// Connection Quality Metrics
	PacketLossPercent float64 `json:"packet_loss_percent" db:"packet_loss_percent"`
	PacketsSent       int     `json:"packets_sent" db:"packets_sent"`
	PacketsReceived   int     `json:"packets_received" db:"packets_received"`

	// Measurement Metadata
	MeasurementType       string `json:"measurement_type" db:"measurement_type"`
	MeasurementDurationMS int    `json:"measurement_duration_ms" db:"measurement_duration_ms"`
	MeasurementSuccess    bool   `json:"measurement_success" db:"measurement_success"`
	ErrorMessage          string `json:"error_message,omitempty" db:"error_message"`

	// Network Information
	GatewayEndpoint string `json:"gateway_endpoint,omitempty" db:"gateway_endpoint"`
	Protocol        string `json:"protocol" db:"protocol"`
}

// SiteGatewayLatencySummary provides latest latency information for a server
type SiteGatewayLatencySummary struct {
	GatewayID         string    `json:"gateway_id"`
	Hostname          string    `json:"hostname"`
	LastUpdate        time.Time `json:"last_update"`
	LatencyMS         float64   `json:"latency_ms"`
	AvgLatencyMS      float64   `json:"avg_latency_ms"`
	JitterMS          float64   `json:"jitter_ms"`
	PacketLossPercent float64   `json:"packet_loss_percent"`
	MeasurementCount  int       `json:"measurement_count"`
	Quality           string    `json:"quality"` // excellent, good, fair, poor
}

// ServerHealthScore represents comprehensive server health for ranking
type ServerHealthScore struct {
	GatewayID string    `json:"gateway_id"`
	Hostname  string    `json:"hostname"`
	AgentID   string    `json:"agent_id"`
	Timestamp time.Time `json:"timestamp"`

	// Latency metrics
	LatencyMS         float64 `json:"latency_ms"`
	PacketLossPercent float64 `json:"packet_loss_percent"`

	// Server resource metrics
	CPUUsagePercent    float64 `json:"cpu_usage_percent"`
	MemoryUsagePercent float64 `json:"memory_usage_percent"`
	DiskUsagePercent   float64 `json:"disk_usage_percent"`
	DiskTotalGB        float64 `json:"disk_total_gb"`
	VPNActiveConns     int     `json:"vpn_active_connections"`
	VPNTotalPeers      int     `json:"vpn_total_peers"`

	// Calculated health score (0-100, lower is better)
	HealthScore float64 `json:"health_score"`
	Rank        int     `json:"rank"`
	Status      string  `json:"status"` // optimal, good, degraded, unavailable
}

// LatencyHistoryPoint represents a single point in latency time series
type LatencyHistoryPoint struct {
	Timestamp         time.Time `json:"timestamp"`
	LatencyMS         float64   `json:"latency_ms"`
	PacketLossPercent float64   `json:"packet_loss_percent"`
	JitterMS          float64   `json:"jitter_ms,omitempty"`
}

// SiteGatewayLatencyHistory provides time-series latency data for visualization
type SiteGatewayLatencyHistory struct {
	AgentID    string                `json:"agent_id"`
	GatewayID  string                `json:"gateway_id"`
	Hostname   string                `json:"hostname"`
	StartTime  time.Time             `json:"start_time"`
	EndTime    time.Time             `json:"end_time"`
	TableUsed  string                `json:"table_used"` // Which aggregation table was used
	DataPoints []LatencyHistoryPoint `json:"data_points"`
	AvgLatency float64               `json:"avg_latency"`
	MinLatency float64               `json:"min_latency"`
	MaxLatency float64               `json:"max_latency"`
}

// Validation methods
func (sl *SiteGatewayLatency) Validate() error {
	if sl.AgentID == "" {
		return &repository.ValidationError{Message: "agent_id cannot be empty"}
	}
	if sl.GatewayID == "" {
		return &repository.ValidationError{Message: "gateway_id cannot be empty"}
	}
	if sl.LatencyMS < 0 {
		return &repository.ValidationError{Message: "latency_ms cannot be negative"}
	}
	if sl.PacketLossPercent < 0 || sl.PacketLossPercent > 100 {
		return &repository.ValidationError{Message: "packet_loss_percent must be between 0 and 100"}
	}
	if sl.PacketsSent < 0 || sl.PacketsReceived < 0 {
		return &repository.ValidationError{Message: "packet counts cannot be negative"}
	}
	if sl.PacketsReceived > sl.PacketsSent {
		return &repository.ValidationError{Message: "packets_received cannot exceed packets_sent"}
	}
	if sl.MeasurementType == "" {
		sl.MeasurementType = "icmp_ping" // Default
	}
	if sl.Protocol == "" {
		sl.Protocol = "icmp" // Default
	}
	return nil
}

// CalculatePacketLoss computes packet loss percentage
func (sl *SiteGatewayLatency) CalculatePacketLoss() {
	if sl.PacketsSent > 0 {
		lost := sl.PacketsSent - sl.PacketsReceived
		sl.PacketLossPercent = (float64(lost) / float64(sl.PacketsSent)) * 100
	} else {
		sl.PacketLossPercent = 0
	}
}

// GetQuality returns quality rating based on latency and packet loss
func (sl *SiteGatewayLatency) GetQuality() string {
	if !sl.MeasurementSuccess || sl.PacketLossPercent > 10 {
		return "poor"
	}
	if sl.LatencyMS < 20 && sl.PacketLossPercent < 1 {
		return "excellent"
	}
	if sl.LatencyMS < 50 && sl.PacketLossPercent < 2 {
		return "good"
	}
	if sl.LatencyMS < 100 && sl.PacketLossPercent < 5 {
		return "fair"
	}
	return "poor"
}

// CalculateHealthScore computes weighted health score for server ranking
// Lower score = better server health
// Formula: (Latency×0.4) + (CPU×0.2) + (Memory×0.2) + (ConnectionLoad×0.1) + (PacketLoss×0.1)
func (shs *ServerHealthScore) CalculateHealthScore() {
	// Normalize latency to 0-100 scale (200ms = 100 points)
	latencyScore := (shs.LatencyMS / 2.0)
	if latencyScore > 100 {
		latencyScore = 100
	}

	// CPU usage already in 0-100 range
	cpuScore := shs.CPUUsagePercent

	// Memory usage already in 0-100 range
	memoryScore := shs.MemoryUsagePercent

	// Connection load (percentage of capacity)
	connLoadScore := 0.0
	if shs.VPNTotalPeers > 0 {
		connLoadScore = (float64(shs.VPNActiveConns) / float64(shs.VPNTotalPeers)) * 100
	}

	// Packet loss already in 0-100 range
	packetLossScore := shs.PacketLossPercent

	// Weighted calculation
	shs.HealthScore = (latencyScore * 0.40) +
		(cpuScore * 0.20) +
		(memoryScore * 0.20) +
		(connLoadScore * 0.10) +
		(packetLossScore * 0.10)
}

// GetStatus returns status classification based on health score
func (shs *ServerHealthScore) GetStatus() string {
	if shs.HealthScore < 20 {
		return "optimal"
	} else if shs.HealthScore < 40 {
		return "good"
	} else if shs.HealthScore < 70 {
		return "degraded"
	}
	return "unavailable"
}

// PrettyPrint returns formatted string representation
func (sl *SiteGatewayLatency) PrettyPrint() string {
	return fmt.Sprintf("SiteGatewayLatency{Agent: %s, Server: %s, Latency: %.2fms, Loss: %.2f%%, Quality: %s}",
		sl.AgentID, sl.GatewayID, sl.LatencyMS, sl.PacketLossPercent, sl.GetQuality())
}

// PrettyPrint returns formatted string representation
func (shs *ServerHealthScore) PrettyPrint() string {
	return fmt.Sprintf("ServerHealth{Server: %s, Score: %.2f, Rank: %d, Status: %s, Latency: %.2fms}",
		shs.Hostname, shs.HealthScore, shs.Rank, shs.GetStatus(), shs.LatencyMS)
}
