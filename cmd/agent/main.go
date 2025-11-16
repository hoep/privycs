package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/hoep/privycs/cmd/agent/infrastructure/timeseries"
	"github.com/hoep/privycs/cmd/agent/infrastructure/vpn"
	"github.com/hoep/privycs/cmd/agent/infrastructure/wireguard"
	"github.com/hoep/privycs/internal/version"
	"github.com/hoep/privycs/pkg/logger"
)

// Agent represents the Privycs Agent
type Agent struct {
	serverID                 string
	location                 string
	vpnManager               *vpn.AgentVPNManager
	deploymentService        *vpn.RemoteDeploymentService
	metricsService           *vpn.MetricsWebSocketService
	metricsCollector         *WSMetricsCollector
	wireguardMonitor         *wireguard.WireGuardMonitor
	wsAgent                  *WebSocketAgent
	crowdsecReporter         *CrowdSecReporter
	suricataReporter         *SuricataReporter
	securityMetricsCollector *SecurityMetricsCollector
	apiPort                  int
	metricsPort              int
	monitoringEnabled        bool
	logBatcher               *AgentLogBatcher         // Structured log batcher for WebSocket transport
	structuredLogger         *logger.StructuredLogger // Structured logger instance
}

// NewAgent creates a new Privycs Agent
func NewAgent(serverID, location string, apiPort int) *Agent {
	return NewAgentWithPorts(serverID, location, apiPort, 8081)
}

// NewAgentWithPorts creates a new agent instance - all communication via Gateway WebSocket
func NewAgentWithPorts(serverID, location string, apiPort, metricsPort int) *Agent {
	// Initialize core services
	vpnManager := vpn.NewAgentVPNManager(serverID, location)

	// All communication via Gateway WebSocket - no need for HTTP services
	wsAgent := initWebSocketAgent(serverID, location)
	metricsCollector := initWSMetricsCollector(serverID, location, wsAgent, vpnManager)
	// Register metrics collector with wsAgent for runtime interval updates
	wsAgent.SetMetricsCollector(metricsCollector)
	// WireGuard configuration monitoring with encrypted key sync (event-driven)
	wireguardMonitor := initWireGuardMonitor("", serverID)

	return &Agent{
		serverID:          serverID,
		location:          location,
		vpnManager:        vpnManager,
		deploymentService: nil, // Removed - using Gateway WebSocket commands
		metricsService:    nil, // Removed - using Gateway WebSocket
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
		logger.Error("Failed to create metrics service: %v", err)
		os.Exit(1)
	}
	return service
}

// initMetricsCollector initializes the metrics collector
func initMetricsCollector(dbConnString, serverID string) *timeseries.MetricsCollector {
	interval := getMetricsCollectionInterval()
	collector, err := timeseries.NewMetricsCollector(dbConnString, serverID, interval)
	if err != nil {
		logger.Warning("Failed to initialize metrics collector: %v", err)
		logger.Info("Time-series metrics will not be stored in database")
		return nil
	}
	logger.Info("Time-series metrics collector initialized successfully")
	return collector
}

// Start starts the agent
func (a *Agent) Start(ctx context.Context) error {
	logger.Info("Starting Privycs Agent - Server ID: %s, Location: %s", a.serverID, a.location)

	// Initialize VPN manager
	if err := a.vpnManager.Initialize(ctx); err != nil {
		return fmt.Errorf("failed to initialize VPN manager: %w", err)
	}
	logger.Info("VPN manager initialized successfully")

	// WebSocket-only architecture - no HTTP services needed
	logger.Info("Using WebSocket-only communication via Gateway")

	// Start WebSocket agent for gateway communication (optional)
	if a.wsAgent != nil {
		if err := a.wsAgent.Start(); err != nil {
			logger.Error("Failed to start WebSocket agent: %v", err)
		} else {
			logger.Info("WebSocket agent started - connected to gateway")

			// Initialize structured logging with WebSocket transport
			if err := a.InitializeStructuredLogging(); err != nil {
				logger.Warning("Failed to initialize structured logging: %v", err)
			}

			// Detect and report public IPs to gateway
			go func() {
				// Wait 2 seconds for WebSocket connection to stabilize
				time.Sleep(2 * time.Second)

				gatewayURL := "http://localhost:8090"
				reporter := NewPublicIPReporter(gatewayURL, a.serverID)
				if err := reporter.DetectAndReport(); err != nil {
					logger.Warning("Failed to report public IPs: %v", err)
				}
			}()

			// Start CrowdSec reporter (if CrowdSec is installed)
			if isCrowdSecInstalled() {
				reportInterval := a.wsAgent.GetCrowdSecReportInterval()
				a.crowdsecReporter = NewCrowdSecReporter(a.wsAgent, a.serverID, reportInterval)
				a.wsAgent.SetCrowdSecReporter(a.crowdsecReporter) // Allow agent to trigger metric reports
				go a.crowdsecReporter.Start()
				logger.Info("CrowdSec reporter started (interval: %v)", reportInterval)
			} else {
				logger.Debug("CrowdSec not installed, reporter disabled")
			}

			// Start Suricata reporter (if Suricata is installed)
			if isSuricataInstalled() {
				a.suricataReporter = NewSuricataReporter(a.wsAgent)
				go a.suricataReporter.Start()
				logger.Info("Suricata reporter started")
			} else {
				logger.Debug("Suricata not installed, reporter disabled")
			}

			// Start Security Metrics Collector (unified CrowdSec + Suricata metrics)
			a.securityMetricsCollector = NewSecurityMetricsCollector(a.serverID, a.wsAgent)
			a.wsAgent.SetSecurityMetricsCollector(a.securityMetricsCollector) // Allow agent to update interval
			go a.securityMetricsCollector.Start(ctx)
			logger.Info("Security metrics collector started (interval: 10s)")

			// Start Route Discovery and Reporting
			go a.wsAgent.startRouteDiscoveryLoop(60 * time.Second) // Report every 60 seconds
			logger.Info("Route discovery and reporting started (interval: 60s)")

			// Ensure CrowdSec ipset infrastructure (if in ipset mode)
			go a.wsAgent.ensureCrowdSecInfrastructure()
		}
	}

	// Start WebSocket metrics collector
	if a.metricsCollector != nil {
		go func() {
			a.metricsCollector.Start()
		}()
		interval := getMetricsCollectionInterval()
		logger.Info("WebSocket metrics collector started (%v interval)", interval)
	}

	// Start Server Latency Monitor (Task 5.1)
	if a.wsAgent != nil {
		// Create and start latency monitor with same interval as metrics collection
		interval := getMetricsCollectionInterval()
		latencyMonitor := NewLatencyMonitor(a.wsAgent, interval)
		a.wsAgent.latencyMonitor = latencyMonitor
		go func() {
			latencyMonitor.Start()
		}()
		logger.Info("Server latency monitor started (%v interval, same as metrics)", interval)
	}

	// Start WireGuard configuration monitor (event-driven)
	if a.wireguardMonitor != nil {
		// Create adapter for WebSocket agent interface compatibility
		wsAdapter := &WebSocketAgentAdapter{wsAgent: a.wsAgent}
		a.wireguardMonitor.SetWebSocketAgent(wsAdapter)

		go func() {
			a.wireguardMonitor.Start()
		}()
		logger.Info("WireGuard configuration monitor started (change-detection only)")
	}

	// Setup health monitoring
	if a.monitoringEnabled {
		a.setupHealthMonitoring()
		logger.Info("Health monitoring enabled")
	}

	logger.Info("Privycs Agent started successfully")
	return nil
}

// Stop stops the agent
func (a *Agent) Stop(ctx context.Context) error {
	logger.Info("Stopping Privycs Agent...")

	// WebSocket-only architecture - no HTTP services to stop
	logger.Info("Stopping WebSocket-only agent...")

	// Stop WebSocket agent
	if a.wsAgent != nil {
		a.wsAgent.Stop()
		logger.Info("WebSocket agent stopped")
	}

	// Stop WebSocket metrics collector
	if a.metricsCollector != nil {
		a.metricsCollector.Stop()
		logger.Info("WebSocket metrics collector stopped")
	}

	// Stop WireGuard configuration monitor
	if a.wireguardMonitor != nil {
		a.wireguardMonitor.Stop()
		logger.Info("WireGuard configuration monitor stopped")
	}
	logger.Info("WireGuard monitoring handled by WebSocket metrics collector")

	// Stop CrowdSec reporter
	if a.crowdsecReporter != nil {
		a.crowdsecReporter.Stop()
		logger.Info("CrowdSec reporter stopped")
	}

	// Security metrics collector stops via context cancellation (no explicit Stop needed)
	logger.Info("Security metrics collector stopped via context")

	// Stop VPN manager
	if err := a.vpnManager.Stop(ctx); err != nil {
		logger.Error("stopping VPN manager: %v", err)
	}

	logger.Info("Privycs Agent stopped")
	return nil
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
	// Print version information
	version.PrintVersion("Agent")
	fmt.Println()

	serverID, location, apiPort := getAgentConfigFromJSON()

	// Initialize logging system with config-based log level
	logLevel := logger.INFO // Default to INFO level

	// Try to read log level from config file
	if configData, err := os.ReadFile("config/privycs.json"); err == nil { // #nosec G304 -- static configuration path
		var config map[string]interface{}
		if err := json.Unmarshal(configData, &config); err == nil {
			if loggingConfig, ok := config["logging"].(map[string]interface{}); ok {
				if level, ok := loggingConfig["level"].(string); ok {
					logLevel = logger.ParseLogLevel(level)
				}
			}
		}
	}

	// Override with environment variable if set
	if envLevel := os.Getenv("PRIVYCS_LOG_LEVEL"); envLevel != "" {
		logLevel = logger.ParseLogLevel(envLevel)
	}

	// Initialize global logger
	logger.InitGlobalLogger("agent", logLevel)
	logger.InitGlobalEventLogger("agent", logLevel)
	logger.InitGlobalConfigManager()

	logger.Info("Agent v%s starting: %s at %s", version.GetShortVersion(), serverID, location)

	// Create agent
	agent := NewAgent(serverID, location, apiPort)

	// Setup signal handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Start agent
	if err := agent.Start(ctx); err != nil {
		logger.Error("Failed to start agent: %v", err)
		os.Exit(1)
	}

	// Wait for shutdown signal
	<-sigChan
	logger.Info("Received shutdown signal")

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := agent.Stop(shutdownCtx); err != nil {
		logger.Error("during shutdown: %v", err)
	}

	logger.Info("Agent shutdown complete")
}

// WebSocketAgentAdapter adapts WebSocketAgent to wireguard.WebSocketAgentInterface
type WebSocketAgentAdapter struct {
	wsAgent *WebSocketAgent
}

// SendMessage converts between different GatewayMessage types
func (w *WebSocketAgentAdapter) SendMessage(msg wireguard.GatewayMessage) error {
	// Convert wireguard.GatewayMessage to main.GatewayMessage
	adaptedMsg := GatewayMessage{
		Type:      msg.Type,
		AgentID:   msg.AgentID,
		Timestamp: msg.Timestamp,
		Data:      convertToMapInterface(msg.Data),
		RequestID: msg.RequestID,
	}

	return w.wsAgent.SendMessage(adaptedMsg)
}

// GetEncryptionKey returns the encryption key from WebSocket agent
func (w *WebSocketAgentAdapter) GetEncryptionKey() string {
	return w.wsAgent.GetEncryptionKey()
}

// HasEncryptionKey checks if encryption key is available
func (w *WebSocketAgentAdapter) HasEncryptionKey() bool {
	return w.wsAgent.HasEncryptionKey()
}

// convertToMapInterface converts interface{} to map[string]interface{}
func convertToMapInterface(data interface{}) map[string]interface{} {
	if dataMap, ok := data.(map[string]interface{}); ok {
		return dataMap
	}

	// Convert struct to map via JSON marshaling/unmarshaling
	if data != nil {
		jsonData, err := json.Marshal(data)
		if err == nil {
			var result map[string]interface{}
			if json.Unmarshal(jsonData, &result) == nil {
				return result
			}
		}
	}

	return map[string]interface{}{"data": data}
}
