package main

import (
	"fmt"
	"log"
	"time"

	"github.com/hoep/privycs/cmd/agent/infrastructure/vpn"
	"github.com/hoep/privycs/cmd/agent/infrastructure/wireguard"
)

// initWebSocketAgent initializes the WebSocket agent for gateway connection
func initWebSocketAgent(serverID, location string) *WebSocketAgent {
	config, err := loadPrivycsConfig()
	if err != nil {
		log.Printf("Warning: Failed to load config for WebSocket agent: %v", err)
		log.Printf("Using default WebSocket configuration")

		// Default configuration - use localhost as fallback
		wsConfig := &GatewayClientConfig{
			GatewayURL:        "ws://localhost:8090/ws/agent",
			AgentID:           serverID,
			Location:          location,
			Token:             "default-token", // TODO: Implement proper JWT
			SkipTLSVerify:     true,
			ReconnectInterval: 5 * time.Second,
			HeartbeatInterval: 30 * time.Second,
		}

		return NewWebSocketAgent(wsConfig)
	}

	// Use gateway URL from config if available, otherwise build from gateway config
	gatewayURL := config.Agent.GatewayURL
	if gatewayURL == "" {
		// Fallback: build URL from gateway configuration
		gatewayHost := "localhost"
		if config.Gateway.Host != "" && config.Gateway.Host != "0.0.0.0" {
			gatewayHost = config.Gateway.Host
		}
		gatewayURL = fmt.Sprintf("ws://%s:%d/ws/agent", gatewayHost, config.Gateway.Port)
	}

	wsConfig := &GatewayClientConfig{
		GatewayURL:        gatewayURL,
		AgentID:           serverID,
		Location:          location,
		Token:             "agent-token-" + serverID, // TODO: Implement proper JWT
		SkipTLSVerify:     true,                      // For self-signed certificates
		ReconnectInterval: 5 * time.Second,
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
