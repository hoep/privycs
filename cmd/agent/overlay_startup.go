package main

import (
	"context"
	"fmt"
	"net"
	"os"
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

	// Step 3: Update status for already running namespaces and ensure endpoint routes exist
	for _, peerName := range syncResult.Running {
		if entry, ok := m.state.GetNamespace(peerName); ok {
			if IsWireGuardRunningInNamespace(peerName) {
				entry.Status = "active"
				// Ensure endpoint route exists for running namespaces
				// This is critical after system reboot when namespaces persist but routes are lost
				m.ensureEndpointRouteForRunningNamespace(peerName, entry.PeerID)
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

	// Calculate subnet based on peer ID using configurable base subnet
	vethHostIP, vethNsIP, vethHostIPNoMask, _ := CalculateVethSubnet(peerID)

	// Step 1: Check config file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return fmt.Errorf("config file not found: %s", configPath)
	}

	// Step 2: Create namespace if not exists
	if !IsNamespaceRunning(peerName) {
		// #nosec G204 -- namespace name is derived from validated peer name with fixed prefix
		cmd := execCommand("sudo", "ip", "netns", "add", namespace)
		if output, err := cmd.CombinedOutput(); err != nil {
			if !strings.Contains(string(output), "exists") {
				return fmt.Errorf("failed to create namespace: %s", string(output))
			}
		}
	}

	// Step 3: Create veth pair if not exists
	// #nosec G204 -- veth interface name is calculated from validated peer ID
	cmd := execCommand("sudo", "ip", "link", "show", vethHost)
	if cmd.Run() != nil {
		// veth doesn't exist, create it
		// #nosec G204 -- veth interface names are calculated from validated peer ID
		cmd = execCommand("sudo", "ip", "link", "add", vethHost, "type", "veth", "peer", "name", vethNs)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to create veth pair: %s", string(output))
		}

		// Move namespace end to namespace
		// #nosec G204 -- veth interface name and namespace are derived from validated peer data
		cmd = execCommand("sudo", "ip", "link", "set", vethNs, "netns", namespace)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to move veth to namespace: %s", string(output))
		}
	}

	// Step 4: Configure host side veth
	// #nosec G204 -- IP address and interface name are calculated from validated peer ID
	cmd = execCommand("sudo", "ip", "addr", "add", vethHostIP, "dev", vethHost)
	_ = cmd.Run() // Ignore error if already configured

	// #nosec G204 -- veth interface name is calculated from validated peer ID
	cmd = execCommand("sudo", "ip", "link", "set", vethHost, "up")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to bring up host veth: %s", string(output))
	}

	// Step 5: Configure namespace side veth
	// #nosec G204 -- namespace name is derived from validated peer name with fixed prefix
	cmd = execCommand("sudo", "ip", "netns", "exec", namespace, "ip", "link", "set", "lo", "up")
	_ = cmd.Run()

	// #nosec G204 -- namespace, IP address, and interface name are derived from validated peer data
	cmd = execCommand("sudo", "ip", "netns", "exec", namespace, "ip", "addr", "add", vethNsIP, "dev", vethNs)
	_ = cmd.Run() // Ignore error if already configured

	// #nosec G204 -- namespace and interface name are derived from validated peer data
	cmd = execCommand("sudo", "ip", "netns", "exec", namespace, "ip", "link", "set", vethNs, "up")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to bring up namespace veth: %s", string(output))
	}

	// Step 6: Add default route in namespace via veth
	// #nosec G204 -- namespace and IP address are derived from validated peer data
	cmd = execCommand("sudo", "ip", "netns", "exec", namespace, "ip", "route", "add", "default", "via", vethHostIPNoMask)
	_ = cmd.Run() // Ignore error if already exists

	// Step 6.5: Configure DNS in namespace (point to veth gateway where unbound listens)
	// This allows WireGuard to resolve DNS hostnames for endpoints
	// Per ip-netns man page: /etc/netns/NAME/resolv.conf is bind-mounted to /etc/resolv.conf in namespace
	netnsDir := filepath.Join("/etc/netns", namespace)
	resolvConfPath := filepath.Join(netnsDir, "resolv.conf")

	// Create directory on HOST (not in namespace) - requires sudo
	mkdirCmd := execCommand("sudo", "mkdir", "-p", netnsDir)
	if output, err := mkdirCmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to create /etc/netns/%s: %v (output: %s)", namespace, err, string(output))
	}

	// Write resolv.conf on HOST pointing to veth gateway IP - requires sudo
	resolvConfContent := fmt.Sprintf("nameserver %s\n", vethHostIPNoMask)
	writeCmd := execCommand("sudo", "tee", resolvConfPath)
	writeCmd.Stdin = strings.NewReader(resolvConfContent)
	if output, err := writeCmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to write %s: %v (output: %s)", resolvConfPath, err, string(output))
	} else {
		logger.Info("Configured DNS for namespace %s: nameserver %s", namespace, vethHostIPNoMask)
	}

	// Step 7: Enable IP forwarding
	cmd = execCommand("sudo", "sysctl", "-w", "net.ipv4.ip_forward=1")
	_ = cmd.Run()

	// Step 8: Add NAT rule for namespace traffic
	// #nosec G204 -- IP address is calculated from validated peer ID
	cmd = execCommand("sudo", "iptables", "-t", "nat", "-C", "POSTROUTING", "-s", vethNsIP, "-j", "MASQUERADE")
	if cmd.Run() != nil {
		// Rule doesn't exist, add it
		// #nosec G204 -- IP address is calculated from validated peer ID
		cmd = execCommand("sudo", "iptables", "-t", "nat", "-A", "POSTROUTING", "-s", vethNsIP, "-j", "MASQUERADE")
		_ = cmd.Run()
	}

	// Step 8.5: Resolve DNS endpoint and replace in config with working IP
	resolvedIPs, originalEndpoint, err := resolveAndUpdateEndpoint(configPath)
	if err != nil {
		logger.Warning("Failed to resolve DNS endpoint for %s: %v (will try with original endpoint)", peerName, err)
	} else if len(resolvedIPs) > 0 {
		logger.Info("Resolved %s to %d IPs: %v", originalEndpoint, len(resolvedIPs), resolvedIPs)
	}

	// Step 9: Start WireGuard in namespace (skip if already running)
	// #nosec G204 -- namespace and peer name are derived from validated data
	cmd = execCommand("sudo", "ip", "netns", "exec", namespace, "wg-quick", "up", peerName)
	if output, err := cmd.CombinedOutput(); err != nil {
		// Check if error is because interface already exists (after reboot/restart)
		if !strings.Contains(string(output), "already exists") {
			return fmt.Errorf("failed to start WireGuard: %s", string(output))
		}
		logger.Info("WireGuard %s already running in namespace %s", peerName, namespace)
	}

	// Step 9.5: Add NAT MASQUERADE for WireGuard traffic inside namespace
	// This enables internet connectivity for traffic routed through this overlay exit point
	// CRITICAL: Must be added even if WireGuard was already running (iptables rules don't persist across reboots)
	// #nosec G204 -- namespace and interface name are derived from validated peer name
	cmd = execCommand("sudo", "ip", "netns", "exec", namespace, "iptables", "-t", "nat", "-A", "POSTROUTING", "-o", peerName, "-j", "MASQUERADE")
	_ = cmd.Run() // Ignore error if rule already exists

	// Step 9.6: Verify handshake and implement failover if multiple IPs available
	if len(resolvedIPs) > 1 {
		if err := verifyAndFailoverEndpoint(namespace, peerName, resolvedIPs, originalEndpoint); err != nil {
			logger.Warning("Endpoint failover failed for %s: %v", peerName, err)
		}
	}

	// Step 10: Add endpoint route via veth gateway AFTER WireGuard starts
	// WireGuard with AllowedIPs=0.0.0.0/0 sets default route via WG interface
	// The endpoint IP must be routed via veth to reach the actual VPN server
	if err := m.addEndpointRouteAfterWGStart(namespace, peerName, vethHostIPNoMask); err != nil {
		logger.Warning("Failed to add endpoint route for %s: %v", peerName, err)
		// Don't fail - WG might still work if route was added by config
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

	// Check if already running - if so, don't restart (preserve existing connections)
	// Config hash changes are expected (DNS resolution changes Endpoint line)
	// Only restart if namespace or WireGuard is actually down
	if entry, ok := m.state.GetNamespace(peerName); ok {
		namespaceRunning := IsNamespaceRunning(peerName)
		wireguardUp := IsWireGuardRunningInNamespace(peerName)

		if namespaceRunning && wireguardUp {
			// Already running - just update state, don't restart
			logger.Info("Namespace %s already running, preserving connection", peerName)
			entry.Autostart = autostart
			// Update config hash to current (even if different due to DNS resolution)
			entry.ConfigHash = configHash
			_ = m.state.Save()
			return nil
		}

		// Not fully running - cleanup before restart
		if namespaceRunning {
			logger.Info("Namespace %s partially running (WG down), cleaning up for restart", peerName)
			_ = CleanupNamespace(peerName)
		}
	}

	// Write config file
	configPath := filepath.Join(wireguardConfigDir, peerName+".conf")
	if err := os.WriteFile(configPath, []byte(configContent), 0600); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	// Set ownership to root:root (UID=0, GID=0)
	// WireGuard configs must be owned by root for security
	// #nosec G204 -- config path is derived from validated peer name
	chownCmd := execCommand("sudo", "chown", "root:root", configPath)
	if output, err := chownCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to set config ownership to root: %s", string(output))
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

// ensureEndpointRouteForRunningNamespace checks and adds endpoint route for an already running namespace
// This is called during startup to fix namespaces that survived a reboot but lost their routes
func (m *OverlayStartupManager) ensureEndpointRouteForRunningNamespace(peerName string, peerID int) {
	namespace := namespacePrefix + peerName

	// Calculate veth gateway IP from peer ID
	_, _, vethHostIPNoMask, _ := CalculateVethSubnet(peerID)

	// Check if endpoint route already exists
	// #nosec G204 -- namespace and peer name are derived from validated data
	checkCmd := execCommand("sudo", "ip", "netns", "exec", namespace, "wg", "show", peerName, "endpoints")
	output, err := checkCmd.Output()
	if err != nil {
		return // WireGuard not running or error
	}

	// Parse endpoint
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		parts := strings.Split(line, "\t")
		if len(parts) >= 2 {
			endpoint := parts[1]
			if colonIdx := strings.Index(endpoint, ":"); colonIdx != -1 {
				endpointIP := endpoint[:colonIdx]

				// Check if route already exists
				// #nosec G204 -- namespace and endpoint IP are derived from validated data
				routeCheckCmd := execCommand("sudo", "ip", "netns", "exec", namespace,
					"ip", "route", "get", endpointIP)
				routeOutput, _ := routeCheckCmd.Output()

				// If route goes via veth (contains "via"), it's correct
				if strings.Contains(string(routeOutput), "via") {
					return // Route already exists and is correct
				}

				// Route is missing or incorrect - add it
				// #nosec G204 -- namespace, endpoint IP, and gateway IP are derived from validated data
				addRouteCmd := execCommand("sudo", "ip", "netns", "exec", namespace,
					"ip", "route", "add", endpointIP, "via", vethHostIPNoMask)
				if addErr := addRouteCmd.Run(); addErr != nil {
					logger.Debug("Endpoint route for %s might already exist: %v", endpointIP, addErr)
				} else {
					logger.Info("Added missing endpoint route: %s via %s in namespace %s", endpointIP, vethHostIPNoMask, namespace)
				}
				return
			}
		}
	}
}

// addEndpointRouteAfterWGStart adds a route for the VPN endpoint via veth gateway
// This is critical for AllowedIPs=0.0.0.0/0 configs where WG sets default route
// Without this route, traffic to the endpoint would loop through the WG tunnel
func (m *OverlayStartupManager) addEndpointRouteAfterWGStart(namespace, peerName, vethGatewayIP string) error {
	// Get endpoint from wg show
	// #nosec G204 -- namespace and peer name are derived from validated data
	cmd := execCommand("sudo", "ip", "netns", "exec", namespace, "wg", "show", peerName, "endpoints")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to get endpoints: %w", err)
	}

	// Parse endpoint (format: "pubkey\tIP:port\n")
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		parts := strings.Split(line, "\t")
		if len(parts) >= 2 {
			endpoint := parts[1]
			if colonIdx := strings.Index(endpoint, ":"); colonIdx != -1 {
				endpointIP := endpoint[:colonIdx]

				// Add route for endpoint via veth gateway
				// #nosec G204 -- namespace, endpoint IP, and gateway IP are derived from validated data
				routeCmd := execCommand("sudo", "ip", "netns", "exec", namespace,
					"ip", "route", "add", endpointIP, "via", vethGatewayIP)
				if routeErr := routeCmd.Run(); routeErr != nil {
					// Route might already exist, check if it's correct
					logger.Info("Endpoint route for %s might already exist: %v", endpointIP, routeErr)
				} else {
					logger.Info("Added endpoint route: %s via %s in namespace %s", endpointIP, vethGatewayIP, namespace)
				}
				return nil
			}
		}
	}

	return fmt.Errorf("no endpoint found in wg show output")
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

// resolveAndUpdateEndpoint parses DNS-Endpoint comment from config,
// resolves DNS in HOST context, and replaces Endpoint line with first IP
func resolveAndUpdateEndpoint(configPath string) ([]string, string, error) {
	// Read config file with sudo (WireGuard configs are owned by root)
	// #nosec G204 -- config path is derived from validated peer name
	cmd := execCommand("sudo", "cat", configPath)
	configData, err := cmd.Output()
	if err != nil {
		return nil, "", fmt.Errorf("failed to read config: %w", err)
	}

	configContent := string(configData)
	lines := strings.Split(configContent, "\n")

	// Parse for DNS-Endpoint comment: # DNS-Endpoint: hostname:port
	var dnsEndpoint string
	var endpointLineIdx int = -1

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# DNS-Endpoint:") {
			dnsEndpoint = strings.TrimSpace(strings.TrimPrefix(trimmed, "# DNS-Endpoint:"))
		}
		if strings.HasPrefix(trimmed, "Endpoint =") || strings.HasPrefix(trimmed, "Endpoint=") {
			endpointLineIdx = i
		}
	}

	// If no DNS-Endpoint comment found, nothing to resolve
	if dnsEndpoint == "" {
		return nil, "", nil
	}

	// Split hostname:port
	var hostname, port string
	if colonIdx := strings.LastIndex(dnsEndpoint, ":"); colonIdx > 0 {
		hostname = dnsEndpoint[:colonIdx]
		port = dnsEndpoint[colonIdx+1:]
	} else {
		return nil, "", fmt.Errorf("invalid DNS endpoint format: %s", dnsEndpoint)
	}

	// Resolve DNS in HOST context (not in namespace)
	logger.Info("Resolving DNS for %s in HOST context...", hostname)
	ips, err := net.LookupIP(hostname)
	if err != nil {
		return nil, "", fmt.Errorf("failed to resolve %s: %w", hostname, err)
	}

	// Filter IPv4 addresses only
	var ipv4s []string
	for _, ip := range ips {
		if ipv4 := ip.To4(); ipv4 != nil {
			ipv4s = append(ipv4s, ipv4.String())
		}
	}

	if len(ipv4s) == 0 {
		return nil, "", fmt.Errorf("no IPv4 addresses found for %s", hostname)
	}

	// Replace Endpoint line with first resolved IP
	if endpointLineIdx >= 0 {
		newEndpoint := fmt.Sprintf("Endpoint = %s:%s", ipv4s[0], port)
		lines[endpointLineIdx] = newEndpoint

		// Write updated config back with sudo
		newConfig := strings.Join(lines, "\n")
		tmpPath := configPath + ".tmp"

		if err := os.WriteFile(tmpPath, []byte(newConfig), 0600); err != nil {
			return nil, "", fmt.Errorf("failed to write temp config: %w", err)
		}

		// Use sudo to move temp file to final location
		// #nosec G204 -- config path is derived from validated peer name
		cmd := execCommand("sudo", "mv", tmpPath, configPath)
		if output, err := cmd.CombinedOutput(); err != nil {
			return nil, "", fmt.Errorf("failed to update config with sudo: %s", string(output))
		}

		// Ensure proper permissions
		// #nosec G204 -- config path is derived from validated peer name
		cmd = execCommand("sudo", "chmod", "600", configPath)
		_ = cmd.Run()

		logger.Info("Updated %s: Endpoint = %s:%s (resolved from %s)", configPath, ipv4s[0], port, hostname)
	}

	return ipv4s, dnsEndpoint, nil
}

// verifyAndFailoverEndpoint verifies WireGuard handshake and implements failover
// through all resolved IPs using 'wg set' if initial endpoint doesn't work
func verifyAndFailoverEndpoint(namespace, peerName string, resolvedIPs []string, originalEndpoint string) error {
	// Extract port from original endpoint
	var port string
	if colonIdx := strings.LastIndex(originalEndpoint, ":"); colonIdx > 0 {
		port = originalEndpoint[colonIdx+1:]
	} else {
		return fmt.Errorf("invalid endpoint format: %s", originalEndpoint)
	}

	// Get peer public key from wg show
	// #nosec G204 -- namespace and peer name are validated
	cmd := execCommand("sudo", "ip", "netns", "exec", namespace, "wg", "show", peerName, "peers")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to get peer public key: %s", string(output))
	}

	peerPublicKey := strings.TrimSpace(string(output))
	if peerPublicKey == "" {
		return fmt.Errorf("no peer public key found")
	}

	// Try each IP until we get a successful handshake
	for i, ip := range resolvedIPs {
		logger.Info("Testing endpoint %s:%s (%d/%d) for %s...", ip, port, i+1, len(resolvedIPs), peerName)

		// If not first IP, update endpoint with wg set
		if i > 0 {
			// #nosec G204 -- validated parameters
			setCmd := execCommand("sudo", "ip", "netns", "exec", namespace, "wg", "set", peerName,
				"peer", peerPublicKey, "endpoint", fmt.Sprintf("%s:%s", ip, port))
			if output, err := setCmd.CombinedOutput(); err != nil {
				logger.Warning("Failed to set endpoint %s:%s: %s", ip, port, string(output))
				continue
			}
			logger.Info("Updated endpoint to %s:%s", ip, port)
		}

		// Wait for handshake (5-10 seconds)
		time.Sleep(8 * time.Second)

		// Check for handshake and transfer
		// #nosec G204 -- validated parameters
		showCmd := execCommand("sudo", "ip", "netns", "exec", namespace, "wg", "show", peerName)
		showOutput, err := showCmd.CombinedOutput()
		if err != nil {
			logger.Warning("Failed to check WireGuard status: %s", string(showOutput))
			continue
		}

		wgOutput := string(showOutput)
		hasHandshake := strings.Contains(wgOutput, "latest handshake:")
		hasTransfer := strings.Contains(wgOutput, "transfer:")

		// Parse handshake time to verify it's recent (not from previous connection)
		handshakeRecent := false
		for _, line := range strings.Split(wgOutput, "\n") {
			if strings.Contains(line, "latest handshake:") {
				// If line doesn't contain "ago" or contains "second" or "minute" it's recent
				if !strings.Contains(line, "ago") ||
				   strings.Contains(line, "second") ||
				   strings.Contains(line, "minute") {
					handshakeRecent = true
				}
				break
			}
		}

		if hasHandshake && handshakeRecent && hasTransfer {
			logger.Info("✓ Endpoint %s:%s works! Handshake successful with transfer", ip, port)
			return nil
		}

		logger.Warning("✗ Endpoint %s:%s failed (handshake: %v, recent: %v, transfer: %v)",
			ip, port, hasHandshake, handshakeRecent, hasTransfer)
	}

	return fmt.Errorf("all %d endpoints failed for %s", len(resolvedIPs), peerName)
}
