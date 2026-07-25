package main

import "time"

// Message types for bidirectional communication
const (
	MessageTypeMetrics            = "metrics"
	MessageTypeCommand            = "command"
	MessageTypeResponse           = "response"
	MessageTypeHeartbeat          = "heartbeat"
	MessageTypeAuth               = "auth"
	MessageTypeStatus             = "status"
	MessageTypeConfig             = "config"
	MessageTypeLog                = "agent_log"
	MessageTypeLogBatch           = "agent_log_batch"
	MessageTypeLogConfigUpdate    = "log_config_update"
	MessageTypeError              = "error"
	MessageTypeWireGuardSync      = "wireguard_interface_sync"
	MessageTypePeerTraffic        = "peer_traffic"
	MessageTypeRoutingSync        = "routing_sync"
	MessageTypeIPRulesSync        = "ip_rules_sync"     // v0.9.0.12: per-agent ip rule sync
	MessageTypePortForwardSync    = "port_forward_sync" // per-agent inbound port-forwarding (ingress) sync
	MessageTypeSiteGatewayLatency = "site_latency"
	MessageTypePeerHealthReport   = "peer_health_report"

	// DNS Configuration Messages (CoreDNS Management)
	MessageTypeDNSConfigSync = "dns_config_sync" // Gateway -> Agent: Push DNS configuration
	MessageTypeDNSConfigAck  = "dns_config_ack"  // Agent -> Gateway: Acknowledge config sync
	MessageTypeDNSMetrics    = "dns_metrics"     // Agent -> Gateway: Report DNS metrics
	MessageTypeDNSTest       = "dns_test"        // Gateway -> Agent: Run DNS resolution test
	MessageTypeDNSTestResult = "dns_test_result" // Agent -> Gateway: DNS test result

	// DNS Blocklist Messages (ad/tracker/malware blocking via dnsmasq)
	MessageTypeDNSBlocklistConfig = "dns_blocklist_config" // Gateway -> Agent: Push DNS blocklist configuration

	// Log Rotation Configuration Messages (CrowdSec/Suricata Management)
	MessageTypeLogRotationConfigSync = "log_rotation_config_sync" // Gateway -> Agent: Push log rotation configuration
	MessageTypeLogRotationConfigAck  = "log_rotation_config_ack"  // Agent -> Gateway: Acknowledge config sync
	MessageTypeLogRotationStatus     = "log_rotation_status"      // Agent -> Gateway: Report rotation status

	// Suricata Tuning Configuration Messages (auto-tune workers/ring/block-size to LXC cpuset)
	MessageTypeSuricataTuningConfigSync = "suricata_tuning_config_sync" // Gateway -> Agent: Push tuning configuration
	MessageTypeSuricataTuningConfigAck  = "suricata_tuning_config_ack"  // Agent -> Gateway: Acknowledge tuning apply
)

// GatewayMessage represents all WebSocket messages
type GatewayMessage struct {
	Type      string                 `json:"type"`
	AgentID   string                 `json:"agent_id"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
	RequestID string                 `json:"request_id,omitempty"`
}

// AuthMessage represents authentication request
type AuthMessage struct {
	AgentID     string `json:"agent_id"`
	Location    string `json:"location"`
	Token       string `json:"token,omitempty"`
	Certificate string `json:"certificate,omitempty"`
}

// MetricsMessage represents metrics data
type MetricsMessage struct {
	MetricType string                 `json:"metric_type"`
	Data       map[string]interface{} `json:"data"`
}

// CommandMessage represents a command to send to agent
type CommandMessage struct {
	Command   string                 `json:"command"`
	Arguments map[string]interface{} `json:"arguments"`
	Timeout   int                    `json:"timeout,omitempty"`
}

// ResponseMessage represents command response
type ResponseMessage struct {
	RequestID string      `json:"request_id"`
	Success   bool        `json:"success"`
	Result    interface{} `json:"result,omitempty"`
	Error     string      `json:"error,omitempty"`
}

// StatusMessage represents agent status
type StatusMessage struct {
	CPUUsage    float64           `json:"cpu_usage"`
	MemoryUsage float64           `json:"memory_usage"`
	DiskUsage   float64           `json:"disk_usage"`
	Uptime      int64             `json:"uptime_seconds"`
	Services    map[string]string `json:"services"`
}

// PeerTrafficMessage represents peer traffic metrics
type PeerTrafficMessage struct {
	InterfaceName string     `json:"interface_name"`
	PeerPublicKey string     `json:"peer_public_key"`
	RxBytes       int64      `json:"rx_bytes"`
	TxBytes       int64      `json:"tx_bytes"`
	ConnectedIP   string     `json:"connected_ip,omitempty"`
	LastHandshake *time.Time `json:"last_handshake,omitempty"`
	IsConnected   bool       `json:"is_connected"`
	Timestamp     int64      `json:"timestamp"`
}

// RoutingSyncMessage represents routing configuration to sync to agent
// Gateway pushes routes on agent connect (event-driven synchronization)
type RoutingSyncMessage struct {
	Routes    []RouteDefinition `json:"routes"`
	SyncTime  int64             `json:"sync_time"`
	RequestID string            `json:"request_id,omitempty"`
}

// RouteDefinition represents a single route to configure on agent
type RouteDefinition struct {
	DestinationCIDR string  `json:"destination_cidr"`
	Gateway         *string `json:"gateway,omitempty"`
	InterfaceName   *string `json:"interface_name,omitempty"`
	Metric          *int    `json:"metric,omitempty"`
	TemplateID      string  `json:"template_id"`
	TemplateName    string  `json:"template_name"`
	AssignmentID    string  `json:"assignment_id"`
}

// RoutingSyncResponse represents agent response after applying routes
type RoutingSyncResponse struct {
	Success      bool     `json:"success"`
	AppliedCount int      `json:"applied_count"`
	RemovedCount int      `json:"removed_count"`
	FailedRoutes []string `json:"failed_routes,omitempty"`
	Error        string   `json:"error,omitempty"`
	RequestID    string   `json:"request_id,omitempty"`
}

// SiteGatewayLatencyMessage represents latency measurement from agent to gateway server
type SiteGatewayLatencyMessage struct {
	GatewayID             string  `json:"server_id"`
	Hostname              string  `json:"hostname"`
	LatencyMS             float64 `json:"latency_ms"`
	MinLatencyMS          float64 `json:"min_latency_ms,omitempty"`
	MaxLatencyMS          float64 `json:"max_latency_ms,omitempty"`
	AvgLatencyMS          float64 `json:"avg_latency_ms,omitempty"`
	JitterMS              float64 `json:"jitter_ms,omitempty"`
	PacketLossPercent     float64 `json:"packet_loss_percent"`
	PacketsSent           int     `json:"packets_sent"`
	PacketsReceived       int     `json:"packets_received"`
	MeasurementType       string  `json:"measurement_type"`
	MeasurementDurationMS int     `json:"measurement_duration_ms"`
	MeasurementSuccess    bool    `json:"measurement_success"`
	ErrorMessage          string  `json:"error_message,omitempty"`
	GatewayEndpoint       string  `json:"server_endpoint,omitempty"`
	Protocol              string  `json:"protocol"`
}
