package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// OverlayStartupManager handles overlay namespace lifecycle on agent startup
type OverlayStartupManager struct {
	state      *OverlayState
	agent      *WebSocketAgent
	maxRetries int
	retryDelay time.Duration
}

// NewOverlayStartupManager creates a new startup manager
func NewOverlayStartupManager(state *OverlayState, agent *WebSocketAgent) *OverlayStartupManager {
	return &OverlayStartupManager{
		state:      state,
		agent:      agent,
		maxRetries: maxRetryCount,
		retryDelay: retryDelaySeconds * time.Second,
	}
}

// RunStartupSequence executes the full startup sequence for overlay namespaces
func (m *OverlayStartupManager) RunStartupSequence(ctx context.Context) error {
	logger.Info("Starting overlay namespace startup sequence")

	// Step 1: Load state from disk
	if err := m.state.Load(); err != nil {
		logger.Warning("Failed to load overlay state: %v", err)
	}

	// Step 2: Sync with system to find what's running vs expected
	syncResult, err := m.state.SyncWithSystem()
	if err != nil {
		logger.Error("Failed to sync with system: %v", err)
		return err
	}

	logger.Info("Overlay sync: %d running, %d expected, %d need start, %d orphaned",
		len(syncResult.Running), len(syncResult.Expected),
		len(syncResult.NeedStart), len(syncResult.Orphaned))

	// Step 3: Update status for already running namespaces
	for _, peerName := range syncResult.Running {
		if entry, ok := m.state.GetNamespace(peerName); ok {
			if IsWireGuardRunningInNamespace(peerName) {
				entry.Status = "active"
			} else {
				entry.Status = "partial"
			}
		}
	}

	// Step 4: Start namespaces that should be running but aren't
	for _, peerName := range syncResult.NeedStart {
		entry, ok := m.state.GetNamespace(peerName)
		if !ok {
			continue
		}

		logger.Info("Starting namespace for peer %s (autostart=true)", peerName)
		if err := m.startNamespaceWithRetry(ctx, entry); err != nil {
			logger.Error("Failed to start namespace for %s after retries: %v", peerName, err)
			entry.Status = "error"
			entry.LastError = err.Error()
		}
	}

	// Step 5: Save updated state
	if err := m.state.Save(); err != nil {
		logger.Warning("Failed to save overlay state: %v", err)
	}

	// Note: Orphan cleanup happens after Gateway connection is established
	// (see SyncWithGatewayAndCleanup)

	logger.Info("Overlay startup sequence completed")
	return nil
}

// startNamespaceWithRetry attempts to start a namespace with retry logic
func (m *OverlayStartupManager) startNamespaceWithRetry(ctx context.Context, entry *OverlayNamespaceEntry) error {
	var lastErr error

	for attempt := 1; attempt <= m.maxRetries; attempt++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		entry.Status = "starting"
		entry.RetryCount = attempt

		logger.Info("Starting namespace %s (attempt %d/%d)", entry.PeerName, attempt, m.maxRetries)

		if err := m.startNamespace(entry); err != nil {
			lastErr = err
			logger.Warning("Attempt %d failed for %s: %v", attempt, entry.PeerName, err)

			if attempt < m.maxRetries {
				time.Sleep(m.retryDelay)
			}
			continue
		}

		// Success
		entry.Status = "active"
		entry.LastStart = time.Now()
		entry.LastError = ""
		entry.RetryCount = 0
		return nil
	}

	return fmt.Errorf("failed after %d attempts: %v", m.maxRetries, lastErr)
}

// startNamespace creates and starts a single namespace
func (m *OverlayStartupManager) startNamespace(entry *OverlayNamespaceEntry) error {
	peerName := entry.PeerName
	peerID := entry.PeerID
	namespace := namespacePrefix + peerName
	configPath := filepath.Join(wireguardConfigDir, peerName+".conf")

	// Use peer ID for veth names to stay under 15 char Linux limit
	// v0-{peerID} (host) <-> v1-{peerID} (namespace)
	vethHost := fmt.Sprintf("v0-%d", peerID)
	vethNs := fmt.Sprintf("v1-%d", peerID)

	// Calculate subnet based on peer ID
	subnetID := (peerID % 250) + 1
	vethHostIP := fmt.Sprintf("10.200.%d.1/30", subnetID)
	vethNsIP := fmt.Sprintf("10.200.%d.2/30", subnetID)
	vethHostIPNoMask := fmt.Sprintf("10.200.%d.1", subnetID)

	// Step 1: Check config file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return fmt.Errorf("config file not found: %s", configPath)
	}

	// Step 2: Create namespace if not exists
	if !IsNamespaceRunning(peerName) {
		cmd := exec.Command("sudo", "ip", "netns", "add", namespace)
		if output, err := cmd.CombinedOutput(); err != nil {
			if !strings.Contains(string(output), "exists") {
				return fmt.Errorf("failed to create namespace: %s", string(output))
			}
		}
	}

	// Step 3: Create veth pair if not exists
	cmd := exec.Command("ip", "link", "show", vethHost)
	if cmd.Run() != nil {
		// veth doesn't exist, create it
		cmd = exec.Command("sudo", "ip", "link", "add", vethHost, "type", "veth", "peer", "name", vethNs)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to create veth pair: %s", string(output))
		}

		// Move namespace end to namespace
		cmd = exec.Command("sudo", "ip", "link", "set", vethNs, "netns", namespace)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to move veth to namespace: %s", string(output))
		}
	}

	// Step 4: Configure host side veth
	cmd = exec.Command("sudo", "ip", "addr", "add", vethHostIP, "dev", vethHost)
	cmd.Run() // Ignore error if already configured

	cmd = exec.Command("sudo", "ip", "link", "set", vethHost, "up")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to bring up host veth: %s", string(output))
	}

	// Step 5: Configure namespace side veth
	cmd = exec.Command("sudo", "ip", "netns", "exec", namespace, "ip", "link", "set", "lo", "up")
	cmd.Run()

	cmd = exec.Command("sudo", "ip", "netns", "exec", namespace, "ip", "addr", "add", vethNsIP, "dev", vethNs)
	cmd.Run() // Ignore error if already configured

	cmd = exec.Command("sudo", "ip", "netns", "exec", namespace, "ip", "link", "set", vethNs, "up")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to bring up namespace veth: %s", string(output))
	}

	// Step 6: Add default route in namespace via veth
	cmd = exec.Command("sudo", "ip", "netns", "exec", namespace, "ip", "route", "add", "default", "via", vethHostIPNoMask)
	cmd.Run() // Ignore error if already exists

	// Step 7: Enable IP forwarding
	cmd = exec.Command("sudo", "sysctl", "-w", "net.ipv4.ip_forward=1")
	cmd.Run()

	// Step 8: Add NAT rule for namespace traffic
	cmd = exec.Command("sudo", "iptables", "-t", "nat", "-C", "POSTROUTING", "-s", vethNsIP, "-j", "MASQUERADE")
	if cmd.Run() != nil {
		// Rule doesn't exist, add it
		cmd = exec.Command("sudo", "iptables", "-t", "nat", "-A", "POSTROUTING", "-s", vethNsIP, "-j", "MASQUERADE")
		cmd.Run()
	}

	// Step 9: Start WireGuard in namespace
	cmd = exec.Command("sudo", "ip", "netns", "exec", namespace, "wg-quick", "up", configPath)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to start WireGuard: %s", string(output))
	}

	logger.Info("Successfully started namespace %s with WireGuard", namespace)
	return nil
}

// SyncWithGatewayAndCleanup syncs state with gateway and cleans up orphans
func (m *OverlayStartupManager) SyncWithGatewayAndCleanup(ctx context.Context, validPeerNames []string) error {
	logger.Info("Syncing overlay state with gateway")

	// Get running namespaces
	running, err := GetRunningNamespaces()
	if err != nil {
		return fmt.Errorf("failed to get running namespaces: %w", err)
	}

	// Build set of valid peer names from gateway
	validSet := make(map[string]bool)
	for _, name := range validPeerNames {
		validSet[name] = true
	}

	// Find orphans: running but not valid according to gateway
	for _, peerName := range running {
		if !validSet[peerName] {
			logger.Warning("Found orphaned namespace %s - cleaning up", peerName)
			if err := CleanupNamespace(peerName); err != nil {
				logger.Error("Failed to cleanup orphan %s: %v", peerName, err)
			}
			// Remove from state
			m.state.RemoveNamespace(peerName)
		}
	}

	// Update state with valid namespaces from gateway
	for _, peerName := range validPeerNames {
		if entry, ok := m.state.GetNamespace(peerName); ok {
			// Update status based on actual state
			if IsNamespaceRunning(peerName) && IsWireGuardRunningInNamespace(peerName) {
				entry.Status = "active"
			} else if IsNamespaceRunning(peerName) {
				entry.Status = "partial"
			} else {
				entry.Status = "inactive"
			}
		}
	}

	// Save updated state
	if err := m.state.Save(); err != nil {
		logger.Warning("Failed to save state after sync: %v", err)
	}

	logger.Info("Overlay sync with gateway completed")
	return nil
}

// ActivateNamespace activates a namespace with autostart
func (m *OverlayStartupManager) ActivateNamespace(ctx context.Context, peerName string, peerID, interfaceID int, configContent string, autostart bool) error {
	// Calculate config hash
	configHash := CalculateConfigHash(configContent)

	// Check if already exists with same config
	if entry, ok := m.state.GetNamespace(peerName); ok {
		if entry.ConfigHash == configHash && IsNamespaceRunning(peerName) && IsWireGuardRunningInNamespace(peerName) {
			logger.Info("Namespace %s already running with same config", peerName)
			entry.Autostart = autostart
			m.state.Save()
			return nil
		}
		// Config changed or not running - cleanup and restart
		if IsNamespaceRunning(peerName) {
			CleanupNamespace(peerName)
		}
	}

	// Write config file
	configPath := filepath.Join(wireguardConfigDir, peerName+".conf")
	if err := os.WriteFile(configPath, []byte(configContent), 0600); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	// Create state entry
	entry := &OverlayNamespaceEntry{
		PeerName:    peerName,
		PeerID:      peerID,
		InterfaceID: interfaceID,
		Autostart:   autostart,
		ConfigHash:  configHash,
		Status:      "starting",
	}
	m.state.SetNamespace(entry)

	// Start with retry
	if err := m.startNamespaceWithRetry(ctx, entry); err != nil {
		return err
	}

	// Save state
	return m.state.Save()
}

// DeactivateNamespace stops and optionally removes autostart
func (m *OverlayStartupManager) DeactivateNamespace(peerName string, removeAutostart bool) error {
	entry, ok := m.state.GetNamespace(peerName)
	if !ok {
		// Not in state, just cleanup if exists
		if IsNamespaceRunning(peerName) {
			return CleanupNamespace(peerName)
		}
		return nil
	}

	entry.Status = "stopping"

	// Cleanup namespace
	if err := CleanupNamespace(peerName); err != nil {
		logger.Warning("Cleanup error for %s: %v", peerName, err)
	}

	if removeAutostart {
		m.state.RemoveNamespace(peerName)
	} else {
		entry.Status = "inactive"
		entry.Autostart = false
	}

	return m.state.Save()
}

// GetStatus returns status of all namespaces
func (m *OverlayStartupManager) GetStatus() []map[string]interface{} {
	var statuses []map[string]interface{}
	for _, entry := range m.state.GetAllNamespaces() {
		status := GetNamespaceStatus(entry.PeerName)
		status["autostart"] = entry.Autostart
		status["config_hash"] = entry.ConfigHash
		status["last_start"] = entry.LastStart
		status["last_error"] = entry.LastError
		status["retry_count"] = entry.RetryCount
		statuses = append(statuses, status)
	}
	return statuses
}
