package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/url"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// WebSocketAgent handles WebSocket connection to gateway
type WebSocketAgent struct {
	config        *GatewayClientConfig
	conn          *websocket.Conn
	authenticated bool
	reconnectCh   chan bool
	stopCh        chan bool
	metricsCh     chan interface{}
	statusCh      chan interface{}
	mutex         sync.RWMutex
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
}

// GatewayMessage represents messages sent to/from gateway
type GatewayMessage struct {
	Type      string                 `json:"type"`
	AgentID   string                 `json:"agent_id"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
	RequestID string                 `json:"request_id,omitempty"`
}

// NewWebSocketAgent creates a new WebSocket agent
func NewWebSocketAgent(config *GatewayClientConfig) *WebSocketAgent {
	return &WebSocketAgent{
		config:      config,
		reconnectCh: make(chan bool),
		stopCh:      make(chan bool),
		metricsCh:   make(chan interface{}, 100),
		statusCh:    make(chan interface{}, 10),
	}
}

// Start starts the WebSocket agent
func (w *WebSocketAgent) Start() error {
	log.Printf("Starting WebSocket agent for gateway connection")
	
	// Start connection manager
	go w.connectionManager()
	
	// Start metrics sender
	go w.metricsSender()
	
	// Start heartbeat
	go w.heartbeatSender()
	
	return w.connect()
}

// Stop stops the WebSocket agent
func (w *WebSocketAgent) Stop() error {
	log.Println("Stopping WebSocket agent...")
	
	close(w.stopCh)
	
	w.mutex.Lock()
	if w.conn != nil {
		w.conn.Close()
	}
	w.mutex.Unlock()
	
	return nil
}

// connect establishes WebSocket connection to gateway
func (w *WebSocketAgent) connect() error {
	log.Printf("Connecting to gateway: %s", w.config.GatewayURL)
	
	// Parse URL
	u, err := url.Parse(w.config.GatewayURL)
	if err != nil {
		return fmt.Errorf("invalid gateway URL: %w", err)
	}
	
	// Configure TLS
	tlsConfig := &tls.Config{
		InsecureSkipVerify: w.config.SkipTLSVerify,
	}
	
	// Create dialer with TLS config
	dialer := &websocket.Dialer{
		TLSClientConfig: tlsConfig,
		HandshakeTimeout: 45 * time.Second,
	}
	
	// Connect to gateway
	conn, _, err := dialer.Dial(u.String(), nil)
	if err != nil {
		return fmt.Errorf("failed to connect to gateway: %w", err)
	}
	
	w.mutex.Lock()
	w.conn = conn
	w.mutex.Unlock()
	
	log.Println("Connected to gateway, sending authentication...")
	
	// Send authentication
	if err := w.authenticate(); err != nil {
		conn.Close()
		return err
	}
	
	// Start message handler
	go w.messageHandler()
	
	return nil
}

// authenticate sends authentication message to gateway
func (w *WebSocketAgent) authenticate() error {
	authMsg := GatewayMessage{
		Type:      "auth",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"agent_id": w.config.AgentID,
			"location": w.config.Location,
			"token":    w.config.Token,
		},
	}
	
	return w.sendMessage(authMsg)
}

// messageHandler handles incoming messages from gateway
func (w *WebSocketAgent) messageHandler() {
	defer func() {
		log.Println("Message handler stopped")
		w.reconnectCh <- true
	}()
	
	w.mutex.RLock()
	conn := w.conn
	w.mutex.RUnlock()
	
	for {
		var msg GatewayMessage
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Printf("Failed to read message from gateway: %v", err)
			return
		}
		
		// Process message based on type
		switch msg.Type {
		case "auth":
			w.handleAuth(msg)
		case "command":
			w.handleCommand(msg)
		case "heartbeat":
			w.handleHeartbeat(msg)
		case "config":
			w.handleConfig(msg)
		default:
			log.Printf("Unknown message type from gateway: %s", msg.Type)
		}
	}
}

// handleAuth handles authentication response
func (w *WebSocketAgent) handleAuth(msg GatewayMessage) {
	authenticated, _ := msg.Data["authenticated"].(bool)
	if authenticated {
		log.Println("Successfully authenticated with gateway")
		w.authenticated = true
	} else {
		log.Println("Authentication failed")
		w.authenticated = false
	}
}

// handleCommand handles command from gateway
func (w *WebSocketAgent) handleCommand(msg GatewayMessage) {
	log.Printf("Received command from gateway: %v", msg.Data)
	
	command, _ := msg.Data["command"].(string)
	args, _ := msg.Data["arguments"].(map[string]interface{})
	
	// Execute command and send response
	result := w.executeCommand(command, args)
	
	response := GatewayMessage{
		Type:      "response",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"request_id": msg.RequestID,
			"success":    result.Success,
			"result":     result.Result,
			"error":      result.Error,
		},
		RequestID: msg.RequestID,
	}
	
	w.sendMessage(response)
}

// handleHeartbeat responds to heartbeat from gateway
func (w *WebSocketAgent) handleHeartbeat(msg GatewayMessage) {
	response := GatewayMessage{
		Type:      "heartbeat",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"status": "alive",
		},
	}
	w.sendMessage(response)
}

// handleConfig handles configuration updates
func (w *WebSocketAgent) handleConfig(msg GatewayMessage) {
	log.Printf("Received config update: %v", msg.Data)
}

// executeCommand executes a command received from gateway
func (w *WebSocketAgent) executeCommand(command string, args map[string]interface{}) *CommandResult {
	log.Printf("Executing command: %s with args: %v", command, args)
	
	switch command {
	case "restart_service":
		return w.restartService(args)
	case "get_status":
		return w.getStatus()
	case "update_config":
		return w.updateConfig(args)
	default:
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("Unknown command: %s", command),
		}
	}
}

// CommandResult represents command execution result
type CommandResult struct {
	Success bool
	Result  interface{}
	Error   string
}

// restartService restarts a service
func (w *WebSocketAgent) restartService(args map[string]interface{}) *CommandResult {
	serviceName, _ := args["service_name"].(string)
	log.Printf("Restarting service: %s", serviceName)
	
	// TODO: Implement actual service restart
	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("Service %s restarted", serviceName),
	}
}

// getStatus returns agent status
func (w *WebSocketAgent) getStatus() *CommandResult {
	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"agent_id":      w.config.AgentID,
			"location":      w.config.Location,
			"authenticated": w.authenticated,
			"uptime":        time.Since(time.Now()).Seconds(),
		},
	}
}

// updateConfig updates agent configuration
func (w *WebSocketAgent) updateConfig(args map[string]interface{}) *CommandResult {
	log.Printf("Updating configuration: %v", args)
	
	// TODO: Implement configuration update
	return &CommandResult{
		Success: true,
		Result:  "Configuration updated",
	}
}

// SendMetrics sends metrics to gateway
func (w *WebSocketAgent) SendMetrics(metrics interface{}) error {
	if !w.authenticated {
		return fmt.Errorf("not authenticated with gateway")
	}
	
	select {
	case w.metricsCh <- metrics:
		return nil
	default:
		return fmt.Errorf("metrics channel full")
	}
}

// SendStatus sends status update to gateway
func (w *WebSocketAgent) SendStatus(status interface{}) error {
	if !w.authenticated {
		return fmt.Errorf("not authenticated with gateway")
	}
	
	select {
	case w.statusCh <- status:
		return nil
	default:
		return fmt.Errorf("status channel full")
	}
}

// sendMessage sends a message to gateway
func (w *WebSocketAgent) sendMessage(msg GatewayMessage) error {
	w.mutex.RLock()
	conn := w.conn
	w.mutex.RUnlock()
	
	if conn == nil {
		return fmt.Errorf("no connection to gateway")
	}
	
	return conn.WriteJSON(msg)
}

// metricsSender handles sending metrics to gateway
func (w *WebSocketAgent) metricsSender() {
	for {
		select {
		case metrics := <-w.metricsCh:
			if w.authenticated {
				msg := GatewayMessage{
					Type:      "metrics",
					AgentID:   w.config.AgentID,
					Timestamp: time.Now(),
					Data:      map[string]interface{}{"data": metrics},
				}
				
				if err := w.sendMessage(msg); err != nil {
					log.Printf("Failed to send metrics: %v", err)
				}
			}
		case status := <-w.statusCh:
			if w.authenticated {
				msg := GatewayMessage{
					Type:      "status",
					AgentID:   w.config.AgentID,
					Timestamp: time.Now(),
					Data:      map[string]interface{}{"status": status},
				}
				
				if err := w.sendMessage(msg); err != nil {
					log.Printf("Failed to send status: %v", err)
				}
			}
		case <-w.stopCh:
			return
		}
	}
}

// heartbeatSender sends periodic heartbeats to gateway
func (w *WebSocketAgent) heartbeatSender() {
	ticker := time.NewTicker(w.config.HeartbeatInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			if w.authenticated {
				msg := GatewayMessage{
					Type:      "heartbeat",
					AgentID:   w.config.AgentID,
					Timestamp: time.Now(),
					Data: map[string]interface{}{
						"status": "alive",
					},
				}
				
				if err := w.sendMessage(msg); err != nil {
					log.Printf("Failed to send heartbeat: %v", err)
				}
			}
		case <-w.stopCh:
			return
		}
	}
}

// connectionManager handles reconnection logic
func (w *WebSocketAgent) connectionManager() {
	for {
		select {
		case <-w.reconnectCh:
			log.Println("Connection lost, attempting to reconnect...")
			
			w.mutex.Lock()
			w.authenticated = false
			if w.conn != nil {
				w.conn.Close()
				w.conn = nil
			}
			w.mutex.Unlock()
			
			// Wait before reconnecting
			time.Sleep(w.config.ReconnectInterval)
			
			// Attempt to reconnect
			if err := w.connect(); err != nil {
				log.Printf("Reconnection failed: %v", err)
				w.reconnectCh <- true
			}
			
		case <-w.stopCh:
			return
		}
	}
}