package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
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
	metricsCollector  *timeseries.MetricsCollector
	wireguardMonitor  *wireguard.WireGuardMonitor
	apiPort           int
	metricsPort       int
	monitoringEnabled bool
}

// NewAgent creates a new Privycs Agent
func NewAgent(serverID, location string, apiPort int) *Agent {
	vpnManager := vpn.NewAgentVPNManager(serverID, location)
	deploymentService := vpn.NewRemoteDeploymentService(vpnManager, apiPort)
	metricsService := vpn.NewMetricsWebSocketService(vpnManager)

	// Initialize metrics collector for time-series database
	var metricsCollector *timeseries.MetricsCollector
	var wireguardMonitor *wireguard.WireGuardMonitor
	dbConnString := os.Getenv("DATABASE_URL")
	if dbConnString == "" {
		// Dynamic hostname resolution - CLAUDE.md compliant
		hostname, err := os.Hostname()
		if err != nil {
			// Fallback to environment variable or default
			hostname = os.Getenv("DB_HOST")
			if hostname == "" {
				hostname = "database" // Docker/k8s service name
			}
		}
		dbUser := os.Getenv("DB_USER")
		if dbUser == "" {
			dbUser = "privycs_user"
		}
		dbPass := os.Getenv("DB_PASS")
		if dbPass == "" {
			dbPass = "securepw"
		}
		dbName := os.Getenv("DB_NAME")
		if dbName == "" {
			dbName = "privycs_db"
		}
		dbPort := os.Getenv("DB_PORT")
		if dbPort == "" {
			dbPort = "5432"
		}
		dbConnString = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", 
			dbUser, dbPass, hostname, dbPort, dbName)
	}

	if collector, err := timeseries.NewMetricsCollector(dbConnString, serverID, 5*time.Second); err != nil {
		log.Printf("Warning: Failed to initialize metrics collector: %v", err)
		log.Printf("Time-series metrics will not be stored in database")
	} else {
		metricsCollector = collector
		log.Printf("Time-series metrics collector initialized successfully")
	}

	// Initialize WireGuard monitor
	if monitor, err := wireguard.NewWireGuardMonitor(dbConnString, serverID, 10*time.Second); err != nil {
		log.Printf("Warning: Failed to initialize WireGuard monitor: %v", err)
		log.Printf("WireGuard interfaces will not be monitored")
	} else {
		wireguardMonitor = monitor
		log.Printf("WireGuard monitor initialized successfully")
	}

	return &Agent{
		serverID:          serverID,
		location:          location,
		vpnManager:        vpnManager,
		deploymentService: deploymentService,
		metricsService:    metricsService,
		metricsCollector:  metricsCollector,
		wireguardMonitor:  wireguardMonitor,
		apiPort:           apiPort,
		metricsPort:       8081, // WebSocket metrics on separate port
		monitoringEnabled: true,
	}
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
		if err := a.metricsService.Start(a.metricsPort); err != nil {
			log.Printf("Error starting metrics service: %v", err)
		}
	}()
	log.Printf("Metrics WebSocket service started on port %d", a.metricsPort)

	// Start time-series metrics collector
	if a.metricsCollector != nil {
		go func() {
			a.metricsCollector.Start()
		}()
		log.Printf("Time-series metrics collector started (5s interval)")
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

	// Stop time-series metrics collector
	if a.metricsCollector != nil {
		a.metricsCollector.Stop()
		log.Println("Time-series metrics collector stopped")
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

// main is the entry point for the agent
func main() {
	// Get configuration from environment variables or command line
	serverID := os.Getenv("PRIVYCS_SERVER_ID")
	if serverID == "" {
		serverID = "agent-001"
	}

	location := os.Getenv("PRIVYCS_LOCATION")
	if location == "" {
		location = "unknown"
	}

	apiPort := 8080
	if port := os.Getenv("PRIVYCS_API_PORT"); port != "" {
		// Parse port from environment (simplified)
		if port == "8081" {
			apiPort = 8081
		} else if port == "8082" {
			apiPort = 8082
		}
	}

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
