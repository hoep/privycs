package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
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
	startOnce  sync.Once // Prevents concurrent/duplicate startup sequences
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

// RunStartupSequence executes the full startup sequence for OpenVPN overlay exits.
// Protected by sync.Once to prevent duplicate starts when triggered by both
// the boot goroutine and the config sync handler concurrently.
func (m *OvpnOverlayStartupManager) RunStartupSequence(ctx context.Context) error {
	var startupErr error
	m.startOnce.Do(func() {
		startupErr = m.runStartupSequenceInternal(ctx)
	})
	return startupErr
}

// runStartupSequenceInternal is the actual startup logic (called once via sync.Once)
func (m *OvpnOverlayStartupManager) runStartupSequenceInternal(ctx context.Context) error {
	logger.Info("Starting OpenVPN overlay exit startup sequence")

	// Step 1: Wait for config sync from Gateway to populate state
	// The boot goroutine may fire before the Gateway sends ovpn_overlay_config_sync.
	// Without this wait, sync.Once would complete with an empty state and never run again.
	if ok := m.state.WaitForConfigSync(60 * time.Second); !ok {
		logger.Warning("OpenVPN overlay config sync did not arrive within 60s, proceeding with local state")
	} else {
		logger.Info("OpenVPN overlay config sync received, proceeding with startup")
	}

	existingExits := m.state.GetAllExits()
	if len(existingExits) == 0 {
		// State is still empty after waiting - initialize fresh
		if err := m.state.Load(); err != nil {
			logger.Warning("Failed to load OpenVPN overlay state: %v", err)
		}
	} else {
		logger.Info("OpenVPN overlay state populated with %d exits from Gateway config sync", len(existingExits))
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

	// Step 3: Clean up duplicate processes in ALL running namespaces
	// Orphaned processes from previous agent sessions may still be running
	for _, exitName := range syncResult.Running {
		configPath := GetOvpnConfigPath(exitName)
		namespace := GetOvpnNamespaceName(exitName)
		pidPath := GetOvpnPidPath(exitName)

		// Count OpenVPN processes for this config
		pgrepCmd := execCommand("pgrep", "-f", configPath) // #nosec G204
		if pgrepOutput, err := pgrepCmd.Output(); err == nil {
			pids := []string{}
			for _, line := range strings.Split(strings.TrimSpace(string(pgrepOutput)), "\n") {
				pid := strings.TrimSpace(line)
				if pid != "" {
					pids = append(pids, pid)
				}
			}

			if len(pids) > 1 {
				logger.Info("Found %d duplicate OpenVPN processes for %s, cleaning up", len(pids), exitName)
				// Kill all, then restart one clean instance
				for _, pid := range pids {
					logger.Info("Killing duplicate OpenVPN PID %s for %s", pid, exitName)
					_ = execCommand("kill", pid).Run() // #nosec G204
				}
				time.Sleep(time.Second)

				// Remove stale tun devices
				tunListCmd := execCommand("ip", "netns", "exec", namespace, "ip", "-br", "link") // #nosec G204
				if tunOutput, err := tunListCmd.Output(); err == nil {
					for _, tunLine := range strings.Split(string(tunOutput), "\n") {
						fields := strings.Fields(tunLine)
						if len(fields) > 0 && strings.HasPrefix(fields[0], "tun") {
							_ = execCommand("ip", "netns", "exec", namespace, "ip", "link", "delete", fields[0]).Run() // #nosec G204
						}
					}
				}
				_ = os.Remove(pidPath)

				// Add to NeedStart so it gets restarted below
				syncResult.NeedStart = append(syncResult.NeedStart, exitName)
				continue
			}
		}

		// Single process or no process - update status
		if entry, ok := m.state.GetExit(exitName); ok {
			if IsOpenVPNRunningInNamespace(exitName) {
				entry.Status = "active"
				// Refresh IPv4 return routes for already-running OpenVPN exits.
				// After agent restart the namespace survives but its return
				// routes may be missing or stale — same concern as the
				// WireGuard ensureEndpointRouteForRunningNamespace path.
				// Auto-discovers vethHostIP and v1-* from the namespace.
				if m.agent != nil && m.agent.overlayStartup != nil {
					m.agent.overlayStartup.ensureNamespaceIPv4Routing(namespace, "")
				}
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

	// Resolve subnet: prefer the Gateway-sent CIDR on the state entry, fall back to local math.
	vethHostIP, vethNsIP, vethHostIPNoMask, _ := ResolveOvpnVethSubnet(entry)

	// Step 1: Check config file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return fmt.Errorf("config file not found: %s", configPath)
	}

	// Step 2: Create namespace if not exists
	if !IsOvpnOverlayNamespaceRunning(exitName) {
		// #nosec G204 -- namespace name is derived from validated exit name with fixed prefix
		cmd := execCommand("ip", "netns", "add", namespace)
		if output, err := cmd.CombinedOutput(); err != nil {
			if !strings.Contains(string(output), "exists") {
				return fmt.Errorf("failed to create namespace: %s", string(output))
			}
		}
		// Enable loopback
		_ = execCommand("ip", "netns", "exec", namespace, "ip", "link", "set", "lo", "up").Run() // #nosec G204
	}

	// Step 3: Create veth pair if not exists
	// #nosec G204 -- veth interface name is calculated from validated exit ID
	cmd := execCommand("ip", "link", "show", veth0)
	if cmd.Run() != nil {
		// veth doesn't exist, create it
		// #nosec G204 -- veth interface names are calculated from validated exit ID
		cmd = execCommand("ip", "link", "add", veth0, "type", "veth", "peer", "name", veth1)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to create veth pair: %s", string(output))
		}

		// Move namespace end to namespace
		// #nosec G204 -- veth interface name and namespace are derived from validated exit data
		cmd = execCommand("ip", "link", "set", veth1, "netns", namespace)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to move veth to namespace: %s", string(output))
		}
	}

	// Step 4: Configure host side veth
	// #nosec G204 -- IP address and interface name are calculated from validated exit ID
	_ = execCommand("ip", "addr", "add", vethHostIP, "dev", veth0).Run()
	// #nosec G204 -- veth interface name is calculated from validated exit ID
	cmd = execCommand("ip", "link", "set", veth0, "up")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to bring up host veth: %s", string(output))
	}

	// Step 5: Configure namespace side veth
	// #nosec G204 -- namespace, IP address, and interface name are derived from validated exit data
	_ = execCommand("ip", "netns", "exec", namespace, "ip", "addr", "add", vethNsIP, "dev", veth1).Run()
	// #nosec G204 -- namespace and interface name are derived from validated exit data
	cmd = execCommand("ip", "netns", "exec", namespace, "ip", "link", "set", veth1, "up")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to bring up namespace veth: %s", string(output))
	}

	// Step 6: Add default route in namespace via veth
	// #nosec G204 -- namespace and IP address are derived from validated exit data
	_ = execCommand("ip", "netns", "exec", namespace, "ip", "route", "add", "default", "via", vethHostIPNoMask).Run()

	// Step 7: Configure DNS in namespace
	netnsDir := GetOvpnOverlayNamespaceDir(exitName)
	resolvConfPath := filepath.Join(netnsDir, "resolv.conf")

	// Create directory on HOST
	mkdirCmd := execCommand("mkdir", "-p", netnsDir)
	if output, err := mkdirCmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to create /etc/netns/%s: %v (output: %s)", namespace, err, string(output))
	}

	// Write resolv.conf pointing to veth gateway
	resolvConfContent := fmt.Sprintf("nameserver %s\n", vethHostIPNoMask)
	writeCmd := execCommand("tee", resolvConfPath)
	writeCmd.Stdin = strings.NewReader(resolvConfContent)
	if output, err := writeCmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to write %s: %v (output: %s)", resolvConfPath, err, string(output))
	} else {
		logger.Info("Configured DNS for OpenVPN overlay namespace %s: nameserver %s", namespace, vethHostIPNoMask)
	}

	// Step 8: Enable IP forwarding
	_ = execCommand("sysctl", "-w", "net.ipv4.ip_forward=1").Run()

	// Step 9: Add NAT rule for namespace traffic
	// #nosec G204 -- IP address is calculated from validated exit ID
	cmd = execCommand("iptables", "-t", "nat", "-C", "POSTROUTING", "-s", vethNsIP, "-j", "MASQUERADE")
	if cmd.Run() != nil {
		// Rule doesn't exist, add it
		// #nosec G204 -- IP address is calculated from validated exit ID
		cmd = execCommand("iptables", "-t", "nat", "-A", "POSTROUTING", "-s", vethNsIP, "-j", "MASQUERADE")
		_ = cmd.Run()
	}

	// Step 10: Add DNS redirect rules for CoreDNS integration
	// #nosec G204 -- veth interface name is calculated from validated exit ID
	cmd = execCommand("iptables", "-t", "nat", "-C", "PREROUTING", "-i", veth0, "-p", "udp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
	if cmd.Run() != nil {
		// #nosec G204 -- veth interface name is calculated from validated exit ID
		cmd = execCommand("iptables", "-t", "nat", "-A", "PREROUTING", "-i", veth0, "-p", "udp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
		if output, err := cmd.CombinedOutput(); err != nil {
			logger.Warning("Failed to add DNS redirect rule for %s: %s", veth0, string(output))
		} else {
			logger.Info("Added DNS redirect rule for OpenVPN overlay namespace %s: port 53 -> 5353", namespace)
		}
	}
	// Also redirect TCP DNS queries
	// #nosec G204 -- veth interface name is calculated from validated exit ID
	cmd = execCommand("iptables", "-t", "nat", "-C", "PREROUTING", "-i", veth0, "-p", "tcp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
	if cmd.Run() != nil {
		// #nosec G204 -- veth interface name is calculated from validated exit ID
		cmd = execCommand("iptables", "-t", "nat", "-A", "PREROUTING", "-i", veth0, "-p", "tcp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
		_ = cmd.Run()
	}

	// IPv6 DNS redirect rules — required for IPv6-only or dual-stack namespaces
	cmd = execCommand("ip6tables", "-t", "nat", "-C", "PREROUTING", "-i", veth0, "-p", "udp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
	if cmd.Run() != nil {
		cmd = execCommand("ip6tables", "-t", "nat", "-A", "PREROUTING", "-i", veth0, "-p", "udp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
		_ = cmd.Run()
	}
	cmd = execCommand("ip6tables", "-t", "nat", "-C", "PREROUTING", "-i", veth0, "-p", "tcp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
	if cmd.Run() != nil {
		cmd = execCommand("ip6tables", "-t", "nat", "-A", "PREROUTING", "-i", veth0, "-p", "tcp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
		_ = cmd.Run()
	}

	// Step 11: Kill any orphaned OpenVPN processes for this config before starting
	// This prevents duplicate processes from previous agent sessions
	// #nosec G204 -- configPath is derived from validated exit name
	pgrepCmd := execCommand("pgrep", "-f", configPath)
	if pgrepOutput, err := pgrepCmd.Output(); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(pgrepOutput)), "\n") {
			pid := strings.TrimSpace(line)
			if pid != "" {
				logger.Info("Killing orphaned OpenVPN process PID %s for %s before startup", pid, exitName)
				_ = execCommand("kill", pid).Run() // #nosec G204
			}
		}
		time.Sleep(time.Second)

		// Remove stale tun devices left by killed processes
		tunListCmd := execCommand("ip", "netns", "exec", namespace, "ip", "-br", "link") // #nosec G204
		if tunOutput, err := tunListCmd.Output(); err == nil {
			for _, tunLine := range strings.Split(string(tunOutput), "\n") {
				fields := strings.Fields(tunLine)
				if len(fields) > 0 && strings.HasPrefix(fields[0], "tun") {
					logger.Info("Removing stale tun device %s in namespace %s", fields[0], namespace)
					_ = execCommand("ip", "netns", "exec", namespace, "ip", "link", "delete", fields[0]).Run() // #nosec G204
				}
			}
		}
	}
	// Clean up PID files
	_ = os.Remove(pidPath)
	legacyPidPath := fmt.Sprintf("/var/run/openvpn-overlay-%s.pid", exitName)
	_ = os.Remove(legacyPidPath)

	// Start OpenVPN in namespace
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
	cmd = execCommand(openvpnArgs[0], openvpnArgs[1:]...)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to start OpenVPN: %s", string(output))
	}

	// Wait for daemon to start
	time.Sleep(3 * time.Second)

	// Verify PID file exists
	if _, err := os.Stat(pidPath); os.IsNotExist(err) {
		// Check log file for errors
		// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
		logContent, _ := os.ReadFile(logPath)
		return fmt.Errorf("OpenVPN failed to start, check log: %s", string(logContent))
	}

	// Step 12: Add NAT MASQUERADE for OpenVPN traffic inside namespace
	// Use wildcard tun+ to match any tun device name
	// #nosec G204 -- namespace is derived from validated exit name
	cmd = execCommand("ip", "netns", "exec", namespace, "iptables", "-t", "nat", "-C", "POSTROUTING", "-o", "tun+", "-j", "MASQUERADE")
	if cmd.Run() != nil {
		cmd = execCommand("ip", "netns", "exec", namespace, "iptables", "-t", "nat", "-A", "POSTROUTING", "-o", "tun+", "-j", "MASQUERADE")
		_ = cmd.Run() // #nosec G204
	}

	// Step 13: Add IPv4 return routes for all VPN client subnets into the namespace.
	// Without these, reply packets whose destination was un-NAT'd back to a VPN
	// client IP (e.g. 10.100.113.2 from wgShield1, when domain routing sends
	// that peer's traffic through this OpenVPN exit) fall through to the default
	// route and get sent out via tun0 instead of back via v1-ovpn-<exitID>.
	// ensureNamespaceIPv4Routing auto-discovers the v1-* veth name from the
	// namespace, so the same function handles both WG and OpenVPN naming.
	if m.agent != nil && m.agent.overlayStartup != nil {
		m.agent.overlayStartup.ensureNamespaceIPv4Routing(namespace, vethHostIPNoMask)
	}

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
			switch {
			case IsOvpnOverlayNamespaceRunning(exitName) && IsOpenVPNRunningInNamespace(exitName):
				entry.Status = "active"
			case IsOvpnOverlayNamespaceRunning(exitName):
				entry.Status = "partial"
			default:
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

// ovpnLiveExitIsCurrent reports whether the exit is already running EXACTLY the
// configuration the gateway just sent, and may therefore be left alone.
//
// The config hash is what makes that answer honest. The check used to be
// "namespace up && openvpn up -> preserve the connection", which silently
// conflated "running" with "running what we asked for". An exit whose server,
// port, cipher or extra_config had just been changed is still running -- on its
// OLD config -- so ActivateExit returned nil without ever writing the new
// config file or restarting OpenVPN, and it overwrote the state entry's
// ConfigHash with the hash of the config it had NOT applied. The agent replied
// success and the gateway's exit-update endpoint reported the new settings as
// live (cmd/gateway/openvpn_overlay_exits_api.go, HandleUpdateOpenVPNOverlayExit
// -> sendOpenVPNOverlayExitUpdate -> activateOpenVPNOverlayExitByID, which only
// runs when the exit IS active -- i.e. exactly the case that took the shortcut).
//
// An empty stored hash means the running config cannot be proven to match, so it
// is treated as a mismatch: re-applying costs a reconnect, believing it does not
// leaves the operator with an exit that ignores its own configuration.
func ovpnLiveExitIsCurrent(entry *OvpnOverlayExitEntry, namespaceRunning, openvpnUp bool, desiredConfigHash string) bool {
	if entry == nil || !namespaceRunning || !openvpnUp {
		return false
	}
	return entry.ConfigHash != "" && entry.ConfigHash == desiredConfigHash
}

// ActivateExit activates an OpenVPN overlay exit with autostart
// vethSubnet, when non-empty, is the Gateway-sent veth subnet CIDR. It is stored on the
// state entry and PREFERRED over local recomputation (CalculateOvpnVethSubnet) when the exit
// is (re)started; an empty value preserves the legacy local-math behavior.
//
// A live exit is only left untouched when it already runs the config being sent
// (ovpnLiveExitIsCurrent). Any other state -- half up, or up on a different
// config -- is torn down and re-applied, so a nil return means the exit really
// is running configContent.
func (m *OvpnOverlayStartupManager) ActivateExit(ctx context.Context, exitName string, exitID, providerID int, configContent, authContent string, autostart, useDCO bool, vethSubnet string) error {
	// Calculate config hash
	configHash := CalculateConfigHash(configContent)

	// Check if already running
	if entry, ok := m.state.GetExit(exitName); ok {
		namespaceRunning := IsOvpnOverlayNamespaceRunning(exitName)
		openvpnUp := IsOpenVPNRunningInNamespace(exitName)

		if ovpnLiveExitIsCurrent(entry, namespaceRunning, openvpnUp, configHash) {
			// Running the config we were asked to apply: nothing to do but record
			// the flags. Tearing the tunnel down here would drop live clients for
			// no gain.
			logger.Info("OpenVPN overlay exit %s already running the requested config, preserving connection", exitName)
			entry.Autostart = autostart
			if vethSubnet != "" {
				entry.VethSubnet = vethSubnet
			}
			_ = m.state.Save()
			return nil
		}

		// Either only half up, or up but running a DIFFERENT config than the one
		// just sent. Both need the namespace torn down so the new config is
		// written and OpenVPN restarted on it below.
		if namespaceRunning {
			logger.Info("OpenVPN overlay exit %s must be re-applied (running=%v/%v, config changed=%v), cleaning up for restart",
				exitName, namespaceRunning, openvpnUp, entry.ConfigHash != configHash)
			_ = CleanupOvpnOverlayNamespace(exitName, exitID)
		}
	}

	// Ensure config directory exists (use sudo via execCommand)
	configDir := GetOvpnOverlayConfigDir()
	mkdirCmd := execCommand("mkdir", "-p", configDir)
	if output, err := mkdirCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to create config directory: %w, output: %s", err, string(output))
	}

	// Prepare config content - replace placeholder auth path with actual path
	authPath := GetOvpnAuthPath(exitName)
	finalConfig := configContent
	if authContent != "" {
		// Replace the placeholder auth path with the actual auth file path
		finalConfig = strings.Replace(configContent, "auth-user-pass /tmp/ovpn-auth.txt", "auth-user-pass "+authPath, 1)
	}

	// Write config file (via sudo using writeFileWithSudo from openvpn_pki.go)
	configPath := GetOvpnConfigPath(exitName)
	if err := writeFileWithSudo(configPath, []byte(finalConfig), 0600); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	// Write auth file if provided (via sudo)
	if authContent != "" {
		if err := writeFileWithSudo(authPath, []byte(authContent), 0600); err != nil {
			return fmt.Errorf("failed to write auth file: %w", err)
		}
	}

	// Create state entry
	entry := &OvpnOverlayExitEntry{
		ExitName:   exitName,
		ExitID:     exitID,
		ProviderID: providerID,
		Autostart:  autostart,
		ConfigHash: configHash,
		UseDCO:     useDCO,
		VethSubnet: vethSubnet,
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
