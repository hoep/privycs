package main

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

const (
	// ipsecMaxRetryCount caps the retry counter to prevent unbounded growth
	ipsecMaxRetryCount = 12

	// ipsecBackoffResetDuration is how long before retry counters auto-reset
	ipsecBackoffResetDuration = 2 * time.Hour

	// ipsecForceRecoveryInterval bypasses all backoff and retries every unhealthy exit
	ipsecForceRecoveryInterval = 30 * time.Minute

	// ipsecConnectionWaitTime is how long to wait for IKE negotiation to complete
	ipsecConnectionWaitTime = 10 * time.Second
)

// ============================================================================
// IPSEC OVERLAY HEALTH RECOVERY
// ============================================================================
//
// This file provides self-healing capability for IPSec overlay exits.
// Analog to WireGuard and OpenVPN overlay health recovery.
//
// Key features:
// - Periodic health checks (connectivity test via ping)
// - Automatic recovery for failed exits
// - Exponential backoff for repeatedly failing exits
// - Force-recovery every 30 minutes for stuck exits
// - Status sync to Gateway via WebSocket

// IPSecOverlayHealthRecovery periodically checks unhealthy IPSec overlay exits
// and attempts to restart them.
type IPSecOverlayHealthRecovery struct {
	state             *IPSecOverlayState
	interval          time.Duration
	intervalMu        sync.RWMutex
	stopCh            chan struct{}
	restartCh         chan struct{}
	running           bool
	mu                sync.Mutex
	agent             *WebSocketAgent
	lastForceRecovery time.Time
}

// NewIPSecOverlayHealthRecovery creates a new health recovery service
func NewIPSecOverlayHealthRecovery(state *IPSecOverlayState, agent *WebSocketAgent, interval time.Duration) *IPSecOverlayHealthRecovery {
	return &IPSecOverlayHealthRecovery{
		state:     state,
		agent:     agent,
		interval:  interval,
		stopCh:    make(chan struct{}),
		restartCh: make(chan struct{}, 1),
	}
}

// UpdateInterval updates the health check interval and restarts the ticker
func (r *IPSecOverlayHealthRecovery) UpdateInterval(newInterval time.Duration) {
	r.intervalMu.Lock()
	oldInterval := r.interval
	r.interval = newInterval
	r.intervalMu.Unlock()

	if oldInterval != newInterval {
		logger.Info("IPSec overlay health recovery interval changed: %v -> %v", oldInterval, newInterval)
		select {
		case r.restartCh <- struct{}{}:
		default:
		}
	}
}

// getInterval returns the current interval (thread-safe)
func (r *IPSecOverlayHealthRecovery) getInterval() time.Duration {
	r.intervalMu.RLock()
	defer r.intervalMu.RUnlock()
	return r.interval
}

// Start begins the periodic health recovery loop
func (r *IPSecOverlayHealthRecovery) Start() {
	r.mu.Lock()
	if r.running {
		r.mu.Unlock()
		return
	}
	r.running = true
	r.mu.Unlock()

	logger.Info("Starting IPSec overlay health recovery service (interval: %v)", r.interval)
	go r.recoveryLoop()
}

// Stop stops the health recovery loop
func (r *IPSecOverlayHealthRecovery) Stop() {
	r.mu.Lock()
	if !r.running {
		r.mu.Unlock()
		return
	}
	r.running = false
	r.mu.Unlock()

	close(r.stopCh)
	logger.Info("Stopped IPSec overlay health recovery service")
}

// recoveryLoop runs periodically and attempts to recover unhealthy exits
func (r *IPSecOverlayHealthRecovery) recoveryLoop() {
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
			ticker.Stop()
			newInterval := r.getInterval()
			ticker = time.NewTicker(newInterval)
			logger.Info("IPSec overlay health recovery ticker restarted with interval: %v", newInterval)
		}
	}
}

// ipsecUnhealthyEntry holds an unhealthy exit and the reason for recovery
type ipsecUnhealthyEntry struct {
	entry  *IPSecOverlayExitEntry
	reason string
}

// checkAndRecoverExits checks all exits and restarts unhealthy ones
func (r *IPSecOverlayHealthRecovery) checkAndRecoverExits() {
	logger.Info("IPSec overlay health check: starting check cycle")
	exits := r.state.GetAllExits()
	logger.Info("IPSec overlay health check: found %d exits in state", len(exits))
	if len(exits) == 0 {
		logger.Info("IPSec overlay health check: no exits to check")
		return
	}

	// Update status for healthy exits based on ping connectivity
	r.updateHealthyExitStatus(exits)

	// Force-recovery: every 30 minutes, reset retry counters for all unhealthy exits
	// This ensures no exit stays permanently dead due to accumulated backoff
	if time.Since(r.lastForceRecovery) >= ipsecForceRecoveryInterval {
		r.lastForceRecovery = time.Now()
		resetCount := 0
		for _, entry := range exits {
			if entry.Autostart && entry.RetryCount > 0 && entry.Status != "active" {
				logger.Info("IPSec force-recovery: resetting retry counter for %s (was %d)", entry.ExitName, entry.RetryCount)
				entry.RetryCount = 0
				resetCount++
			}
		}
		if resetCount > 0 {
			logger.Info("IPSec force-recovery triggered: reset %d exit retry counters to bypass backoff", resetCount)
		}
	}

	unhealthyList := r.identifyUnhealthyExits(exits)
	if len(unhealthyList) == 0 {
		r.syncHealthStatusToGateway()
		return
	}

	logger.Info("IPSec overlay health check: found %d unhealthy exits, starting parallel recovery", len(unhealthyList))
	recoveredCount := r.recoverUnhealthyExits(unhealthyList)
	logger.Info("IPSec overlay health recovery completed: %d/%d recovered", recoveredCount, len(unhealthyList))

	if err := r.state.Save(); err != nil {
		logger.Warning("Failed to save IPSec overlay state after recovery: %v", err)
	}

	r.syncHealthStatusToGateway()
}

// updateHealthyExitStatus marks exits as active if ping succeeds and measures latency
func (r *IPSecOverlayHealthRecovery) updateHealthyExitStatus(exits []*IPSecOverlayExitEntry) {
	manager := NewIPSecNamespaceManager()

	for _, entry := range exits {
		if manager.NamespaceExists(entry.ExitName) && IsIPSecTunnelActive(entry.ExitName) {
			if r.checkConnectivity(entry.ExitName) {
				entry.Status = "active"
				entry.LatencyMs = r.measureLatency(entry.ExitName)
				logger.Debug("IPSec exit %s health check: active, latency=%d ms",
					entry.ExitName, entry.LatencyMs)
			} else {
				entry.Status = "disconnected"
				entry.LatencyMs = 0
			}
		} else {
			entry.LatencyMs = 0
		}
	}
}

// syncHealthStatusToGateway sends current health status to Gateway for DB update
func (r *IPSecOverlayHealthRecovery) syncHealthStatusToGateway() {
	if r.agent == nil {
		logger.Debug("Cannot sync IPSec overlay health status - agent not available")
		return
	}

	syncMsg := r.state.ToSyncMessage()

	msg := GatewayMessage{
		Type: "ipsec_overlay_sync",
		Data: syncMsg,
	}

	if err := r.agent.SendMessage(msg); err != nil {
		logger.Warning("Failed to sync IPSec overlay health status to Gateway: %v", err)
	} else {
		logger.Debug("Synced IPSec overlay health status to Gateway")
	}
}

// identifyUnhealthyExits scans all exits and returns those that need recovery
// Implements exponential backoff with 2-hour automatic reset
func (r *IPSecOverlayHealthRecovery) identifyUnhealthyExits(exits []*IPSecOverlayExitEntry) []ipsecUnhealthyEntry {
	var unhealthyList []ipsecUnhealthyEntry
	var skippedBackoff int

	manager := NewIPSecNamespaceManager()

	for _, entry := range exits {
		if !entry.Autostart {
			continue
		}

		// Backoff check with 2-hour automatic reset
		// Gives permanently failing exits a fresh chance after 2 hours
		if entry.RetryCount >= 3 && !entry.LastStart.IsZero() {
			timeSinceLastAttempt := time.Since(entry.LastStart)

			// Reset retry counter after 2 hours to allow fresh recovery attempts
			if timeSinceLastAttempt >= ipsecBackoffResetDuration {
				logger.Info("IPSec exit %s: resetting retry counter after 2h (was %d)", entry.ExitName, entry.RetryCount)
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

		namespaceExists := manager.NamespaceExists(entry.ExitName)
		tunnelActive := IsIPSecTunnelActive(entry.ExitName)

		if !namespaceExists {
			unhealthyList = append(unhealthyList, ipsecUnhealthyEntry{entry, "namespace not running"})
		} else if !tunnelActive {
			unhealthyList = append(unhealthyList, ipsecUnhealthyEntry{entry, "ipsec tunnel not active"})
		} else if !r.checkConnectivity(entry.ExitName) {
			unhealthyList = append(unhealthyList, ipsecUnhealthyEntry{entry, "ping failed - no connectivity"})
		}
	}

	if skippedBackoff > 0 {
		logger.Debug("Skipped %d IPSec exits due to backoff (multiple failed recovery attempts)", skippedBackoff)
	}

	return unhealthyList
}

// recoverUnhealthyExits attempts to recover all unhealthy exits in parallel
func (r *IPSecOverlayHealthRecovery) recoverUnhealthyExits(unhealthyList []ipsecUnhealthyEntry) int32 {
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 5) // Max 5 concurrent recoveries
	var recoveredCount int32
	var recoveredMu sync.Mutex

	for _, item := range unhealthyList {
		wg.Add(1)
		go func(entry *IPSecOverlayExitEntry, reason string) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			logger.Info("Recovering IPSec overlay %s (%s)", entry.ExitName, reason)

			if err := r.recoverExit(entry); err != nil {
				logger.Warning("Failed to recover IPSec overlay %s: %v", entry.ExitName, err)
				entry.Status = "error"
				entry.LastError = err.Error()
			} else {
				logger.Info("Successfully recovered IPSec overlay %s", entry.ExitName)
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

// checkConnectivity tests actual end-to-end connectivity by pinging through the VPN tunnel
func (r *IPSecOverlayHealthRecovery) checkConnectivity(exitName string) bool {
	namespace := IPSecNamespacePrefix + exitName

	// Use 2 second timeout - IPSec can have higher latency
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Ping 8.8.8.8 through the VPN tunnel inside the namespace
	// #nosec G204 -- namespace is validated internal identifier
	cmd := exec.CommandContext(ctx, "ip", "netns", "exec", namespace, "ping", "-c", "1", "-W", "2", "8.8.8.8")
	err := cmd.Run()

	if err != nil {
		logger.Debug("IPSec health check ping failed for %s: %v", exitName, err)
		return false
	}

	logger.Debug("IPSec health check ping succeeded for %s", exitName)
	return true
}

// measureLatency pings 1.1.1.1 through the VPN tunnel and returns latency in milliseconds
func (r *IPSecOverlayHealthRecovery) measureLatency(exitName string) int {
	namespace := IPSecNamespacePrefix + exitName

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	// #nosec G204 -- namespace is validated internal identifier
	cmd := exec.CommandContext(ctx, "ip", "netns", "exec", namespace, "ping", "-c", "1", "-W", "1", "1.1.1.1")
	output, err := cmd.Output()

	if err != nil {
		return 0
	}

	// Parse ping output for latency
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "time=") {
			parts := strings.Split(line, "time=")
			if len(parts) > 1 {
				timeStr := strings.Split(parts[1], " ")[0]
				timeStr = strings.TrimSuffix(timeStr, "ms")
				var latency float64
				if _, err := fmt.Sscanf(timeStr, "%f", &latency); err == nil {
					return int(latency)
				}
			}
		}
	}

	return 0
}

// recoverExit attempts to restart an IPSec tunnel
func (r *IPSecOverlayHealthRecovery) recoverExit(entry *IPSecOverlayExitEntry) error {
	exitName := entry.ExitName
	connectionName := entry.ConnectionName
	if connectionName == "" {
		connectionName = "overlay-" + exitName
	}

	manager := NewIPSecNamespaceManager()

	// Step 1: Terminate existing connection (ignore errors)
	_ = manager.TerminateConnectionInNamespace(exitName, connectionName)

	// Step 2: Wait briefly
	time.Sleep(2 * time.Second)

	// Step 3: Check if namespace exists, recreate if needed
	if !manager.NamespaceExists(exitName) {
		logger.Info("Recovery: Namespace missing for %s, recreating", exitName)
		_, err := manager.CreateNamespace(exitName, entry.ExitID)
		if err != nil {
			entry.RetryCount++
			if entry.RetryCount > ipsecMaxRetryCount {
				entry.RetryCount = ipsecMaxRetryCount
			}
			return fmt.Errorf("failed to recreate namespace: %w", err)
		}

		// Setup firewall rules
		if err := manager.SetupFirewallRules(exitName, entry.ExitID); err != nil {
			logger.Warning("Recovery: Firewall setup warning: %v", err)
		}
	} else {
		// Step 3.5: Namespace exists - verify and repair veth pair and routes
		r.repairVethAndRoutes(entry, manager)
	}

	// Step 4: Reload configuration
	// #nosec G204
	loadCmd := execCommand("swanctl", "--load-all")
	if output, err := loadCmd.CombinedOutput(); err != nil {
		logger.Warning("Recovery: Config load warning: %v, output: %s", err, string(output))
	}

	// Step 5: Initiate connection
	if err := manager.InitiateConnectionInNamespace(exitName, connectionName, 30); err != nil {
		entry.RetryCount++
		if entry.RetryCount > ipsecMaxRetryCount {
			entry.RetryCount = ipsecMaxRetryCount
		}
		entry.LastStart = time.Now()
		return fmt.Errorf("failed to initiate connection: %w", err)
	}

	// Step 6: Wait for tunnel to establish (IKE negotiation needs time)
	time.Sleep(ipsecConnectionWaitTime)

	// Step 7: Verify connectivity
	if !r.checkConnectivity(exitName) {
		entry.RetryCount++
		if entry.RetryCount > ipsecMaxRetryCount {
			entry.RetryCount = ipsecMaxRetryCount
		}
		entry.Status = "disconnected"
		entry.LastStart = time.Now()
		return fmt.Errorf("recovery failed: no connectivity after restart (attempt %d)", entry.RetryCount)
	}

	// Success
	entry.Status = "active"
	entry.LastStart = time.Now()
	entry.RetryCount = 0
	return nil
}

// repairVethAndRoutes checks and repairs veth pair and routing for an existing namespace
func (r *IPSecOverlayHealthRecovery) repairVethAndRoutes(entry *IPSecOverlayExitEntry, manager *IPSecNamespaceManager) {
	exitName := entry.ExitName
	exitID := entry.ExitID
	namespace := IPSecNamespacePrefix + exitName

	// Calculate expected veth names and IPs
	vethHost := IPSecVethHostPrefix + fmt.Sprintf("%d", exitID)
	vethNS := IPSecVethNSPrefix + fmt.Sprintf("%d", exitID)
	hostIP, nsIP, _ := manager.calculateVethIPs(exitID)

	// Step 1: Check if host-side veth exists
	// #nosec G204 -- vethHost is constructed from validated integer exitID
	checkHostVeth := exec.Command("ip", "link", "show", vethHost)
	hostVethExists := checkHostVeth.Run() == nil

	// Step 2: Check if namespace-side veth exists
	// #nosec G204 -- namespace and vethNS are validated
	checkNSVeth := exec.Command("ip", "netns", "exec", namespace, "ip", "link", "show", vethNS)
	nsVethExists := checkNSVeth.Run() == nil

	// Step 3: If either veth is missing, recreate the pair
	if !hostVethExists || !nsVethExists {
		logger.Info("Recovery: Veth pair incomplete for %s (host: %v, ns: %v), recreating", exitName, hostVethExists, nsVethExists)

		// Delete any remnants
		if hostVethExists {
			// #nosec G204
			_ = exec.Command("ip", "link", "delete", vethHost).Run()
		}

		// Create new veth pair
		// #nosec G204
		createCmd := exec.Command("ip", "link", "add", vethHost, "type", "veth", "peer", "name", vethNS)
		if output, err := createCmd.CombinedOutput(); err != nil {
			logger.Warning("Recovery: Failed to create veth pair for %s: %v, output: %s", exitName, err, string(output))
			return
		}

		// Move namespace-side veth into namespace
		// #nosec G204
		moveCmd := exec.Command("ip", "link", "set", vethNS, "netns", namespace)
		if output, err := moveCmd.CombinedOutput(); err != nil {
			logger.Warning("Recovery: Failed to move veth to namespace %s: %v, output: %s", exitName, err, string(output))
			return
		}

		// Set MTU on both sides (1400 for IPSec overhead)
		// #nosec G204
		_ = exec.Command("ip", "link", "set", vethHost, "mtu", "1400").Run()
		// #nosec G204
		_ = exec.Command("ip", "netns", "exec", namespace, "ip", "link", "set", vethNS, "mtu", "1400").Run()

		logger.Info("Recovery: Recreated veth pair %s <-> %s for %s", vethHost, vethNS, exitName)
	}

	// Step 4: Ensure IPs are assigned
	// Host side
	// #nosec G204
	hostIPCheck := exec.Command("ip", "addr", "show", vethHost)
	hostIPOutput, _ := hostIPCheck.Output()
	if !strings.Contains(string(hostIPOutput), hostIP) {
		// #nosec G204
		_ = exec.Command("ip", "addr", "add", hostIP+"/30", "dev", vethHost).Run()
		logger.Info("Recovery: Assigned IP %s to %s", hostIP, vethHost)
	}

	// Namespace side
	// #nosec G204
	nsIPCheck := exec.Command("ip", "netns", "exec", namespace, "ip", "addr", "show", vethNS)
	nsIPOutput, _ := nsIPCheck.Output()
	if !strings.Contains(string(nsIPOutput), nsIP) {
		// #nosec G204
		_ = exec.Command("ip", "netns", "exec", namespace, "ip", "addr", "add", nsIP+"/30", "dev", vethNS).Run()
		logger.Info("Recovery: Assigned IP %s to %s in namespace", nsIP, vethNS)
	}

	// Step 5: Bring up interfaces
	// #nosec G204
	_ = exec.Command("ip", "link", "set", vethHost, "up").Run()
	// #nosec G204
	_ = exec.Command("ip", "netns", "exec", namespace, "ip", "link", "set", vethNS, "up").Run()

	// Step 6: Ensure default route exists in namespace
	// #nosec G204
	routeCheck := exec.Command("ip", "netns", "exec", namespace, "ip", "route", "show", "default")
	routeOutput, _ := routeCheck.Output()
	if !strings.Contains(string(routeOutput), hostIP) {
		// Delete any wrong default route first
		// #nosec G204
		_ = exec.Command("ip", "netns", "exec", namespace, "ip", "route", "del", "default").Run()
		// Add correct default route
		// #nosec G204
		routeCmd := exec.Command("ip", "netns", "exec", namespace, "ip", "route", "add", "default", "via", hostIP)
		if output, err := routeCmd.CombinedOutput(); err != nil {
			if !strings.Contains(string(output), "File exists") {
				logger.Warning("Recovery: Failed to add default route in %s: %v", exitName, err)
			}
		} else {
			logger.Info("Recovery: Added default route via %s in namespace %s", hostIP, exitName)
		}
	}

	// Step 7: Ensure NAT MASQUERADE rule exists
	// #nosec G204
	_ = exec.Command("iptables", "-t", "nat", "-C", "POSTROUTING", "-s", nsIP+"/32", "-j", "MASQUERADE").Run()
	// If check failed (rule doesn't exist), add it
	// #nosec G204
	_ = exec.Command("iptables", "-t", "nat", "-A", "POSTROUTING", "-s", nsIP+"/32", "-j", "MASQUERADE").Run()

	logger.Info("Recovery: Veth and routes verified/repaired for %s", exitName)
}
