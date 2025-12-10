package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// OverlayHealthRecovery periodically checks unhealthy overlay namespaces
// and attempts to restart them. This provides self-healing capability
// for VPN exit points that lose connectivity.
type OverlayHealthRecovery struct {
	state    *OverlayState
	startup  *OverlayStartupManager
	interval time.Duration
	stopCh   chan struct{}
	running  bool
	mu       sync.Mutex
}

// NewOverlayHealthRecovery creates a new health recovery service
func NewOverlayHealthRecovery(state *OverlayState, startup *OverlayStartupManager, interval time.Duration) *OverlayHealthRecovery {
	return &OverlayHealthRecovery{
		state:    state,
		startup:  startup,
		interval: interval,
		stopCh:   make(chan struct{}),
	}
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
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-r.stopCh:
			return
		case <-ticker.C:
			r.checkAndRecoverNamespaces()
		}
	}
}

// checkAndRecoverNamespaces checks all namespaces and restarts unhealthy ones in parallel
func (r *OverlayHealthRecovery) checkAndRecoverNamespaces() {
	namespaces := r.state.GetAllNamespaces()
	if len(namespaces) == 0 {
		return
	}

	// First pass: identify unhealthy namespaces
	type unhealthyEntry struct {
		entry  *OverlayNamespaceEntry
		reason string
	}
	var unhealthyList []unhealthyEntry

	for _, entry := range namespaces {
		// Skip namespaces that are not supposed to be running
		if !entry.Autostart {
			continue
		}

		// Check current health status
		namespaceExists := IsNamespaceRunning(entry.PeerName)
		wireguardUp := IsWireGuardRunningInNamespace(entry.PeerName)
		hasHandshake := r.checkHandshake(entry.PeerName)

		// Determine if recovery is needed
		if !namespaceExists {
			unhealthyList = append(unhealthyList, unhealthyEntry{entry, "namespace not running"})
		} else if !wireguardUp {
			unhealthyList = append(unhealthyList, unhealthyEntry{entry, "wireguard not running"})
		} else if !hasHandshake {
			unhealthyList = append(unhealthyList, unhealthyEntry{entry, "no recent handshake"})
		}
	}

	if len(unhealthyList) == 0 {
		return
	}

	logger.Info("Overlay health check: found %d unhealthy interfaces, starting parallel recovery", len(unhealthyList))

	// Second pass: recover in parallel with limited concurrency
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 10) // Max 10 concurrent recoveries
	var recoveredCount int32
	var recoveredMu sync.Mutex

	for _, item := range unhealthyList {
		wg.Add(1)
		go func(entry *OverlayNamespaceEntry, reason string) {
			defer wg.Done()
			semaphore <- struct{}{}        // Acquire
			defer func() { <-semaphore }() // Release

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

	logger.Info("Overlay health recovery completed: %d/%d recovered", recoveredCount, len(unhealthyList))

	// Save state after recovery attempts
	if err := r.state.Save(); err != nil {
		logger.Warning("Failed to save overlay state after recovery: %v", err)
	}
}

// checkHandshake checks if the WireGuard interface has a recent handshake
// A missing or stale handshake indicates the connection is not working
func (r *OverlayHealthRecovery) checkHandshake(peerName string) bool {
	namespace := namespacePrefix + peerName

	// Get WireGuard status
	// #nosec G204 -- namespace and peerName are validated internal identifiers
	cmd := execCommand("sudo", "ip", "netns", "exec", namespace, "wg", "show", peerName)
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	wgOutput := string(output)

	// Check for "latest handshake:" line
	// If it exists and contains "second" or "minute", handshake is recent
	// If it contains "hour" or "day", connection is stale
	for _, line := range splitLines(wgOutput) {
		if containsString(line, "latest handshake:") {
			// Recent handshake (within ~3 minutes is considered healthy)
			if containsString(line, "second") || containsString(line, "minute") {
				return true
			}
			// Stale handshake (hours or days old)
			return false
		}
	}

	// No handshake line means no connection established yet
	return false
}

// recoverNamespace attempts to restart WireGuard inside an existing namespace
// This is a lightweight recovery - just wg-quick down/up, not full namespace rebuild
func (r *OverlayHealthRecovery) recoverNamespace(entry *OverlayNamespaceEntry) error {
	namespace := namespacePrefix + entry.PeerName
	peerName := entry.PeerName

	// Step 1: Stop WireGuard in namespace (ignore errors - might not be running)
	logger.Info("Stopping WireGuard %s in namespace for recovery", peerName)
	// #nosec G204 -- namespace and peerName are validated internal identifiers
	stopCmd := execCommand("sudo", "ip", "netns", "exec", namespace, "wg-quick", "down", peerName)
	_ = stopCmd.Run() // Ignore error

	// Step 2: Wait briefly
	time.Sleep(1 * time.Second)

	// Step 3: Start WireGuard in namespace
	logger.Info("Starting WireGuard %s in namespace", peerName)
	// #nosec G204 -- namespace and peerName are validated internal identifiers
	startCmd := execCommand("sudo", "ip", "netns", "exec", namespace, "wg-quick", "up", peerName)
	if output, err := startCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("wg-quick up failed: %s", string(output))
	}

	// Step 4: Re-add NAT MASQUERADE rule (might have been lost)
	// #nosec G204 -- namespace and peerName are validated internal identifiers
	natCmd := execCommand("sudo", "ip", "netns", "exec", namespace, "iptables", "-t", "nat", "-A", "POSTROUTING", "-o", peerName, "-j", "MASQUERADE")
	_ = natCmd.Run() // Ignore error if rule already exists

	entry.Status = "active"
	entry.LastStart = time.Now()
	return nil
}

// splitLines splits a string into lines
func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

// containsString checks if a string contains a substring
func containsString(s, substr string) bool {
	return len(s) >= len(substr) && findSubstring(s, substr) >= 0
}

// findSubstring finds the index of a substring
func findSubstring(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
