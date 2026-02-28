package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

const (
	// ovpnMaxRetryCount caps the retry counter to prevent unbounded growth
	ovpnMaxRetryCount = 12

	// ovpnBackoffResetDuration is how long before retry counters auto-reset
	ovpnBackoffResetDuration = 2 * time.Hour

	// ovpnForceRecoveryInterval bypasses all backoff and retries every unhealthy exit
	ovpnForceRecoveryInterval = 30 * time.Minute

	// ovpnConnectionWaitTime is how long to wait for OpenVPN TLS handshake to complete
	ovpnConnectionWaitTime = 15 * time.Second
)

// ============================================================================
// OPENVPN OVERLAY HEALTH RECOVERY
// ============================================================================
//
// This file provides self-healing capability for OpenVPN overlay exits.
// Analog to WireGuard's overlay_health_recovery.go, it periodically checks
// exit health and attempts automatic recovery.
//
// Key features:
// - Periodic health checks (connectivity test via ping)
// - Automatic recovery for failed exits
// - Exponential backoff for repeatedly failing exits
// - Force-recovery every 30 minutes for stuck exits
// - Status sync to Gateway via WebSocket

// OvpnOverlayHealthRecovery periodically checks unhealthy OpenVPN overlay exits
// and attempts to restart them.
type OvpnOverlayHealthRecovery struct {
	state             *OvpnOverlayState
	startup           *OvpnOverlayStartupManager
	interval          time.Duration
	intervalMu        sync.RWMutex
	stopCh            chan struct{}
	restartCh         chan struct{} // Signal to restart ticker with new interval
	running           bool
	mu                sync.Mutex
	lastForceRecovery time.Time
}

// NewOvpnOverlayHealthRecovery creates a new health recovery service
func NewOvpnOverlayHealthRecovery(state *OvpnOverlayState, startup *OvpnOverlayStartupManager, interval time.Duration) *OvpnOverlayHealthRecovery {
	return &OvpnOverlayHealthRecovery{
		state:     state,
		startup:   startup,
		interval:  interval,
		stopCh:    make(chan struct{}),
		restartCh: make(chan struct{}, 1), // Buffered to avoid blocking
	}
}

// UpdateInterval updates the health check interval and restarts the ticker
func (r *OvpnOverlayHealthRecovery) UpdateInterval(newInterval time.Duration) {
	r.intervalMu.Lock()
	oldInterval := r.interval
	r.interval = newInterval
	r.intervalMu.Unlock()

	if oldInterval != newInterval {
		logger.Info("OpenVPN overlay health recovery interval changed: %v -> %v", oldInterval, newInterval)
		// Signal restart (non-blocking)
		select {
		case r.restartCh <- struct{}{}:
		default:
		}
	}
}

// getInterval returns the current interval (thread-safe)
func (r *OvpnOverlayHealthRecovery) getInterval() time.Duration {
	r.intervalMu.RLock()
	defer r.intervalMu.RUnlock()
	return r.interval
}

// Start begins the periodic health recovery loop
func (r *OvpnOverlayHealthRecovery) Start() {
	r.mu.Lock()
	if r.running {
		r.mu.Unlock()
		return
	}
	r.running = true
	r.mu.Unlock()

	logger.Info("Starting OpenVPN overlay health recovery service (interval: %v)", r.interval)

	go r.recoveryLoop()
}

// Stop stops the health recovery loop
func (r *OvpnOverlayHealthRecovery) Stop() {
	r.mu.Lock()
	if !r.running {
		r.mu.Unlock()
		return
	}
	r.running = false
	r.mu.Unlock()

	close(r.stopCh)
	logger.Info("Stopped OpenVPN overlay health recovery service")
}

// recoveryLoop runs periodically and attempts to recover unhealthy exits
func (r *OvpnOverlayHealthRecovery) recoveryLoop() {
	interval := r.getInterval()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-r.stopCh:
			return
		case <-ticker.C:
			r.checkAndRecoverExits()
		case <-r.restartCh:
			// Restart ticker with new interval
			ticker.Stop()
			newInterval := r.getInterval()
			ticker = time.NewTicker(newInterval)
			logger.Info("OpenVPN overlay health recovery ticker restarted with interval: %v", newInterval)
		}
	}
}

// ovpnUnhealthyEntry holds an unhealthy exit and the reason for recovery
type ovpnUnhealthyEntry struct {
	entry  *OvpnOverlayExitEntry
	reason string
}

// checkAndRecoverExits checks all exits and restarts unhealthy ones in parallel
func (r *OvpnOverlayHealthRecovery) checkAndRecoverExits() {
	logger.Info("OpenVPN overlay health check: starting check cycle")
	exits := r.state.GetAllExits()
	logger.Info("OpenVPN overlay health check: found %d exits in state", len(exits))
	if len(exits) == 0 {
		logger.Info("OpenVPN overlay health check: no exits to check")
		return
	}

	// Update status for healthy exits based on ping connectivity
	r.updateHealthyExitStatus(exits)

	// Force-recovery: every 30 minutes, bypass backoff for all unhealthy exits
	if time.Since(r.lastForceRecovery) >= ovpnForceRecoveryInterval {
		r.lastForceRecovery = time.Now()
		resetCount := 0
		for _, entry := range exits {
			if entry.Autostart && entry.RetryCount > 0 && entry.Status != "active" {
				logger.Info("OpenVPN force-recovery: resetting retry counter for %s (was %d)", entry.ExitName, entry.RetryCount)
				entry.RetryCount = 0
				resetCount++
			}
		}
		if resetCount > 0 {
			logger.Info("OpenVPN force-recovery triggered: reset %d exit retry counters to bypass backoff", resetCount)
		}
	}

	unhealthyList := r.identifyUnhealthyExits(exits)
	if len(unhealthyList) == 0 {
		// Count active exits for logging
		activeCount := 0
		for _, entry := range exits {
			if entry.Status == "active" {
				activeCount++
			}
		}
		logger.Info("OpenVPN overlay health check: all %d exits healthy (%d active), syncing status", len(exits), activeCount)
		r.syncHealthStatusToGateway()
		return
	}

	logger.Info("OpenVPN overlay health check: found %d unhealthy exits, starting parallel recovery", len(unhealthyList))
	recoveredCount := r.recoverUnhealthyExits(unhealthyList)
	logger.Info("OpenVPN overlay health recovery completed: %d/%d recovered", recoveredCount, len(unhealthyList))

	if err := r.state.Save(); err != nil {
		logger.Warning("Failed to save OpenVPN overlay state after recovery: %v", err)
	}

	// Sync health status to Gateway after recovery
	r.syncHealthStatusToGateway()
}

// updateHealthyExitStatus marks exits as active if ping succeeds and measures latency.
// Also collects traffic statistics from the veth interface for each active exit.
// Note: We check ALL exits that are running, regardless of autostart setting.
// autostart only controls whether exit starts on agent boot, not health checking.
func (r *OvpnOverlayHealthRecovery) updateHealthyExitStatus(exits []*OvpnOverlayExitEntry) {
	for _, entry := range exits {
		// Check if namespace and OpenVPN are running
		if IsOvpnOverlayNamespaceRunning(entry.ExitName) && IsOpenVPNRunningInNamespace(entry.ExitName) {
			// Verify actual connectivity with ping
			if r.checkConnectivity(entry.ExitName) {
				entry.Status = "active"
				// Measure latency for healthy exits
				entry.LatencyMs = r.measureLatency(entry.ExitName)

				// Collect traffic statistics from veth interface
				r.collectTrafficStats(entry)

				logger.Debug("OpenVPN exit %s health check: active, latency=%d ms, rx=%d tx=%d",
					entry.ExitName, entry.LatencyMs, entry.BytesReceived, entry.BytesSent)
			} else {
				// Will be picked up by identifyUnhealthyExits
				entry.Status = "disconnected"
				entry.LatencyMs = 0
			}
		} else {
			// Not running - clear latency
			entry.LatencyMs = 0
		}
	}
}

// collectTrafficStats reads traffic statistics from the host-side veth interface
// and updates the entry with cumulative byte counts.
func (r *OvpnOverlayHealthRecovery) collectTrafficStats(entry *OvpnOverlayExitEntry) {
	stats, err := GetOvpnOverlayTrafficStats(entry.ExitID)
	if err != nil {
		logger.Debug("Failed to collect traffic stats for %s: %v", entry.ExitName, err)
		return
	}

	// Update cumulative counters
	entry.BytesReceived = stats.RxBytes
	entry.BytesSent = stats.TxBytes
	entry.LastTrafficAt = time.Now()
}

// syncHealthStatusToGateway sends current health status to Gateway for DB update
func (r *OvpnOverlayHealthRecovery) syncHealthStatusToGateway() {
	if r.startup == nil || r.startup.agent == nil {
		logger.Debug("Cannot sync OpenVPN overlay health status - agent not available")
		return
	}

	// Build health status data from state
	syncMsg := r.state.ToSyncMessage()

	// Send as ovpn_overlay_sync for Gateway to update DB
	msg := GatewayMessage{
		Type: "ovpn_overlay_sync",
		Data: syncMsg,
	}

	if err := r.startup.agent.SendMessage(msg); err != nil {
		logger.Warning("Failed to sync OpenVPN overlay health status to Gateway: %v", err)
	} else {
		logger.Debug("Synced OpenVPN overlay health status to Gateway")
	}
}

// identifyUnhealthyExits scans all exits and returns those that need recovery
// Implements exponential backoff: after 3 failed attempts, skip for increasing intervals
func (r *OvpnOverlayHealthRecovery) identifyUnhealthyExits(exits []*OvpnOverlayExitEntry) []ovpnUnhealthyEntry {
	var unhealthyList []ovpnUnhealthyEntry
	var skippedBackoff, skippedGrace int

	for _, entry := range exits {
		if !entry.Autostart {
			continue
		}

		// Backoff check with automatic reset
		// Gives permanently failing exits a fresh chance after backoff reset duration
		if entry.RetryCount >= 3 && !entry.LastStart.IsZero() {
			timeSinceLastAttempt := time.Since(entry.LastStart)

			// Reset retry counter after backoff reset duration to allow fresh recovery attempts
			if timeSinceLastAttempt >= ovpnBackoffResetDuration {
				logger.Info("OpenVPN exit %s: resetting retry counter after %v (was %d)", entry.ExitName, ovpnBackoffResetDuration, entry.RetryCount)
				entry.RetryCount = 0
				// Continue with normal health check - do not skip
			} else {
				// Exponential backoff: 3 retries = 15min, 6 retries = 30min, 9 retries = 1h
				backoffMinutes := (entry.RetryCount / 3) * 15
				if backoffMinutes > 60 {
					backoffMinutes = 60 // Cap at 1 hour
				}
				if timeSinceLastAttempt < time.Duration(backoffMinutes)*time.Minute {
					skippedBackoff++
					continue // Skip this exit due to backoff
				}
			}
		}

		// Grace period: skip exits that were recently started/recovered.
		// OpenVPN TLS handshake can take 15+ seconds, and providers need time to set up NAT.
		// Without this, health check would immediately declare a newly started exit as unhealthy
		// and trigger another recovery cycle, creating a cascading failure loop.
		if !entry.LastStart.IsZero() && time.Since(entry.LastStart) < 45*time.Second {
			skippedGrace++
			continue
		}

		namespaceExists := IsOvpnOverlayNamespaceRunning(entry.ExitName)
		openvpnUp := IsOpenVPNRunningInNamespace(entry.ExitName)

		if !namespaceExists {
			unhealthyList = append(unhealthyList, ovpnUnhealthyEntry{entry, "namespace not running"})
		} else if !openvpnUp {
			unhealthyList = append(unhealthyList, ovpnUnhealthyEntry{entry, "openvpn not running"})
		} else if !r.checkConnectivity(entry.ExitName) {
			unhealthyList = append(unhealthyList, ovpnUnhealthyEntry{entry, "connectivity failed (ICMP+TCP)"})
		}
	}

	if skippedBackoff > 0 {
		logger.Debug("Skipped %d OpenVPN exits due to backoff (multiple failed recovery attempts)", skippedBackoff)
	}
	if skippedGrace > 0 {
		logger.Debug("Skipped %d OpenVPN exits in startup grace period (< 45s since last start)", skippedGrace)
	}

	return unhealthyList
}

// recoverUnhealthyExits attempts to recover all unhealthy exits in parallel
func (r *OvpnOverlayHealthRecovery) recoverUnhealthyExits(unhealthyList []ovpnUnhealthyEntry) int32 {
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 5) // Max 5 concurrent recoveries (OpenVPN is heavier than WireGuard)
	var recoveredCount int32
	var recoveredMu sync.Mutex

	for _, item := range unhealthyList {
		wg.Add(1)
		go func(entry *OvpnOverlayExitEntry, reason string) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			logger.Info("Recovering OpenVPN overlay %s (%s)", entry.ExitName, reason)

			if err := r.recoverExit(entry); err != nil {
				logger.Warning("Failed to recover OpenVPN overlay %s: %v", entry.ExitName, err)
				entry.Status = "error"
				entry.LastError = err.Error()
			} else {
				logger.Info("Successfully recovered OpenVPN overlay %s", entry.ExitName)
				entry.Status = "active"
				entry.LastError = ""
				recoveredMu.Lock()
				recoveredCount++
				recoveredMu.Unlock()
			}
		}(item.entry, item.reason)
	}

	wg.Wait()
	return recoveredCount
}

// checkConnectivity tests actual end-to-end connectivity through the VPN tunnel.
// Uses a multi-strategy approach: tun0 verification, then ICMP ping, then TCP connect fallback.
// Many VPN providers (e.g. ProtonVPN) block ICMP forwarding through their tunnels,
// so relying on ping alone causes false-negative health and infinite recovery loops.
func (r *OvpnOverlayHealthRecovery) checkConnectivity(exitName string) bool {
	namespace := GetOvpnNamespaceName(exitName)

	// CRITICAL: First verify tun0 interface exists in the namespace
	// Without tun0, traffic would go through veth to host internet (not through VPN tunnel)
	// This prevents false-positive health status when OpenVPN process runs but tunnel is not connected
	tunCheckCtx, tunCheckCancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer tunCheckCancel()

	// #nosec G204 -- namespace is validated internal identifier derived from exitName
	tunCheckCmd := exec.CommandContext(tunCheckCtx, "sudo", "ip", "netns", "exec", namespace, "ip", "link", "show", "tun0")
	if err := tunCheckCmd.Run(); err != nil {
		logger.Debug("OpenVPN health check: tun0 not found in %s (tunnel not connected)", exitName)
		return false
	}

	// Strategy 1: Try ICMP ping (fast, preferred when provider allows it)
	pingCtx, pingCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer pingCancel()

	// #nosec G204 -- namespace is validated internal identifier derived from exitName
	pingCmd := exec.CommandContext(pingCtx, "sudo", "ip", "netns", "exec", namespace, "ping", "-c", "1", "-W", "2", "8.8.8.8")
	if err := pingCmd.Run(); err == nil {
		logger.Debug("OpenVPN health check: ping succeeded for %s (tun0 verified)", exitName)
		return true
	}

	// Strategy 2: TCP connect fallback - many VPN providers block ICMP forwarding
	// but TCP traffic works fine through their tunnels
	logger.Debug("OpenVPN health check: ping failed for %s, trying TCP connect fallback", exitName)
	return r.checkTCPConnectivity(exitName, namespace)
}

// checkTCPConnectivity tests tunnel connectivity via TCP connect to 1.1.1.1:443.
// This works even when the VPN provider blocks ICMP forwarding.
// Uses nsenter to perform the TCP dial inside the network namespace.
func (r *OvpnOverlayHealthRecovery) checkTCPConnectivity(exitName, namespace string) bool {
	// Use nsenter with TCP connect test via bash timeout + /dev/tcp
	// This is more reliable than exec-ing a full curl binary
	tcpCtx, tcpCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer tcpCancel()

	// #nosec G204 -- namespace is validated internal identifier derived from exitName
	tcpCmd := exec.CommandContext(tcpCtx, "sudo", "ip", "netns", "exec", namespace,
		"bash", "-c", "echo -n | timeout 2 openssl s_client -connect 1.1.1.1:443 2>/dev/null | grep -q CONNECTED")
	if err := tcpCmd.Run(); err == nil {
		logger.Debug("OpenVPN health check: TCP connect succeeded for %s (tun0 verified, ICMP blocked by provider)", exitName)
		return true
	}

	// Final fallback: try raw TCP connect to port 80
	// #nosec G204 -- namespace is validated internal identifier
	tcpRawCtx, tcpRawCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer tcpRawCancel()

	// #nosec G204
	tcpRawCmd := exec.CommandContext(tcpRawCtx, "sudo", "ip", "netns", "exec", namespace,
		"bash", "-c", "timeout 2 bash -c 'echo > /dev/tcp/1.1.1.1/80' 2>/dev/null")
	if err := tcpRawCmd.Run(); err == nil {
		logger.Debug("OpenVPN health check: raw TCP connect succeeded for %s (tun0 verified, ICMP+TLS blocked)", exitName)
		return true
	}

	logger.Debug("OpenVPN health check: all connectivity tests failed for %s", exitName)
	return false
}

// measureLatency measures tunnel latency using ICMP ping with TCP fallback.
// Returns latency in milliseconds, or 0 if measurement fails.
func (r *OvpnOverlayHealthRecovery) measureLatency(exitName string) int {
	namespace := GetOvpnNamespaceName(exitName)

	// Strategy 1: Try ICMP ping for accurate RTT measurement
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	// #nosec G204 -- namespace is validated internal identifier derived from exitName
	cmd := exec.CommandContext(ctx, "sudo", "ip", "netns", "exec", namespace, "ping", "-c", "1", "-W", "1", "1.1.1.1")
	output, err := cmd.Output()

	if err == nil {
		// Parse ping output for latency (format: "time=X.X ms")
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if strings.Contains(line, "time=") {
				parts := strings.Split(line, "time=")
				if len(parts) > 1 {
					timeStr := strings.Split(parts[1], " ")[0]
					timeStr = strings.TrimSuffix(timeStr, "ms")
					if latency, parseErr := parseFloat(timeStr); parseErr == nil {
						latencyMs := int(latency)
						logger.Debug("OpenVPN latency for %s: %d ms (ICMP)", exitName, latencyMs)
						return latencyMs
					}
				}
			}
		}
	}

	// Strategy 2: TCP connect latency (for providers that block ICMP)
	return r.measureTCPLatency(exitName, namespace)
}

// measureTCPLatency measures round-trip time via TCP connect to 1.1.1.1:443.
// Less accurate than ICMP ping but works when providers block ICMP forwarding.
func (r *OvpnOverlayHealthRecovery) measureTCPLatency(exitName, namespace string) int {
	start := time.Now()

	tcpCtx, tcpCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer tcpCancel()

	// #nosec G204 -- namespace is validated internal identifier
	tcpCmd := exec.CommandContext(tcpCtx, "sudo", "ip", "netns", "exec", namespace,
		"bash", "-c", "echo -n | timeout 2 openssl s_client -connect 1.1.1.1:443 2>/dev/null | grep -q CONNECTED")
	if err := tcpCmd.Run(); err == nil {
		latencyMs := int(time.Since(start).Milliseconds())
		logger.Debug("OpenVPN latency for %s: %d ms (TCP)", exitName, latencyMs)
		return latencyMs
	}

	logger.Debug("OpenVPN latency measurement failed for %s (both ICMP and TCP)", exitName)
	return 0
}

// parseFloat is a helper to parse float from string
func parseFloat(s string) (float64, error) {
	var f float64
	_, err := fmt.Sscanf(s, "%f", &f)
	return f, err
}

// recoverExit attempts to restart OpenVPN inside an existing namespace.
// It performs a full infrastructure verification to match the startup code's 12-step
// setup, ensuring veth pairs, routes, DNS, and NAT rules are all intact before
// restarting OpenVPN. This is critical because any of these components can degrade
// independently while the namespace itself remains present.
func (r *OvpnOverlayHealthRecovery) recoverExit(entry *OvpnOverlayExitEntry) error {
	exitName := entry.ExitName
	namespace := GetOvpnNamespaceName(exitName)
	configPath := GetOvpnConfigPath(exitName)
	pidPath := GetOvpnPidPath(exitName)
	logPath := GetOvpnLogPath(exitName)

	veth0, veth1 := GetOvpnVethNames(entry.ExitID)
	hostIPWithMask, nsIPWithMask, hostIPNoMask, _ := CalculateOvpnVethSubnet(entry.ExitID)

	// Step 1: Stop ALL OpenVPN processes for this exit (regardless of PID file state).
	// Always run this - processes may be running with PID files from older code versions
	// that IsOpenVPNRunningInNamespace() cannot detect.
	r.stopOpenVPN(exitName, pidPath)

	// Step 2: Wait briefly for clean shutdown
	time.Sleep(2 * time.Second)

	// Step 3: Verify namespace exists, recreate if needed
	if !IsOvpnOverlayNamespaceRunning(exitName) {
		logger.Info("Recovery: Namespace missing for %s, recreating", exitName)
		// #nosec G204 -- namespace is validated
		createCmd := execCommand("ip", "netns", "add", namespace)
		if output, err := createCmd.CombinedOutput(); err != nil {
			if !strings.Contains(string(output), "exists") {
				return fmt.Errorf("recreate namespace failed: %s", string(output))
			}
		}
		// Enable loopback
		// #nosec G204
		_ = execCommand("ip", "netns", "exec", namespace, "ip", "link", "set", "lo", "up").Run()
	}

	// Step 4: Clean up ALL stale tun interfaces, routes, and iptables rules
	// This MUST happen before starting OpenVPN to prevent:
	// - Stale tun device accumulation (tun0, tun1, ..., tun256+)
	// - Route conflicts where redirect-gateway routes point to dead tun devices
	// - Duplicate MASQUERADE rules from repeated recovery attempts
	cleanupStaleTunInterfaces(exitName, namespace)

	// Step 5: Verify and repair veth pair infrastructure
	// Even when namespace exists, the veth pair or its configuration may be broken
	// #nosec G204 -- veth interface name is calculated from validated exit ID
	vethCheck := execCommand("ip", "link", "show", veth0)
	if vethCheck.Run() != nil {
		logger.Info("Recovery: Host veth %s missing for %s, recreating pair", veth0, exitName)
		// #nosec G204
		vethCmd := execCommand("ip", "link", "add", veth0, "type", "veth", "peer", "name", veth1)
		if output, err := vethCmd.CombinedOutput(); err != nil {
			logger.Warning("Veth creation during recovery: %s", string(output))
		}
		// Move veth1 to namespace
		// #nosec G204
		_ = execCommand("ip", "link", "set", veth1, "netns", namespace).Run()
	}

	// Ensure host-side veth is up with correct IP
	// #nosec G204
	_ = execCommand("ip", "addr", "add", hostIPWithMask, "dev", veth0).Run()
	// #nosec G204
	_ = execCommand("ip", "link", "set", veth0, "up").Run()

	// Ensure namespace-side veth is up with correct IP
	// #nosec G204
	_ = execCommand("ip", "netns", "exec", namespace, "ip", "addr", "add", nsIPWithMask, "dev", veth1).Run()
	// #nosec G204
	_ = execCommand("ip", "netns", "exec", namespace, "ip", "link", "set", veth1, "up").Run()

	// Step 6: Ensure default route exists in namespace
	// #nosec G204
	_ = execCommand("ip", "netns", "exec", namespace, "ip", "route", "replace", "default", "via", hostIPNoMask).Run()

	// Step 7: Ensure IP forwarding is enabled
	_ = execCommand("sysctl", "-w", "net.ipv4.ip_forward=1").Run()

	// Step 8: Ensure host-side NAT MASQUERADE for veth subnet
	// #nosec G204
	natCheck := execCommand("iptables", "-t", "nat", "-C", "POSTROUTING", "-s", nsIPWithMask, "-j", "MASQUERADE")
	if natCheck.Run() != nil {
		// #nosec G204
		_ = execCommand("iptables", "-t", "nat", "-A", "POSTROUTING", "-s", nsIPWithMask, "-j", "MASQUERADE").Run()
	}

	// Step 9: Ensure DNS redirect rules for CoreDNS
	// #nosec G204
	dnsCheck := execCommand("iptables", "-t", "nat", "-C", "PREROUTING", "-i", veth0, "-p", "udp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
	if dnsCheck.Run() != nil {
		// #nosec G204
		_ = execCommand("iptables", "-t", "nat", "-A", "PREROUTING", "-i", veth0, "-p", "udp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353").Run()
	}
	// TCP DNS
	// #nosec G204
	dnsTcpCheck := execCommand("iptables", "-t", "nat", "-C", "PREROUTING", "-i", veth0, "-p", "tcp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
	if dnsTcpCheck.Run() != nil {
		// #nosec G204
		_ = execCommand("iptables", "-t", "nat", "-A", "PREROUTING", "-i", veth0, "-p", "tcp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353").Run()
	}

	// Step 10: Start OpenVPN in namespace
	var openvpnArgs []string
	openvpnArgs = append(openvpnArgs, "ip", "netns", "exec", namespace, "openvpn")
	openvpnArgs = append(openvpnArgs, "--config", configPath)
	openvpnArgs = append(openvpnArgs, "--daemon", fmt.Sprintf("ovpn-%s", exitName))
	openvpnArgs = append(openvpnArgs, "--writepid", pidPath)
	openvpnArgs = append(openvpnArgs, "--log", logPath)

	// DCO settings
	if !entry.UseDCO {
		openvpnArgs = append(openvpnArgs, "--disable-dco")
	}

	// #nosec G204 -- all arguments are constructed from validated exit data
	startCmd := execCommand(openvpnArgs[0], openvpnArgs[1:]...)
	if output, err := startCmd.CombinedOutput(); err != nil {
		entry.RetryCount++
		if entry.RetryCount > ovpnMaxRetryCount {
			entry.RetryCount = ovpnMaxRetryCount
		}
		return fmt.Errorf("openvpn start failed: %s", string(output))
	}

	// Step 11: Wait for OpenVPN to establish connection (TLS handshake needs 10-15s)
	time.Sleep(ovpnConnectionWaitTime)

	// Step 12: Add NAT MASQUERADE for OpenVPN traffic inside namespace
	// Use -C to check first, preventing duplicate rules from repeated recoveries
	// #nosec G204
	tunNatCheck := execCommand("ip", "netns", "exec", namespace, "iptables", "-t", "nat", "-C", "POSTROUTING", "-o", "tun0", "-j", "MASQUERADE")
	if tunNatCheck.Run() != nil {
		// #nosec G204
		_ = execCommand("ip", "netns", "exec", namespace, "iptables", "-t", "nat", "-A", "POSTROUTING", "-o", "tun0", "-j", "MASQUERADE").Run()
	}

	// Step 13: Verify connectivity with ping
	if !r.checkConnectivity(exitName) {
		entry.RetryCount++
		if entry.RetryCount > ovpnMaxRetryCount {
			entry.RetryCount = ovpnMaxRetryCount
		}
		entry.Status = "disconnected"
		entry.LastStart = time.Now()
		return fmt.Errorf("recovery failed: no connectivity after restart (attempt %d)", entry.RetryCount)
	}

	// Success - connection verified
	entry.Status = "active"
	entry.LastStart = time.Now()
	entry.RetryCount = 0
	return nil
}

// stopOpenVPN stops ALL OpenVPN processes for an exit.
// Uses two strategies: PID file AND process-name search within the namespace.
// This prevents zombie processes when PID file paths change between code versions.
func (r *OvpnOverlayHealthRecovery) stopOpenVPN(exitName, pidPath string) {
	namespace := GetOvpnNamespaceName(exitName)
	configPath := GetOvpnConfigPath(exitName)

	// Strategy 1: Kill via PID file (if it exists and PID is valid)
	if pidBytes, err := os.ReadFile(pidPath); err == nil {
		pid := strings.TrimSpace(string(pidBytes))
		if pid != "" {
			// #nosec G204
			_ = execCommand("kill", pid).Run()
		}
	}

	// Strategy 2: Kill ALL openvpn processes referencing this exit's config file.
	// This catches processes started by older code versions with different PID file paths.
	// #nosec G204 -- exitName is validated internal identifier
	pgrepCmd := execCommand("pgrep", "-f", configPath)
	if output, err := pgrepCmd.Output(); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
			pid := strings.TrimSpace(line)
			if pid != "" {
				// #nosec G204
				_ = execCommand("kill", pid).Run()
			}
		}
	}

	time.Sleep(time.Second)

	// Force-kill any remaining processes referencing this config
	// #nosec G204
	pgrepForce := execCommand("pgrep", "-f", configPath)
	if output, err := pgrepForce.Output(); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
			pid := strings.TrimSpace(line)
			if pid != "" {
				// #nosec G204
				_ = execCommand("kill", "-9", pid).Run()
			}
		}
	}

	// Clean up all known PID file patterns for this exit
	_ = os.Remove(pidPath)
	// Also remove legacy PID file pattern from older code versions
	legacyPidPath := fmt.Sprintf("/var/run/openvpn-overlay-%s.pid", exitName)
	_ = os.Remove(legacyPidPath)

	// Also kill any openvpn processes running inside the namespace that reference this config.
	// This handles edge cases where the process is running in the namespace context.
	// #nosec G204 -- namespace and exitName are validated
	nsKillCmd := execCommand("ip", "netns", "exec", namespace, "pkill", "-f", exitName)
	_ = nsKillCmd.Run()
}

// cleanupStaleTunInterfaces removes all tun interfaces from a namespace
// This prevents accumulation of dead tun devices after failed OpenVPN restarts.
// CRITICAL: Must use execCommand() (which prepends sudo) since agent runs as non-root user.
func cleanupStaleTunInterfaces(exitName, namespace string) {
	// List all interfaces in the namespace and find tun devices
	// #nosec G204 -- namespace is validated internal identifier
	cmd := execCommand("ip", "netns", "exec", namespace, "ip", "-o", "link", "show")
	output, err := cmd.Output()
	if err != nil {
		logger.Warning("Failed to list interfaces in namespace %s: %v", namespace, err)
		return
	}

	// Parse output to find tun interfaces
	// Format: "75: tun0: <NO-CARRIER,POINTOPOINT,NOARP,UP> mtu 1500 ..."
	lines := strings.Split(string(output), "\n")
	tunCount := 0
	for _, line := range lines {
		if !strings.Contains(line, "tun") {
			continue
		}
		// Extract interface name (second field after colon)
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		// Remove trailing colon from interface name
		ifName := strings.TrimSuffix(parts[1], ":")
		if !strings.HasPrefix(ifName, "tun") {
			continue
		}

		// Delete this tun interface
		// #nosec G204 -- namespace and ifName are validated
		delCmd := execCommand("ip", "netns", "exec", namespace, "ip", "link", "delete", ifName)
		if err := delCmd.Run(); err != nil {
			logger.Debug("Failed to delete %s in %s: %v", ifName, namespace, err)
		} else {
			tunCount++
		}
	}

	if tunCount > 0 {
		logger.Info("Cleaned up %d stale tun interfaces in namespace %s before OpenVPN restart", tunCount, exitName)
	}

	// Also flush stale routes that reference dead tun interfaces
	// This prevents route conflicts when OpenVPN creates a new tun device
	// #nosec G204 -- namespace is validated internal identifier
	flushCmd := execCommand("ip", "netns", "exec", namespace, "ip", "route", "flush", "dev", "tun0")
	_ = flushCmd.Run() // Ignore error if tun0 doesn't exist or has no routes

	// Flush the redirect-gateway split routes that may point to dead tun devices
	// These are 0.0.0.0/1 and 128.0.0.0/1 added by OpenVPN's redirect-gateway
	// #nosec G204
	_ = execCommand("ip", "netns", "exec", namespace, "ip", "route", "del", "0.0.0.0/1").Run()
	// #nosec G204
	_ = execCommand("ip", "netns", "exec", namespace, "ip", "route", "del", "128.0.0.0/1").Run()

	// Remove tun-specific MASQUERADE rules instead of flushing the entire POSTROUTING chain
	// Flushing would destroy non-tun NAT rules (e.g., veth MASQUERADE for client routing)
	// The recovery code will re-add the correct tun+ rule after OpenVPN reconnects
	// #nosec G204
	_ = execCommand("ip", "netns", "exec", namespace, "iptables", "-t", "nat", "-D", "POSTROUTING", "-o", "tun+", "-j", "MASQUERADE").Run()
	// Also try specific tun0 rule in case it was added with explicit device name
	// #nosec G204
	_ = execCommand("ip", "netns", "exec", namespace, "iptables", "-t", "nat", "-D", "POSTROUTING", "-o", "tun0", "-j", "MASQUERADE").Run()
}
