package main

import (
	"context"
	"fmt"
	"os/exec"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// OverlayHealthRecovery periodically checks unhealthy overlay namespaces
// and attempts to restart them. This provides self-healing capability
// for VPN exit points that lose connectivity.
type OverlayHealthRecovery struct {
	state      *OverlayState
	startup    *OverlayStartupManager
	interval   time.Duration
	intervalMu sync.RWMutex
	stopCh     chan struct{}
	restartCh  chan struct{} // Signal to restart ticker with new interval
	running    bool
	mu         sync.Mutex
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
	logger.Info("WireGuard overlay health check: starting check cycle")
	namespaces := r.state.GetAllNamespaces()
	logger.Info("WireGuard overlay health check: found %d namespaces in state", len(namespaces))
	if len(namespaces) == 0 {
		logger.Info("WireGuard overlay health check: no namespaces to check")
		return
	}

	// Update status for healthy namespaces based on ping connectivity
	r.updateHealthyNamespaceStatus(namespaces)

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
					disconnectedCount++
					countMu.Unlock()
				}
			}
		}(entry)
	}

	wg.Wait()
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
			"request_type":      "sync_overlay_health_status",
			"overlay_status":    syncMsg,
			"timestamp":         time.Now().Unix(),
		},
	}

	if err := r.startup.agent.SendMessage(msg); err != nil {
		logger.Warning("Failed to sync health status to Gateway: %v", err)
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

		// Backoff check: skip peers that have failed multiple times recently
		if entry.RetryCount >= 3 && !entry.LastStart.IsZero() {
			// Exponential backoff: 3 retries = 15min, 6 retries = 30min, 9 retries = 1h
			backoffMinutes := (entry.RetryCount / 3) * 15
			if backoffMinutes > 60 {
				backoffMinutes = 60 // Cap at 1 hour
			}
			timeSinceLastAttempt := time.Since(entry.LastStart)
			if timeSinceLastAttempt < time.Duration(backoffMinutes)*time.Minute {
				skippedBackoff++
				continue // Skip this peer due to backoff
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

	// Use 1.5 second timeout - allows for high-latency servers while keeping health checks responsive
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()

	// Ping 1.1.1.1 (Cloudflare DNS) through the VPN tunnel inside the namespace
	// This tests actual end-to-end connectivity, not just WireGuard handshake status
	// #nosec G204 -- namespace is validated internal identifier derived from peerName
	cmd := exec.CommandContext(ctx, "sudo", "ip", "netns", "exec", namespace, "ping", "-c", "1", "-W", "1", "1.1.1.1")
	err := cmd.Run()

	if err != nil {
		logger.Debug("Health check ping failed for %s: %v", peerName, err)
		return false
	}

	logger.Debug("Health check ping succeeded for %s", peerName)
	return true
}

// recoverNamespace attempts to restart WireGuard inside an existing namespace
// This is a lightweight recovery - just wg-quick down/up, not full namespace rebuild
// Returns nil only if connectivity is verified after restart
func (r *OverlayHealthRecovery) recoverNamespace(entry *OverlayNamespaceEntry) error {
	namespace := namespacePrefix + entry.PeerName
	peerName := entry.PeerName

	// Step 1: Stop WireGuard in namespace (ignore errors - might not be running)
	// #nosec G204 -- namespace and peerName are validated internal identifiers
	stopCmd := execCommand("ip", "netns", "exec", namespace, "wg-quick", "down", peerName)
	_ = stopCmd.Run() // Ignore error

	// Step 2: Wait briefly for clean shutdown
	time.Sleep(1 * time.Second)

	// Step 2.5: Re-resolve DNS endpoint before restart (fixes IP rotation issues)
	// This is critical for providers like Surfshark/Mullvad that rotate server IPs
	configPath := "/etc/wireguard/" + peerName + ".conf"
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
			if vethGatewayIP != "" {
				logger.Debug("Recovery: Using actual veth IP from system for %s: %s", peerName, vethGatewayIP)
			} else if entry.VethSubnet != "" {
				// Fallback: use state
				_, _, vethGatewayIP, _ = parseSubnetToVethIPs(entry.VethSubnet)
				logger.Warning("Recovery: veth not found, using state subnet %s for %s", entry.VethSubnet, peerName)
			} else {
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
		return fmt.Errorf("wg-quick up failed: %s", string(output))
	}

	// Step 4: Re-add NAT MASQUERADE rule (might have been lost)
	// #nosec G204 -- namespace and peerName are validated internal identifiers
	natCmd := execCommand("ip", "netns", "exec", namespace, "iptables", "-t", "nat", "-A", "POSTROUTING", "-o", peerName, "-j", "MASQUERADE")
	_ = natCmd.Run() // Ignore error if rule already exists

	// Step 5: Wait for connection to establish (handshake needs time)
	time.Sleep(3 * time.Second)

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
