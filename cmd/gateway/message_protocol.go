package main

import "time"

// Message types for bidirectional communication
const (
	MessageTypeMetrics          = "metrics"
	MessageTypeCommand          = "command"
	MessageTypeResponse         = "response"
	MessageTypeHeartbeat        = "heartbeat"
	MessageTypeAuth             = "auth"
	MessageTypeStatus           = "status"
	MessageTypeConfig           = "config"
	MessageTypeLog              = "log"
	MessageTypeError            = "error"
	MessageTypeWireGuardSync    = "wireguard_interface_sync"
	MessageTypePeerTraffic      = "peer_traffic"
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
	CPUUsage    float64 `json:"cpu_usage"`
	MemoryUsage float64 `json:"memory_usage"`
	DiskUsage   float64 `json:"disk_usage"`
	Uptime      int64   `json:"uptime_seconds"`
	Services    map[string]string `json:"services"`
}

// PeerTrafficMessage represents peer traffic metrics
type PeerTrafficMessage struct {
	InterfaceName   string    `json:"interface_name"`
	PeerPublicKey   string    `json:"peer_public_key"`
	RxBytes         int64     `json:"rx_bytes"`
	TxBytes         int64     `json:"tx_bytes"`
	ConnectedIP     string    `json:"connected_ip,omitempty"`
	LastHandshake   *time.Time `json:"last_handshake,omitempty"`
	IsConnected     bool      `json:"is_connected"`
	Timestamp       int64     `json:"timestamp"`
}