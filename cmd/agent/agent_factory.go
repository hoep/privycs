package main

import (
	"fmt"
	"time"

	"github.com/hoep/privycs/cmd/agent/infrastructure/vpn"
	"github.com/hoep/privycs/cmd/agent/infrastructure/wireguard"
	"github.com/hoep/privycs/pkg/logger"
)

// initWebSocketAgent initializes the WebSocket agent for gateway connection.
// It returns an error (rather than calling os.Exit) so callers -- and tests --
// can decide what to do; main() is the only place that turns this into a fatal
// exit. This is what makes the agent constructors testable without a real
// privycs.json killing the test binary.
func initWebSocketAgent(serverID, location string) (*WebSocketAgent, error) {
	config, err := loadPrivycsConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// Use gateway URL from config - must be configured
	gatewayURL := config.Agent.GatewayURL
	if gatewayURL == "" {
		return nil, fmt.Errorf("gateway URL not configured in privycs.json (agent.gateway_url is required)")
	}

	// Enrollment mode: if ServerID is empty but EnrollmentToken is set, enroll first
	if serverID == "" && config.Agent.EnrollmentToken != "" {
		logger.Info("Enrollment mode detected - enrolling with gateway before connecting")
		if err := enrollWithGateway(config); err != nil {
			return nil, fmt.Errorf("enrollment failed: %w", err)
		}
		// Reload config after enrollment (enrollment writes updated config to disk)
		config, err = loadPrivycsConfig()
		if err != nil {
			return nil, fmt.Errorf("failed to reload config after enrollment: %w", err)
		}
		serverID = config.Agent.ServerID
		location = config.Agent.Location
		logger.Info("Enrollment complete: server_id=%s location=%s", serverID, location)
	}

	// Authentication token: the per-agent JWT obtained at enrollment. The legacy
	// "agent-token-"+serverID fallback was REMOVED (P0-2) -- the gateway no longer
	// accepts it, so emitting it only produced a doomed, deprecated handshake. An agent
	// without a JWT must (re-)enroll via an enrollment_token in privycs.json.
	authToken := config.Agent.JWTToken
	if authToken == "" {
		logger.Error("No JWT token -- this agent is not enrolled. Set an enrollment_token in privycs.json to enroll (legacy agent-token- auth was removed for security, P0-2).")
	} else {
		logger.Info("Using JWT authentication for agent %s", serverID)
	}

	wsConfig := &GatewayClientConfig{
		GatewayURL:        gatewayURL,
		AgentID:           serverID,
		Location:          location,
		Token:             authToken,
		SkipTLSVerify:     config.Agent.SkipTLSVerify, // P0-2: default false (verify gateway cert); skip_tls_verify:true only for self-signed gateways
		ReconnectInterval: 10 * time.Second,           // Quick reconnect when metrics flow shows disconnected
		HeartbeatInterval: 30 * time.Second,
	}

	agent := NewWebSocketAgent(wsConfig)
	logger.Info("WebSocket agent initialized for gateway: %s", wsConfig.GatewayURL)
	return agent, nil
}

// initWSMetricsCollector initializes the WebSocket metrics collector
func initWSMetricsCollector(serverID, location string, wsAgent *WebSocketAgent, vpnManager *vpn.AgentVPNManager) *WSMetricsCollector {
	collector := NewWSMetricsCollector(serverID, location, wsAgent, vpnManager)
	logger.Info("WebSocket metrics collector initialized for agent %s", serverID)
	return collector
}

// initWireGuardMonitor initializes the WireGuard monitor (WebSocket-only, no DB)
func initWireGuardMonitor(dbConnString, serverID string) *wireguard.WireGuardMonitor {
	// WireGuard monitor uses WebSocket-only communication, no direct DB connection needed
	// Use same interval as metrics collector for real-time interface state detection
	interval := getMetricsCollectionInterval()
	monitor, err := wireguard.NewWireGuardMonitor(serverID, interval)
	if err != nil {
		logger.Warning("Failed to initialize WireGuard monitor: %v", err)
		logger.Warning("WireGuard configuration sync will not be available")
		return nil
	}
	logger.Info("WireGuard configuration monitor initialized (WebSocket-only, %v interval)", interval)
	return monitor
}
