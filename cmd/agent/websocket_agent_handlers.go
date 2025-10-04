package main

import (
	"log"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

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

// handleConfigUpdate handles configuration updates pushed from gateway
func (w *WebSocketAgent) handleConfigUpdate(msg GatewayMessage) {
	module, ok := msg.Data["module"].(string)
	if !ok {
		log.Printf("[ERROR] Config update missing module field")
		return
	}

	config, ok := msg.Data["config"].(map[string]interface{})
	if !ok {
		log.Printf("[ERROR] Config update missing config field")
		return
	}

	log.Printf("[INFO] Received config update for module: %s", module)

	// Handle different module types
	switch module {
	case "endpoint":
		w.handleEndpointConfigUpdate(config)
	default:
		log.Printf("[WARNING] Unknown config module: %s", module)
	}
}

// handleEndpointConfigUpdate applies endpoint configuration from gateway
func (w *WebSocketAgent) handleEndpointConfigUpdate(config map[string]interface{}) {
	// Extract endpoint configuration
	publicIPv4, _ := config["public_ipv4"].(string)
	publicIPv6, _ := config["public_ipv6"].(string)
	publicFQDN, _ := config["public_fqdn"].(string)
	endpointPreference, _ := config["endpoint_preference"].(string)
	managedByGateway, _ := config["managed_by_gateway"].(bool)

	log.Printf("[INFO] Applying endpoint configuration - IPv4: %s, IPv6: %s, FQDN: %s, Preference: %s, Managed: %v",
		publicIPv4, publicIPv6, publicFQDN, endpointPreference, managedByGateway)

	// Store configuration in agent's state to prevent auto-detection override
	w.mutex.Lock()
	if w.config.EndpointConfig == nil {
		w.config.EndpointConfig = make(map[string]interface{})
	}
	w.config.EndpointConfig["public_ipv4"] = publicIPv4
	w.config.EndpointConfig["public_ipv6"] = publicIPv6
	w.config.EndpointConfig["public_fqdn"] = publicFQDN
	w.config.EndpointConfig["endpoint_preference"] = endpointPreference
	w.config.EndpointConfig["managed_by_gateway"] = managedByGateway
	w.mutex.Unlock()

	log.Printf("[SUCCESS] Endpoint configuration applied and stored - auto-detection will be skipped")
}
