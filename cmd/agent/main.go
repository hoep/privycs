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
	shieldMetricsCollector   *ShieldMetricsCollector
	postureCollector         *PostureCollector
	trafficFlowCollector     *TrafficFlowCollector
}

// Agent represents the Privycs Agent
type Agent struct {
	serverID          string
	location          string
	vpnManager        *vpn.AgentVPNManager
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
func NewAgent(serverID, location string, apiPort int) (*Agent, error) {
	return NewAgentWithPorts(serverID, location, apiPort, 8081)
}

// NewAgentWithPorts creates a new agent instance - all communication via Gateway WebSocket
func NewAgentWithPorts(serverID, location string, apiPort, metricsPort int) (*Agent, error) {
	// Initialize core services
	vpnManager := vpn.NewAgentVPNManager(serverID, location)

	// All communication via Gateway WebSocket - no need for HTTP services
	wsAgent, err := initWebSocketAgent(serverID, location)
	if err != nil {
		return nil, fmt.Errorf("init WebSocket agent: %w", err)
	}
	metricsCollector := initWSMetricsCollector(serverID, location, wsAgent, vpnManager)
	// Register metrics collector with wsAgent for runtime interval updates
	wsAgent.SetMetricsCollector(metricsCollector)
	// WireGuard configuration monitoring with encrypted key sync (event-driven)
	wireguardMonitor := initWireGuardMonitor("", serverID)

	return &Agent{
		serverID:          serverID,
		location:          location,
		vpnManager:        vpnManager,
		metricsCollector:  metricsCollector,
		wireguardMonitor:  wireguardMonitor,
		wsAgent:           wsAgent,
		security:          &SecurityServices{}, // Initialize security services container
		apiPort:           apiPort,
		metricsPort:       metricsPort,
		monitoringEnabled: true,
	}, nil
}

// Start starts the agent
func (a *Agent) Start(ctx context.Context) error {
	logger.Info("Starting Privycs Agent - Server ID: %s, Location: %s", a.serverID, a.location)

	// Initialize VPN manager
	if err := a.vpnManager.Initialize(ctx); err != nil {
		return fmt.Errorf("failed to initialize VPN manager: %w", err)
	}
	logger.Info("VPN manager initialized successfully")

	// Proactively sync systemd FD limits with current fs.file-max at startup.
	// Performance profiles set fs.file-max via sysctl but systemd LimitNOFILE
	// may still be at the old/default value after a reboot.
	syncFDLimitsFromSystem()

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

	// Catch up on interfaces systemd was meant to start at boot but did not.
	// Runs in its own goroutine: it shells out to systemctl per interface and
	// must not hold up the rest of the agent. It is a no-op unless the host
	// booted minutes ago -- see runBootAutostartRecovery.
	go a.runBootAutostartRecovery(ctx)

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
	// Start CrowdSec reporter always — it reports installed=false when not installed
	reportInterval := a.wsAgent.GetCrowdSecReportInterval()
	a.security.crowdsecReporter = NewCrowdSecReporter(a.wsAgent, a.serverID, reportInterval)
	a.wsAgent.SetCrowdSecReporter(a.security.crowdsecReporter)
	go a.security.crowdsecReporter.Start()
	if isCrowdSecInstalled() {
		logger.Info("CrowdSec reporter started (installed, interval: %v)", reportInterval)
	} else {
		logger.Info("CrowdSec reporter started (not installed, will report status)")
	}

	// Start Suricata reporter always — it reports installed=false when not installed
	a.security.suricataReporter = NewSuricataReporter(a.wsAgent)
	go a.security.suricataReporter.Start()

	// Restore the persisted Suricata auto-update timer (survives agent restarts
	// without a gateway re-push of the config).
	suricataAutoUpdate.attach(a.wsAgent)

	// Restore the persisted DNS blocklist refresh timer (survives agent restarts
	// without a gateway re-push; rebuilds the dnsmasq drop-in on startup).
	dnsBlocklist.attach(a.wsAgent)

	// Suppress Suricata stream-engine anomaly noise (asymmetric forwarded traffic
	// on the WAN floods the feed with non-threat SYN-resend/invalid-ack events).
	// Runs in the background since it may restart Suricata.
	go ensureSuricataStreamEventSuppression()

	// Keep the IPv6 default route learned by RA while the host forwards IPv6.
	go ensureUplinkAcceptsRouterAdverts()
	if isSuricataInstalled() {
		logger.Info("Suricata reporter started (installed)")
	} else {
		logger.Info("Suricata reporter started (not installed, will report status)")
	}

	// Start Security Metrics Collector (unified CrowdSec + Suricata metrics)
	a.security.securityMetricsCollector = NewSecurityMetricsCollector(a.serverID, a.wsAgent)
	a.wsAgent.SetSecurityMetricsCollector(a.security.securityMetricsCollector)
	go a.security.securityMetricsCollector.Start(ctx)
	logger.Info("Security metrics collector started (interval: 10s)")

	// Start WireGuard kernel log monitor (monitors dmesg for real-time connection detection)
	// 5s interval provides near-real-time peer connect/disconnect detection from kernel events
	kernelMonitorInterval := 5 * time.Second
	a.security.wireguardKernelMonitor = NewWireGuardKernelMonitor(a.wsAgent, kernelMonitorInterval)
	go a.security.wireguardKernelMonitor.Start()
	logger.Info("WireGuard kernel monitor started (interval: %v) - real-time connection detection enabled", kernelMonitorInterval)

	// Start Shield Metrics Collector (overlay client connections visualization)
	a.security.shieldMetricsCollector = NewShieldMetricsCollector(a.serverID, a.wsAgent)
	a.wsAgent.SetShieldMetricsCollector(a.security.shieldMetricsCollector)
	go a.security.shieldMetricsCollector.Start(ctx)
	logger.Info("Shield metrics collector started (interval: 30s, configurable via Gateway)")

	// Start Posture Collector (device compliance reporting)
	a.security.postureCollector = NewPostureCollector(a.serverID, a.wsAgent)
	a.wsAgent.SetPostureCollector(a.security.postureCollector)
	go a.security.postureCollector.Start(ctx)
	logger.Info("Posture collector started (interval: 5min)")

	// Start Traffic Flow Collector (network flow monitoring)
	a.security.trafficFlowCollector = NewTrafficFlowCollector(a.serverID, a.wsAgent)
	a.wsAgent.SetTrafficFlowCollector(a.security.trafficFlowCollector)
	go a.security.trafficFlowCollector.Start(ctx)
	logger.Info("Traffic flow collector started (interval: 60s)")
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

	// Self-heal the amneziawg kernel module after a reboot into a new kernel.
	// Async (mirrors 'go a.wireguardMonitor.Start()' above) so a multi-minute
	// DKMS rebuild never delays the gateway connect.
	if a.wsAgent != nil {
		go a.wsAgent.selfHealAmneziaWGModule()
	}
}

// Stop stops the agent with timeout protection
func (a *Agent) Stop(ctx context.Context) error {
	logger.Info("Stopping Privycs Agent...")

	// Run all shutdown operations with timeout protection
	done := make(chan struct{})
	go func() {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("PANIC in shutdown goroutine: %v", r)
			}
			close(done)
		}()

		// WebSocket-only architecture - no HTTP services to stop
		logger.Info("Stopping WebSocket-only agent...")

		// Stop WebSocket agent
		if a.wsAgent != nil {
			_ = a.wsAgent.Stop()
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

		// Stop Shield metrics collector
		if a.security.shieldMetricsCollector != nil {
			a.security.shieldMetricsCollector.Stop()
			logger.Info("Shield metrics collector stopped")
		}

		// Stop Posture collector
		if a.security.postureCollector != nil {
			a.security.postureCollector.Stop()
			logger.Info("Posture collector stopped")
		}

		// Stop Traffic Flow collector
		if a.security.trafficFlowCollector != nil {
			a.security.trafficFlowCollector.Stop()
			logger.Info("Traffic flow collector stopped")
		}

		// Stop CrowdSec reporter
		if a.security.crowdsecReporter != nil {
			a.security.crowdsecReporter.Stop()
			logger.Info("CrowdSec reporter stopped")
		}

		// Security metrics collector uses context from Start(), will be stopped by os.Exit()

		// Stop latency monitor
		if a.wsAgent != nil && a.wsAgent.latencyMonitor != nil {
			a.wsAgent.latencyMonitor.Stop()
			logger.Info("Latency monitor stopped")
		}

		// Stop VPN manager
		if err := a.vpnManager.Stop(ctx); err != nil {
			logger.Error("stopping VPN manager: %v", err)
		}

		// Stop log batcher LAST (to allow other components to log their shutdown)
		if a.logBatcher != nil {
			// Use fmt instead of logger to avoid circular dependency
			fmt.Fprintf(os.Stderr, "[%s] DEBUG: Stopping log batcher...\n", time.Now().Format("2006-01-02T15:04:05.000"))
			a.logBatcher.Stop()
			fmt.Fprintf(os.Stderr, "[%s] DEBUG: Log batcher stopped\n", time.Now().Format("2006-01-02T15:04:05.000"))
		}
		fmt.Fprintf(os.Stderr, "[%s] DEBUG: Shutdown goroutine completed\n", time.Now().Format("2006-01-02T15:04:05.000"))
	}()

	// Wait for shutdown or timeout
	select {
	case <-done:
		// Don't use logger here - log batcher is already stopped
		fmt.Fprintf(os.Stderr, "[%s] INFO: Privycs Agent stopped gracefully\n", time.Now().Format("2006-01-02T15:04:05.000"))
	case <-ctx.Done():
		// Don't use logger here - log batcher might be stopped
		fmt.Fprintf(os.Stderr, "[%s] WARNING: Agent shutdown timeout - forcing exit\n", time.Now().Format("2006-01-02T15:04:05.000"))
		return fmt.Errorf("shutdown timeout exceeded")
	}

	return nil
}

// main is the entry point for the agent
func main() {
	// Sub-command: run as namespace health checker subprocess
	// Usage: agent --ns-checker (started by agent itself as child process)
	if len(os.Args) > 1 && os.Args[1] == "--ns-checker" {
		runNSCheckerSubprocess()
		return
	}

	// Handle --version flag: print version and exit immediately
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		version.PrintVersion("Agent")
		return
	}

	// Print version information
	version.PrintVersion("Agent")
	fmt.Println()

	// CRITICAL: Check for post-update crash rollback BEFORE any heavy initialization.
	// If the agent crashed shortly after a binary update, restore the previous binary
	// and exit immediately so systemd restarts with the known-good binary.
	if checkAndRollbackAfterCrash() {
		fmt.Fprintf(os.Stderr, "ROLLBACK: Previous binary restored. Exiting for systemd restart.\n")
		os.Exit(0)
	}

	serverID, location, apiPort := getAgentConfigFromJSON()

	// Initialize logging system
	initializeLogging()

	logger.Info("Agent v%s starting: %s at %s", version.GetShortVersion(), serverID, location)

	// Create agent
	agent, err := NewAgent(serverID, location, apiPort)
	if err != nil {
		logger.Error("Failed to create agent: %v", err)
		os.Exit(1)
	}

	// Setup signal handling. cancel() is invoked explicitly on every exit path
	// below (start-failure and normal shutdown), so no deferred cancel is used --
	// an os.Exit on the start-failure path would otherwise skip a deferred cancel.
	ctx, cancel := context.WithCancel(context.Background())

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Start agent
	if err := agent.Start(ctx); err != nil {
		logger.Error("Failed to start agent: %v", err)
		cancel()
		os.Exit(1)
	}

	// Wait for shutdown signal
	<-sigChan
	logger.Info("Received shutdown signal")
	// A signal stop is deliberate, not a crash: it must not trigger the
	// post-update rollback on the next start. Done first, so it holds even if
	// the graceful shutdown below hangs and is killed.
	clearBootAttemptOnDeliberateStop()

	// Cancel the main context FIRST to stop all context-based goroutines
	// (SecurityMetricsCollector, etc.)
	logger.Info("DEBUG: Cancelling main context to stop context-based goroutines...")
	cancel()

	// Give context-based goroutines a moment to detect cancellation
	time.Sleep(100 * time.Millisecond)

	// Graceful shutdown with timeout
	logger.Info("DEBUG: Creating shutdown context...")
	// shutdownCancel() is invoked explicitly before each os.Exit below instead of
	// via defer, since os.Exit would otherwise skip a deferred call.
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)

	// Failsafe: Force exit after maximum wait time to prevent infinite hangs
	fmt.Fprintf(os.Stderr, "[%s] DEBUG: Failsafe timer started (3 seconds)\n", time.Now().Format("2006-01-02T15:04:05.000"))
	go func() {
		time.Sleep(3 * time.Second)
		fmt.Fprintf(os.Stderr, "[%s] FAILSAFE: Forcing exit after 3 seconds\n", time.Now().Format("2006-01-02T15:04:05.000"))
		os.Exit(0)
	}()

	logger.Info("DEBUG: Calling agent.Stop()...")
	if err := agent.Stop(shutdownCtx); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] ERROR: during shutdown: %v\n", time.Now().Format("2006-01-02T15:04:05.000"), err)
		shutdownCancel()
		os.Exit(1)
	}

	// Don't use logger after agent.Stop() - log batcher is stopped
	fmt.Fprintf(os.Stderr, "[%s] INFO: Agent shutdown complete\n", time.Now().Format("2006-01-02T15:04:05.000"))

	// Force exit to prevent hanging goroutines from blocking shutdown
	// (e.g., latency measurements that are mid-execution)
	shutdownCancel()
	os.Exit(0)
}
