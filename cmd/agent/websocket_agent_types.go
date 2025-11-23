package main

import (
	"context"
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
	authResponseCh           chan bool // Channel for authentication response (buffered, set during connect)
	reconnectCh              chan bool
	stopCh                   chan bool
	metricsCh                chan interface{}
	statusCh                 chan interface{}
	mutex                    sync.RWMutex
	writeMutex               sync.Mutex
	connectMutex             sync.Mutex          // Prevents concurrent reconnection attempts
	lastFirewallAppliedState json.RawMessage     // Last applied firewall state for drift detection
	runtimeConfig              *AgentRuntimeConfig        // Runtime config received from Gateway
	runtimeConfigMutex         sync.RWMutex               // Protects runtimeConfig
	crowdsecReporter           *CrowdSecReporter          // CrowdSec metrics reporter (set after initialization)
	securityMetricsCollector   *SecurityMetricsCollector  // Security metrics collector (set after initialization)
	metricsCollector           *WSMetricsCollector        // System + VPN metrics collector (set after initialization)
	whitelistFileWatcher       *WhitelistFileWatcher      // Whitelist file watcher for bidirectional sync
	commandHandler             *CommandHandler            // Enterprise Command & Control handler (Task 6.1)
	latencyMonitor             *LatencyMonitor            // Server latency monitor (Task 5.1)
	startTime                  time.Time                  // Agent start time for uptime tracking
	// Overlay namespace management
	overlayState               *OverlayState              // Local overlay namespace state
	overlayStartup             *OverlayStartupManager     // Overlay startup/lifecycle manager
	ctx                        context.Context            // Agent context for cancellation
	ctxCancel                  context.CancelFunc         // Context cancel function
}

// AgentRuntimeConfig holds configuration values sent by Gateway at runtime
// This allows centralized config management without agents reading config files
type AgentRuntimeConfig struct {
	MetricsCollectionInterval  time.Duration
	WireguardMonitorInterval   time.Duration
	CrowdSecReportInterval     time.Duration
	FirewallDriftCheckInterval time.Duration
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

// SetCrowdSecReporter sets the CrowdSec reporter for this agent
func (w *WebSocketAgent) SetCrowdSecReporter(reporter *CrowdSecReporter) {
	w.crowdsecReporter = reporter
}

// SetSecurityMetricsCollector sets the security metrics collector for this agent
func (w *WebSocketAgent) SetSecurityMetricsCollector(collector *SecurityMetricsCollector) {
	w.securityMetricsCollector = collector
}

// SetMetricsCollector sets the system + VPN metrics collector for this agent
func (w *WebSocketAgent) SetMetricsCollector(collector *WSMetricsCollector) {
	w.metricsCollector = collector
}

// UpdateSecurityMetricsInterval updates the security metrics collection interval
func (w *WebSocketAgent) UpdateSecurityMetricsInterval(intervalSec int) {
	if w.securityMetricsCollector != nil {
		w.securityMetricsCollector.UpdateInterval(intervalSec)
	} else {
		// Log warning if collector not initialized
		if len(w.config.AgentID) > 0 {
			// Only log if agent is initialized
		}
	}
}

// IsConnected returns true if the agent is connected and authenticated with the gateway
func (w *WebSocketAgent) IsConnected() bool {
	w.mutex.RLock()
	defer w.mutex.RUnlock()
	return w.conn != nil && w.authenticated
}
