package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// OverlayStartupManager handles overlay namespace lifecycle on agent startup
type OverlayStartupManager struct {
	state       *OverlayState
	agent       *WebSocketAgent
	maxRetries  int
	retryDelay  time.Duration
	startMu     sync.Mutex // Prevents concurrent startup sequences (but allows re-runs)
	startedOnce bool       // Skip WaitForConfigSync on subsequent runs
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

// RunStartupSequence executes the full startup sequence for overlay namespaces.
// Uses mutex to prevent concurrent execution but allows re-runs (e.g. after config sync
// delivers new subnet assignments that weren't available during the first run).
func (m *OverlayStartupManager) RunStartupSequence(ctx context.Context) error {
	m.startMu.Lock()
	defer m.startMu.Unlock()
	return m.runStartupSequenceInternal(ctx)
}

// runStartupSequenceInternal is the actual startup logic, called once via sync.Once
func (m *OverlayStartupManager) runStartupSequenceInternal(ctx context.Context) error {
	logger.Info("Starting overlay namespace startup sequence")

	// Step 1: Wait for config sync from Gateway to populate state (first run only)
	if !m.startedOnce {
		if ok := m.state.WaitForConfigSync(60 * time.Second); !ok {
			logger.Warning("WireGuard overlay config sync did not arrive within 60s, proceeding with local state")
		} else {
			logger.Info("WireGuard overlay config sync received, proceeding with startup")
		}
		m.startedOnce = true
	} else {
		logger.Info("Re-running overlay startup sequence (config sync already completed)")
	}

	existingNamespaces := m.state.GetAllNamespaces()
	if len(existingNamespaces) == 0 {
		// State is still empty after waiting - initialize fresh
		if err := m.state.Load(); err != nil {
			logger.Warning("Failed to load overlay state: %v", err)
		}
	} else {
		logger.Info("State populated with %d namespaces from Gateway config sync", len(existingNamespaces))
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

	// Step 2a: Remove the unused veth pairs that older health recovery code
	// created under wrong names (see overlay_stray_recovery_veths.go).
	removeStrayRecoveryVethPairs()

	// Step 3: Update status for already running namespaces and ensure endpoint routes exist.
	// Also detect veth subnet mismatches — if the Gateway reassigned a subnet (e.g. collision fix),
	// tear down the namespace and recreate it with the correct subnet.
	var subnetMismatchRestart []string
	for _, peerName := range syncResult.Running {
		if IsWireGuardRunningInNamespace(peerName) {
			var peerID int
			if entry, ok := m.state.GetNamespace(peerName); ok {
				// Check for veth subnet mismatch between running namespace and Gateway-assigned value
				if entry.VethSubnet != "" {
					actualSubnet := m.getRunningVethSubnet(peerName, entry.PeerID)
					if actualSubnet != "" && actualSubnet != entry.VethSubnet {
						logger.Warning("Veth subnet mismatch for %s: running=%s, expected=%s — will recreate",
							peerName, actualSubnet, entry.VethSubnet)
						subnetMismatchRestart = append(subnetMismatchRestart, peerName)
						continue
					}
				}
				entry.Status = "active"
				peerID = entry.PeerID
			} else {
				peerID = m.getPeerIDFromNamespace(peerName)
				if peerID == 0 {
					logger.Warning("Could not determine PeerID for %s, skipping endpoint route setup", peerName)
					continue
				}
				logger.Debug("Extracted PeerID %d from namespace veth for %s (state not available)", peerID, peerName)
			}
			// Running namespaces never pass through startNamespace, so the
			// veth MTU is converged here as well (non-disruptive on a live link).
			applyOverlayVethMTU(namespacePrefix+peerName, fmt.Sprintf("v0-%d", peerID), fmt.Sprintf("v1-%d", peerID))
			m.ensureEndpointRouteForRunningNamespace(peerName, peerID)
		} else if entry, ok := m.state.GetNamespace(peerName); ok {
			entry.Status = "partial"
		}
	}

	// Tear down namespaces with subnet mismatches and add to NeedStart (deduplicated)
	for _, peerName := range subnetMismatchRestart {
		logger.Info("Destroying namespace %s for subnet reassignment", peerName)
		m.destroyNamespace(peerName)
		// Only add if not already in NeedStart
		alreadyQueued := false
		for _, ns := range syncResult.NeedStart {
			if ns == peerName {
				alreadyQueued = true
				break
			}
		}
		if !alreadyQueued {
			syncResult.NeedStart = append(syncResult.NeedStart, peerName)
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

	// Signal that startup is done (veths are created, namespaces are running)
	// This unblocks syncOverlayClientRouting which needs veths to exist
	m.state.MarkStartupDone()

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

	// Re-read entry from state — the pointer may be stale if config sync replaced it.
	if fresh, ok := m.state.GetNamespace(peerName); ok {
		entry = fresh
	}

	namespace := namespacePrefix + peerName
	configPath := filepath.Join(wireguardConfigDir, peerName+".conf")

	vethHost := fmt.Sprintf("v0-%d", peerID)
	vethNs := fmt.Sprintf("v1-%d", peerID)

	// Use ONLY Gateway-allocated subnet — no local fallback.
	// The Gateway Allocator is the single source of truth for subnet assignments.
	if entry.VethSubnet == "" {
		return fmt.Errorf("no Gateway subnet for %s — waiting for overlay_config_sync", peerName)
	}
	vethHostIP, vethNsIP, vethHostIPNoMask, _ := parseSubnetToVethIPs(entry.VethSubnet)

	// Step 1: Check config file exists — generate from state if missing
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		if entry.PrivateKey == "" || entry.PublicKey == "" || entry.Endpoint == "" {
			return fmt.Errorf("config file not found and state lacks WG config data: %s", configPath)
		}
		logger.Info("Config file missing for %s, generating from state data", peerName)
		config := m.generateConfigFromState(entry, entry.VethSubnet)
		if writeErr := os.WriteFile(configPath, []byte(config), 0600); writeErr != nil {
			return fmt.Errorf("failed to write generated config: %w", writeErr)
		}
		chownCmd := execCommand("chown", "root:root", configPath)
		_ = chownCmd.Run()
	}

	// Step 2: Create namespace if not exists
	if !IsNamespaceRunning(peerName) {
		// #nosec G204 -- namespace name is derived from validated peer name with fixed prefix
		cmd := execCommand("ip", "netns", "add", namespace)
		if output, err := cmd.CombinedOutput(); err != nil {
			if !strings.Contains(string(output), "exists") {
				return fmt.Errorf("failed to create namespace: %s", string(output))
			}
		}
	}

	// Step 3: Create veth pair if not exists
	// #nosec G204 -- veth interface name is calculated from validated peer ID
	cmd := execCommand("ip", "link", "show", vethHost)
	if cmd.Run() != nil {
		// veth doesn't exist, create it
		// #nosec G204 -- veth interface names are calculated from validated peer ID
		cmd = execCommand("ip", "link", "add", vethHost, "type", "veth", "peer", "name", vethNs)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to create veth pair: %s", string(output))
		}

		// Move namespace end to namespace
		// #nosec G204 -- veth interface name and namespace are derived from validated peer data
		cmd = execCommand("ip", "link", "set", vethNs, "netns", namespace)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to move veth to namespace: %s", string(output))
		}
	}
	applyOverlayVethMTU(namespace, vethHost, vethNs)

	// Step 4: Configure host side veth
	// Use "replace" to ensure correct IP even if veth was recycled with old IP
	// #nosec G204 -- IP address and interface name are calculated from validated peer ID
	cmd = execCommand("ip", "addr", "flush", "dev", vethHost)
	_ = cmd.Run()
	cmd = execCommand("ip", "addr", "add", vethHostIP, "dev", vethHost)
	_ = cmd.Run()

	// #nosec G204 -- veth interface name is calculated from validated peer ID
	cmd = execCommand("ip", "link", "set", vethHost, "up")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to bring up host veth: %s", string(output))
	}

	// Guarantee an IPv6 link-local on the host side of the veth. The
	// `ip addr flush` above also removes the kernel's auto-generated fe80::,
	// and the kernel does NOT regenerate it on an already-up interface. Without
	// a link-local, getVethLinkLocalIPv6() returns "" and the IPv6 default
	// route (Step 6a + cross-protocol) is deliberately omitted ("v6 flushed"
	// sinkhole), silently killing IPv6 for every shielded client on this exit.
	// Deterministic per veth pair (its own L2 link) + idempotent.
	_ = execCommand("ip", "-6", "addr", "add", "fe80::1/64", "dev", vethHost, "scope", "link", "nodad").Run()

	// CRITICAL FIX: Read ACTUAL veth IP from system after setup
	// This ensures we use the real IP even if State/calculation was wrong
	// The veth might already exist with a different IP (after reboot with new settings)
	actualVethHostIP := m.getVethHostIPFromSystem(peerID)
	if actualVethHostIP != "" {
		if actualVethHostIP != vethHostIPNoMask {
			logger.Warning("veth IP mismatch for %s: expected %s, actual %s - using actual IP from system",
				peerName, vethHostIPNoMask, actualVethHostIP)
		}
		vethHostIPNoMask = actualVethHostIP
	} else {
		logger.Warning("Could not read veth IP from system for %s, using calculated: %s", peerName, vethHostIPNoMask)
	}

	// Step 5: Configure namespace side veth
	// #nosec G204 -- namespace name is derived from validated peer name with fixed prefix
	cmd = execCommand("ip", "netns", "exec", namespace, "ip", "link", "set", "lo", "up")
	_ = cmd.Run()

	// Flush and set correct IP (prevents stale IPs from previous subnet assignment)
	// #nosec G204 -- namespace, IP address, and interface name are derived from validated peer data
	cmd = execCommand("ip", "netns", "exec", namespace, "ip", "addr", "flush", "dev", vethNs)
	_ = cmd.Run()
	cmd = execCommand("ip", "netns", "exec", namespace, "ip", "addr", "add", vethNsIP, "dev", vethNs)
	_ = cmd.Run()

	// #nosec G204 -- namespace and interface name are derived from validated peer data
	cmd = execCommand("ip", "netns", "exec", namespace, "ip", "link", "set", vethNs, "up")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to bring up namespace veth: %s", string(output))
	}

	// Same guarantee for the namespace side: the flush removed its fe80:: and
	// the kernel will not regenerate it; without a link-local Step 6a's gate
	// (getNamespaceVethLinkLocalIPv6) fails and IPv6 is sinkholed for this exit.
	_ = execCommand("ip", "netns", "exec", namespace, "ip", "-6", "addr", "add", "fe80::2/64", "dev", vethNs, "scope", "link", "nodad").Run()

	// Step 6: Add default route in namespace via veth (IPv4)
	// #nosec G204 -- namespace and IP address are derived from validated peer data
	cmd = execCommand("ip", "netns", "exec", namespace, "ip", "route", "add", "default", "via", vethHostIPNoMask)
	_ = cmd.Run() // Ignore error if already exists

	// Step 6a: Add IPv6 default route in namespace via veth link-local address.
	// The fe80:: addresses are now explicitly guaranteed above (the earlier
	// `ip addr flush` strips the kernel auto-assigned one and it is not
	// regenerated), so the lookups below are reliable.
	ipv6LL := getNamespaceVethLinkLocalIPv6(namespace, vethNs)
	if ipv6LL != "" {
		// Enable IPv6 forwarding in namespace
		_ = execCommand("ip", "netns", "exec", namespace, "sysctl", "-w", "net.ipv6.conf.all.forwarding=1").Run()
		// Route via host-side link-local (need to read it from the namespace perspective)
		hostLL := getVethLinkLocalIPv6(vethHost)
		if hostLL != "" {
			cmd = execCommand("ip", "netns", "exec", namespace,
				"ip", "-6", "route", "add", "default", "via", hostLL, "dev", vethNs)
			_ = cmd.Run()
			logger.Info("Added IPv6 default route in namespace %s via %s dev %s", namespace, hostLL, vethNs)
		}
	}

	// Step 6.5: Configure DNS in namespace (point to veth gateway where unbound listens)
	// This allows WireGuard to resolve DNS hostnames for endpoints
	// Per ip-netns man page: /etc/netns/NAME/resolv.conf is bind-mounted to /etc/resolv.conf in namespace
	netnsDir := filepath.Join("/etc/netns", namespace)
	resolvConfPath := filepath.Join(netnsDir, "resolv.conf")

	// Create directory on HOST (not in namespace) - requires sudo
	mkdirCmd := execCommand("mkdir", "-p", netnsDir)
	if output, err := mkdirCmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to create /etc/netns/%s: %v (output: %s)", namespace, err, string(output))
	}

	// Write resolv.conf on HOST pointing to veth gateway IP - requires sudo
	resolvConfContent := fmt.Sprintf("nameserver %s\n", vethHostIPNoMask)
	writeCmd := execCommand("tee", resolvConfPath)
	writeCmd.Stdin = strings.NewReader(resolvConfContent)
	if output, err := writeCmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to write %s: %v (output: %s)", resolvConfPath, err, string(output))
	} else {
		logger.Info("Configured DNS for namespace %s: nameserver %s", namespace, vethHostIPNoMask)
	}

	// Step 7: Enable IP forwarding
	cmd = execCommand("sysctl", "-w", "net.ipv4.ip_forward=1")
	_ = cmd.Run()

	// Step 8: Add NAT rule for namespace traffic
	// #nosec G204 -- IP address is calculated from validated peer ID
	cmd = execCommand("iptables", "-t", "nat", "-C", "POSTROUTING", "-s", vethNsIP, "-j", "MASQUERADE")
	if cmd.Run() != nil {
		// Rule doesn't exist, add it
		// #nosec G204 -- IP address is calculated from validated peer ID
		cmd = execCommand("iptables", "-t", "nat", "-A", "POSTROUTING", "-s", vethNsIP, "-j", "MASQUERADE")
		_ = cmd.Run()
	}

	// Step 8.1: Add DNS redirect rule for CoreDNS integration
	// Redirect DNS queries (port 53) from namespaces via veth to CoreDNS (port 5353)
	// This allows namespaces to use site-specific DNS servers configured in CoreDNS
	// #nosec G204 -- veth interface name is calculated from validated peer ID
	cmd = execCommand("iptables", "-t", "nat", "-C", "PREROUTING", "-i", vethHost, "-p", "udp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
	if cmd.Run() != nil {
		// Rule doesn't exist, add it
		// #nosec G204 -- veth interface name is calculated from validated peer ID
		cmd = execCommand("iptables", "-t", "nat", "-A", "PREROUTING", "-i", vethHost, "-p", "udp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
		if output, err := cmd.CombinedOutput(); err != nil {
			logger.Warning("Failed to add DNS redirect rule for %s: %s", vethHost, string(output))
		} else {
			logger.Info("Added DNS redirect rule for namespace %s: port 53 -> 5353", namespace)
		}
	}
	// Also redirect TCP DNS queries
	// #nosec G204 -- veth interface name is calculated from validated peer ID
	cmd = execCommand("iptables", "-t", "nat", "-C", "PREROUTING", "-i", vethHost, "-p", "tcp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
	if cmd.Run() != nil {
		// #nosec G204 -- veth interface name is calculated from validated peer ID
		cmd = execCommand("iptables", "-t", "nat", "-A", "PREROUTING", "-i", vethHost, "-p", "tcp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
		_ = cmd.Run()
	}

	// IPv6 DNS redirect rules — required for IPv6-only or dual-stack namespaces
	// #nosec G204 -- veth interface name is calculated from validated peer ID
	cmd = execCommand("ip6tables", "-t", "nat", "-C", "PREROUTING", "-i", vethHost, "-p", "udp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
	if cmd.Run() != nil {
		cmd = execCommand("ip6tables", "-t", "nat", "-A", "PREROUTING", "-i", vethHost, "-p", "udp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
		_ = cmd.Run()
	}
	cmd = execCommand("ip6tables", "-t", "nat", "-C", "PREROUTING", "-i", vethHost, "-p", "tcp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
	if cmd.Run() != nil {
		cmd = execCommand("ip6tables", "-t", "nat", "-A", "PREROUTING", "-i", vethHost, "-p", "tcp", "--dport", "53", "-j", "REDIRECT", "--to-port", "5353")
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
	cmd = execCommand("ip", "netns", "exec", namespace, "wg-quick", "up", peerName)
	if output, err := cmd.CombinedOutput(); err != nil {
		// Check if error is because interface already exists (after reboot/restart)
		if !strings.Contains(string(output), "already exists") {
			return fmt.Errorf("failed to start WireGuard: %s", string(output))
		}
		logger.Info("WireGuard %s already running in namespace %s", peerName, namespace)
	}

	// Step 9.5: Add NAT MASQUERADE for WireGuard traffic inside namespace (IPv4)
	// This enables internet connectivity for traffic routed through this overlay exit point
	// CRITICAL: Must be added even if WireGuard was already running (iptables rules don't persist across reboots)
	// Use -C (check) before -A (append) to prevent duplicate rules accumulating across restarts
	// #nosec G204 -- namespace and interface name are derived from validated peer name
	checkMasq := execCommand("ip", "netns", "exec", namespace, "iptables", "-t", "nat", "-C", "POSTROUTING", "-o", peerName, "-j", "MASQUERADE")
	if checkMasq.Run() != nil {
		// Rule doesn't exist, add it
		// #nosec G204 -- namespace and interface name are derived from validated peer name
		cmd = execCommand("ip", "netns", "exec", namespace, "iptables", "-t", "nat", "-A", "POSTROUTING", "-o", peerName, "-j", "MASQUERADE")
		_ = cmd.Run()
	}

	// Step 9.5a: Enable IPv6 forwarding in namespace and add IPv6 NAT MASQUERADE.
	// Without this, IPv6 traffic from overlay clients is dropped at the namespace boundary.
	_ = execCommand("ip", "netns", "exec", namespace, "sysctl", "-w", "net.ipv6.conf.all.forwarding=1").Run()

	checkMasqV6 := execCommand("ip", "netns", "exec", namespace, "ip6tables", "-t", "nat", "-C", "POSTROUTING", "-o", peerName, "-j", "MASQUERADE")
	if checkMasqV6.Run() != nil {
		cmd = execCommand("ip", "netns", "exec", namespace, "ip6tables", "-t", "nat", "-A", "POSTROUTING", "-o", peerName, "-j", "MASQUERADE")
		_ = cmd.Run()
	}

	// Accept IPv6 forwarding in namespace (in case default policy is DROP)
	checkFwdV6 := execCommand("ip", "netns", "exec", namespace, "ip6tables", "-C", "FORWARD", "-j", "ACCEPT")
	if checkFwdV6.Run() != nil {
		cmd = execCommand("ip", "netns", "exec", namespace, "ip6tables", "-A", "FORWARD", "-j", "ACCEPT")
		_ = cmd.Run()
	}

	logger.Debug("Configured IPv6 forwarding + NAT MASQUERADE in namespace %s", namespace)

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

	// Step 11: Add IPv4 return routes for all VPN client subnets into the namespace.
	// Mirrors the IPv6 logic in ensureNamespaceIPv6Routing. Without these,
	// reply packets whose destination was un-NAT'd back to a VPN client IP
	// (e.g. 10.100.113.2) follow the namespace default route out through the
	// exit tunnel instead of returning via the veth — silent drop, 30s TCP hang.
	m.ensureNamespaceIPv4Routing(namespace, vethHostIPNoMask)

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
			switch {
			case IsNamespaceRunning(peerName) && IsWireGuardRunningInNamespace(peerName):
				entry.Status = "active"
			case IsNamespaceRunning(peerName):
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
	// CRITICAL: Add endpoint route PostUp/PreDown to config BEFORE writing
	// This ensures the route persists across WireGuard restarts
	// IMPORTANT: Use Gateway-allocated VethSubnet from state (NOT calculated!)
	var vethSubnet string
	if entry, ok := m.state.GetNamespace(peerName); ok && entry.VethSubnet != "" {
		vethSubnet = entry.VethSubnet
		logger.Debug("Using Gateway-allocated subnet %s for config of %s", vethSubnet, peerName)
	}
	modifiedConfig := AddEndpointRouteToConfig(configContent, peerID, peerName, vethSubnet)

	configPath := filepath.Join(wireguardConfigDir, peerName+".conf")
	if err := os.WriteFile(configPath, []byte(modifiedConfig), 0600); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	// Set ownership to root:root (UID=0, GID=0)
	// WireGuard configs must be owned by root for security
	// #nosec G204 -- config path is derived from validated peer name
	chownCmd := execCommand("chown", "root:root", configPath)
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

// generateConfigFromState creates a WireGuard config file from state data.
// Used when the config file is missing (e.g. after cleanup) but the state
// has all required WG config data from the Gateway config sync.
func (m *OverlayStartupManager) generateConfigFromState(entry *OverlayNamespaceEntry, vethSubnet string) string {
	var hostIP string
	if vethSubnet != "" {
		hostIP, _, _, _ = parseSubnetToVethIPs(vethSubnet)
		// Strip mask for route command
		if idx := strings.Index(hostIP, "/"); idx > 0 {
			hostIP = hostIP[:idx]
		}
	}

	config := fmt.Sprintf("[Interface]\n# VPN Provider Peer: %s\nPrivateKey = %s\n", entry.PeerName, entry.PrivateKey)
	if entry.WGInterfaceIP != "" {
		config += fmt.Sprintf("Address = %s\n", entry.WGInterfaceIP)
	}
	config += "MTU = 1420\nTable = off\n"

	// PostUp: endpoint route via veth + default route through WG tunnel
	endpointHost := entry.Endpoint
	if idx := strings.LastIndex(endpointHost, ":"); idx > 0 {
		endpointHost = endpointHost[:idx]
	}
	if hostIP != "" && endpointHost != "" {
		config += fmt.Sprintf("PostUp = ip route add %s via %s dev v1-%d 2>/dev/null || true\n",
			endpointHost, hostIP, entry.PeerID)
		config += fmt.Sprintf("PostUp = ip route replace default dev %s\n", entry.PeerName)
		config += fmt.Sprintf("PreDown = ip route del %s 2>/dev/null || true\n", endpointHost)
		config += fmt.Sprintf("PreDown = ip route del default dev %s 2>/dev/null || true\n", entry.PeerName)
	}

	config += fmt.Sprintf("\n[Peer]\nPublicKey = %s\n", entry.PublicKey)
	if entry.PresharedKey != "" {
		config += fmt.Sprintf("PresharedKey = %s\n", entry.PresharedKey)
	}
	config += fmt.Sprintf("Endpoint = %s\n", entry.Endpoint)
	config += fmt.Sprintf("AllowedIPs = %s\n", entry.AllowedIPs)
	if entry.Keepalive > 0 {
		config += fmt.Sprintf("PersistentKeepalive = %d\n", entry.Keepalive)
	}

	return config
}

// destroyNamespace tears down a running namespace for recreation with new veth subnet.
// Preserves the WireGuard config file so the namespace can be restarted.
func (m *OverlayStartupManager) destroyNamespace(peerName string) {
	namespace := namespacePrefix + peerName

	// Stop WireGuard in namespace
	configPath := filepath.Join(wireguardConfigDir, peerName+".conf")
	_ = execCommand("ip", "netns", "exec", namespace, "wg-quick", "down", configPath).Run()

	// Delete namespace (removes interfaces inside)
	_ = execCommand("ip", "netns", "delete", namespace).Run()

	// Remove host-side veth (both old and new naming)
	if entry, ok := m.state.GetNamespace(peerName); ok {
		_ = execCommand("ip", "link", "del", fmt.Sprintf("v0-%d", entry.PeerID)).Run()
		entry.Status = "inactive"
	}
	_ = execCommand("ip", "link", "del", vethHostPrefix+peerName).Run()

	// DO NOT delete config file — it will be reused on restart
	logger.Info("Namespace %s destroyed (config file preserved for restart)", peerName)
}

// getRunningVethSubnet reads the current veth subnet from a running namespace's host-side interface.
func (m *OverlayStartupManager) getRunningVethSubnet(peerName string, peerID int) string {
	vethName := fmt.Sprintf("v0-%d", peerID)
	out, err := execCommand("ip", "-4", "addr", "show", vethName).Output()
	if err != nil {
		return ""
	}
	// Parse "inet 10.200.108.17/28 scope global v0-83239"
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "inet ") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				// Convert host IP/mask to network: 10.200.108.17/28 -> 10.200.108.16/28
				return ipToNetwork(parts[1])
			}
		}
	}
	return ""
}

// ipToNetwork converts an IP/prefix to its network address (e.g. 10.200.108.17/28 -> 10.200.108.16/28)
func ipToNetwork(ipWithMask string) string {
	ip, ipNet, err := net.ParseCIDR(ipWithMask)
	if err != nil {
		return ""
	}
	_ = ip
	return ipNet.String()
}

// getPeerIDFromNamespace extracts the PeerID by looking at the veth interface inside the namespace
// The veth naming convention is v1-<peerID> inside the namespace
// This allows us to recover PeerID even when state data is not available (before Gateway sync)
func (m *OverlayStartupManager) getPeerIDFromNamespace(peerName string) int {
	namespace := namespacePrefix + peerName
	// List interfaces in namespace and find the v1-* interface
	// #nosec G204 -- namespace is derived from validated peer name with fixed prefix
	cmd := execCommand("ip", "netns", "exec", namespace, "ip", "-o", "link", "show")
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	// Parse output to find v1-<peerID> interface
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		// Line format: "index: ifname@... ..."
		// We're looking for "v1-<number>"
		if strings.Contains(line, "v1-") {
			// Extract the interface name
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				ifPart := parts[1] // This will be "v1-12345@if..."
				if atIdx := strings.Index(ifPart, "@"); atIdx != -1 {
					ifName := ifPart[:atIdx]
					if strings.HasPrefix(ifName, "v1-") {
						peerIDStr := strings.TrimPrefix(ifName, "v1-")
						if peerID, err := strconv.Atoi(peerIDStr); err == nil && peerID > 0 {
							return peerID
						}
					}
				} else if strings.HasPrefix(ifPart, "v1-") {
					// Interface name without @
					peerIDStr := strings.TrimPrefix(strings.TrimSuffix(ifPart, ":"), "v1-")
					if peerID, err := strconv.Atoi(peerIDStr); err == nil && peerID > 0 {
						return peerID
					}
				}
			}
		}
	}
	return 0
}

// Note: Endpoint route management functions (ensureEndpointRouteForRunningNamespace, addEndpointRouteAfterWGStart)
// have been extracted to overlay_endpoint_routes.go for better maintainability

// GetStatus returns status of all namespaces
func (m *OverlayStartupManager) GetStatus() []map[string]interface{} {
	var statuses []map[string]interface{}
	for _, entry := range m.state.GetAllNamespaces() {
		status := GetNamespaceStatus(entry.PeerName, entry.PeerID)
		status["autostart"] = entry.Autostart
		status["config_hash"] = entry.ConfigHash
		status["last_start"] = entry.LastStart
		status["last_error"] = entry.LastError
		status["retry_count"] = entry.RetryCount
		statuses = append(statuses, status)
	}
	return statuses
}

// Note: DNS resolution functions (resolveAndUpdateEndpoint, verifyAndFailoverEndpoint)
// have been extracted to overlay_dns_resolution.go for better maintainability
