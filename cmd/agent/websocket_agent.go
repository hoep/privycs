package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hoep/privycs/pkg/logger"
)

// WebSocketAgent handles WebSocket connection to gateway
type WebSocketAgent struct {
	config        *GatewayClientConfig
	conn          *websocket.Conn
	authenticated   bool
	encryptionKey   string // Agent-specific encryption key (memory only)
	reconnectCh     chan bool
	stopCh          chan bool
	metricsCh       chan interface{}
	statusCh        chan interface{}
	mutex           sync.RWMutex
	writeMutex      sync.Mutex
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
// log.Printf("Starting WebSocket agent for gateway connection")

	// Start connection manager
	go w.connectionManager()

	// Start metrics sender
	go w.metricsSender()

	// Start heartbeat
	go w.heartbeatSender()

	// Try initial connection, but don't fail if it doesn't work - let reconnect handle it
	if err := w.connect(); err != nil {
// log.Printf("Initial connection failed: %v - will retry via reconnect mechanism", err)
		go func() {
			w.reconnectCh <- true
		}()
	}

	return nil
}

// Stop stops the WebSocket agent
func (w *WebSocketAgent) Stop() error {
// log.Println("Stopping WebSocket agent...")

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
// log.Printf("Connecting to gateway: %s", w.config.GatewayURL)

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
		TLSClientConfig:  tlsConfig,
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

// log.Println("Connected to gateway, sending authentication...")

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
// log.Println("Message handler stopped")
		w.reconnectCh <- true
	}()

	for {
		// Check connection state on EVERY iteration to prevent race conditions
		w.mutex.RLock()
		conn := w.conn
		w.mutex.RUnlock()

		// Check for nil connection to prevent panic
		if conn == nil {
			log.Printf("WebSocket connection is nil, returning from messageHandler")
			return
		}

		var msg GatewayMessage
		err := conn.ReadJSON(&msg)
		if err != nil {
// log.Printf("Failed to read message from gateway: %v", err)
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
		case "encryption_key":
			w.handleEncryptionKey(msg)
		default:
// log.Printf("Unknown message type from gateway: %s", msg.Type)
		}
	}
}

// handleAuth handles authentication response
func (w *WebSocketAgent) handleAuth(msg GatewayMessage) {
	authenticated, _ := msg.Data["authenticated"].(bool)
	if authenticated {
// log.Println("Successfully authenticated with gateway")
		w.authenticated = true
	} else {
// log.Println("Authentication failed")
		w.authenticated = false
	}
}

// handleCommand handles command from gateway
func (w *WebSocketAgent) handleCommand(msg GatewayMessage) {
// log.Printf("Received command from gateway: %v", msg.Data)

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
	// FIXED: Don't respond to heartbeats to avoid ping-pong loop
	// Just acknowledge receipt - no response needed
}

// handleConfig handles configuration updates including log level
func (w *WebSocketAgent) handleConfig(msg GatewayMessage) {
	// Check for explicit log level update (takes priority)
	if logLevel, ok := msg.Data["log_level"].(string); ok {
		w.updateLogLevel(logLevel)
		return // Don't override with enable_debug if explicit level is set
	}
	
	// Only fall back to enable_debug if no explicit log_level was provided
	if debugEnabled, ok := msg.Data["enable_debug"].(bool); ok {
		if debugEnabled {
			w.updateLogLevel("debug")
		} else {
			w.updateLogLevel("info")
		}
	}
}

// updateLogLevel updates the agent's log level dynamically
func (w *WebSocketAgent) updateLogLevel(level string) {
	// Map string to logger level
	var newLevel logger.LogLevel
	switch strings.ToLower(level) {
	case "debug":
		newLevel = logger.DEBUG
	case "info":
		newLevel = logger.INFO
	case "warning", "warn":
		newLevel = logger.WARNING
	case "error":
		newLevel = logger.ERROR
	default:
		newLevel = logger.INFO
	}
	
	// Update global logger level
	logger.SetGlobalLevel(newLevel)
	logger.Info("Log level updated to: %s", level)
}

// handleEncryptionKey handles encryption key distribution from gateway
func (w *WebSocketAgent) handleEncryptionKey(msg GatewayMessage) {
	encryptionKey, ok := msg.Data["encryption_key"].(string)
	if !ok || encryptionKey == "" {
		log.Printf("ERROR: Invalid encryption key received from gateway")
		return
	}

	// Store key in memory only (never write to disk)
	w.mutex.Lock()
	w.encryptionKey = encryptionKey
	w.mutex.Unlock()

	log.Printf("SUCCESS: Received and stored encryption key from gateway")

	// Notify WireGuard monitor that encryption key is available
	w.notifyEncryptionKeyAvailable()
}

// GetEncryptionKey returns the current encryption key (thread-safe)
func (w *WebSocketAgent) GetEncryptionKey() string {
	w.mutex.RLock()
	defer w.mutex.RUnlock()
	return w.encryptionKey
}

// HasEncryptionKey checks if encryption key is available
func (w *WebSocketAgent) HasEncryptionKey() bool {
	w.mutex.RLock()
	defer w.mutex.RUnlock()
	return w.encryptionKey != ""
}

// notifyEncryptionKeyAvailable notifies other components that encryption key is ready
func (w *WebSocketAgent) notifyEncryptionKeyAvailable() {
	// This will be called by the main agent to activate WireGuard monitor
	log.Printf("Encryption key available - WireGuard monitor can be activated")
}

// executeCommand executes a command received from gateway
func (w *WebSocketAgent) executeCommand(command string, args map[string]interface{}) *CommandResult {
// log.Printf("Executing command: %s with args: %v", command, args)

	switch command {
	case "restart_service":
		return w.restartService(args)
	case "get_status":
		return w.getStatus()
	case "update_config":
		return w.updateConfig(args)
	case "update_wireguard_config":
		return w.updateWireguardConfig(args)
	case "add_wireguard_peer":
		return w.addWireguardPeer(args)
	case "remove_wireguard_peer":
		return w.removeWireguardPeer(args)
	case "restart_wireguard_interface":
		return w.restartWireguardInterface(args)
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
// log.Printf("Restarting service: %s", serviceName)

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
// log.Printf("Updating configuration: %v", args)

	// TODO: Implement configuration update
	return &CommandResult{
		Success: true,
		Result:  "Configuration updated",
	}
}

// updateWireguardConfig updates WireGuard interface configuration
func (w *WebSocketAgent) updateWireguardConfig(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface"].(string)
	configContent, _ := args["config"].(string)
	
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface name required",
		}
	}
	
	if configContent == "" {
		return &CommandResult{
			Success: false,
			Error:   "config content required", 
		}
	}
	
	// Write config to /etc/wireguard/
	configPath := fmt.Sprintf("/etc/wireguard/%s.conf", interfaceName)
	
	// Stop interface if running
	cmd := exec.Command("wg-quick", "down", interfaceName)
	cmd.Run() // Ignore errors if interface not running
	
	// Write new config
	if err := os.WriteFile(configPath, []byte(configContent), 0600); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to write config: %v", err),
		}
	}
	
	// Start interface with new config
	cmd = exec.Command("wg-quick", "up", interfaceName)
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to start interface: %v", err),
		}
	}
	
	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("WireGuard interface %s updated and restarted", interfaceName),
	}
}

// addWireguardPeer adds a peer to existing WireGuard interface
func (w *WebSocketAgent) addWireguardPeer(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface"].(string)
	publicKey, _ := args["public_key"].(string)
	allowedIPs, _ := args["allowed_ips"].(string)
	endpoint, _ := args["endpoint"].(string)
	
	if interfaceName == "" || publicKey == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface and public_key required",
		}
	}
	
	// Build wg command
	cmdArgs := []string{"set", interfaceName, "peer", publicKey}
	
	if allowedIPs != "" {
		cmdArgs = append(cmdArgs, "allowed-ips", allowedIPs)
	}
	
	if endpoint != "" {
		cmdArgs = append(cmdArgs, "endpoint", endpoint)
	}
	
	cmd := exec.Command("wg", cmdArgs...)
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to add peer: %v", err),
		}
	}
	
	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("Peer %s added to interface %s", publicKey[:12]+"...", interfaceName),
	}
}

// removeWireguardPeer removes a peer from WireGuard interface
func (w *WebSocketAgent) removeWireguardPeer(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface"].(string)
	publicKey, _ := args["public_key"].(string)
	
	if interfaceName == "" || publicKey == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface and public_key required",
		}
	}
	
	cmd := exec.Command("wg", "set", interfaceName, "peer", publicKey, "remove")
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to remove peer: %v", err),
		}
	}
	
	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("Peer %s removed from interface %s", publicKey[:12]+"...", interfaceName),
	}
}

// restartWireguardInterface restarts a WireGuard interface
func (w *WebSocketAgent) restartWireguardInterface(args map[string]interface{}) *CommandResult {
	interfaceName, _ := args["interface"].(string)
	
	if interfaceName == "" {
		return &CommandResult{
			Success: false,
			Error:   "interface name required",
		}
	}
	
	// Stop interface
	cmd := exec.Command("wg-quick", "down", interfaceName)
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to stop interface: %v", err),
		}
	}
	
	// Start interface
	cmd = exec.Command("wg-quick", "up", interfaceName)
	if err := cmd.Run(); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to start interface: %v", err),
		}
	}
	
	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("WireGuard interface %s restarted", interfaceName),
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

// SendMessage sends a custom message to the gateway (for WireGuard sync)
func (w *WebSocketAgent) SendMessage(msg GatewayMessage) error {
	if !w.authenticated {
		return fmt.Errorf("not authenticated with gateway")
	}

	// Set agent ID if not already set
	if msg.AgentID == "" {
		msg.AgentID = w.config.AgentID
	}

	// Set timestamp if not already set
	if msg.Timestamp.IsZero() {
		msg.Timestamp = time.Now()
	}

	return w.sendMessage(msg)
}

// sendMessage sends a message to gateway
func (w *WebSocketAgent) sendMessage(msg GatewayMessage) error {
	w.mutex.RLock()
	conn := w.conn
	w.mutex.RUnlock()

	if conn == nil {
		return fmt.Errorf("no connection to gateway")
	}

	// Protect WebSocket writes with mutex to prevent concurrent write panic
	w.writeMutex.Lock()
	defer w.writeMutex.Unlock()

	return conn.WriteJSON(msg)
}

// metricsSender handles sending metrics to gateway
func (w *WebSocketAgent) metricsSender() {
	for {
		select {
		case metrics := <-w.metricsCh:
			if w.authenticated {
				// Convert metrics to map[string]interface{} safely
				var metricsData map[string]interface{}
				if data, ok := metrics.(map[string]interface{}); ok {
					metricsData = data
				} else {
// log.Printf("ERROR: Unable to convert metrics to map, got type %T", metrics)
					continue
				}

				msg := GatewayMessage{
					Type:      "metrics",
					AgentID:   w.config.AgentID,
					Timestamp: time.Now(),
					Data:      metricsData,
				}

				if err := w.sendMessage(msg); err != nil {
					log.Printf("DEBUG: Failed to send metrics: %v - triggering reconnect", err)
					// Trigger reconnect instead of immediately setting authenticated = false
					go func() {
						w.reconnectCh <- true
					}()
				} else {
				}
			} else {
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
// log.Printf("Failed to send status: %v", err)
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
// log.Printf("Failed to send heartbeat: %v", err)
				}
			}
		case <-w.stopCh:
			return
		}
	}
}

// connectionManager handles reconnection logic
func (w *WebSocketAgent) connectionManager() {
	ticker := time.NewTicker(w.config.ReconnectInterval)
	defer ticker.Stop()

	for {
		select {
		case <-w.reconnectCh:
			log.Println("DEBUG: Connection lost, attempting to reconnect...")

			w.mutex.Lock()
			// Fixed: Don't aggressively reset authenticated - let auth process handle it
			if w.conn != nil {
				w.conn.Close()
				w.conn = nil
			}
			w.mutex.Unlock()

			// Wait before reconnecting
			time.Sleep(w.config.ReconnectInterval)

			// Attempt to reconnect
			if err := w.connect(); err != nil {
				log.Printf("DEBUG: Reconnection failed: %v", err)
				// Don't send to channel - ticker will handle periodic retries
			} else {
				log.Println("DEBUG: Reconnection successful!")
			}

		case <-ticker.C:
			// Only check if connection is completely dead (nil), don't check auth status
			// Auth status gets set asynchronously after connect, so checking it here causes premature disconnects
			w.mutex.RLock()
			connectionExists := w.conn != nil
			w.mutex.RUnlock()

			if !connectionExists {
				log.Println("DEBUG: Connection check: no connection object, attempting to reconnect...")

				// Attempt to reconnect
				if err := w.connect(); err != nil {
					log.Printf("DEBUG: Periodic reconnection failed: %v", err)
				} else {
					log.Println("DEBUG: Periodic reconnection successful!")
				}
			}

		case <-w.stopCh:
			return
		}
	}
}
