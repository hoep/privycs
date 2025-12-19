package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// OPENVPN OVERLAY STARTUP MANAGER
// ============================================================================
//
// This file handles the lifecycle of OpenVPN overlay exits on agent startup.
// It manages autostart, state synchronization, and connection health.
//
// Key responsibilities:
// - Start autostart exits on agent boot
// - Sync state with Gateway
// - Cleanup orphaned namespaces
// - Health monitoring and recovery

// OvpnOverlayStartupManager handles OpenVPN overlay exit lifecycle on agent startup
type OvpnOverlayStartupManager struct {
	state      *OvpnOverlayState
	agent      *WebSocketAgent
	maxRetries int
	retryDelay time.Duration
}

// NewOvpnOverlayStartupManager creates a new startup manager
func NewOvpnOverlayStartupManager(state *OvpnOverlayState, agent *WebSocketAgent) *OvpnOverlayStartupManager {
	return &OvpnOverlayStartupManager{
		state:      state,
		agent:      agent,
		maxRetries: maxRetryCount,
		retryDelay: retryDelaySeconds * time.Second,
	}
}

// RunStartupSequence executes the full startup sequence for OpenVPN overlay exits
func (m *OvpnOverlayStartupManager) RunStartupSequence(ctx context.Context) error {
	logger.Info("Starting OpenVPN overlay exit startup sequence")

	// Step 1: Check if state was already populated by config sync from Gateway
	existingExits := m.state.GetAllExits()
	if len(existingExits) == 0 {
		// State is empty - initialize fresh
		if err := m.state.Load(); err != nil {
			logger.Warning("Failed to load OpenVPN overlay state: %v", err)
		}
	} else {
		logger.Info("OpenVPN overlay state already populated with %d exits from Gateway config sync", len(existingExits))
	}

	// Step 2: Sync with system to find what's running vs expected
	syncResult, err := m.state.SyncWithSystem()
	if err != nil {
		logger.Error("Failed to sync with system: %v", err)
		return err
	}

	logger.Info("OpenVPN overlay sync: %d running, %d expected, %d need start, %d orphaned",
		len(syncResult.Running), len(syncResult.Expected),
		len(syncResult.NeedStart), len(syncResult.Orphaned))

	// Step 3: Update status for already running exits
	for _, exitName := range syncResult.Running {
		if entry, ok := m.state.GetExit(exitName); ok {
			if IsOpenVPNRunningInNamespace(exitName) {
				entry.Status = "active"
			} else {
				entry.Status = "partial"
			}
		}
	}

	// Step 4: Start exits that should be running but aren't
	for _, exitName := range syncResult.NeedStart {
		entry, ok := m.state.GetExit(exitName)
		if !ok {
			continue
		}

		logger.Info("Starting OpenVPN overlay exit %s (autostart=true)", exitName)
		if err := m.startExitWithRetry(ctx, entry); err != nil {
			logger.Error("Failed to start exit %s after retries: %v", exitName, err)
			entry.Status = "error"
			entry.LastError = err.Error()
		}
	}

	// Step 5: Save updated state
	if err := m.state.Save(); err != nil {
		logger.Warning("Failed to save OpenVPN overlay state: %v", err)
	}

	logger.Info("OpenVPN overlay startup sequence completed")
	return nil
}

// startExitWithRetry attempts to start an exit with retry logic
func (m *OvpnOverlayStartupManager) startExitWithRetry(ctx context.Context, entry *OvpnOverlayExitEntry) error {
	var lastErr error

	for attempt := 1; attempt <= m.maxRetries; attempt++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		entry.Status = "starting"
		entry.RetryCount = attempt

		logger.Info("Starting OpenVPN overlay exit %s (attempt %d/%d)", entry.ExitName, attempt, m.maxRetries)

		if err := m.startExit(entry); err != nil {
			lastErr = err
			logger.Warning("Attempt %d failed for %s: %v", attempt, entry.ExitName, err)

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

// startExit creates and starts a single OpenVPN overlay exit
func (m *OvpnOverlayStartupManager) startExit(entry *OvpnOverlayExitEntry) error {
	exitName := entry.ExitName
	exitID := entry.ExitID
	namespace := GetOvpnNamespaceName(exitName)
	configPath := GetOvpnConfigPath(exitName)
	pidPath := GetOvpnPidPath(exitName)
	logPath := GetOvpnLogPath(exitName)

	// Use exit ID for veth names
	veth0, veth1 := GetOvpnVethNames(exitID)

	// Calculate subnet based on exit ID
	vethHostIP, vethNsIP, vethHostIPNoMask, _ := CalculateOvpnVethSubnet(exitID)

	// Step 1: Check config file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return fmt.Errorf("config file not found: %s", configPath)
	}

	// Step 2: Create namespace if not exists
	if !IsOvpnOverlayNamespaceRunning(exitName) {
		// #nosec G204 -- namespace name is derived from validated exit name with fixed prefix
		cmd := execCommand("sudo", "ip", "netns", "add", namespace)
		if output, err := cmd.CombinedOutput(); err != nil {
			if !strings.Contains(string(output), "exists") {
				return fmt.Errorf("failed to create namespace: %s", string(output))
			}
		}
		// Enable loopback
		_ = execCommand("sudo", "ip", "netns", "exec", namespace, "ip", "link", "set", "lo", "up").Run() // #nosec G204
	}

	// Step 3: Create veth pair if not exists
	// #nosec G204 -- veth interface name is calculated from validated exit ID
	cmd := execCommand("sudo", "ip", "link", "show", veth0)
	if cmd.Run() != nil {
		// veth doesn't exist, create it
		// #nosec G204 -- veth interface names are calculated from validated exit ID
		cmd = execCommand("sudo", "ip", "link", "add", veth0, "type", "veth", "peer", "name", veth1)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to create veth pair: %s", string(output))
		}

		// Move namespace end to namespace
		// #nosec G204 -- veth interface name and namespace are derived from validated exit data
		cmd = execCommand("sudo", "ip", "link", "set", veth1, "netns", namespace)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to move veth to namespace: %s", string(output))
		}
	}

	// Step 4: Configure host side veth
	// #nosec G204 -- IP address and interface name are calculated from validated exit ID
	_ = execCommand("sudo", "ip", "addr", "add", vethHostIP, "dev", veth0).Run()
	// #nosec G204 -- veth interface name is calculated from validated exit ID
	cmd = execCommand("sudo", "ip", "link", "set", veth0, "up")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to bring up host veth: %s", string(output))
	}

	// Step 5: Configure namespace side veth
	// #nosec G204 -- namespace, IP address, and interface name are derived from validated exit data
	_ = execCommand("sudo", "ip", "netns", "exec", namespace, "ip", "addr", "add", vethNsIP, "dev", veth1).Run()
	// #nosec G204 -- namespace and interface name are derived from validated exit data
	cmd = execCommand("sudo", "ip", "netns", "exec", namespace, "ip", "link", "set", veth1, "up")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to bring up namespace veth: %s", string(output))
	}

	// Step 6: Add default route in namespace via veth
	// #nosec G204 -- namespace and IP address are derived from validated exit data
	_ = execCommand("sudo", "ip", "netns", "exec", namespace, "ip", "route", "add", "default", "via", vethHostIPNoMask).Run()

	// Step 7: Configure DNS in namespace
	netnsDir := GetOvpnOverlayNamespaceDir(exitName)
	resolvConfPath := filepath.Join(netnsDir, "resolv.conf")

	// Create directory on HOST
	mkdirCmd := execCommand("sudo", "mkdir", "-p", netnsDir)
	if output, err := mkdirCmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to create /etc/netns/%s: %v (output: %s)", namespace, err, string(output))
	}

	// Write resolv.conf pointing to veth gateway
	resolvConfContent := fmt.Sprintf("nameserver %s\n", vethHostIPNoMask)
	writeCmd := execCommand("sudo", "tee", resolvConfPath)
	writeCmd.Stdin = strings.NewReader(resolvConfContent)
	if output, err := writeCmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to write %s: %v (output: %s)", resolvConfPath, err, string(output))
	} else {
		logger.Info("Configured DNS for OpenVPN overlay namespace %s: nameserver %s", namespace, vethHostIPNoMask)
	}

	// Step 8: Enable IP forwarding
	_ = execCommand("sudo", "sysctl", "-w", "net.ipv4.ip_forward=1").Run()

	// Step 9: Add NAT rule for namespace traffic
	// #nosec G204 -- IP address is calculated from validated exit ID
	cmd = execCommand("sudo", "iptables", "-t", "nat", "-C", "POSTROUTING", "-s", vethNsIP, "-j", "MASQUERADE")
	if cmd.Run() != nil {
		// Rule doesn't exist, add it
		// #nosec G204 -- IP address is calculated from validated exit ID
		cmd = execCommand("sudo", "iptables", "-t", "nat", "-A", "POSTROUTING", "-s", vethNsIP, "-j", "MASQUERADE")
		_ = cmd.Run()
	}

	// Step 10: Add DNS redirect rules for CoreDNS integration
	// #nosec G204 -- veth interface name is calculated from validated exit ID
	cmd = execCommand("sudo", "iptables", "-t", "nat", "-C", "PREROUTING", "-i", veth0, "-p", "udp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
	if cmd.Run() != nil {
		// #nosec G204 -- veth interface name is calculated from validated exit ID
		cmd = execCommand("sudo", "iptables", "-t", "nat", "-A", "PREROUTING", "-i", veth0, "-p", "udp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
		if output, err := cmd.CombinedOutput(); err != nil {
			logger.Warning("Failed to add DNS redirect rule for %s: %s", veth0, string(output))
		} else {
			logger.Info("Added DNS redirect rule for OpenVPN overlay namespace %s: port 53 -> 5353", namespace)
		}
	}
	// Also redirect TCP DNS queries
	// #nosec G204 -- veth interface name is calculated from validated exit ID
	cmd = execCommand("sudo", "iptables", "-t", "nat", "-C", "PREROUTING", "-i", veth0, "-p", "tcp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
	if cmd.Run() != nil {
		// #nosec G204 -- veth interface name is calculated from validated exit ID
		cmd = execCommand("sudo", "iptables", "-t", "nat", "-A", "PREROUTING", "-i", veth0, "-p", "tcp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
		_ = cmd.Run()
	}

	// Step 11: Start OpenVPN in namespace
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
	cmd = execCommand("sudo", openvpnArgs...)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to start OpenVPN: %s", string(output))
	}

	// Wait for daemon to start
	time.Sleep(3 * time.Second)

	// Verify PID file exists
	if _, err := os.Stat(pidPath); os.IsNotExist(err) {
		// Check log file for errors
		logContent, _ := os.ReadFile(logPath)
		return fmt.Errorf("OpenVPN failed to start, check log: %s", string(logContent))
	}

	// Step 12: Add NAT MASQUERADE for OpenVPN traffic inside namespace
	// #nosec G204 -- namespace is derived from validated exit name
	cmd = execCommand("sudo", "ip", "netns", "exec", namespace, "iptables", "-t", "nat", "-A", "POSTROUTING", "-o", "tun0", "-j", "MASQUERADE")
	_ = cmd.Run()

	logger.Info("Successfully started OpenVPN overlay exit %s in namespace %s", exitName, namespace)
	return nil
}

// SyncWithGatewayAndCleanup syncs state with gateway and cleans up orphans
func (m *OvpnOverlayStartupManager) SyncWithGatewayAndCleanup(ctx context.Context, validExitNames []string) error {
	logger.Info("Syncing OpenVPN overlay state with gateway")

	// Get running namespaces
	running, err := GetRunningOvpnOverlayNamespaces()
	if err != nil {
		return fmt.Errorf("failed to get running namespaces: %w", err)
	}

	// Build set of valid exit names from gateway
	validSet := make(map[string]bool)
	for _, name := range validExitNames {
		validSet[name] = true
	}

	// Find orphans: running but not valid according to gateway
	for _, exitName := range running {
		if !validSet[exitName] {
			logger.Warning("Found orphaned OpenVPN overlay namespace %s - cleaning up", exitName)
			// Get exit ID from state if available, otherwise use 0
			exitID := 0
			if entry, ok := m.state.GetExit(exitName); ok {
				exitID = entry.ExitID
			}
			if err := CleanupOvpnOverlayNamespace(exitName, exitID); err != nil {
				logger.Error("Failed to cleanup orphan %s: %v", exitName, err)
			}
			// Remove from state
			m.state.RemoveExit(exitName)
		}
	}

	// Update state with valid exits from gateway
	for _, exitName := range validExitNames {
		if entry, ok := m.state.GetExit(exitName); ok {
			// Update status based on actual state
			if IsOvpnOverlayNamespaceRunning(exitName) && IsOpenVPNRunningInNamespace(exitName) {
				entry.Status = "active"
			} else if IsOvpnOverlayNamespaceRunning(exitName) {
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

	logger.Info("OpenVPN overlay sync with gateway completed")
	return nil
}

// ActivateExit activates an OpenVPN overlay exit with autostart
func (m *OvpnOverlayStartupManager) ActivateExit(ctx context.Context, exitName string, exitID, providerID int, configContent, authContent string, autostart, useDCO bool) error {
	// Calculate config hash
	configHash := CalculateConfigHash(configContent)

	// Check if already running
	if entry, ok := m.state.GetExit(exitName); ok {
		namespaceRunning := IsOvpnOverlayNamespaceRunning(exitName)
		openvpnUp := IsOpenVPNRunningInNamespace(exitName)

		if namespaceRunning && openvpnUp {
			// Already running - just update state
			logger.Info("OpenVPN overlay exit %s already running, preserving connection", exitName)
			entry.Autostart = autostart
			entry.ConfigHash = configHash
			_ = m.state.Save()
			return nil
		}

		// Not fully running - cleanup before restart
		if namespaceRunning {
			logger.Info("OpenVPN overlay exit %s partially running, cleaning up for restart", exitName)
			_ = CleanupOvpnOverlayNamespace(exitName, exitID)
		}
	}

	// Ensure config directory exists
	configDir := GetOvpnOverlayConfigDir()
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Write config file
	configPath := GetOvpnConfigPath(exitName)
	if err := os.WriteFile(configPath, []byte(configContent), 0600); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	// Set ownership to root:root
	// #nosec G204 -- config path is derived from validated exit name
	chownCmd := execCommand("sudo", "chown", "root:root", configPath)
	if output, err := chownCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to set config ownership to root: %s", string(output))
	}

	// Write auth file if provided
	if authContent != "" {
		authPath := GetOvpnAuthPath(exitName)
		if err := os.WriteFile(authPath, []byte(authContent), 0600); err != nil {
			return fmt.Errorf("failed to write auth file: %w", err)
		}
		// #nosec G204 -- auth path is derived from validated exit name
		chownAuthCmd := execCommand("sudo", "chown", "root:root", authPath)
		_ = chownAuthCmd.Run()
	}

	// Create state entry
	entry := &OvpnOverlayExitEntry{
		ExitName:   exitName,
		ExitID:     exitID,
		ProviderID: providerID,
		Autostart:  autostart,
		ConfigHash: configHash,
		UseDCO:     useDCO,
		Status:     "starting",
	}
	m.state.SetExit(entry)

	// Start with retry
	if err := m.startExitWithRetry(ctx, entry); err != nil {
		return err
	}

	// Save state
	return m.state.Save()
}

// DeactivateExit stops and optionally removes autostart
func (m *OvpnOverlayStartupManager) DeactivateExit(exitName string, exitID int, removeAutostart bool) error {
	entry, ok := m.state.GetExit(exitName)
	if !ok {
		// Not in state, just cleanup if exists
		if IsOvpnOverlayNamespaceRunning(exitName) {
			return CleanupOvpnOverlayNamespace(exitName, exitID)
		}
		return nil
	}

	entry.Status = "stopping"

	// Cleanup namespace
	if err := CleanupOvpnOverlayNamespace(exitName, exitID); err != nil {
		logger.Warning("Cleanup error for %s: %v", exitName, err)
	}

	if removeAutostart {
		m.state.RemoveExit(exitName)
	} else {
		entry.Status = "inactive"
		entry.Autostart = false
	}

	return m.state.Save()
}

// GetStatus returns status of all OpenVPN overlay exits
func (m *OvpnOverlayStartupManager) GetStatus() []map[string]interface{} {
	var statuses []map[string]interface{}
	for _, entry := range m.state.GetAllExits() {
		status := GetOvpnOverlayStatus(entry.ExitName)
		status["autostart"] = entry.Autostart
		status["config_hash"] = entry.ConfigHash
		status["use_dco"] = entry.UseDCO
		status["provider_id"] = entry.ProviderID
		status["last_start"] = entry.LastStart
		status["last_error"] = entry.LastError
		status["retry_count"] = entry.RetryCount
		statuses = append(statuses, status)
	}
	return statuses
}

// RecoverFailedExits attempts to restart failed exits
func (m *OvpnOverlayStartupManager) RecoverFailedExits(ctx context.Context) {
	for _, entry := range m.state.GetAllExits() {
		if entry.Status == "error" && entry.Autostart && entry.RetryCount < m.maxRetries {
			logger.Info("Attempting recovery for failed OpenVPN overlay exit %s", entry.ExitName)
			if err := m.startExitWithRetry(ctx, entry); err != nil {
				logger.Error("Recovery failed for %s: %v", entry.ExitName, err)
			}
		}
	}
}
