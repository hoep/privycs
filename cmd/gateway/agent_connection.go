package main

import (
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
	mutex          sync.RWMutex
	commandChannel chan GatewayMessage
}

// NewAgentConnection creates a new agent connection
func NewAgentConnection(conn *websocket.Conn, remoteAddr string) *AgentConnection {
	return &AgentConnection{
		Conn:           conn,
		RemoteAddr:     remoteAddr,
		ConnectedAt:    time.Now(),
		LastHeartbeat:  time.Now(),
		commandChannel: make(chan GatewayMessage, 10),
		MetricsBuffer:  make([]GatewayMessage, 0),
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
	select {
	case a.commandChannel <- command:
		return nil
	case <-time.After(5 * time.Second):
		return ErrCommandTimeout
	}
}

// Close closes the agent connection
func (a *AgentConnection) Close() {
	if a.Conn != nil {
		a.Conn.Close()
	}
	if a.commandChannel != nil {
		close(a.commandChannel)
	}
}

// IsAlive checks if the connection is still alive
func (a *AgentConnection) IsAlive(timeout time.Duration) bool {
	return time.Since(a.GetLastHeartbeat()) < timeout
}