package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/hoep/privycs/cmd/agent/infrastructure/timeseries"
	"github.com/hoep/privycs/cmd/agent/infrastructure/vpn"
	"github.com/hoep/privycs/cmd/agent/infrastructure/wireguard"
)

// Agent represents the Privycs Agent
type Agent struct {
	serverID          string
	location          string
	vpnManager        *vpn.AgentVPNManager
	deploymentService *vpn.RemoteDeploymentService
	metricsService    *vpn.MetricsWebSocketService
	metricsCollector  interface{} // Now supports both old and new collectors
	wireguardMonitor  *wireguard.WireGuardMonitor
	wsAgent           *WebSocketAgent
	apiPort           int
	metricsPort       int
	monitoringEnabled bool
}

// NewAgent creates a new Privycs Agent
func NewAgent(serverID, location string, apiPort int) *Agent {
	return NewAgentWithPorts(serverID, location, apiPort, 8081)
}

// NewAgentWithPorts creates a new agent instance with custom ports
func NewAgentWithPorts(serverID, location string, apiPort, metricsPort int) *Agent {
	// Initialize core services
	vpnManager := vpn.NewAgentVPNManager(serverID, location)
	deploymentService := vpn.NewRemoteDeploymentService(vpnManager, apiPort)
	metricsService := createMetricsService(vpnManager, serverID, metricsPort)

	// Initialize WebSocket connection to gateway
	wsAgent := initWebSocketAgent(serverID, location)
	metricsCollector := initWSMetricsCollector(serverID, location, wsAgent, vpnManager)
	wireguardMonitor := initWireGuardMonitor("", serverID) // No DB connection needed

	return &Agent{
		serverID:          serverID,
		location:          location,
		vpnManager:        vpnManager,
		deploymentService: deploymentService,
		metricsService:    metricsService,
		metricsCollector:  metricsCollector,
		wireguardMonitor:  wireguardMonitor,
		wsAgent:           wsAgent,
		apiPort:           apiPort,
		metricsPort:       metricsPort,
		monitoringEnabled: true,
	}
}

// createMetricsService creates and initializes the metrics service
func createMetricsService(vpnManager *vpn.AgentVPNManager, serverID string, port int) *vpn.MetricsWebSocketService {
	service, err := vpn.NewMetricsWebSocketService(vpnManager, "", serverID, port)
	if err != nil {
		log.Fatalf("Failed to create metrics service: %v", err)
	}
	return service
}

// initMetricsCollector initializes the metrics collector
func initMetricsCollector(dbConnString, serverID string) *timeseries.MetricsCollector {
	collector, err := timeseries.NewMetricsCollector(dbConnString, serverID, 5*time.Second)
	if err != nil {
		log.Printf("Warning: Failed to initialize metrics collector: %v", err)
		log.Printf("Time-series metrics will not be stored in database")
		return nil
	}
	log.Printf("Time-series metrics collector initialized successfully")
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

// initWebSocketAgent initializes the WebSocket agent for gateway connection
func initWebSocketAgent(serverID, location string) *WebSocketAgent {
	log.Printf("DEBUG: Starting WebSocket agent initialization for %s at %s", serverID, location)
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

// Start starts the agent
func (a *Agent) Start(ctx context.Context) error {
	log.Printf("Starting Privycs Agent - Server ID: %s, Location: %s", a.serverID, a.location)

	// Initialize VPN manager
	if err := a.vpnManager.Initialize(ctx); err != nil {
		return fmt.Errorf("failed to initialize VPN manager: %w", err)
	}
	log.Println("VPN manager initialized successfully")

	// Start remote deployment service
	if err := a.deploymentService.Start(ctx); err != nil {
		return fmt.Errorf("failed to start deployment service: %w", err)
	}
	log.Printf("Remote deployment service started on port %d", a.apiPort)

	// Start metrics WebSocket service
	go func() {
		a.metricsService.Start()
	}()
	log.Printf("Metrics WebSocket service started on port %d", a.metricsPort)

	// Start WebSocket agent for gateway communication
	if a.wsAgent != nil {
		log.Printf("DEBUG: Starting WebSocket agent...")
		if err := a.wsAgent.Start(); err != nil {
			log.Printf("Failed to start WebSocket agent: %v", err)
		} else {
			log.Printf("WebSocket agent started - connected to gateway")
		}
	} else {
		log.Printf("DEBUG: WebSocket agent is nil - not starting")
	}

	// Start WebSocket metrics collector
	if wsCollector, ok := a.metricsCollector.(*WSMetricsCollector); ok {
		wsCollector.Start()
		log.Printf("WebSocket metrics collector started (5s interval)")
	}

	// Start WireGuard monitor
	if a.wireguardMonitor != nil {
		go func() {
			a.wireguardMonitor.Start()
		}()
		log.Printf("WireGuard monitor started (10s interval)")
	}

	// Setup health monitoring
	if a.monitoringEnabled {
		a.setupHealthMonitoring()
		log.Println("Health monitoring enabled")
	}

	log.Println("Privycs Agent started successfully")
	return nil
}

// Stop stops the agent
func (a *Agent) Stop(ctx context.Context) error {
	log.Println("Stopping Privycs Agent...")

	// Stop deployment service
	if err := a.deploymentService.Stop(ctx); err != nil {
		log.Printf("Error stopping deployment service: %v", err)
	}

	// Stop metrics service
	a.metricsService.Stop()
	log.Println("Metrics WebSocket service stopped")

	// Stop WebSocket agent
	if a.wsAgent != nil {
		a.wsAgent.Stop()
		log.Println("WebSocket agent stopped")
	}

	// Stop WebSocket metrics collector
	if wsCollector, ok := a.metricsCollector.(*WSMetricsCollector); ok {
		wsCollector.Stop()
		log.Println("WebSocket metrics collector stopped")
	}

	// Stop WireGuard monitor
	if a.wireguardMonitor != nil {
		a.wireguardMonitor.Stop()
		log.Println("WireGuard monitor stopped")
	}

	// Stop VPN manager
	if err := a.vpnManager.Stop(ctx); err != nil {
		log.Printf("Error stopping VPN manager: %v", err)
	}

	log.Println("Privycs Agent stopped")
	return nil
}

// setupHealthMonitoring sets up health monitoring callbacks
func (a *Agent) setupHealthMonitoring() {
	healthStatus := a.vpnManager.GetHealthStatus()

	// Log initial health status
	for service, result := range healthStatus {
		status := "unhealthy"
		if result.Healthy {
			status = "healthy"
		}
		log.Printf("Service %s is %s", service, status)
	}

	// This would set up periodic health monitoring in a production system
	go a.healthMonitoringLoop()
}

// healthMonitoringLoop runs the health monitoring loop
func (a *Agent) healthMonitoringLoop() {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			a.logHealthStatus()
		}
	}
}

// logHealthStatus logs current health status
func (a *Agent) logHealthStatus() {
	healthStatus := a.vpnManager.GetHealthStatus()
	deploymentStatus := a.vpnManager.GetStatus()

	log.Printf("Overall deployment state: %s", deploymentStatus.OverallState)

	healthyCount := 0
	totalServices := len(healthStatus)

	for service, result := range healthStatus {
		if result.Healthy {
			healthyCount++
		} else {
			log.Printf("Service %s is unhealthy: %s", service, result.Error)
		}
	}

	if totalServices > 0 {
		healthPercentage := float64(healthyCount) / float64(totalServices) * 100
		log.Printf("Health status: %d/%d services healthy (%.1f%%)", healthyCount, totalServices, healthPercentage)
	}
}

// getAgentConfiguration loads configuration from environment variables
func getAgentConfiguration() (string, string, int) {
	serverID := os.Getenv("PRIVYCS_SERVER_ID")
	if serverID == "" {
		hostname, err := os.Hostname()
		if err != nil {
			serverID = fmt.Sprintf("agent-%d", time.Now().Unix())
		} else {
			serverID = fmt.Sprintf("agent-%s", hostname)
		}
	}

	location := os.Getenv("PRIVYCS_LOCATION")
	if location == "" {
		if hostname, err := os.Hostname(); err == nil {
			location = hostname
		} else {
			location = fmt.Sprintf("host-%d", time.Now().Unix())
		}
	}

	apiPort := 8080
	if port := os.Getenv("PRIVYCS_API_PORT"); port != "" {
		if parsedPort, err := strconv.Atoi(port); err == nil {
			apiPort = parsedPort
		}
	}

	return serverID, location, apiPort
}

// main is the entry point for the agent
func main() {
	serverID, location, apiPort := getAgentConfigFromJSON()

	// Create agent
	agent := NewAgent(serverID, location, apiPort)

	// Setup signal handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Start agent
	if err := agent.Start(ctx); err != nil {
		log.Fatalf("Failed to start agent: %v", err)
	}

	// Wait for shutdown signal
	<-sigChan
	log.Println("Received shutdown signal")

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := agent.Stop(shutdownCtx); err != nil {
		log.Printf("Error during shutdown: %v", err)
	}

	log.Println("Agent shutdown complete")
}
