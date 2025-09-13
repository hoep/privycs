package vpn

import (
	"context"
	"database/sql"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Global variables for simple VPN throughput calculation
var (
	lastVPNTotal         uint64
	lastVPNTimestamp     time.Time
	lastVPNLatency       int
	lastLatencyCheck     time.Time
	latencyCheckInterval = 2 * time.Second // Check latency every 2 seconds for live updates
	// Cache for last known good VPN metrics to prevent falling to 0
	lastKnownVPNMetrics *VPNMetrics
	lastKnownTraffic    *VPNTrafficMetrics
	lastKnownPacketLoss float64
	lastPacketLossTime  time.Time
	metricsCacheMutex   sync.RWMutex
)

// Global variables for CPU delta calculation
var (
	lastCPUTotal  uint64
	lastCPUIdle   uint64
	lastCPUUser   uint64
	lastCPUSystem uint64
)

// MetricsWebSocketService provides real-time metrics via WebSocket
// Enhanced version 0.6.1.10 with strict quality gates
type MetricsWebSocketService struct {
	agentVPN     *AgentVPNManager
	upgrader     websocket.Upgrader
	clients      map[*websocket.Conn]*MetricsClient
	broadcast    chan []byte
	register     chan *MetricsClient
	unregister   chan *MetricsClient
	mutex        sync.RWMutex
	ctx          context.Context
	cancel       context.CancelFunc
	metricsTimer *time.Ticker
	db           *sql.DB
	agentID      string
	port         int
	server       *http.Server
}

// MetricsClient represents a connected WebSocket client
type MetricsClient struct {
	conn   *websocket.Conn
	send   chan []byte
	hub    *MetricsWebSocketService
	userID string
}

// MetricsMessage represents a real-time metrics message
type MetricsMessage struct {
	Type      string                 `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	AgentID   string                 `json:"agent_id"`
	Location  string                 `json:"location"`
	Data      map[string]interface{} `json:"data"`
}

// SystemMetrics represents system performance metrics
type SystemMetrics struct {
	CPU       CPUMetrics     `json:"cpu"`
	Memory    MemoryMetrics  `json:"memory"`
	Network   NetworkMetrics `json:"network"`
	Disk      DiskMetrics    `json:"disk"`
	VPN       VPNMetrics     `json:"vpn"`
	Processes int            `json:"processes"`
	Uptime    string         `json:"uptime"`
	LoadAvg   []float64      `json:"load_avg"`
	Timestamp time.Time      `json:"timestamp"`
}

// CPUMetrics represents CPU usage metrics
type CPUMetrics struct {
	Usage   float64 `json:"usage_percent"`
	User    float64 `json:"user_percent"`
	System  float64 `json:"system_percent"`
	Idle    float64 `json:"idle_percent"`
	Cores   int     `json:"cores"`
	Threads int     `json:"threads"`
}

// MemoryMetrics represents memory usage metrics
type MemoryMetrics struct {
	Total       uint64  `json:"total_bytes"`
	Available   uint64  `json:"available_bytes"`
	Used        uint64  `json:"used_bytes"`
	UsedPercent float64 `json:"used_percent"`
	Free        uint64  `json:"free_bytes"`
	Cached      uint64  `json:"cached_bytes"`
	Buffers     uint64  `json:"buffers_bytes"`
}

// NetworkMetrics represents network interface metrics
type NetworkMetrics struct {
	Interfaces        []NetworkInterface `json:"interfaces"`
	TotalRxBytes      uint64             `json:"total_rx_bytes"`
	TotalTxBytes      uint64             `json:"total_tx_bytes"`
	ActiveConnections int                `json:"active_connections"`
}

// NetworkInterface represents a single network interface
type NetworkInterface struct {
	Name          string `json:"name"`
	RxBytes       uint64 `json:"rx_bytes"`
	TxBytes       uint64 `json:"tx_bytes"`
	RxPackets     uint64 `json:"rx_packets"`
	TxPackets     uint64 `json:"tx_packets"`
	RxErrors      uint64 `json:"rx_errors"`
	TxErrors      uint64 `json:"tx_errors"`
	IsUp          bool   `json:"is_up"`
	InterfaceType string `json:"interface_type"`
}

// DiskMetrics represents disk usage metrics
type DiskMetrics struct {
	Total       uint64  `json:"total_bytes"`
	Used        uint64  `json:"used_bytes"`
	Available   uint64  `json:"available_bytes"`
	UsedPercent float64 `json:"used_percent"`
	Inodes      uint64  `json:"inodes"`
	InodesUsed  uint64  `json:"inodes_used"`
}

// VPNMetrics represents VPN-specific metrics
type VPNMetrics struct {
	ActiveConnections int                   `json:"active_connections"`
	TotalPeers        int                   `json:"total_peers"`
	Interfaces        []VPNInterfaceMetrics `json:"interfaces"`
	Traffic           VPNTrafficMetrics     `json:"traffic"`
	Performance       VPNPerformanceMetrics `json:"performance"`
}

// VPNInterfaceMetrics represents metrics for a single VPN interface
type VPNInterfaceMetrics struct {
	Name           string    `json:"name"`
	Type           string    `json:"type"`
	Status         string    `json:"status"`
	ConnectedPeers int       `json:"connected_peers"`
	TotalPeers     int       `json:"total_peers"`
	LastHandshake  time.Time `json:"last_handshake"`
	RxBytes        uint64    `json:"rx_bytes"`
	TxBytes        uint64    `json:"tx_bytes"`
	ListenPort     int       `json:"listen_port,omitempty"`
	PublicKey      string    `json:"public_key,omitempty"`
}

// VPNTrafficMetrics represents VPN traffic statistics
type VPNTrafficMetrics struct {
	TotalRxBytes    uint64  `json:"total_rx_bytes"`
	TotalTxBytes    uint64  `json:"total_tx_bytes"`
	ThroughputMbps  float64 `json:"throughput_mbps"`
	ThroughputValue float64 `json:"throughput_value"`
	ThroughputUnit  string  `json:"throughput_unit"`
}

// VPNPerformanceMetrics represents VPN performance indicators
type VPNPerformanceMetrics struct {
	LatencyMs           float64 `json:"latency_ms"`
	PacketLossPercent   float64 `json:"packet_loss_percent"`
	AvailabilityPercent float64 `json:"availability_percent"`
	ConnectionStability string  `json:"connection_stability"`
}
