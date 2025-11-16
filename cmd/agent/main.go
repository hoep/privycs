package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hoep/privycs/cmd/agent/infrastructure/vpn"
	"github.com/hoep/privycs/cmd/agent/infrastructure/wireguard"
	"github.com/hoep/privycs/internal/version"
	"github.com/hoep/privycs/pkg/logger"
)

// SecurityServices groups security-related monitoring services
type SecurityServices struct {
	crowdsecReporter         *CrowdSecReporter
	suricataReporter         *SuricataReporter
	securityMetricsCollector *SecurityMetricsCollector
	wireguardKernelMonitor   *WireGuardKernelMonitor
}

// Agent represents the Privycs Agent
type Agent struct {
	serverID          string
	location          string
	vpnManager        *vpn.AgentVPNManager
	deploymentService *vpn.RemoteDeploymentService
	metricsService    *vpn.MetricsWebSocketService
	metricsCollector  *WSMetricsCollector
	wireguardMonitor  *wireguard.WireGuardMonitor
	wsAgent           *WebSocketAgent
	security          *SecurityServices // Security monitoring services
	apiPort           int
	metricsPort       int
	monitoringEnabled bool
	logBatcher        *AgentLogBatcher         // Structured log batcher for WebSocket transport
	structuredLogger  *logger.StructuredLogger // Structured logger instance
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
		security:          &SecurityServices{}, // Initialize security services container
		apiPort:           apiPort,
		metricsPort:       metricsPort,
		monitoringEnabled: true,
	}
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

	// Start WebSocket-based services
	a.startWebSocketServices(ctx)

	// Start monitoring services
	a.startMonitoringServices()

	// Setup health monitoring
	if a.monitoringEnabled {
		a.setupHealthMonitoring()
		logger.Info("Health monitoring enabled")
	}

	logger.Info("Privycs Agent started successfully")
	return nil
}

// startWebSocketServices starts all WebSocket-based agent services
func (a *Agent) startWebSocketServices(ctx context.Context) {
	if a.wsAgent == nil {
		return
	}

	if err := a.wsAgent.Start(); err != nil {
		logger.Error("Failed to start WebSocket agent: %v", err)
		return
	}
	logger.Info("WebSocket agent started - connected to gateway")

	// Initialize structured logging with WebSocket transport
	if err := a.InitializeStructuredLogging(); err != nil {
		logger.Warning("Failed to initialize structured logging: %v", err)
	}

	// Detect and report public IPs to gateway
	go func() {
		time.Sleep(2 * time.Second) // Wait for WebSocket connection to stabilize
		gatewayURL := "http://localhost:8090"
		reporter := NewPublicIPReporter(gatewayURL, a.serverID)
		if err := reporter.DetectAndReport(); err != nil {
			logger.Warning("Failed to report public IPs: %v", err)
		}
	}()

	// Start security reporters
	a.startSecurityReporters(ctx)

	// Start Route Discovery and Reporting
	go a.wsAgent.startRouteDiscoveryLoop(60 * time.Second)
	logger.Info("Route discovery and reporting started (interval: 60s)")

	// Ensure CrowdSec ipset infrastructure (if in ipset mode)
	go a.wsAgent.ensureCrowdSecInfrastructure()
}

// startSecurityReporters starts CrowdSec, Suricata, and security metrics collectors
func (a *Agent) startSecurityReporters(ctx context.Context) {
	// Start CrowdSec reporter (if CrowdSec is installed)
	if isCrowdSecInstalled() {
		reportInterval := a.wsAgent.GetCrowdSecReportInterval()
		a.security.crowdsecReporter = NewCrowdSecReporter(a.wsAgent, a.serverID, reportInterval)
		a.wsAgent.SetCrowdSecReporter(a.security.crowdsecReporter)
		go a.security.crowdsecReporter.Start()
		logger.Info("CrowdSec reporter started (interval: %v)", reportInterval)
	} else {
		logger.Debug("CrowdSec not installed, reporter disabled")
	}

	// Start Suricata reporter (if Suricata is installed)
	if isSuricataInstalled() {
		a.security.suricataReporter = NewSuricataReporter(a.wsAgent)
		go a.security.suricataReporter.Start()
		logger.Info("Suricata reporter started")
	} else {
		logger.Debug("Suricata not installed, reporter disabled")
	}

	// Start Security Metrics Collector (unified CrowdSec + Suricata metrics)
	a.security.securityMetricsCollector = NewSecurityMetricsCollector(a.serverID, a.wsAgent)
	a.wsAgent.SetSecurityMetricsCollector(a.security.securityMetricsCollector)
	go a.security.securityMetricsCollector.Start(ctx)
	logger.Info("Security metrics collector started (interval: 10s)")

	// Start WireGuard kernel log monitor (monitors dmesg for WireGuard events)
	kernelMonitorInterval := 30 * time.Second
	a.security.wireguardKernelMonitor = NewWireGuardKernelMonitor(a.wsAgent, kernelMonitorInterval)
	go a.security.wireguardKernelMonitor.Start()
	logger.Info("WireGuard kernel monitor started (interval: %v)", kernelMonitorInterval)
}

// startMonitoringServices starts metrics collection and monitoring services
func (a *Agent) startMonitoringServices() {
	// Start WebSocket metrics collector
	if a.metricsCollector != nil {
		go a.metricsCollector.Start()
		interval := getMetricsCollectionInterval()
		logger.Info("WebSocket metrics collector started (%v interval)", interval)
	}

	// Start Server Latency Monitor
	if a.wsAgent != nil {
		interval := getMetricsCollectionInterval()
		latencyMonitor := NewLatencyMonitor(a.wsAgent, interval)
		a.wsAgent.latencyMonitor = latencyMonitor
		go latencyMonitor.Start()
		logger.Info("Server latency monitor started (%v interval, same as metrics)", interval)
	}

	// Start WireGuard configuration monitor (event-driven)
	if a.wireguardMonitor != nil {
		wsAdapter := &WebSocketAgentAdapter{wsAgent: a.wsAgent}
		a.wireguardMonitor.SetWebSocketAgent(wsAdapter)
		go a.wireguardMonitor.Start()
		logger.Info("WireGuard configuration monitor started (change-detection only)")
	}
}

// Stop stops the agent with timeout protection
func (a *Agent) Stop(ctx context.Context) error {
	logger.Info("Stopping Privycs Agent...")

	// Run all shutdown operations with timeout protection
	done := make(chan struct{})
	go func() {
		defer close(done)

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

		// Stop WireGuard kernel monitor
		if a.security.wireguardKernelMonitor != nil {
			a.security.wireguardKernelMonitor.Stop()
			logger.Info("WireGuard kernel monitor stopped")
		}

		// Stop CrowdSec reporter
		if a.security.crowdsecReporter != nil {
			a.security.crowdsecReporter.Stop()
			logger.Info("CrowdSec reporter stopped")
		}

		// Stop VPN manager
		if err := a.vpnManager.Stop(ctx); err != nil {
			logger.Error("stopping VPN manager: %v", err)
		}

		// Stop log batcher
		if a.logBatcher != nil {
			a.logBatcher.Stop()
		}
	}()

	// Wait for shutdown or timeout
	select {
	case <-done:
		logger.Info("Privycs Agent stopped gracefully")
	case <-ctx.Done():
		logger.Warning("Agent shutdown timeout - forcing exit")
		return fmt.Errorf("shutdown timeout exceeded")
	}

	return nil
}

// main is the entry point for the agent
func main() {
	// Print version information
	version.PrintVersion("Agent")
	fmt.Println()

	serverID, location, apiPort := getAgentConfigFromJSON()

	// Initialize logging system
	initializeLogging()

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
