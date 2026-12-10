package main

import (
	"context"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// handleAuth handles authentication response
func (w *WebSocketAgent) handleAuth(msg GatewayMessage) {
	logger.Debug("handleAuth called - msg.Data: %+v", msg.Data)
	authenticated, ok := msg.Data["authenticated"].(bool)
	logger.Debug("handleAuth - authenticated=%v, type_assert_ok=%v", authenticated, ok)

	w.mutex.Lock()
	w.authenticated = authenticated
	w.mutex.Unlock()

	if authenticated {
		logger.Info("Successfully authenticated with gateway")
		// Pin the gateway's update-signing key on first use. Runs before any
		// later message (an update can only follow this auth response), so a
		// first update is already verified against the pinned key.
		announcedKey, _ := msg.Data["agent_signing_pub_key_hex"].(string)
		pinGatewaySigningKey(announcedKey)
		// Request autostart overlay peers after successful authentication
		go w.requestAutostartOverlayPeers()
	} else {
		logger.Warning("Authentication failed")
	}

	// Send authentication result to waiting goroutine
	// Use short timeout to avoid blocking if channel is not being read
	select {
	case w.authResponseCh <- authenticated:
		logger.Debug("Auth response sent to channel: authenticated=%v", authenticated)
	case <-time.After(5 * time.Second):
		logger.Warning("Auth response channel timeout - no receiver waiting (authenticated=%v)", authenticated)
	}
}

// handleCommand handles command from gateway
func (w *WebSocketAgent) handleCommand(msg GatewayMessage) {
	logger.Info("handleCommand called with type=%s", msg.Type)

	// Debug: log all Data keys at INFO level for visibility
	dataKeys := make([]string, 0, len(msg.Data))
	for k := range msg.Data {
		dataKeys = append(dataKeys, k)
	}
	logger.Info("handleCommand Data keys: %v", dataKeys)

	// Debug: specifically log command_type and command_id if present
	if cmdType, ok := msg.Data["command_type"].(string); ok {
		logger.Info("handleCommand found command_type: %s", cmdType)
	}
	if cmdID, ok := msg.Data["command_id"].(string); ok {
		logger.Info("handleCommand found command_id: %s", cmdID)
	}

	// Check if this is an Enterprise C&C command (has command_id)
	if commandID, ok := msg.Data["command_id"].(string); ok && commandID != "" {
		logger.Info("Enterprise C&C command detected: command_id=%s", commandID)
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
	logger.Info("handleCommand executing legacy command: %s", command)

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
	case "suricata_update_rules":
		responseType = "suricata_update_rules_response"
	case "suricata_reload_rules":
		responseType = "suricata_reload_rules_response"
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

	_ = w.sendMessage(response)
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
	vpnMonitorIntervalStr, _ := msg.Data["vpn_monitor_interval"].(string)
	crowdsecIntervalStr, _ := msg.Data["crowdsec_report_interval"].(string)
	firewallIntervalStr, _ := msg.Data["firewall_drift_check_interval"].(string)
	vpnTrafficIntervalStr, _ := msg.Data["vpn_traffic_metrics_interval"].(string)
	overlayHealthIntervalStr, _ := msg.Data["overlay_health_check_interval"].(string)

	// Extract overlay configuration
	overlayVethBaseSubnet, _ := msg.Data["overlay_veth_base_subnet"].(string)
	overlayVethPrefixLength, _ := msg.Data["overlay_veth_prefix_length"].(float64) // JSON numbers are float64

	// Extract DNS networks configuration (networks that need return routes from exit namespaces)
	var dnsNetworks []string
	if dnsNetworksRaw, ok := msg.Data["dns_networks"].([]interface{}); ok {
		for _, network := range dnsNetworksRaw {
			if networkStr, ok := network.(string); ok {
				dnsNetworks = append(dnsNetworks, networkStr)
			}
		}
	}

	// Parse intervals with defaults
	metricsInterval := 2 * time.Second
	if metricsIntervalStr != "" {
		if parsed, err := time.ParseDuration(metricsIntervalStr); err == nil {
			metricsInterval = parsed
		} else {
			logger.Warning("Invalid metrics_collection_interval from Gateway: %s, using default %v", metricsIntervalStr, metricsInterval)
		}
	}

	vpnMonitorInterval := 2 * time.Second
	if vpnMonitorIntervalStr != "" {
		if parsed, err := time.ParseDuration(vpnMonitorIntervalStr); err == nil {
			vpnMonitorInterval = parsed
		} else {
			logger.Warning("Invalid vpn_monitor_interval from Gateway: %s, using default %v", vpnMonitorIntervalStr, vpnMonitorInterval)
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

	vpnTrafficInterval := 30 * time.Second
	if vpnTrafficIntervalStr != "" {
		if parsed, err := time.ParseDuration(vpnTrafficIntervalStr); err == nil {
			vpnTrafficInterval = parsed
		} else {
			logger.Warning("Invalid vpn_traffic_metrics_interval from Gateway: %s, using default %v", vpnTrafficIntervalStr, vpnTrafficInterval)
		}
	}

	overlayHealthInterval := 5 * time.Minute
	if overlayHealthIntervalStr != "" {
		if parsed, err := time.ParseDuration(overlayHealthIntervalStr); err == nil {
			overlayHealthInterval = parsed
		} else {
			logger.Warning("Invalid overlay_health_check_interval from Gateway: %s, using default %v", overlayHealthIntervalStr, overlayHealthInterval)
		}
	}

	// Update runtime config with all intervals
	w.UpdateRuntimeConfig(metricsInterval, vpnMonitorInterval, crowdsecInterval, firewallInterval, vpnTrafficInterval, overlayHealthInterval)

	// Update overlay configuration
	if overlayVethBaseSubnet != "" {
		w.UpdateOverlayConfig(overlayVethBaseSubnet, int(overlayVethPrefixLength))
		logger.Info("Overlay configuration applied - VethBaseSubnet: %s, PrefixLength: %d",
			overlayVethBaseSubnet, int(overlayVethPrefixLength))
	}

	// Update DNS networks configuration
	if len(dnsNetworks) > 0 {
		w.SetDNSNetworks(dnsNetworks)
		logger.Info("DNS networks configuration applied: %v", dnsNetworks)
	}

	// v0.8.3.0: per-agent DNS bypass enforcement (DoT/DoH block via iptables).
	// Mode comes from the gateway's agent_configurations.dns_enforcement_mode
	// column. Default 'off' = no enforcement. Mode-change is applied
	// idempotently — calling with the same mode after rules are already in
	// place is a no-op; switching modes flushes and re-fills the chain
	// atomically. Failure here is non-fatal: log and continue, the next
	// system-config tick will retry.
	dnsEnforceMode, _ := msg.Data["dns_enforcement_mode"].(string)
	dnsPrimaryV4, _ := msg.Data["dns_ipv4_primary"].(string)
	dnsPrimaryV6, _ := msg.Data["dns_ipv6_primary"].(string)
	if err := w.applyDNSEnforcement(dnsEnforceMode, dnsPrimaryV4, dnsPrimaryV6); err != nil {
		logger.Warning("DNS enforcement (mode=%q) failed: %v", dnsEnforceMode, err)
	}

	logger.Info("System configuration applied - Metrics: %v, VPNMonitor: %v, CrowdSec: %v, Firewall: %v, VPNTraffic: %v, OverlayHealth: %v",
		metricsInterval, vpnMonitorInterval, crowdsecInterval, firewallInterval, vpnTrafficInterval, overlayHealthInterval)
}

// handleOverlayConfigUpdate handles overlay network configuration update from gateway
// When the veth subnet changes, all namespaces must be rebuilt with the new config
func (w *WebSocketAgent) handleOverlayConfigUpdate(msg GatewayMessage) {
	logger.Info("Received overlay configuration update from Gateway")

	// Extract overlay configuration
	newBaseSubnet, _ := msg.Data["overlay_veth_base_subnet"].(string)
	newPrefixLength, _ := msg.Data["overlay_veth_prefix_length"].(float64) // JSON numbers are float64

	// Extract DNS networks configuration (networks that need return routes from exit namespaces)
	var dnsNetworks []string
	if dnsNetworksRaw, ok := msg.Data["dns_networks"].([]interface{}); ok {
		for _, network := range dnsNetworksRaw {
			if networkStr, ok := network.(string); ok {
				dnsNetworks = append(dnsNetworks, networkStr)
			}
		}
	}

	// Update DNS networks if provided (can be updated independently of veth subnet)
	if len(dnsNetworks) > 0 {
		w.SetDNSNetworks(dnsNetworks)
		logger.Info("DNS networks configuration updated: %v", dnsNetworks)
	}

	if newBaseSubnet == "" {
		logger.Warning("Empty overlay config received, ignoring")
		return
	}

	// Get current config to check if it changed
	oldBaseSubnet, oldPrefixLength := GetOverlayNetworkConfig()

	// Check if config actually changed
	if oldBaseSubnet == newBaseSubnet && oldPrefixLength == int(newPrefixLength) {
		logger.Info("Overlay configuration unchanged, no rebuild needed")
		return
	}

	logger.Info("Overlay configuration changed: %s/%d -> %s/%d - triggering rebuild",
		oldBaseSubnet, oldPrefixLength, newBaseSubnet, int(newPrefixLength))

	// Rebuild all namespaces with new config
	go w.rebuildAllOverlayNamespaces(newBaseSubnet, int(newPrefixLength))
}

// rebuildAllOverlayNamespaces tears down all namespaces and rebuilds with new veth config
func (w *WebSocketAgent) rebuildAllOverlayNamespaces(newBaseSubnet string, newPrefixLength int) {
	logger.Info("Starting overlay namespace rebuild with new config: %s/%d", newBaseSubnet, newPrefixLength)

	// Get overlay state
	if w.overlayState == nil {
		logger.Warning("No overlay state available, skipping rebuild")
		SetOverlayNetworkConfig(newBaseSubnet, newPrefixLength)
		return
	}

	// Get all namespaces that need to be rebuilt
	allNamespaces := w.overlayState.GetAllNamespaces()
	if len(allNamespaces) == 0 {
		logger.Info("No namespaces to rebuild, just updating config")
		SetOverlayNetworkConfig(newBaseSubnet, newPrefixLength)
		return
	}

	logger.Info("Rebuilding %d overlay namespaces", len(allNamespaces))

	// Step 1: Tear down all namespaces with OLD config (to cleanup old veth IPs and iptables)
	for _, entry := range allNamespaces {
		logger.Info("Tearing down namespace %s (peer ID: %d, subnet: %s) with old config", entry.PeerName, entry.PeerID, entry.VethSubnet)
		if err := CleanupNamespaceWithIPTables(entry.PeerName, entry.PeerID, entry.VethSubnet); err != nil {
			logger.Warning("Failed to cleanup namespace %s: %v", entry.PeerName, err)
		}
	}

	// Step 2: Update the global config to new values
	SetOverlayNetworkConfig(newBaseSubnet, newPrefixLength)
	logger.Info("Updated overlay config to: %s/%d", newBaseSubnet, newPrefixLength)

	// Step 3: Rebuild all namespaces with NEW config
	startupMgr := NewOverlayStartupManager(w.overlayState, w)
	ctx := context.Background()

	for _, entry := range allNamespaces {
		if !entry.Autostart {
			logger.Debug("Skipping non-autostart namespace %s", entry.PeerName)
			continue
		}

		logger.Info("Rebuilding namespace %s (peer ID: %d) with new config", entry.PeerName, entry.PeerID)
		entry.Status = "rebuilding"

		if err := startupMgr.startNamespaceWithRetry(ctx, entry); err != nil {
			logger.Error("Failed to rebuild namespace %s: %v", entry.PeerName, err)
			entry.Status = "error"
			entry.LastError = err.Error()
		} else {
			entry.Status = "active"
			entry.LastError = ""
		}
	}

	// Step 4: Save updated state
	if err := w.overlayState.Save(); err != nil {
		logger.Warning("Failed to save overlay state after rebuild: %v", err)
	}

	logger.Info("Overlay namespace rebuild completed")
}
