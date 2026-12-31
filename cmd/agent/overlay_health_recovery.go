package main

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

const (
	// wgMaxRetryCount caps the retry counter to prevent unbounded growth
	wgMaxRetryCount = 12

	// wgBackoffResetDuration is how long before retry counters auto-reset
	wgBackoffResetDuration = 2 * time.Hour

	// wgForceRecoveryInterval bypasses all backoff and retries every unhealthy exit
	wgForceRecoveryInterval = 30 * time.Minute

	// wgConnectionWaitTime is how long to wait after wg-quick up for handshake
	wgConnectionWaitTime = 5 * time.Second
)

// OverlayHealthRecovery periodically checks unhealthy overlay namespaces
// and attempts to restart them. This provides self-healing capability
// for VPN exit points that lose connectivity.
type OverlayHealthRecovery struct {
	state             *OverlayState
	startup           *OverlayStartupManager
	interval          time.Duration
	intervalMu        sync.RWMutex
	stopCh            chan struct{}
	restartCh         chan struct{} // Signal to restart ticker with new interval
	running           bool
	mu                sync.Mutex
	lastForceRecovery time.Time

	// cycle is held while exits are checked and restarted, so that the periodic
	// check and a request of the gateway never work on the same tunnel.
	cycle sync.Mutex
}

// NewOverlayHealthRecovery creates a new health recovery service
func NewOverlayHealthRecovery(state *OverlayState, startup *OverlayStartupManager, interval time.Duration) *OverlayHealthRecovery {
	return &OverlayHealthRecovery{
		state:     state,
		startup:   startup,
		interval:  interval,
		stopCh:    make(chan struct{}),
		restartCh: make(chan struct{}, 1), // Buffered to avoid blocking
	}
}

// UpdateInterval updates the health check interval and restarts the ticker
func (r *OverlayHealthRecovery) UpdateInterval(newInterval time.Duration) {
	r.intervalMu.Lock()
	oldInterval := r.interval
	r.interval = newInterval
	r.intervalMu.Unlock()

	if oldInterval != newInterval {
		logger.Info("WireGuard overlay health recovery interval changed: %v -> %v", oldInterval, newInterval)
		// Signal restart (non-blocking)
		select {
		case r.restartCh <- struct{}{}:
		default:
		}
	}
}

// getInterval returns the current interval (thread-safe)
func (r *OverlayHealthRecovery) getInterval() time.Duration {
	r.intervalMu.RLock()
	defer r.intervalMu.RUnlock()
	return r.interval
}

// Start begins the periodic health recovery loop
func (r *OverlayHealthRecovery) Start() {
	r.mu.Lock()
	if r.running {
		r.mu.Unlock()
		return
	}
	r.running = true
	r.mu.Unlock()

	logger.Info("Starting overlay health recovery service (interval: %v)", r.interval)

	go r.recoveryLoop()
}

// Stop stops the health recovery loop
func (r *OverlayHealthRecovery) Stop() {
	r.mu.Lock()
	if !r.running {
		r.mu.Unlock()
		return
	}
	r.running = false
	r.mu.Unlock()

	close(r.stopCh)
	logger.Info("Stopped overlay health recovery service")
}

// recoveryLoop runs periodically and attempts to recover unhealthy namespaces
func (r *OverlayHealthRecovery) recoveryLoop() {
	interval := r.getInterval()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-r.stopCh:
			return
		case <-ticker.C:
			r.checkAndRecoverNamespaces()
		case <-r.restartCh:
			// Restart ticker with new interval
			ticker.Stop()
			newInterval := r.getInterval()
			ticker = time.NewTicker(newInterval)
			logger.Info("WireGuard overlay health recovery ticker restarted with interval: %v", newInterval)
		}
	}
}

// unhealthyEntry holds an unhealthy namespace and the reason for recovery
type unhealthyEntry struct {
	entry  *OverlayNamespaceEntry
	reason string
}

// unhealthyStats holds statistics about unhealthy namespaces by reason
type unhealthyStats struct {
	nsMissing  int // Namespace not running
	wgDown     int // WireGuard not running in namespace
	pingFailed int // Ping connectivity check failed
}

// checkAndRecoverNamespaces checks all namespaces and restarts unhealthy ones in parallel
func (r *OverlayHealthRecovery) checkAndRecoverNamespaces() {
	r.cycle.Lock()
	defer r.cycle.Unlock()

	logger.Info("WireGuard overlay health check: starting check cycle")
	namespaces := r.state.GetAllNamespaces()
	logger.Info("WireGuard overlay health check: found %d namespaces in state", len(namespaces))
	if len(namespaces) == 0 {
		logger.Info("WireGuard overlay health check: no namespaces to check")
		return
	}

	// Update status for healthy namespaces based on ping connectivity
	r.updateHealthyNamespaceStatus(namespaces)

	// Force-recovery: every 30 minutes, bypass backoff for all unhealthy exits
	if time.Since(r.lastForceRecovery) >= wgForceRecoveryInterval {
		r.lastForceRecovery = time.Now()
		resetCount := 0
		for _, entry := range namespaces {
			if entry.Autostart && entry.RetryCount > 0 && entry.Status != "active" {
				logger.Info("WireGuard force-recovery: resetting retry counter for %s (was %d)", entry.PeerName, entry.RetryCount)
				entry.RetryCount = 0
				resetCount++
			}
		}
		if resetCount > 0 {
			logger.Info("WireGuard force-recovery triggered: reset %d exit retry counters to bypass backoff", resetCount)
		}
	}

	unhealthyList, unhealthyStats := r.identifyUnhealthyNamespaces(namespaces)
	if len(unhealthyList) == 0 {
		logger.Info("WireGuard overlay health check: all namespaces healthy, syncing status to Gateway")
		// Even if no unhealthy namespaces, sync status to Gateway
		r.syncHealthStatusToGateway()
		return
	}

	logger.Info("WireGuard overlay health check: found %d unhealthy interfaces (ns_missing: %d, wg_down: %d, ping_failed: %d), starting parallel recovery",
		len(unhealthyList), unhealthyStats.nsMissing, unhealthyStats.wgDown, unhealthyStats.pingFailed)
	recoveredCount := r.recoverUnhealthyNamespaces(unhealthyList)
	logger.Info("Overlay health recovery completed: %d/%d recovered", recoveredCount, len(unhealthyList))

	if err := r.state.Save(); err != nil {
		logger.Warning("Failed to save overlay state after recovery: %v", err)
	}

	// Sync health status to Gateway after recovery
	r.syncHealthStatusToGateway()
}

// updateHealthyNamespaceStatus marks namespaces as active if ping succeeds
// This ensures healthy namespaces have their status properly set for Gateway sync
// Uses parallel ping checks for performance (max 20 concurrent)
func (r *OverlayHealthRecovery) updateHealthyNamespaceStatus(namespaces []*OverlayNamespaceEntry) {
	startTime := time.Now()
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 20) // Max 20 concurrent ping checks

	var checkedCount, activeCount, disconnectedCount, skippedCount int32
	var countMu sync.Mutex
	var failed []string

	for _, entry := range namespaces {
		if !entry.Autostart {
			countMu.Lock()
			skippedCount++
			countMu.Unlock()
			continue
		}

		wg.Add(1)
		go func(e *OverlayNamespaceEntry) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			countMu.Lock()
			checkedCount++
			countMu.Unlock()

			// Check if namespace and WireGuard are running
			if IsNamespaceRunning(e.PeerName) && IsWireGuardRunningInNamespace(e.PeerName) {
				// Verify actual connectivity with ping
				if r.checkConnectivity(e.PeerName) {
					e.Status = "active"
					countMu.Lock()
					activeCount++
					countMu.Unlock()
				} else {
					// Will be picked up by identifyUnhealthyNamespaces
					e.Status = "disconnected"
					countMu.Lock()
					failed = append(failed, namespacePrefix+e.PeerName)
					disconnectedCount++
					countMu.Unlock()
				}
			}
		}(entry)
	}

	wg.Wait()

	// The recovery restarts the tunnel and interrupts every device on it, so one
	// lost connection is not enough for it.
	down := stillUnreachable(failed)
	for _, entry := range namespaces {
		if entry.Autostart && entry.Status == "disconnected" && slices.Contains(failed, namespacePrefix+entry.PeerName) && !down[namespacePrefix+entry.PeerName] {
			entry.Status = "active"
			activeCount++
			disconnectedCount--
		}
	}
	elapsed := time.Since(startTime)
	logger.Info("WireGuard overlay health check: parallel status update completed in %v (checked: %d, active: %d, disconnected: %d, skipped: %d)",
		elapsed, checkedCount, activeCount, disconnectedCount, skippedCount)
}

// syncHealthStatusToGateway sends current health status to Gateway for DB update
func (r *OverlayHealthRecovery) syncHealthStatusToGateway() {
	if r.startup == nil || r.startup.agent == nil {
		logger.Debug("Cannot sync health status - agent not available")
		return
	}

	// Build health status data from state
	syncMsg := r.state.ToSyncMessage()

	// Send as agent_request with request_type for Gateway to update DB
	msg := GatewayMessage{
		Type: "agent_request",
		Data: map[string]interface{}{
			"request_type":   "sync_overlay_health_status",
			"overlay_status": syncMsg,
			"timestamp":      time.Now().Unix(),
		},
	}

	if err := r.startup.agent.SendMessage(msg); err != nil {
		logNotSent(logger.Warning, "Failed to sync health status to Gateway: %v", err)
	} else {
		logger.Debug("Synced overlay health status to Gateway")
	}
}

// identifyUnhealthyNamespaces scans all namespaces and returns those that need recovery
// Uses the status already set by updateHealthyNamespaceStatus() to avoid redundant ping checks
// Implements exponential backoff: after 3 failed attempts, skip for increasing intervals
// Returns both the unhealthy list and statistics for detailed logging
func (r *OverlayHealthRecovery) identifyUnhealthyNamespaces(namespaces []*OverlayNamespaceEntry) ([]unhealthyEntry, unhealthyStats) {
	var unhealthyList []unhealthyEntry
	var stats unhealthyStats
	var skippedBackoff int
	var skippedAutostart int

	for _, entry := range namespaces {
		if !entry.Autostart {
			skippedAutostart++
			continue
		}

		// Backoff check with automatic reset
		// Gives permanently failing exits a fresh chance after backoff reset duration
		if entry.RetryCount >= 3 && !entry.LastStart.IsZero() {
			timeSinceLastAttempt := time.Since(entry.LastStart)

			// Reset retry counter after backoff reset duration to allow fresh recovery attempts
			if timeSinceLastAttempt >= wgBackoffResetDuration {
				logger.Info("WireGuard peer %s: resetting retry counter after %v (was %d)", entry.PeerName, wgBackoffResetDuration, entry.RetryCount)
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
					continue // Skip this peer due to backoff
				}
			}
		}

		// Use status already set by updateHealthyNamespaceStatus() for "disconnected" entries
		// Only do additional checks for entries that weren't checked (namespace/wg not running)
		if entry.Status == "disconnected" {
			// Status was set by updateHealthyNamespaceStatus() - no need to re-ping
			unhealthyList = append(unhealthyList, unhealthyEntry{entry, "ping failed - no connectivity"})
			stats.pingFailed++
			continue
		}

		// For entries not yet checked (status not set to active/disconnected), do full check
		namespaceExists := IsNamespaceRunning(entry.PeerName)
		wireguardUp := IsWireGuardRunningInNamespace(entry.PeerName)

		if !namespaceExists {
			unhealthyList = append(unhealthyList, unhealthyEntry{entry, "namespace not running"})
			stats.nsMissing++
		} else if !wireguardUp {
			unhealthyList = append(unhealthyList, unhealthyEntry{entry, "wireguard not running"})
			stats.wgDown++
		}
		// Note: If namespace and WireGuard are running but status != "active",
		// the entry was already marked as disconnected by updateHealthyNamespaceStatus
	}

	if skippedBackoff > 0 || skippedAutostart > 0 {
		logger.Info("WireGuard overlay health check: skipped %d (backoff) + %d (autostart=false) namespaces",
			skippedBackoff, skippedAutostart)
	}

	return unhealthyList, stats
}

// recoverUnhealthyNamespaces attempts to recover all unhealthy namespaces in parallel
func (r *OverlayHealthRecovery) recoverUnhealthyNamespaces(unhealthyList []unhealthyEntry) int32 {
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 10) // Max 10 concurrent recoveries
	var recoveredCount int32
	var recoveredMu sync.Mutex

	for _, item := range unhealthyList {
		wg.Add(1)
		go func(entry *OverlayNamespaceEntry, reason string) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			logger.Info("Recovering overlay %s (%s)", entry.PeerName, reason)

			if err := r.recoverNamespace(entry); err != nil {
				logger.Warning("Failed to recover overlay %s: %v", entry.PeerName, err)
				entry.Status = "error"
				entry.LastError = err.Error()
			} else {
				logger.Info("Successfully recovered overlay %s", entry.PeerName)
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

// checkConnectivity tests actual end-to-end connectivity by pinging 1.1.1.1 through the VPN tunnel
// This is more reliable than handshake check because it verifies real data can flow through the tunnel
func (r *OverlayHealthRecovery) checkConnectivity(peerName string) bool {
	namespace := namespacePrefix + peerName
	ok, _ := GetNSChecker().Check(namespace, "1.1.1.1:443", 2*time.Second)
	if !ok {
		logger.Debug("Health check failed for %s", peerName)
		return false
	}
	logger.Debug("Health check succeeded for %s", peerName)
	return true
}

// recoverNamespace attempts to restart WireGuard inside an existing namespace
// This is a lightweight recovery - just wg-quick down/up, not full namespace rebuild
// Returns nil only if connectivity is verified after restart
func (r *OverlayHealthRecovery) recoverNamespace(entry *OverlayNamespaceEntry) error {
	namespace := namespacePrefix + entry.PeerName
	peerName := entry.PeerName

	// Without its namespace the exit needs a full start.
	if !IsNamespaceRunning(peerName) {
		return r.rebuildNamespace(entry)
	}

	// Step 1: Stop WireGuard in namespace (ignore errors - might not be running)
	// #nosec G204 -- namespace and peerName are validated internal identifiers
	stopCmd := execCommand("ip", "netns", "exec", namespace, "wg-quick", "down", peerName)
	_ = stopCmd.Run() // Ignore error

	// Step 2: Wait briefly for clean shutdown
	time.Sleep(1 * time.Second)

	// Step 2.3: Verify and repair veth pair if needed
	r.repairVethPairIfNeeded(entry)

	// Step 2.5: Re-resolve DNS endpoint before restart (fixes IP rotation issues)
	// This is critical for providers like Surfshark/Mullvad that rotate server IPs.
	// Overlay per-peer namespaces are typically vanilla-WG (Mullvad/Surfshark
	// don't ship AmneziaWG configs), but if the vanilla path is missing we
	// fall back to /etc/amnezia/amneziawg to support AWG-inside-namespace.
	configPath := "/etc/wireguard/" + peerName + ".conf"
	if !overlayFileExists(configPath) {
		awgPath := "/etc/amnezia/amneziawg/" + peerName + ".conf"
		if overlayFileExists(awgPath) {
			configPath = awgPath
		}
	}
	resolvedIPs, originalEndpoint, err := resolveAndUpdateEndpoint(configPath)
	if err != nil {
		logger.Warning("DNS resolution failed for %s during recovery: %v", peerName, err)
		// Continue anyway - might work with existing IP
	} else if len(resolvedIPs) > 0 {
		logger.Info("Recovery: Resolved %d IPs for %s from %s", len(resolvedIPs), peerName, originalEndpoint)

		// Step 2.6: Update endpoint route for new IP
		// CRITICAL: ALWAYS read actual veth IP from system FIRST
		if entry.PeerID > 0 {
			var vethGatewayIP string
			// Try to get actual IP from running veth interface (most reliable)
			vethGatewayIP = r.startup.getVethHostIPFromSystem(entry.PeerID)
			switch {
			case vethGatewayIP != "":
				logger.Debug("Recovery: Using actual veth IP from system for %s: %s", peerName, vethGatewayIP)
			case entry.VethSubnet != "":
				// Fallback: use state
				_, _, vethGatewayIP, _ = parseSubnetToVethIPs(entry.VethSubnet)
				logger.Warning("Recovery: veth not found, using state subnet %s for %s", entry.VethSubnet, peerName)
			default:
				// Last resort: calculate (may be wrong!)
				_, _, vethGatewayIP, _ = CalculateVethSubnet(entry.PeerID)
				logger.Warning("Recovery: No veth and no VethSubnet for %s, using calculated IP %s (may be incorrect!)", peerName, vethGatewayIP)
			}
			// Add route for new endpoint IP
			// #nosec G204 -- namespace and IPs are validated
			routeCmd := execCommand("ip", "netns", "exec", namespace,
				"ip", "route", "replace", resolvedIPs[0], "via", vethGatewayIP)
			if routeErr := routeCmd.Run(); routeErr != nil {
				logger.Debug("Endpoint route update for %s: %v", resolvedIPs[0], routeErr)
			} else {
				logger.Info("Recovery: Updated endpoint route %s via %s", resolvedIPs[0], vethGatewayIP)
			}
		}
	}

	// Step 3: Start WireGuard in namespace
	// #nosec G204 -- namespace and peerName are validated internal identifiers
	startCmd := execCommand("ip", "netns", "exec", namespace, "wg-quick", "up", peerName)
	if output, err := startCmd.CombinedOutput(); err != nil {
		entry.RetryCount++
		if entry.RetryCount > wgMaxRetryCount {
			entry.RetryCount = wgMaxRetryCount
		}
		return fmt.Errorf("wg-quick up failed: %s", string(output))
	}

	// Step 4: Re-add NAT MASQUERADE rule (might have been lost)
	// #nosec G204 -- namespace and peerName are validated internal identifiers
	natCmd := execAppendOnce("ip", "netns", "exec", namespace, "iptables", "-t", "nat", "-A", "POSTROUTING", "-o", peerName, "-j", "MASQUERADE")
	_ = natCmd.Run() // Ignore error if rule already exists

	// Step 5: Wait for connection to establish (handshake needs time)
	time.Sleep(wgConnectionWaitTime)

	// Step 6: VERIFY connectivity with ping - this is the real success check
	if !r.checkConnectivity(peerName) {
		// Step 6.5: Try failover to alternate IPs if available
		if len(resolvedIPs) > 1 && originalEndpoint != "" {
			logger.Info("Recovery: First IP failed for %s, trying failover with %d alternate IPs", peerName, len(resolvedIPs)-1)
			if failoverErr := verifyAndFailoverEndpoint(namespace, peerName, resolvedIPs, originalEndpoint); failoverErr != nil {
				logger.Warning("Recovery: Failover failed for %s: %v", peerName, failoverErr)
			} else {
				// Failover succeeded - verify connectivity again
				time.Sleep(2 * time.Second)
				if r.checkConnectivity(peerName) {
					logger.Info("Recovery: Failover succeeded for %s", peerName)
					entry.Status = "active"
					entry.LastStart = time.Now()
					entry.RetryCount = 0
					return nil
				}
			}
		}

		entry.RetryCount++
		if entry.RetryCount > wgMaxRetryCount {
			entry.RetryCount = wgMaxRetryCount
		}
		entry.Status = "disconnected"
		entry.LastStart = time.Now() // Track attempt time for backoff
		return fmt.Errorf("recovery failed: no connectivity after restart (attempt %d)", entry.RetryCount)
	}

	// Success - connection verified!
	entry.Status = "active"
	entry.LastStart = time.Now()
	entry.RetryCount = 0 // Reset on success
	return nil
}

// rebuildNamespace starts an exit whose namespace is gone, as at agent start.
func (r *OverlayHealthRecovery) rebuildNamespace(entry *OverlayNamespaceEntry) error {
	err := errors.New("the namespace is missing")
	if r.startup != nil {
		err = r.startup.startNamespace(entry)
	}
	if err == nil {
		time.Sleep(wgConnectionWaitTime)
		if r.checkConnectivity(entry.PeerName) {
			entry.LastStart = time.Now()
			entry.RetryCount = 0
			return nil
		}
		err = errors.New("no connectivity after the namespace was rebuilt")
	}
	entry.RetryCount = min(entry.RetryCount+1, wgMaxRetryCount)
	entry.LastStart = time.Now()
	return fmt.Errorf("recovery failed: %w (attempt %d)", err, entry.RetryCount)
}

// repairVethPairIfNeeded checks and repairs the veth pair for a WireGuard namespace.
// The pair uses the same names and setup as startNamespace (v0-<id> on the host,
// v1-<id> in the namespace). Any other name never matches the live pair, so the
// check would always fail and a second, address-less pair would be created.
func (r *OverlayHealthRecovery) repairVethPairIfNeeded(entry *OverlayNamespaceEntry) {
	if entry.PeerID == 0 {
		return // Cannot repair without PeerID
	}

	peerName := entry.PeerName
	namespace := namespacePrefix + peerName
	peerID := entry.PeerID

	vethHost := fmt.Sprintf("v0-%d", peerID)
	vethNS := fmt.Sprintf("v1-%d", peerID)

	// A missing namespace makes the check below fail as well; deleting the
	// host end then would only break things. A full start rebuilds it.
	if !IsNamespaceRunning(peerName) {
		return
	}

	// #nosec G204 -- vethHost is constructed from validated integer peerID
	hostVethExists := execCommand("ip", "link", "show", vethHost).Run() == nil
	// #nosec G204 -- namespace and vethNS are validated
	nsVethExists := execCommand("ip", "netns", "exec", namespace, "ip", "link", "show", vethNS).Run() == nil

	// If both exist, just verify they're up
	if hostVethExists && nsVethExists {
		// #nosec G204
		_ = execCommand("ip", "link", "set", vethHost, "up").Run()
		// #nosec G204
		_ = execCommand("ip", "netns", "exec", namespace, "ip", "link", "set", vethNS, "up").Run()
		return
	}

	// Only the Gateway-allocated subnet is used, as in startNamespace: a
	// locally computed one can collide with another exit's subnet.
	if entry.VethSubnet == "" {
		logger.Warning("Recovery: Veth pair incomplete for %s but no Gateway subnet known, not recreating", peerName)
		return
	}
	// Expected addresses, each with its prefix length (e.g. 10.200.52.209/28).
	hostIP, nsIP, hostIPNoMask, _ := parseSubnetToVethIPs(entry.VethSubnet)

	// Veth pair is broken - recreate it
	logger.Info("Recovery: Veth pair incomplete for %s (host: %v, ns: %v), recreating", peerName, hostVethExists, nsVethExists)

	// Delete any remnants
	if hostVethExists {
		// #nosec G204
		_ = execCommand("ip", "link", "delete", vethHost).Run()
	}

	// #nosec G204
	createCmd := execCommand("ip", "link", "add", vethHost, "type", "veth", "peer", "name", vethNS)
	if output, err := createCmd.CombinedOutput(); err != nil {
		logger.Warning("Recovery: Failed to create veth pair for %s: %v, output: %s", peerName, err, string(output))
		return
	}

	// #nosec G204
	moveCmd := execCommand("ip", "link", "set", vethNS, "netns", namespace)
	if output, err := moveCmd.CombinedOutput(); err != nil {
		logger.Warning("Recovery: Failed to move veth to namespace %s: %v, output: %s", peerName, err, string(output))
		return
	}

	applyOverlayVethMTU(namespace, vethHost, vethNS)

	// Assign IPs. parseSubnetToVethIPs already returns them with the prefix
	// length of the Gateway-allocated subnet; no further mask is appended.
	if hostIP != "" {
		// #nosec G204
		_ = execCommand("ip", "addr", "add", hostIP, "dev", vethHost).Run()
	}
	if nsIP != "" {
		// #nosec G204
		_ = execCommand("ip", "netns", "exec", namespace, "ip", "addr", "add", nsIP, "dev", vethNS).Run()
	}

	// #nosec G204
	_ = execCommand("ip", "link", "set", vethHost, "up").Run()
	// #nosec G204
	_ = execCommand("ip", "netns", "exec", namespace, "ip", "link", "set", vethNS, "up").Run()

	// Link-local IPv6 on both ends, as in startNamespace, which the IPv6
	// routing of the exit depends on. The IPv6 default route itself is not
	// rebuilt here.
	// #nosec G204
	_ = execCommand("ip", "-6", "addr", "add", "fe80::1/64", "dev", vethHost, "scope", "link", "nodad").Run()
	// #nosec G204
	_ = execCommand("ip", "netns", "exec", namespace, "ip", "-6", "addr", "add", "fe80::2/64", "dev", vethNS, "scope", "link", "nodad").Run()

	// Add default route in namespace
	if hostIPNoMask != "" {
		// #nosec G204
		_ = execCommand("ip", "netns", "exec", namespace, "ip", "route", "add", "default", "via", hostIPNoMask).Run()
	}

	// NAT for the namespace subnet; same rule as startNamespace, added only once.
	if nsIP != "" {
		// #nosec G204
		if execCommand("iptables", "-t", "nat", "-C", "POSTROUTING", "-s", nsIP, "-j", "MASQUERADE").Run() != nil {
			// #nosec G204
			_ = execAppendOnce("iptables", "-t", "nat", "-A", "POSTROUTING", "-s", nsIP, "-j", "MASQUERADE").Run()
		}
	}

	logger.Info("Recovery: Recreated veth pair %s <-> %s for %s", vethHost, vethNS, peerName)
}
