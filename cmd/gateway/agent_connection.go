package main

import (
	"github.com/hoep/privycs/pkg/logger"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// AgentConnection represents a connected agent
type AgentConnection struct {
	ID             string
	Location       string
	Conn           *websocket.Conn
	Authenticated  bool
	LastHeartbeat  time.Time
	Certificate    string
	RemoteAddr     string
	ConnectedAt    time.Time
	MetricsBuffer  []GatewayMessage
	LatestMetrics  map[string]interface{}
	SystemMetrics  map[string]interface{}
	VPNMetrics     map[string]interface{}
	mutex          sync.RWMutex        // Protects fields (LastHeartbeat, MetricsBuffer, etc.)
	writeMutex     sync.Mutex          // Dedicated mutex for WebSocket write operations (gorilla/websocket is not thread-safe)
	commandChannel chan GatewayMessage // Outgoing commands to agent (buffer: 100)
	messageQueue   chan GatewayMessage // Incoming messages from agent for async processing (buffer: 10000)
	closeOnce      sync.Once
	// System Agent fields
	IsSystemAgent  bool   // true if this agent runs on gateway server (local or virtual)
	DeploymentMode string // "local" (standalone gateway), "hybrid" (gateway+agent), "remote" (separate server)
	Hostname       string // hostname of the agent server
	// Version information
	Version     string // semantic version (e.g., "0.6.3.75")
	BuildNumber string // build number (e.g., "dev" or "163")
	// Logging configuration (set via log_config_update, default: info)
	LogLevel      string // current log level (debug/info/warning/error)
	RemoteLogging bool   // whether remote logging is enabled
	// PinnedAgentSigningPubKeyHex: the gateway-signing pubkey this agent
	// was built with (sent in the auth payload as of v0.9.0.4). Empty for
	// legacy agents that pre-date the embed. Used by the auto-update worker
	// to skip pushes that would fail signature-verify on the agent side.
	PinnedAgentSigningPubKeyHex string
}

// NewAgentConnection creates a new agent connection
func NewAgentConnection(conn *websocket.Conn, remoteAddr string) *AgentConnection {
	return &AgentConnection{
		Conn:           conn,
		RemoteAddr:     remoteAddr,
		ConnectedAt:    time.Now(),
		LastHeartbeat:  time.Now(),
		commandChannel: make(chan GatewayMessage, 100),   // Increased buffer: 10 -> 100 for high-load scenarios
		messageQueue:   make(chan GatewayMessage, 10000), // Increased: 1000 -> 10000 for high peer traffic
		MetricsBuffer:  make([]GatewayMessage, 0),
		LatestMetrics:  make(map[string]interface{}),
		SystemMetrics:  make(map[string]interface{}),
		VPNMetrics:     make(map[string]interface{}),
	}
}

// UpdateHeartbeat updates the last heartbeat time
func (a *AgentConnection) UpdateHeartbeat() {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.LastHeartbeat = time.Now()
}

// GetLastHeartbeat returns the last heartbeat time
func (a *AgentConnection) GetLastHeartbeat() time.Time {
	a.mutex.RLock()
	defer a.mutex.RUnlock()
	return a.LastHeartbeat
}

// AddMetric adds a metric to the buffer
func (a *AgentConnection) AddMetric(metric GatewayMessage) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.MetricsBuffer = append(a.MetricsBuffer, metric)
}

// GetAndClearMetrics returns all buffered metrics and clears the buffer
func (a *AgentConnection) GetAndClearMetrics() []GatewayMessage {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	metrics := a.MetricsBuffer
	a.MetricsBuffer = make([]GatewayMessage, 0)
	return metrics
}

// SendCommand queues a command to be sent to the agent
func (a *AgentConnection) SendCommand(command GatewayMessage) error {
	// Protect against sending on closed channel
	defer func() {
		if r := recover(); r != nil {
			logger.Error("Recovered from panic in SendCommand: %v", r)
		}
	}()

	a.mutex.Lock()
	if a.commandChannel == nil {
		a.mutex.Unlock()
		return ErrCommandTimeout
	}
	ch := a.commandChannel
	a.mutex.Unlock()

	select {
	case ch <- command:
		return nil
	case <-time.After(5 * time.Second):
		return ErrCommandTimeout
	}
}

// SendMessage sends a message directly via WebSocket connection
// Uses dedicated writeMutex to prevent concurrent writes (gorilla/websocket is not thread-safe)
func (a *AgentConnection) SendMessage(message GatewayMessage) error {
	// Check if connection exists (use RLock for read check)
	a.mutex.RLock()
	conn := a.Conn
	a.mutex.RUnlock()

	if conn == nil {
		logger.Debug("SendMessage: Connection is nil for agent %s", a.ID)
		return ErrAgentNotFound
	}

	// Serialize WebSocket writes with dedicated mutex
	a.writeMutex.Lock()
	defer a.writeMutex.Unlock()

	// Debug: log message type before sending
	cmdName, _ := message.Data["command"].(string)
	if cmdName != "" {
		logger.Debug("SendMessage: Writing to WebSocket for agent %s, type=%s, command=%s, requestID=%s", a.ID, message.Type, cmdName, message.RequestID)
	}

	err := conn.WriteJSON(message)
	if err != nil {
		logger.Error("SendMessage: WriteJSON failed for agent %s: %v", a.ID, err)
	}
	return err
}

// Close closes the agent connection
func (a *AgentConnection) Close() {
	a.closeOnce.Do(func() {
		if a.Conn != nil {
			if err := a.Conn.Close(); err != nil {
				logger.Warning("Failed to close agent connection: %v", err)
			}
		}
		if a.commandChannel != nil {
			close(a.commandChannel)
		}
		if a.messageQueue != nil {
			close(a.messageQueue)
		}
	})
}

// IsAlive checks if the connection is still alive
func (a *AgentConnection) IsAlive(timeout time.Duration) bool {
	return time.Since(a.GetLastHeartbeat()) < timeout
}

// UpdateLatestMetrics updates the latest metrics data
func (a *AgentConnection) UpdateLatestMetrics(metrics map[string]interface{}) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	// Initialize if nil
	if a.LatestMetrics == nil {
		a.LatestMetrics = make(map[string]interface{})
	}

	// Store in appropriate bucket based on metric_category
	metricCategory, _ := metrics["metric_category"].(string)
	switch metricCategory {
	case "system_metrics":
		a.SystemMetrics = metrics
	case "vpn_metrics":
		a.VPNMetrics = metrics
	default:
		// Fallback: merge all metrics
		for key, value := range metrics {
			a.LatestMetrics[key] = value
		}
	}
}

// GetLatestMetrics returns the latest metrics
func (a *AgentConnection) GetLatestMetrics() map[string]interface{} {
	a.mutex.RLock()
	defer a.mutex.RUnlock()
	return a.LatestMetrics
}

// GetSystemMetrics returns system metrics only
func (a *AgentConnection) GetSystemMetrics() map[string]interface{} {
	a.mutex.RLock()
	defer a.mutex.RUnlock()
	return a.SystemMetrics
}

// GetVPNMetrics returns VPN metrics only
func (a *AgentConnection) GetVPNMetrics() map[string]interface{} {
	a.mutex.RLock()
	defer a.mutex.RUnlock()
	return a.VPNMetrics
}
