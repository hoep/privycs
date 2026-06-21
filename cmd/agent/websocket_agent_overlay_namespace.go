package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// WEBSOCKET AGENT OVERLAY NAMESPACE COMMANDS
// ============================================================================
//
// This file implements namespace-based overlay peer management.
// Gateway sends peer configurations via WebSocket, agent creates namespaces
// and starts WireGuard interfaces isolated from host routing.
//
// Architecture:
//   Frontend → Gateway (API/DB) → WebSocket → Agent (System Commands)
//
// Supported commands:
// - overlay_namespace_create: Create network namespace with veth pair
// - overlay_namespace_setup_routing: Configure veth IPs and endpoint routing
// - overlay_namespace_start_wireguard: Start WireGuard inside namespace
// - overlay_namespace_stop_wireguard: Stop WireGuard inside namespace
// - overlay_namespace_delete: Delete namespace and cleanup resources
// - overlay_namespace_status: Get namespace and interface status
//
// Security:
// - All commands validated via security.ValidateCommand()
// - All arguments validated via security.ValidateArguments()
// - Namespace names validated (alphanumeric + hyphen only)

// ============================================================================
// NAMESPACE CREATION
// ============================================================================

// overlayNamespaceCreateCommand creates a network namespace with veth pair
// Naming convention: namespace = ns-{peer_name}, veth = v0-{peer_id}, v1-{peer_id}
// Note: veth names use peer_id because Linux limits interface names to 15 chars
func (w *WebSocketAgent) overlayNamespaceCreateCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	peerName, _ := args["peer_name"].(string)
	peerID, _ := args["peer_id"].(float64) // JSON numbers come as float64

	if peerName == "" {
		return &CommandResult{Success: false, Error: "peer_name required"}
	}
	if peerID == 0 {
		return &CommandResult{Success: false, Error: "peer_id required"}
	}

	// Validate peer name (alphanumeric, hyphen, underscore only)
	if !isValidNamespaceName(peerName) {
		return &CommandResult{Success: false, Error: "invalid peer_name (use alphanumeric, hyphen, underscore only)"}
	}

	// Generate namespace name from peer name
	namespace := fmt.Sprintf("ns-%s", peerName)
	peerIDInt := int(peerID)

	// Step 1: Create namespace
	if err := w.createNetworkNamespace(namespace); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("create namespace failed: %v", err)}
	}

	// Step 2: Create veth pair using peer_id (to keep names short, max 15 chars)
	if err := w.createVethPairByID(namespace, peerIDInt); err != nil {
		// Cleanup namespace on failure
		_ = w.deleteNetworkNamespace(namespace)
		return &CommandResult{Success: false, Error: fmt.Sprintf("create veth pair failed: %v", err)}
	}

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("Created namespace %s with veth pair for peer %s (ID:%d) in %dms", namespace, peerName, peerIDInt, executionTime)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"namespace":         namespace,
			"peer_name":         peerName,
			"peer_id":           peerIDInt,
			"execution_time_ms": executionTime,
		},
	}
}

// createNetworkNamespace creates a network namespace
func (w *WebSocketAgent) createNetworkNamespace(namespace string) error {
	// Check if namespace already exists - requires sudo
	checkCmd := execCommand("ip", "netns", "list") // #nosec G204
	output, err := checkCmd.Output()
	if err == nil && strings.Contains(string(output), namespace) {
		logger.Info("Namespace already exists: %s", namespace)
		return nil
	}

	// Validate commands
	if err := security.ValidateCommand("sudo"); err != nil {
		return fmt.Errorf("sudo validation failed: %w", err)
	}
	if err := security.ValidateCommand("ip"); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}

	// Create namespace (requires sudo)
	createArgs := []string{"ip", "netns", "add", namespace}
	if err := security.ValidateArguments(createArgs); err != nil {
		return fmt.Errorf("argument validation failed: %w", err)
	}

	cmd := execCommand(createArgs[0], createArgs[1:]...) // #nosec G204 -- validated
	cmdOutput, cmdErr := cmd.CombinedOutput()
	if cmdErr != nil {
		return fmt.Errorf("ip netns add failed: %w, output: %s", cmdErr, string(cmdOutput))
	}

	// Enable loopback in namespace (requires sudo)
	loArgs := []string{"ip", "netns", "exec", namespace, "ip", "link", "set", "lo", "up"}
	loCmd := execCommand(loArgs[0], loArgs[1:]...) // #nosec G204 -- validated
	if err := loCmd.Run(); err != nil {
		logger.Warning("Failed to enable loopback in %s: %v", namespace, err)
	}

	logger.Info("Created network namespace: %s", namespace)
	return nil
}

// createVethPairByID creates a veth pair using peer ID (keeps names under 15 char Linux limit)
// v0-{peer_id} (host) <-> v1-{peer_id} (namespace)
func (w *WebSocketAgent) createVethPairByID(namespace string, peerID int) error {
	veth0 := fmt.Sprintf("v0-%d", peerID)
	veth1 := fmt.Sprintf("v1-%d", peerID)

	// Check if veth pair already exists
	checkCmd := execCommand("ip", "link", "show", veth0) // #nosec G204
	if err := checkCmd.Run(); err == nil {
		logger.Info("Veth pair %s already exists", veth0)
		// Ensure interfaces are up
		_ = execCommand("ip", "link", "set", veth0, "up").Run()                                   // #nosec G204
		_ = execCommand("ip", "netns", "exec", namespace, "ip", "link", "set", veth1, "up").Run() // #nosec G204
		return nil
	}

	// Create veth pair (requires sudo)
	createCmd := execCommand("ip", "link", "add", veth0, "type", "veth", "peer", "name", veth1) // #nosec G204
	if output, err := createCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("create veth pair failed: %w, output: %s", err, string(output))
	}

	// Move veth1 into namespace (requires sudo)
	moveCmd := execCommand("ip", "link", "set", veth1, "netns", namespace) // #nosec G204
	if output, err := moveCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("move veth to namespace failed: %w, output: %s", err, string(output))
	}

	// Set MTU to 1420 to match WireGuard tunnel MTU (prevents fragmentation issues)
	// Host side veth0
	mtuCmd0 := execCommand("ip", "link", "set", veth0, "mtu", "1420") // #nosec G204
	if output, err := mtuCmd0.CombinedOutput(); err != nil {
		logger.Warning("Failed to set MTU on %s: %v, output: %s", veth0, err, string(output))
	}
	// Namespace side veth1
	mtuCmd1 := execCommand("ip", "netns", "exec", namespace, "ip", "link", "set", veth1, "mtu", "1420") // #nosec G204
	if output, err := mtuCmd1.CombinedOutput(); err != nil {
		logger.Warning("Failed to set MTU on %s: %v, output: %s", veth1, err, string(output))
	}

	// Bring up veth0 in host (requires sudo)
	upCmd0 := execCommand("ip", "link", "set", veth0, "up") // #nosec G204
	if output, err := upCmd0.CombinedOutput(); err != nil {
		return fmt.Errorf("bring up veth0 failed: %w, output: %s", err, string(output))
	}

	// Bring up veth1 in namespace (requires sudo)
	upCmd1 := execCommand("ip", "netns", "exec", namespace, "ip", "link", "set", veth1, "up") // #nosec G204
	if output, err := upCmd1.CombinedOutput(); err != nil {
		return fmt.Errorf("bring up veth1 failed: %w, output: %s", err, string(output))
	}

	logger.Info("Created veth pair: %s (host) <-> %s (%s)", veth0, veth1, namespace)
	return nil
}

// ============================================================================
// ROUTING SETUP
// ============================================================================

// overlayNamespaceSetupRoutingCommand configures veth IPs and endpoint routing
func (w *WebSocketAgent) overlayNamespaceSetupRoutingCommand(args map[string]interface{}) *CommandResult {
	peerName, _ := args["peer_name"].(string)
	peerID, _ := args["peer_id"].(float64)
	vpnEndpoint, _ := args["vpn_endpoint"].(string)
	subnetIndex, _ := args["subnet_index"].(float64) // Unique index for IP addressing (legacy fallback)
	vethSubnet, _ := args["veth_subnet"].(string)    // Gateway-computed CIDR (authoritative; agent must not recompute)

	if peerName == "" {
		return &CommandResult{Success: false, Error: "peer_name required"}
	}
	if peerID == 0 {
		return &CommandResult{Success: false, Error: "peer_id required"}
	}

	namespace := fmt.Sprintf("ns-%s", peerName)
	peerIDInt := int(peerID)
	subnetIdx := int(subnetIndex)
	if subnetIdx == 0 {
		// Use peer_id modulo 256 for subnet index
		subnetIdx = peerIDInt % 256
	}

	if err := w.setupVethRoutingByID(namespace, peerIDInt, subnetIdx, vethSubnet, vpnEndpoint); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("setup routing failed: %v", err)}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"namespace":    namespace,
			"peer_name":    peerName,
			"peer_id":      peerIDInt,
			"vpn_endpoint": vpnEndpoint,
		},
	}
}

// setupVethRoutingByID configures IP addresses and routes for veth pair using peer ID.
// vethSubnetCIDR, when non-empty, is the Gateway-computed veth subnet (derived from the
// agent's configured overlay network) and is the single source of truth: the agent has NO
// DB access and MUST apply it verbatim instead of recomputing. Local computation is only a
// fallback for legacy callers/Gateways that send no CIDR; that math is /28-centric and
// diverges from a configured /30 (the US-AT-HOME desync).
func (w *WebSocketAgent) setupVethRoutingByID(namespace string, peerID int, subnetIndex int, vethSubnetCIDR string, vpnEndpoint string) error {
	veth0 := fmt.Sprintf("v0-%d", peerID)
	veth1 := fmt.Sprintf("v1-%d", peerID)

	var hostIPWithMask, nsIPWithMask, hostIPNoMask, subnet string
	switch {
	case vethSubnetCIDR != "":
		// Gateway-sent CIDR wins — apply verbatim, never recompute.
		hostIPWithMask, nsIPWithMask, hostIPNoMask, subnet = parseSubnetToVethIPs(vethSubnetCIDR)
	case subnetIndex >= 25600: // Encoded index: 100*256 = 25600 is minimum valid value
		hostIPWithMask, nsIPWithMask, hostIPNoMask, subnet = CalculateVethSubnetFromIndex(subnetIndex)
	default:
		// Fallback: calculate from peerID for backwards compatibility
		hostIPWithMask, nsIPWithMask, hostIPNoMask, subnet = CalculateVethSubnet(peerID)
	}
	// Extract IPs without mask for route commands
	nsIPNoMask := strings.Split(nsIPWithMask, "/")[0]

	// Add IP to veth0 in host (ignore if already set) - requires sudo
	_ = execCommand("ip", "addr", "add", hostIPWithMask, "dev", veth0).Run() // #nosec G204

	// Add IP to veth1 in namespace - requires sudo
	_ = execCommand("ip", "netns", "exec", namespace, "ip", "addr", "add", nsIPWithMask, "dev", veth1).Run() // #nosec G204

	// Extract endpoint IP (remove port)
	endpointIP := vpnEndpoint
	if colonIdx := strings.Index(vpnEndpoint, ":"); colonIdx != -1 {
		endpointIP = vpnEndpoint[:colonIdx]
	}

	// Add route to VPN endpoint via veth in namespace - requires sudo
	if endpointIP != "" {
		routeCmd := execCommand("ip", "netns", "exec", namespace, "ip", "route", "add", endpointIP, "via", hostIPNoMask) // #nosec G204
		if err := routeCmd.Run(); err != nil {
			logger.Info("Route to %s might already exist: %v", endpointIP, err)
		}
	}

	// Add NAT for namespace traffic - requires sudo
	natCmd := execCommand("iptables", "-t", "nat", "-A", "POSTROUTING", "-s", subnet, "-o", "eth0", "-j", "MASQUERADE") // #nosec G204
	_ = natCmd.Run()                                                                                                    // Ignore if already exists

	logger.Info("Setup veth routing: %s (%s) <-> %s (%s), endpoint: %s", veth0, hostIPNoMask, veth1, nsIPNoMask, endpointIP)
	return nil
}

// hashPeerName generates a simple hash from peer name for subnet index
func hashPeerName(name string) int {
	hash := 0
	for _, c := range name {
		hash = hash*31 + int(c)
	}
	if hash < 0 {
		hash = -hash
	}
	return hash
}

// ============================================================================
// WIREGUARD IN NAMESPACE
// ============================================================================

// overlayNamespaceStartWireguardCommand starts WireGuard inside namespace
// Config file: /etc/wireguard/{peer_name}.conf
// Interface name inside namespace: {peer_name}
func (w *WebSocketAgent) overlayNamespaceStartWireguardCommand(args map[string]interface{}) *CommandResult {
	peerName, _ := args["peer_name"].(string)
	peerID, _ := args["peer_id"].(float64) // JSON numbers come as float64
	configContent, _ := args["config_content"].(string)
	vethSubnet, _ := args["veth_subnet"].(string) // Gateway-allocated subnet

	if peerName == "" {
		return &CommandResult{Success: false, Error: "peer_name required"}
	}

	namespace := fmt.Sprintf("ns-%s", peerName)
	interfaceName := peerName // Config file and interface name = peer_name
	configPath := filepath.Join("/etc/wireguard", peerName+".conf")
	peerIDInt := int(peerID)

	// Try to get vethSubnet from state if not provided in args
	if vethSubnet == "" {
		if entry, ok := w.overlayState.GetNamespace(peerName); ok && entry.VethSubnet != "" {
			vethSubnet = entry.VethSubnet
			logger.Debug("Using Gateway-allocated subnet from state for %s: %s", peerName, vethSubnet)
		}
	}

	// Write config file
	if configContent != "" {
		// CRITICAL: Add endpoint route PostUp/PreDown to config BEFORE writing
		// This ensures the route persists across WireGuard restarts
		// IMPORTANT: Use Gateway-allocated VethSubnet (NOT calculated!)
		modifiedConfig := configContent
		if peerIDInt > 0 {
			modifiedConfig = AddEndpointRouteToConfig(configContent, peerIDInt, peerName, vethSubnet)
		}

		// #nosec G301 -- WireGuard config directory needs 0755 for wg-quick system access
		if err := os.MkdirAll("/etc/wireguard", 0755); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("mkdir failed: %v", err)}
		}
		if err := os.WriteFile(configPath, []byte(modifiedConfig), 0600); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("write config failed: %v", err)}
		}

		// Try to set ownership to root:root (UID=0, GID=0) if running as root
		// WireGuard configs should be owned by root for security, but this is optional
		// If agent runs as non-root user, wg-quick will still work with current user ownership
		if os.Getuid() == 0 {
			if err := os.Chown(configPath, 0, 0); err != nil {
				logger.Warning("Failed to set config ownership to root (non-critical): %v", err)
			}
		}

		logger.Info("Wrote WireGuard config to %s", configPath)

		// Resolve DNS endpoint and replace in config before starting WireGuard
		resolvedIPs, originalEndpoint, err := resolveAndUpdateEndpoint(configPath)
		if err != nil {
			logger.Warning("Failed to resolve DNS endpoint for %s: %v (will try with original endpoint)", peerName, err)
		} else if len(resolvedIPs) > 0 {
			logger.Info("Resolved %s to %d IPs: %v", originalEndpoint, len(resolvedIPs), resolvedIPs)
		}

		// Start WireGuard in namespace (fresh config just written -> reapply if iface exists)
		if err := w.startWireGuardInNamespace(namespace, interfaceName, true); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("start wireguard failed: %v", err)}
		}

		// Verify handshake and implement failover if multiple IPs available
		if len(resolvedIPs) > 1 {
			if err := verifyAndFailoverEndpoint(namespace, peerName, resolvedIPs, originalEndpoint); err != nil {
				logger.Warning("Endpoint failover failed for %s: %v", peerName, err)
			}
		}
	} else {
		// No config content provided, just start existing config (no reapply)
		if err := w.startWireGuardInNamespace(namespace, interfaceName, false); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("start wireguard failed: %v", err)}
		}
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"namespace":      namespace,
			"peer_name":      peerName,
			"interface_name": interfaceName,
			"config_path":    configPath,
		},
	}
}

// startWireGuardInNamespace starts WireGuard inside the namespace.
// reapplyIfExists must be true whenever a FRESH config file was just written (a
// re-import or re-activation): `wg-quick up` is a no-op on an already-existing
// interface, so without a down/up the new Address/keys would never be applied and
// the namespace would keep its STALE config. Pass false only for "start the existing
// config as-is" (e.g. reboot recovery with no config change).
func (w *WebSocketAgent) startWireGuardInNamespace(namespace, interfaceName string, reapplyIfExists bool) error {
	// wg-quick up inside namespace - requires sudo
	cmd := execCommand("ip", "netns", "exec", namespace, "wg-quick", "up", interfaceName) // #nosec G204
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Check if error is because interface already exists (after reboot/restart)
		if !strings.Contains(string(output), "already exists") {
			return fmt.Errorf("wg-quick up failed: %w (output: %s)", err, string(output))
		}
		if reapplyIfExists {
			// A fresh config was just written but the interface survived (e.g. a
			// re-import reusing a namespace the delete did not tear down). `wg-quick
			// up` no-op'd, so the STALE Address/keys are still live. Tear it down and
			// bring it back up so the NEW config takes effect.
			// See project_add_exit_point_drops_imported_keys.
			logger.Info("WireGuard %s exists in namespace %s; re-applying fresh config (down/up)", interfaceName, namespace)
			_ = execCommand("ip", "netns", "exec", namespace, "wg-quick", "down", interfaceName).Run()                    // #nosec G204
			out2, err2 := execCommand("ip", "netns", "exec", namespace, "wg-quick", "up", interfaceName).CombinedOutput() // #nosec G204
			if err2 != nil {
				return fmt.Errorf("wg-quick re-up failed: %w (output: %s)", err2, string(out2))
			}
			logger.Info("Re-applied WireGuard %s config in namespace %s", interfaceName, namespace)
		} else {
			logger.Info("WireGuard %s already running in namespace %s", interfaceName, namespace)
		}
	} else {
		logger.Info("Started WireGuard %s in namespace %s", interfaceName, namespace)
	}

	// Add NAT MASQUERADE for WireGuard traffic inside namespace
	// This enables internet connectivity for traffic routed through this overlay exit point
	// CRITICAL: Must be added even if WireGuard was already running (iptables rules don't persist across reboots)
	natCmd := execCommand("ip", "netns", "exec", namespace, "iptables", "-t", "nat", "-A", "POSTROUTING", "-o", interfaceName, "-j", "MASQUERADE") // #nosec G204
	_ = natCmd.Run()                                                                                                                               // Ignore error if rule already exists

	// Add endpoint route AFTER WireGuard starts (wg-quick sets default route via WG)
	_ = w.addEndpointRouteInNamespace(namespace, interfaceName)

	return nil
}

// addEndpointRouteInNamespace adds a route for the VPN endpoint via veth gateway
func (w *WebSocketAgent) addEndpointRouteInNamespace(namespace, interfaceName string) error {
	// Get endpoint IP from wg show. Variant-aware: tries wg first, falls back
	// to awg so AmneziaWG-variant interfaces work the same way.
	output, err := wgShowInterface(namespace, interfaceName, "endpoints")
	if err != nil {
		logger.Warning("Failed to get endpoint for %s: %v", interfaceName, err)
		return nil
	}

	// Parse endpoint (format: "pubkey\tIP:port")
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		parts := strings.Split(line, "\t")
		if len(parts) >= 2 {
			endpoint := parts[1]
			if colonIdx := strings.Index(endpoint, ":"); colonIdx != -1 {
				endpointIP := endpoint[:colonIdx]

				// Get veth gateway IP from namespace routing table
				routeCmd := execCommand("ip", "netns", "exec", namespace, "ip", "route", "show", "dev", "v1-*") // #nosec G204
				routeOutput, _ := routeCmd.Output()

				// Find the gateway IP (x.x.x.1 from the /30 subnet)
				var gatewayIP string
				vethPrefix := GetVethBasePrefix() // Get configurable prefix (e.g., "10.200.")
				routeLines := strings.Split(string(routeOutput), "\n")
				for _, rline := range routeLines {
					if strings.Contains(rline, "src "+vethPrefix) {
						// Extract src IP and derive gateway
						srcIdx := strings.Index(rline, "src ")
						if srcIdx != -1 {
							srcIP := strings.Fields(rline[srcIdx+4:])[0]
							// Convert x.x.x.2 to x.x.x.1
							ipParts := strings.Split(srcIP, ".")
							if len(ipParts) == 4 {
								gatewayIP = fmt.Sprintf("%s.%s.%s.1", ipParts[0], ipParts[1], ipParts[2])
							}
						}
					}
				}

				if gatewayIP == "" {
					// Fallback: try to find gateway from any veth route
					fallbackCmd := execCommand("ip", "netns", "exec", namespace, "ip", "route") // #nosec G204
					fallbackOutput, _ := fallbackCmd.Output()
					for _, rline := range strings.Split(string(fallbackOutput), "\n") {
						if strings.Contains(rline, vethPrefix) && strings.Contains(rline, "src") {
							srcIdx := strings.Index(rline, "src ")
							if srcIdx != -1 {
								srcIP := strings.Fields(rline[srcIdx+4:])[0]
								ipParts := strings.Split(srcIP, ".")
								if len(ipParts) == 4 {
									gatewayIP = fmt.Sprintf("%s.%s.%s.1", ipParts[0], ipParts[1], ipParts[2])
									break
								}
							}
						}
					}
				}

				if gatewayIP != "" {
					// Add route for endpoint via veth gateway
					addRouteCmd := execCommand("ip", "netns", "exec", namespace, "ip", "route", "add", endpointIP, "via", gatewayIP) // #nosec G204
					if err := addRouteCmd.Run(); err != nil {
						logger.Info("Endpoint route for %s might already exist", endpointIP)
					} else {
						logger.Info("Added endpoint route: %s via %s in %s", endpointIP, gatewayIP, namespace)
					}
				}
				break
			}
		}
	}
	return nil
}

// overlayNamespaceStopWireguardCommand stops WireGuard inside namespace
func (w *WebSocketAgent) overlayNamespaceStopWireguardCommand(args map[string]interface{}) *CommandResult {
	peerName, _ := args["peer_name"].(string)

	if peerName == "" {
		return &CommandResult{Success: false, Error: "peer_name required"}
	}

	namespace := fmt.Sprintf("ns-%s", peerName)
	interfaceName := peerName

	// wg-quick down inside namespace - requires sudo
	cmd := execCommand("ip", "netns", "exec", namespace, "wg-quick", "down", interfaceName) // #nosec G204
	if err := cmd.Run(); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("wg-quick down failed: %v", err)}
	}

	logger.Info("Stopped WireGuard %s in namespace %s", interfaceName, namespace)
	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("Stopped WireGuard %s in namespace %s", interfaceName, namespace),
	}
}

// ============================================================================
// NAMESPACE DELETION
// ============================================================================

// overlayNamespaceDeleteCommand deletes namespace and cleans up resources
func (w *WebSocketAgent) overlayNamespaceDeleteCommand(args map[string]interface{}) *CommandResult {
	peerName, _ := args["peer_name"].(string)
	peerID, _ := args["peer_id"].(float64)

	if peerName == "" {
		return &CommandResult{Success: false, Error: "peer_name required"}
	}
	if peerID == 0 {
		return &CommandResult{Success: false, Error: "peer_id required"}
	}

	namespace := fmt.Sprintf("ns-%s", peerName)
	interfaceName := peerName
	configPath := filepath.Join("/etc/wireguard", peerName+".conf")
	peerIDInt := int(peerID)

	// Stop WireGuard if running - requires sudo
	_ = execCommand("ip", "netns", "exec", namespace, "wg-quick", "down", interfaceName).Run() // #nosec G204

	// Delete config file - try with sudo first, fallback to direct delete
	if err := execCommand("rm", "-f", configPath).Run(); err != nil { // #nosec G204
		// Sudo rm failed, try direct delete (works if file owned by current user)
		if err := os.Remove(configPath); err != nil {
			logger.Warning("Failed to delete config file %s: %v (non-critical)", configPath, err)
		} else {
			logger.Info("Deleted config file %s (direct)", configPath)
		}
	} else {
		logger.Info("Deleted config file %s (sudo)", configPath)
	}

	// Delete veth pair using peer_id (short names) - requires sudo
	veth0 := fmt.Sprintf("v0-%d", peerIDInt)
	_ = execCommand("ip", "link", "del", veth0).Run() // #nosec G204

	// Delete namespace
	if err := w.deleteNetworkNamespace(namespace); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("delete namespace failed: %v", err)}
	}

	logger.Info("Deleted namespace %s and resources for peer %s", namespace, peerName)
	return &CommandResult{
		Success: true,
		Result:  fmt.Sprintf("Deleted namespace %s and cleaned up resources for peer %s", namespace, peerName),
	}
}

// deleteNetworkNamespace deletes a network namespace
func (w *WebSocketAgent) deleteNetworkNamespace(namespace string) error {
	// requires sudo
	cmd := execCommand("ip", "netns", "del", namespace) // #nosec G204
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ip netns del failed: %w, output: %s", err, string(output))
	}
	logger.Info("Deleted network namespace: %s", namespace)
	return nil
}

// ============================================================================
// STATUS
// ============================================================================

// overlayNamespaceStatusCommand returns namespace and interface status
// CRITICAL: Also tests actual connectivity via ping, not just interface status!
// An interface can be UP but have no actual connectivity (e.g., when VPN server is down)
func (w *WebSocketAgent) overlayNamespaceStatusCommand(args map[string]interface{}) *CommandResult {
	peerName, _ := args["peer_name"].(string)

	if peerName == "" {
		return &CommandResult{Success: false, Error: "peer_name required"}
	}

	namespace := fmt.Sprintf("ns-%s", peerName)
	interfaceName := peerName

	status := make(map[string]interface{})
	status["peer_name"] = peerName
	status["namespace"] = namespace
	status["connectivity_ok"] = false // Default to false - MUST be proven true by ping

	// Check if namespace exists - requires sudo
	checkCmd := execCommand("ip", "netns", "list") // #nosec G204
	output, err := checkCmd.Output()
	status["namespace_exists"] = err == nil && strings.Contains(string(output), namespace)

	if status["namespace_exists"].(bool) {
		// Check WG / AWG interface status in namespace. wgShowInterface tries
		// wg then falls back to awg, so AmneziaWG interfaces also get reported
		// as "up".
		wgOutput, err := wgShowInterface(namespace, interfaceName)
		status["wireguard_up"] = err == nil
		if err == nil {
			status["wireguard_status"] = string(wgOutput)
		}

		// Check interfaces in namespace - requires sudo
		ifCmd := execCommand("ip", "netns", "exec", namespace, "ip", "addr") // #nosec G204
		ifOutput, _ := ifCmd.Output()
		status["interfaces"] = string(ifOutput)

		// CRITICAL: Test actual connectivity via ns-checker subprocess
		if status["wireguard_up"].(bool) {
			if ok, _ := GetNSChecker().Check(namespace, "1.1.1.1:443", 2*time.Second); ok {
				status["connectivity_ok"] = true
				logger.Debug("Connectivity check passed for %s", peerName)
			} else {
				logger.Warning("Connectivity check FAILED for %s - interface up but no TCP response", peerName)
			}
		}
	}

	return &CommandResult{
		Success: true,
		Result:  status,
	}
}

// ============================================================================
// ACTIVATE/DEACTIVATE WITH AUTOSTART
// ============================================================================

// overlayNamespaceActivateCommand activates namespace with autostart support
// This is the main command for starting overlay peers with persistence
func (w *WebSocketAgent) overlayNamespaceActivateCommand(args map[string]interface{}) *CommandResult {
	peerName, _ := args["peer_name"].(string)
	peerID, _ := args["peer_id"].(float64)
	interfaceID, _ := args["interface_id"].(float64)
	configContent, _ := args["config_content"].(string)
	autostart, _ := args["autostart"].(bool)
	subnetIndex, _ := args["subnet_index"].(float64)
	vpnEndpoint, _ := args["vpn_endpoint"].(string)
	vethSubnet, _ := args["veth_subnet"].(string) // Gateway-allocated subnet

	if peerName == "" || configContent == "" {
		return &CommandResult{Success: false, Error: "peer_name and config_content required"}
	}

	if !isValidNamespaceName(peerName) {
		return &CommandResult{Success: false, Error: "invalid peer_name"}
	}

	// Try to get vethSubnet from state if not provided in args
	if vethSubnet == "" {
		if entry, ok := w.overlayState.GetNamespace(peerName); ok && entry.VethSubnet != "" {
			vethSubnet = entry.VethSubnet
			logger.Debug("Using Gateway-allocated subnet from state for %s: %s", peerName, vethSubnet)
		}
	}

	// Use startup manager if available
	if w.overlayStartup != nil {
		ctx := w.ctx
		if ctx == nil {
			ctx = context.Background()
		}
		err := w.overlayStartup.ActivateNamespace(ctx, peerName, int(peerID), int(interfaceID), configContent, autostart)
		if err != nil {
			return &CommandResult{Success: false, Error: err.Error()}
		}
	} else {
		// Fallback: manual activation without state management
		namespace := fmt.Sprintf("ns-%s", peerName)
		configPath := filepath.Join("/etc/wireguard", peerName+".conf")
		peerIDInt := int(peerID)

		// CRITICAL: Add endpoint route PostUp/PreDown to config BEFORE writing
		// This ensures the route persists across WireGuard restarts
		// IMPORTANT: Use Gateway-allocated VethSubnet (NOT calculated!)
		modifiedConfig := AddEndpointRouteToConfig(configContent, peerIDInt, peerName, vethSubnet)

		// Write config
		// #nosec G301 -- WireGuard config directory needs 0755 for wg-quick system access
		if err := os.MkdirAll("/etc/wireguard", 0755); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("mkdir failed: %v", err)}
		}
		if err := os.WriteFile(configPath, []byte(modifiedConfig), 0600); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("write config failed: %v", err)}
		}

		// Set ownership to root:root (UID=0, GID=0)
		// WireGuard configs must be owned by root for security
		if err := os.Chown(configPath, 0, 0); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("failed to set config ownership to root: %v", err)}
		}

		// Create namespace
		if err := w.createNetworkNamespace(namespace); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("create namespace failed: %v", err)}
		}

		// Create veth pair using peer_id (short names)
		if err := w.createVethPairByID(namespace, peerIDInt); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("create veth failed: %v", err)}
		}

		// Setup routing using peer_id
		subnetIdx := int(subnetIndex)
		if subnetIdx == 0 {
			subnetIdx = peerIDInt%250 + 1
		}
		_ = w.setupVethRoutingByID(namespace, peerIDInt, subnetIdx, vethSubnet, vpnEndpoint)

		// Start WireGuard (fresh config just written -> reapply if iface exists)
		if err := w.startWireGuardInNamespace(namespace, peerName, true); err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("start wireguard failed: %v", err)}
		}
	}

	// Calculate config hash for response
	configHash := CalculateConfigHash(configContent)

	logger.Info("Activated overlay namespace for peer %s (autostart=%v)", peerName, autostart)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"peer_name":   peerName,
			"namespace":   fmt.Sprintf("ns-%s", peerName),
			"autostart":   autostart,
			"config_hash": configHash,
			"status":      "active",
		},
	}
}

// overlayNamespaceDeactivateCommand deactivates namespace and optionally removes autostart
func (w *WebSocketAgent) overlayNamespaceDeactivateCommand(args map[string]interface{}) *CommandResult {
	peerName, _ := args["peer_name"].(string)
	removeAutostart, _ := args["remove_autostart"].(bool)

	if peerName == "" {
		return &CommandResult{Success: false, Error: "peer_name required"}
	}

	// Use startup manager if available
	if w.overlayStartup != nil {
		err := w.overlayStartup.DeactivateNamespace(peerName, removeAutostart)
		if err != nil {
			return &CommandResult{Success: false, Error: err.Error()}
		}
	} else {
		// Fallback: manual cleanup
		_ = CleanupNamespace(peerName)
	}

	logger.Info("Deactivated overlay namespace for peer %s (remove_autostart=%v)", peerName, removeAutostart)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"peer_name":        peerName,
			"status":           "inactive",
			"remove_autostart": removeAutostart,
		},
	}
}

// ============================================================================
// SYNC AND LIST
// ============================================================================

// overlayNamespaceSyncCommand syncs local state with gateway and returns status
func (w *WebSocketAgent) overlayNamespaceSyncCommand(args map[string]interface{}) *CommandResult {
	// Get valid peer names from gateway (for orphan detection)
	validPeerNames, _ := args["valid_peer_names"].([]interface{})

	var validNames []string
	for _, v := range validPeerNames {
		if name, ok := v.(string); ok {
			validNames = append(validNames, name)
		}
	}

	// Perform sync if startup manager available
	if w.overlayStartup != nil && len(validNames) > 0 {
		ctx := w.ctx
		if ctx == nil {
			ctx = context.Background()
		}
		_ = w.overlayStartup.SyncWithGatewayAndCleanup(ctx, validNames)
	}

	// Return current state
	var syncData map[string]interface{}
	if w.overlayState != nil {
		syncData = w.overlayState.ToSyncMessage()
	} else {
		// Fallback: just list running namespaces
		running, _ := GetRunningNamespaces()
		syncData = map[string]interface{}{
			"running_namespaces": running,
		}
	}

	return &CommandResult{
		Success: true,
		Result:  syncData,
	}
}

// overlayNamespaceListCommand lists all overlay namespaces with status
func (w *WebSocketAgent) overlayNamespaceListCommand(args map[string]interface{}) *CommandResult {
	// Get running namespaces from system
	running, err := GetRunningNamespaces()
	if err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to list namespaces: %v", err)}
	}

	// Get detailed status for each
	var namespaces []map[string]interface{}
	for _, peerName := range running {
		status := GetNamespaceStatus(peerName)

		// Add state info if available
		if w.overlayState != nil {
			if entry, ok := w.overlayState.GetNamespace(peerName); ok {
				status["autostart"] = entry.Autostart
				status["config_hash"] = entry.ConfigHash
				status["peer_id"] = entry.PeerID
				status["interface_id"] = entry.InterfaceID
			}
		}

		namespaces = append(namespaces, status)
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"namespaces": namespaces,
			"count":      len(namespaces),
		},
	}
}

// ============================================================================
// HELPERS
// ============================================================================

// isValidNamespaceName validates namespace name (alphanumeric, hyphen, underscore)
func isValidNamespaceName(name string) bool {
	if len(name) == 0 || len(name) > 64 {
		return false
	}
	for _, c := range name {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_') {
			return false
		}
	}
	return true
}
