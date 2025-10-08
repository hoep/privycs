package main

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// WebSocketAgent handles WebSocket connection to gateway
type WebSocketAgent struct {
	config                   *GatewayClientConfig
	conn                     *websocket.Conn
	authenticated            bool
	encryptionKey            string // Agent-specific encryption key (memory only)
	reconnectCh              chan bool
	stopCh                   chan bool
	metricsCh                chan interface{}
	statusCh                 chan interface{}
	mutex                    sync.RWMutex
	writeMutex               sync.Mutex
	connectMutex             sync.Mutex     // Prevents concurrent reconnection attempts
	lastFirewallAppliedState json.RawMessage // Last applied firewall state for drift detection
}

// GatewayClientConfig configuration for gateway connection
type GatewayClientConfig struct {
	GatewayURL        string
	AgentID           string
	Location          string
	Token             string
	CACertFile        string
	ClientCertFile    string
	ClientKeyFile     string
	SkipTLSVerify     bool
	ReconnectInterval time.Duration
	HeartbeatInterval time.Duration
	EndpointConfig    map[string]interface{} // Stores endpoint configuration from gateway
}

// GatewayMessage represents messages sent to/from gateway
type GatewayMessage struct {
	Type      string                 `json:"type"`
	AgentID   string                 `json:"agent_id"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
	RequestID string                 `json:"request_id,omitempty"`
}

// CommandResult represents command execution result
type CommandResult struct {
	Success bool
	Result  interface{}
	Error   string
}
