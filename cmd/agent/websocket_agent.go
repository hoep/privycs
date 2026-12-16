package main

import (
	"context"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hoep/privycs/pkg/logger"
)

// NewWebSocketAgent creates a new WebSocket agent
// startAgentBackgroundLoops gates the long-lived background goroutines that
// NewWebSocketAgent spawns (overlay startup + delayed health recovery). It is
// always true in production; the hermetic unit-test TestMain sets it false so
// constructing an agent to exercise synchronous methods does not leak
// global-reading goroutines that race the DI-based var-swap tests.
var startAgentBackgroundLoops = true

func NewWebSocketAgent(config *GatewayClientConfig) *WebSocketAgent {
	agent := &WebSocketAgent{
		config:         config,
		authResponseCh: make(chan bool, 1), // Buffered channel for auth response
		reconnectCh:    make(chan bool, 1), // Buffered to prevent goroutine leak on failed sends
		stopCh:         make(chan bool),
		metricsCh:      make(chan interface{}, 100),
		statusCh:       make(chan interface{}, 10),
		prioritySendCh: make(chan []byte, 200), // Small critical messages (system metrics, latency, commands, alerts)
		bulkSendCh:     make(chan []byte, 200), // Large payloads (VPN metrics, CrowdSec sync, shield)
		runtimeConfig: &AgentRuntimeConfig{
			// Initial values from config file, runtime values sent by Gateway via WebSocket
			MetricsCollectionInterval:  getMetricsCollectionInterval(),
			VPNMonitorInterval:         getMetricsCollectionInterval(), // Uses same interval as metrics
			CrowdSecReportInterval:     5 * time.Minute,                // Overridden by Gateway
			FirewallDriftCheckInterval: 30 * time.Second,               // Overridden by Gateway
			VPNTrafficMetricsInterval:  30 * time.Second,               // Overridden by Gateway
			OverlayHealthCheckInterval: getOverlayHealthCheckInterval(),
		},
		// Replay protection for state-changing gateway messages. Warn-only by
		// default so a gateway that predates the RequestID/Timestamp stamping
		// cannot lock this agent out of its own command path.
		replayGuard: newCommandReplayGuard(),
	}

	// Initialize whitelist file watcher for bidirectional sync
	agent.whitelistFileWatcher = NewWhitelistFileWatcher(agent)

	// Initialize Enterprise Command & Control handler (Task 6.1)
	agent.commandHandler = NewCommandHandler(agent)
	agent.startTime = time.Now()
	logger.Info("Command handler initialized for Enterprise C&C")

	// Authoritative interface registry -- populated from gateway config pushes,
	// queried by routing/firewall/metrics instead of matching interface names.
	agent.interfaceRegistry = NewInterfaceRegistry()

	// Initialize overlay namespace management with context
	agent.ctx, agent.ctxCancel = context.WithCancel(context.Background())
	agent.overlayState = NewOverlayState(config.AgentID)
	agent.overlayStartup = NewOverlayStartupManager(agent.overlayState, agent)
	logger.Info("WireGuard overlay namespace manager initialized")

	// Initialize OpenVPN overlay namespace management
	agent.ovpnOverlayState = NewOvpnOverlayState(config.AgentID)
	agent.ovpnOverlayStartup = NewOvpnOverlayStartupManager(agent.ovpnOverlayState, agent)
	logger.Info("OpenVPN overlay namespace manager initialized")

	// Initialize health recovery services with interval from config file
	// Runtime interval is sent by Gateway via WebSocket and applied via UpdateInterval()
	overlayHealthInterval := getOverlayHealthCheckInterval()
	agent.overlayHealthRecovery = NewOverlayHealthRecovery(
		agent.overlayState,
		agent.overlayStartup,
		overlayHealthInterval,
	)

	// Initialize OpenVPN overlay health recovery service
	agent.ovpnOverlayHealthRecovery = NewOvpnOverlayHealthRecovery(
		agent.ovpnOverlayState,
		agent.ovpnOverlayStartup,
		overlayHealthInterval,
	)

	// Initialize IPSec overlay state and health recovery service
	agent.ipsecOverlayState = NewIPSecOverlayState(config.AgentID)
	agent.ipsecOverlayHealthRecovery = NewIPSecOverlayHealthRecovery(
		agent.ipsecOverlayState,
		agent,
		overlayHealthInterval,
	)
	logger.Info("IPSec overlay health recovery initialized")

	// Run overlay startup sequences (restore autostart namespaces)
	go func() {
		// Unit tests construct a WebSocketAgent to exercise synchronous methods
		// and must not spawn these long-lived, global-reading background loops
		// (they block on a 60s config-sync wait and then read the shared exec
		// primitive vars, racing the DI-based var-swap tests). The hermetic
		// TestMain sets startAgentBackgroundLoops=false; production leaves it true.
		if !startAgentBackgroundLoops {
			return
		}
		// WireGuard overlay startup
		if err := agent.overlayStartup.RunStartupSequence(agent.ctx); err != nil {
			logger.Error("WireGuard overlay startup sequence failed: %v", err)
		}
		logger.Info("WireGuard overlay startup sequence completed")

		// Re-assert per-client FORWARD internet-egress ACCEPTs. The overlay
		// ip-rules persist across a restart but the per-client setup path is not
		// re-run for already-connected clients, so without this they stay
		// dropped by PRIVYCS-ACCESS. The rules may still be restoring when we
		// first look, so retry briefly (idempotent); the 5-min overlay tick
		// keeps it converged long-term.
		go func() {
			for i := 0; i < 15; i++ {
				agent.ensureAllOverlayClientForwardAccepts()
				select {
				case <-agent.ctx.Done():
					return
				case <-time.After(20 * time.Second):
				}
			}
		}()

		// OpenVPN overlay startup
		if err := agent.ovpnOverlayStartup.RunStartupSequence(agent.ctx); err != nil {
			logger.Error("OpenVPN overlay startup sequence failed: %v", err)
		}
		logger.Info("OpenVPN overlay startup sequence completed")

		// Backstop: make sure this host's CoreDNS unit is ordered after dnsmasq.
		// Agents whose CoreDNS predates the ordering fix still carry the old unit
		// (it is only rewritten on a deploy_dns_stack command), and a reboot can
		// then bring CoreDNS up first, let it take :53, and leave dnsmasq unable
		// to bind -- DNS dead for every VPN client on that agent. No-op once the
		// unit is correct.
		ensureCoreDNSUnitOrdering()

		// Backstop: pin every OpenVPN server's client-subnet route to the tun
		// device that actually carries its server IP. The configs use `dev tun`,
		// so the kernel hands out tun0/tun1/... in start order -- after a reboot
		// two OpenVPN interfaces can come up with SWAPPED numbers while the
		// subnet route still names the old tunN. Replies then land in the wrong
		// tun device and IPv4 is dead for that interface's clients (IPv6 keeps
		// working, since its return route follows the address). Observed
		// 2026-07-12: `10.100.121.0/24 dev tun1` while ovnShield1 had become
		// tun0. Idempotent; only rewrites on genuine drift.
		agent.ensureAllOpenVPNServerSubnetRoutes()

		// Backstop: ensure IPv6 namespace return routes are present for every
		// exit namespace, so already-connected OpenVPN clients (whose
		// cross-protocol routing command isn't re-emitted by the gateway on
		// agent reboot) don't lose v6 reachability after a restart. The
		// per-client logic in cross_protocol_routing.go Step 4a handles new
		// connects; this catches the existing ones.
		agent.ReconcileOVNIPv6ReturnRoutes()
	}()

	// Initialize unified peer health reporter (replaces gateway-side DirectHealthChecker)
	// Reports health status for ALL overlay peers (WG + OVPN + IPSec) to gateway via WebSocket
	agent.peerHealthReporter = NewPeerHealthReporter(agent, overlayHealthInterval)

	// Start health recovery services after initial delay (allows startup to complete)
	go func() {
		// Skipped under the hermetic unit-test TestMain (see startAgentBackgroundLoops):
		// this goroutine sleeps 2 minutes then Start()s several collectors/reporters
		// that read the shared exec vars, leaking readers into the test suite.
		if !startAgentBackgroundLoops {
			return
		}
		// Wait 2 minutes before starting health recovery
		// This gives the startup sequence time to activate namespaces
		time.Sleep(2 * time.Minute)
		agent.overlayHealthRecovery.Start()
		agent.ovpnOverlayHealthRecovery.Start()
		agent.ipsecOverlayHealthRecovery.Start()
		agent.peerHealthReporter.Start()
		logger.Info("Health recovery and peer health reporter started for WireGuard, OpenVPN and IPSec overlay")
	}()

	// Periodic self-heal of exit-namespace return routes.
	// RefreshAllNamespaceReturnRoutes is idempotent — it only adds routes
	// that are missing. This is the standing guarantee that a VPN client
	// interface created AFTER an exit namespace was built still gets its
	// subnet's return route into every static exit / shield / domain-route
	// namespace, without depending on any single interface-create event
	// firing (the create paths are many and easy to miss). The boot
	// startup sequence already applies routes once per namespace; this
	// keeps them converged for interfaces added while the agent runs.
	go func() {
		// Let the startup sequence finish restoring namespaces first.
		select {
		case <-agent.ctx.Done():
			return
		case <-time.After(3 * time.Minute):
		}
		agent.overlayStartup.RefreshAllNamespaceReturnRoutes()
		// Same rationale for the shared bypass routing table 50: a wgRouter* (or
		// any) interface that comes up AFTER table 50 was first built adds its
		// LAN routes only to the main table; nothing re-synced them into table 50
		// unless a bypass-update command happened to fire, leaving per-client
		// Bypass rules (-> lookup 50) pointing at a table with no matching route
		// (internal LANs unreachable). Reconciling here -- not on each
		// interface-restart path -- keeps table 50 converged regardless of which
		// interface restarted. ensureBypassRoutingTable is idempotent (add-only).
		if err := agent.ensureBypassRoutingTable(); err != nil {
			logger.Warning("[Bypass] periodic table-50 reconcile failed: %v", err)
		}

		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-agent.ctx.Done():
				return
			case <-ticker.C:
				agent.overlayStartup.RefreshAllNamespaceReturnRoutes()
				if err := agent.ensureBypassRoutingTable(); err != nil {
					logger.Warning("[Bypass] periodic table-50 reconcile failed: %v", err)
				}
				agent.ensureAllOverlayClientForwardAccepts()
				agent.reconcileOverlayDefaultAlignment()
			}
		}
	}()

	return agent
}

// GetMetricsCollectionInterval returns the configured metrics collection interval
func (w *WebSocketAgent) GetMetricsCollectionInterval() time.Duration {
	w.runtimeConfigMutex.RLock()
	defer w.runtimeConfigMutex.RUnlock()
	if w.runtimeConfig == nil {
		return 2 * time.Second // Fallback
	}
	return w.runtimeConfig.MetricsCollectionInterval
}

// GetVPNMonitorInterval returns the configured VPN monitor interval (WireGuard + OpenVPN)
func (w *WebSocketAgent) GetVPNMonitorInterval() time.Duration {
	w.runtimeConfigMutex.RLock()
	defer w.runtimeConfigMutex.RUnlock()
	if w.runtimeConfig == nil {
		return 2 * time.Second // Fallback
	}
	return w.runtimeConfig.VPNMonitorInterval
}

// GetCrowdSecReportInterval returns the configured CrowdSec reporting interval
func (w *WebSocketAgent) GetCrowdSecReportInterval() time.Duration {
	w.runtimeConfigMutex.RLock()
	defer w.runtimeConfigMutex.RUnlock()
	if w.runtimeConfig == nil {
		return 5 * time.Minute // Fallback
	}
	return w.runtimeConfig.CrowdSecReportInterval
}

// GetFirewallDriftCheckInterval returns the configured firewall drift check interval
func (w *WebSocketAgent) GetFirewallDriftCheckInterval() time.Duration {
	w.runtimeConfigMutex.RLock()
	defer w.runtimeConfigMutex.RUnlock()
	if w.runtimeConfig == nil {
		return 30 * time.Second // Fallback
	}
	return w.runtimeConfig.FirewallDriftCheckInterval
}

// UpdateRuntimeConfig updates the agent's runtime configuration from Gateway
func (w *WebSocketAgent) UpdateRuntimeConfig(metricsInterval, vpnMonitorInterval, crowdsecInterval, firewallInterval, vpnTrafficInterval, overlayHealthInterval time.Duration) {
	w.runtimeConfigMutex.Lock()
	oldCrowdSecInterval := time.Duration(0)
	oldVPNMonitorInterval := time.Duration(0)
	oldMetricsInterval := time.Duration(0)
	oldVPNTrafficInterval := time.Duration(0)
	oldOverlayHealthInterval := time.Duration(0)
	if w.runtimeConfig != nil {
		oldCrowdSecInterval = w.runtimeConfig.CrowdSecReportInterval
		oldVPNMonitorInterval = w.runtimeConfig.VPNMonitorInterval
		oldMetricsInterval = w.runtimeConfig.MetricsCollectionInterval
		oldVPNTrafficInterval = w.runtimeConfig.VPNTrafficMetricsInterval
		oldOverlayHealthInterval = w.runtimeConfig.OverlayHealthCheckInterval
	}

	if w.runtimeConfig == nil {
		w.runtimeConfig = &AgentRuntimeConfig{}
	}

	w.runtimeConfig.MetricsCollectionInterval = metricsInterval
	w.runtimeConfig.VPNMonitorInterval = vpnMonitorInterval
	w.runtimeConfig.CrowdSecReportInterval = crowdsecInterval
	w.runtimeConfig.FirewallDriftCheckInterval = firewallInterval
	w.runtimeConfig.VPNTrafficMetricsInterval = vpnTrafficInterval
	w.runtimeConfig.OverlayHealthCheckInterval = overlayHealthInterval
	w.runtimeConfigMutex.Unlock()

	logger.Info("Runtime config updated: Metrics=%v, VPNMonitor=%v, CrowdSec=%v, Firewall=%v, VPNTraffic=%v, OverlayHealth=%v",
		metricsInterval, vpnMonitorInterval, crowdsecInterval, firewallInterval, vpnTrafficInterval, overlayHealthInterval)

	// Re-assert the System metrics interval on EVERY push. runtimeConfig persists
	// across WebSocket reconnects, so guarding on a value change would make the
	// collector update a no-op on reconnect and the live ticker would never be
	// re-asserted. Ticker.Reset is idempotent, so re-asserting unconditionally is
	// safe and converges the live ticker.
	if w.metricsCollector != nil {
		logger.Debug("Re-asserting system metrics interval %v (was %v)", metricsInterval, oldMetricsInterval)
		w.metricsCollector.UpdateSystemInterval(metricsInterval)
	}

	// Notify CrowdSec reporter if interval changed
	logger.Debug("Checking CrowdSec reporter notification: reporter=%v, oldInterval=%v, newInterval=%v", w.crowdsecReporter != nil, oldCrowdSecInterval, crowdsecInterval)
	switch {
	case w.crowdsecReporter != nil && crowdsecInterval != oldCrowdSecInterval:
		logger.Info("Notifying CrowdSec reporter of interval change: %v -> %v", oldCrowdSecInterval, crowdsecInterval)
		w.crowdsecReporter.UpdateInterval(crowdsecInterval)
	case w.crowdsecReporter == nil:
		logger.Debug("CrowdSec reporter is nil, cannot notify")
	case crowdsecInterval == oldCrowdSecInterval:
		logger.Debug("CrowdSec interval unchanged (%v), no notification needed", crowdsecInterval)
	}

	// Re-assert the VPN Monitor interval on EVERY push, for the same reason as the
	// system interval above: runtimeConfig persists across WebSocket reconnects, so
	// a value-guarded update would leave the live ticker un-reasserted on reconnect.
	// Ticker.Reset is idempotent.
	if w.metricsCollector != nil {
		logger.Debug("Re-asserting VPN Monitor interval %v (was %v)", vpnMonitorInterval, oldVPNMonitorInterval)
		w.metricsCollector.UpdateVPNInterval(vpnMonitorInterval)
	}

	// Notify OpenVPN config monitor if VPN Monitor interval changed
	if w.openvpnConfigMonitor != nil && vpnMonitorInterval != oldVPNMonitorInterval {
		logger.Info("Notifying OpenVPN config monitor of interval change: %v -> %v", oldVPNMonitorInterval, vpnMonitorInterval)
		w.openvpnConfigMonitor.UpdateInterval(vpnMonitorInterval)
	}

	// Notify Shield metrics collector if VPN Traffic interval changed
	if w.shieldMetricsCollector != nil && vpnTrafficInterval != oldVPNTrafficInterval {
		logger.Info("Notifying Shield metrics collector of interval change: %v -> %v", oldVPNTrafficInterval, vpnTrafficInterval)
		w.shieldMetricsCollector.UpdateInterval(vpnTrafficInterval)
	}

	// Notify OpenVPN metrics collector if VPN Traffic interval changed
	if w.openvpnMetricsCollector != nil && vpnTrafficInterval != oldVPNTrafficInterval {
		logger.Info("Notifying OpenVPN metrics collector of interval change: %v -> %v", oldVPNTrafficInterval, vpnTrafficInterval)
		w.openvpnMetricsCollector.UpdateInterval(vpnTrafficInterval)
	}

	// Notify WireGuard overlay health recovery if interval changed
	if w.overlayHealthRecovery != nil && overlayHealthInterval != oldOverlayHealthInterval {
		logger.Info("Notifying WireGuard overlay health recovery of interval change: %v -> %v", oldOverlayHealthInterval, overlayHealthInterval)
		w.overlayHealthRecovery.UpdateInterval(overlayHealthInterval)
	}

	// Notify OpenVPN overlay health recovery if interval changed
	if w.ovpnOverlayHealthRecovery != nil && overlayHealthInterval != oldOverlayHealthInterval {
		logger.Info("Notifying OpenVPN overlay health recovery of interval change: %v -> %v", oldOverlayHealthInterval, overlayHealthInterval)
		w.ovpnOverlayHealthRecovery.UpdateInterval(overlayHealthInterval)
	}

	// Notify IPSec overlay health recovery if interval changed
	if w.ipsecOverlayHealthRecovery != nil && overlayHealthInterval != oldOverlayHealthInterval {
		logger.Info("Notifying IPSec overlay health recovery of interval change: %v -> %v", oldOverlayHealthInterval, overlayHealthInterval)
		w.ipsecOverlayHealthRecovery.UpdateInterval(overlayHealthInterval)
	}

	// Notify the peer health reporter if the interval changed. It is constructed
	// with the same overlayHealthInterval as the three recoveries above but was
	// the only one never reasserted here, so a gateway-side change to
	// overlay_health_check_interval never reached it -- it kept running at
	// whatever value was current when the agent started. That matters more now
	// that peer_health_report is the sole authority for overlay-provider
	// is_connected: its cadence also sets how fast a dead exit is noticed.
	if w.peerHealthReporter != nil && overlayHealthInterval != oldOverlayHealthInterval {
		logger.Info("Notifying peer health reporter of interval change: %v -> %v", oldOverlayHealthInterval, overlayHealthInterval)
		w.peerHealthReporter.UpdateInterval(overlayHealthInterval)
	}
}

// Start starts the WebSocket agent
func (w *WebSocketAgent) Start() error {
	// Start connection manager
	go w.connectionManager()

	// Start priority writer loop (single goroutine that writes to WebSocket)
	go w.writerLoop()

	// Start metrics sender (routes metrics to priority/bulk channels)
	go w.metricsSender()

	// Start heartbeat
	go w.heartbeatSender()

	// Start firewall drift detection with runtime config interval
	go w.startFirewallMonitoring(w.GetFirewallDriftCheckInterval())

	// Start whitelist file watcher for bidirectional sync
	if w.whitelistFileWatcher != nil {
		if err := w.whitelistFileWatcher.Start(); err != nil {
			logger.Info("Failed to start whitelist file watcher: %v", err)
			// Don't fail agent startup - file watcher is optional
		} else {
			logger.Info("Whitelist file watcher started successfully")
		}
	}

	// Start OpenVPN log monitor for client connection events
	// This monitors OpenVPN logs for connect/disconnect events and sends them to Gateway
	// Empty logFile path means it will use journalctl -u openvpn-server@*
	w.openvpnLogMonitor = NewOpenVPNLogMonitor(w, "")
	w.openvpnLogMonitor.Start()

	// Start OpenVPN metrics collector for real-time client status via management interface
	// This collects metrics from ALL OpenVPN interfaces that have management enabled
	// Similar to how WireGuard uses 'wg show' for peer metrics
	w.openvpnMetricsCollector = NewOpenVPNMetricsCollector(w)
	w.openvpnMetricsCollector.Start()

	// Start OpenVPN config monitor for config file change detection
	// Analogous to WireGuard config monitor - detects manual config file changes and syncs to Gateway
	w.openvpnConfigMonitor = NewOpenVPNConfigMonitor(w)
	w.openvpnConfigMonitor.Start()
	logger.Info("OpenVPN config monitor started (interval: configurable via Gateway)")

	// IPsec: strongSwan's boot hook sets each interface to its autostart
	// before strongSwan loads conf.d (stopped interfaces are parked as .off).
	if err := ensureIPSecBootHook(); err != nil {
		logger.Warning("IPSec boot autostart hook not installed: %v", err)
	}

	// Robust initial connection with retry mechanism for post-reboot scenarios
	// Network stack and DNS may not be fully ready immediately after system boot
	// CRITICAL: This MUST be synchronous so metrics collectors start AFTER connection is established
	// Otherwise metrics are lost during the initial connection delay (1-2 minutes)
	w.establishInitialConnection()

	return nil
}

// establishInitialConnection attempts to connect with exponential backoff
// This is critical for post-reboot scenarios where network services may not be ready
func (w *WebSocketAgent) establishInitialConnection() {
	maxAttempts := 10
	baseDelay := 2 * time.Second
	maxDelay := 30 * time.Second

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		// Check if shutdown was requested
		select {
		case <-w.stopCh:
			logger.Info("Initial connection aborted - shutdown requested")
			return
		default:
		}

		logger.Info("Establishing initial gateway connection (attempt %d/%d)...", attempt, maxAttempts)

		err := w.connect()
		if err == nil {
			logger.Info("Initial gateway connection established successfully on attempt %d", attempt)
			return
		}

		logger.Warning("Initial connection attempt %d failed: %v", attempt, err)

		if attempt < maxAttempts {
			// Exponential backoff with cap
			delay := time.Duration(attempt) * baseDelay
			if delay > maxDelay {
				delay = maxDelay
			}
			logger.Info("Waiting %v before retry...", delay)

			select {
			case <-time.After(delay):
				// Continue to next attempt
			case <-w.stopCh:
				logger.Info("Initial connection retry aborted - shutdown requested")
				return
			}
		}
	}

	// All attempts failed - let connectionManager handle ongoing reconnection
	logger.Warning("All %d initial connection attempts failed - connectionManager will continue retrying", maxAttempts)
	go func() {
		select {
		case w.reconnectCh <- true:
		case <-w.stopCh:
		}
	}()
}

// Stop stops the WebSocket agent with clean WebSocket close handshake
func (w *WebSocketAgent) Stop() error {
	logger.Info("Stopping WebSocket agent - initiating clean shutdown...")

	// Signal all goroutines to stop
	close(w.stopCh)

	// Stop OpenVPN log monitor
	if w.openvpnLogMonitor != nil {
		w.openvpnLogMonitor.Stop()
	}

	// Stop OpenVPN metrics collector
	if w.openvpnMetricsCollector != nil {
		w.openvpnMetricsCollector.Stop()
	}

	// Stop OpenVPN config monitor
	if w.openvpnConfigMonitor != nil {
		w.openvpnConfigMonitor.Stop()
	}

	// Stop whitelist file watcher
	if w.whitelistFileWatcher != nil {
		w.whitelistFileWatcher.Stop()
	}

	// Cancel overlay context
	if w.ctxCancel != nil {
		w.ctxCancel()
	}

	w.mutex.Lock()
	conn := w.conn
	w.mutex.Unlock()

	if conn != nil {
		// Send clean WebSocket close message (1000 = Normal Closure)
		// This tells the Gateway we're shutting down gracefully
		logger.Info("Sending WebSocket close message to Gateway...")

		// Set a short deadline for the close handshake
		closeDeadline := time.Now().Add(2 * time.Second)
		if err := conn.SetWriteDeadline(closeDeadline); err != nil {
			logger.Debug("Failed to set write deadline: %v", err)
		}

		// Send close frame with normal closure code
		closeMsg := websocket.FormatCloseMessage(websocket.CloseNormalClosure, "agent shutdown")
		if err := conn.WriteMessage(websocket.CloseMessage, closeMsg); err != nil {
			logger.Debug("Failed to send close message: %v", err)
		} else {
			logger.Info("WebSocket close message sent successfully")
		}

		// Give Gateway a moment to process the close message
		time.Sleep(100 * time.Millisecond)

		// Now close the underlying connection
		w.mutex.Lock()
		if err := conn.Close(); err != nil {
			logger.Debug("Connection close: %v", err)
		}
		w.conn = nil
		w.mutex.Unlock()

		logger.Info("WebSocket connection closed cleanly")
	}

	return nil
}
