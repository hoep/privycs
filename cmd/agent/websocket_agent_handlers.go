package main

import (
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// handleAuth handles authentication response
func (w *WebSocketAgent) handleAuth(msg GatewayMessage) {
	authenticated, _ := msg.Data["authenticated"].(bool)

	w.mutex.Lock()
	w.authenticated = authenticated
	w.mutex.Unlock()

	if authenticated {
		logger.Info("Successfully authenticated with gateway")
		// Request autostart overlay peers after successful authentication
		go w.requestAutostartOverlayPeers()
	} else {
		logger.Warning("Authentication failed")
	}

	// Send authentication result to waiting goroutine (non-blocking)
	select {
	case w.authResponseCh <- authenticated:
	default:
		// Channel not ready or already closed, ignore
	}
}

// handleCommand handles command from gateway
func (w *WebSocketAgent) handleCommand(msg GatewayMessage) {
	// Check if this is an Enterprise C&C command (has command_id)
	if commandID, ok := msg.Data["command_id"].(string); ok && commandID != "" {
		// Enterprise C&C command - use new CommandHandler
		if w.commandHandler != nil {
			if err := w.commandHandler.HandleCommandMessage(msg.Data); err != nil {
				logger.Error("Failed to handle Enterprise C&C command: %v", err)
			}
		} else {
			logger.Error("CommandHandler not initialized for Enterprise C&C")
		}
		return
	}

	// Legacy command handling (backward compatibility)
	command, _ := msg.Data["command"].(string)

	// Check if args are nested under "arguments" or "args" key or directly in Data
	var args map[string]interface{}
	if nestedArgs, ok := msg.Data["arguments"].(map[string]interface{}); ok {
		args = nestedArgs
	} else if nestedArgs, ok := msg.Data["args"].(map[string]interface{}); ok {
		// Support "args" key (used by peer.add command)
		args = nestedArgs
	} else {
		// Args are directly in Data map - use the whole Data map as args
		args = msg.Data
	}

	// Execute command and send response
	result := w.executeCommand(command, args)

	// Determine response message type based on command
	responseType := "response"
	switch command {
	case "suricata_check_update":
		responseType = "suricata_check_update_response"
	case "suricata_check_ruleset_update":
		responseType = "suricata_check_ruleset_update_response"
	case "crowdsec_check_update":
		responseType = "crowdsec_check_update_response"
	case "crowdsec_perform_update":
		responseType = "crowdsec_perform_update_response"
	}

	response := GatewayMessage{
		Type:      responseType,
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
		logger.Error("Invalid encryption key received from gateway")
		return
	}

	// Store key in memory only (never write to disk)
	w.mutex.Lock()
	w.encryptionKey = encryptionKey
	w.mutex.Unlock()

	logger.Info("Received and stored encryption key from gateway")

	// Notify WireGuard monitor that encryption key is available
	w.notifyEncryptionKeyAvailable()
}

// handleConfigUpdate handles configuration updates pushed from gateway
func (w *WebSocketAgent) handleConfigUpdate(msg GatewayMessage) {
	module, ok := msg.Data["module"].(string)
	if !ok {
		logger.Error("Config update missing module field")
		return
	}

	config, ok := msg.Data["config"].(map[string]interface{})
	if !ok {
		logger.Error("Config update missing config field")
		return
	}

	logger.Info("Received config update for module: %s", module)

	// Handle different module types
	switch module {
	case "endpoint":
		w.handleEndpointConfigUpdate(config)
	default:
		logger.Warning("Unknown config module: %s", module)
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

	logger.Info("Applying endpoint configuration - IPv4: %s, IPv6: %s, FQDN: %s, Preference: %s, Managed: %v",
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

	logger.Info("Endpoint configuration applied and stored - auto-detection will be skipped")
}

// handleSystemConfig handles system configuration from gateway
func (w *WebSocketAgent) handleSystemConfig(msg GatewayMessage) {
	logger.Info("Received system configuration from Gateway")

	// Extract intervals from config
	metricsIntervalStr, _ := msg.Data["metrics_collection_interval"].(string)
	wireguardIntervalStr, _ := msg.Data["wireguard_monitor_interval"].(string)
	crowdsecIntervalStr, _ := msg.Data["crowdsec_report_interval"].(string)
	firewallIntervalStr, _ := msg.Data["firewall_drift_check_interval"].(string)

	// Extract overlay configuration
	overlayVethBaseSubnet, _ := msg.Data["overlay_veth_base_subnet"].(string)
	overlayVethPrefixLength, _ := msg.Data["overlay_veth_prefix_length"].(float64) // JSON numbers are float64

	// Parse intervals with defaults
	metricsInterval := 2 * time.Second
	if metricsIntervalStr != "" {
		if parsed, err := time.ParseDuration(metricsIntervalStr); err == nil {
			metricsInterval = parsed
		} else {
			logger.Warning("Invalid metrics_collection_interval from Gateway: %s, using default %v", metricsIntervalStr, metricsInterval)
		}
	}

	wireguardInterval := 2 * time.Second
	if wireguardIntervalStr != "" {
		if parsed, err := time.ParseDuration(wireguardIntervalStr); err == nil {
			wireguardInterval = parsed
		} else {
			logger.Warning("Invalid wireguard_monitor_interval from Gateway: %s, using default %v", wireguardIntervalStr, wireguardInterval)
		}
	}

	crowdsecInterval := 5 * time.Minute
	if crowdsecIntervalStr != "" {
		if parsed, err := time.ParseDuration(crowdsecIntervalStr); err == nil {
			crowdsecInterval = parsed
		} else {
			logger.Warning("Invalid crowdsec_report_interval from Gateway: %s, using default %v", crowdsecIntervalStr, crowdsecInterval)
		}
	}

	firewallInterval := 30 * time.Second
	if firewallIntervalStr != "" {
		if parsed, err := time.ParseDuration(firewallIntervalStr); err == nil {
			firewallInterval = parsed
		} else {
			logger.Warning("Invalid firewall_drift_check_interval from Gateway: %s, using default %v", firewallIntervalStr, firewallInterval)
		}
	}

	// Update runtime config
	w.UpdateRuntimeConfig(metricsInterval, wireguardInterval, crowdsecInterval, firewallInterval)

	// Update overlay configuration
	if overlayVethBaseSubnet != "" {
		w.UpdateOverlayConfig(overlayVethBaseSubnet, int(overlayVethPrefixLength))
		logger.Info("Overlay configuration applied - VethBaseSubnet: %s, PrefixLength: %d",
			overlayVethBaseSubnet, int(overlayVethPrefixLength))
	}

	logger.Info("System configuration applied - Metrics: %v, WireGuard: %v, CrowdSec: %v, Firewall: %v",
		metricsInterval, wireguardInterval, crowdsecInterval, firewallInterval)
}

// handleOverlayConfigUpdate handles overlay network configuration update from gateway
func (w *WebSocketAgent) handleOverlayConfigUpdate(msg GatewayMessage) {
	logger.Info("Received overlay configuration update from Gateway")

	// Extract overlay configuration
	overlayVethBaseSubnet, _ := msg.Data["overlay_veth_base_subnet"].(string)
	overlayVethPrefixLength, _ := msg.Data["overlay_veth_prefix_length"].(float64) // JSON numbers are float64

	if overlayVethBaseSubnet != "" {
		w.UpdateOverlayConfig(overlayVethBaseSubnet, int(overlayVethPrefixLength))
		logger.Info("Overlay configuration updated - VethBaseSubnet: %s, PrefixLength: %d",
			overlayVethBaseSubnet, int(overlayVethPrefixLength))
	}
}
