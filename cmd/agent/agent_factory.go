package main

import (
	"log"
	"time"

	"github.com/hoep/privycs/cmd/agent/infrastructure/vpn"
	"github.com/hoep/privycs/cmd/agent/infrastructure/wireguard"
)

// initWebSocketAgent initializes the WebSocket agent for gateway connection
func initWebSocketAgent(serverID, location string) *WebSocketAgent {
	config, err := loadPrivycsConfig()
	if err != nil {
		log.Fatalf("Cannot create WebSocket agent: failed to load config: %v", err)
	}

	// Use gateway URL from config - must be configured
	gatewayURL := config.Agent.GatewayURL
	if gatewayURL == "" {
		log.Fatalf("Gateway URL not configured in privycs.json - agent.gateway_url is required")
	}

	wsConfig := &GatewayClientConfig{
		GatewayURL:        gatewayURL,
		AgentID:           serverID,
		Location:          location,
		Token:             "agent-token-" + serverID, // TODO: Implement proper JWT
		SkipTLSVerify:     true,                      // For self-signed certificates
		ReconnectInterval: 31 * time.Second,         // Quick reconnect when metrics flow shows disconnected (>30s)
		HeartbeatInterval: 30 * time.Second,
	}

	agent := NewWebSocketAgent(wsConfig)
	log.Printf("WebSocket agent initialized for gateway: %s", wsConfig.GatewayURL)
	return agent
}

// initWSMetricsCollector initializes the WebSocket metrics collector
func initWSMetricsCollector(serverID, location string, wsAgent *WebSocketAgent, vpnManager *vpn.AgentVPNManager) *WSMetricsCollector {
	collector := NewWSMetricsCollector(serverID, location, wsAgent, vpnManager)
	log.Printf("WebSocket metrics collector initialized for agent %s", serverID)
	return collector
}

// initWireGuardMonitor initializes the WireGuard monitor
func initWireGuardMonitor(dbConnString, serverID string) *wireguard.WireGuardMonitor {
	monitor, err := wireguard.NewWireGuardMonitor(dbConnString, serverID, 10*time.Second)
	if err != nil {
		log.Printf("Warning: Failed to initialize WireGuard monitor: %v", err)
		log.Printf("WireGuard interfaces will not be monitored")
		return nil
	}
	log.Printf("WireGuard monitor initialized successfully")
	return monitor
}
