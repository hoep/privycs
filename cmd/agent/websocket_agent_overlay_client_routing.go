package main

import (
	"fmt"
	"net"
	"net/netip"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// WEBSOCKET AGENT OVERLAY CLIENT ROUTING COMMANDS
// ============================================================================
//
// This file implements overlay client routing commands for policy-based routing.
// Client peers on overlay_clients interfaces get routed through VPN exit namespaces
// on overlay_providers interfaces.
//
// Architecture:
//   Frontend → Gateway (API/DB) → WebSocket → Agent (System Commands)
//
// Traffic Flow:
//   Client → WireGuard Interface → ip rules → VPN Exit Namespace → Internet
//
// Supported commands:
// - setup_overlay_client_routing: Configure ip rules to route client through exit
// - update_bypass_networks: Configure split tunneling (bypass networks skip VPN)
// - remove_overlay_client_routing: Remove routing rules for a client
//
// Routing Policy Types:
// - manual: Admin selects exit per peer
// - geo: Route to geographically closest exit
// - lowest_latency: Route to exit with lowest total latency
// - round_robin: Rotate exits in a region at configured interval

const (
	// Base routing table number for overlay clients
	// Each client peer gets table number: overlayClientTableBase + peerID
	overlayClientTableBase = 100

	// ip rule priority for overlay client routing
	overlayClientRulePriority = 1000

	// ip rule priority for bypass networks (higher priority = checked first)
	bypassNetworkRulePriority = 500

	// Routing table number for bypass networks (local infrastructure access)
	// This table contains ONLY routes to local networks, NO default route
	bypassRoutingTable = 50
)

// ============================================================================
// ROUTING SETUP
// ============================================================================

// setupOverlayClientRoutingCommand sets up policy-based routing for a client peer
// Routes client traffic through the specified VPN exit namespace
func (w *WebSocketAgent) setupOverlayClientRoutingCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	clientPeerID, _ := args["client_peer_id"].(float64)
	exitPeerID, _ := args["exit_peer_id"].(float64)
	clientInterface, _ := args["client_interface"].(string)
	clientAllowedIP, _ := args["client_allowed_ip"].(string) // Gateway provides this to avoid lookup confusion
	exitNamespace, _ := args["exit_namespace"].(string)
	pinnedDNS := parsePinnedDNS(args["pushed_dns"])
	// serverInterfaceID from args - reserved for future use

	// Production-readiness finding P1-2 (Iteration 3 Phase A, log-only):
	// clientInterface and exitNamespace flow from WebSocket command args
	// directly into execCommand("wg", ...) and execCommand("ip", "netns",
	// "exec", ...). exec.Command with argument slices already protects
	// against classical shell injection via metacharacters, but a crafted
	// "--flag"-shaped value could still be interpreted as an option to
	// the wg or ip binary. These WOULD-REJECT markers let us observe
	// whether any legitimate caller ever sends a shape that the
	// validateShellIdentifier regex would reject, before Phase B flips
	// the logic to hard rejection. Current behaviour is unchanged.
	if clientInterface != "" {
		if err := validateShellIdentifier(clientInterface); err != nil {
			logger.Warning("WOULD-REJECT[P1-2]: setup_overlay_client_routing client_interface=%q err=%v — Phase A observation", clientInterface, err)
		}
	}
	if exitNamespace != "" {
		if err := validateShellIdentifier(exitNamespace); err != nil {
			logger.Warning("WOULD-REJECT[P1-2]: setup_overlay_client_routing exit_namespace=%q err=%v — Phase A observation", exitNamespace, err)
		}
	}

	if clientPeerID == 0 {
		return &CommandResult{Success: false, Error: "client_peer_id required"}
	}
	if exitPeerID == 0 {
		return &CommandResult{Success: false, Error: "exit_peer_id required"}
	}
	if exitNamespace == "" {
		return &CommandResult{Success: false, Error: "exit_namespace required"}
	}

	clientPeerIDInt := int(clientPeerID)
	exitPeerIDInt := int(exitPeerID)

	logger.Info("Setting up overlay client routing: client_peer=%d -> exit_namespace=%s (exit_peer=%d)",
		clientPeerIDInt, exitNamespace, exitPeerIDInt)

	// The steps below marked "non-fatal" are idempotent ensures that may
	// legitimately be no-ops. Their failures are still real, so they are
	// COLLECTED and returned in the result rather than disappearing into the
	// agent log: a caller that gets Success must be able to see exactly which
	// parts of the setup did not go in.
	warnings := []string{}
	note := func(format string, a ...interface{}) {
		msg := fmt.Sprintf(format, a...)
		logger.Warning("%s", msg)
		warnings = append(warnings, msg)
	}

	// Step 1: Get client's WireGuard IP
	var clientWGIP string
	var err error

	// Use provided client_allowed_ip if available (more reliable than lookup)
	if clientAllowedIP != "" {
		clientWGIP = clientAllowedIP
		logger.Debug("Using provided client IP: %s", clientWGIP)
	} else {
		// Fallback: Try to get from the interface
		clientWGIP, err = w.getClientWireGuardIP(clientInterface, clientPeerIDInt)
		if err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("failed to get client WG IP: %v", err)}
		}
		logger.Debug("Looked up client IP from interface: %s", clientWGIP)
	}

	// Step 2: Get the veth gateway IP for the exit namespace
	vethGatewayIP, err := w.getVethGatewayIP(exitPeerIDInt)
	if err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to get veth gateway IP: %v", err)}
	}

	// Step 3: Create routing table for this client (IPv4)
	tableNum := overlayClientTableBase + clientPeerIDInt
	if err := w.setupClientRoutingTable(tableNum, vethGatewayIP, exitPeerIDInt, pinnedDNS); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to setup routing table: %v", err)}
	}

	// Step 3a: Add IPv6 default route to the same routing table
	if err := w.setupClientRoutingTableIPv6(tableNum, vethGatewayIP, exitPeerIDInt); err != nil {
		note("Failed to setup IPv6 routing table %d: %v (non-fatal)", tableNum, err)
	}

	// Step 4: Add ip rule to use the routing table for this client's traffic (IPv4)
	if err := w.addClientRoutingRule(clientWGIP, tableNum); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to add routing rule: %v", err)}
	}

	// Step 4a: Add IPv6 routing rule if client has an IPv6 address.
	// Extract from WireGuard peer allowed_ips (e.g. "10.100.113.6/32, fd43:43:45::6/128")
	clientIPv6 := w.getClientIPv6FromPeer(clientInterface, clientWGIP)
	if clientIPv6 != "" {
		if err := w.addClientRoutingRuleIPv6(clientIPv6, tableNum); err != nil {
			note("Failed to add IPv6 routing rule for %s: %v (non-fatal)", clientIPv6, err)
		} else {
			logger.Info("Added IPv6 routing rule for %s -> table %d", clientIPv6, tableNum)
		}
	}

	// Step 5: Ensure NAT MASQUERADE is set up in exit namespace for return traffic
	if err := w.ensureNATMasquerade(exitPeerIDInt, exitNamespace); err != nil {
		note("Failed to setup NAT MASQUERADE: %v", err)
		// Non-fatal - might already be set up
	}

	// Step 5a: IPv6 NAT MASQUERADE in the exit namespace (catch-all) — the v6
	// counterpart of Step 5. The cross-protocol and IPSec setup paths both call
	// this unconditionally so dual-stack replies can be un-NAT'd back to the
	// client; the WireGuard/AmneziaWG shield path was the only one missing it.
	// Idempotent (ip6tables -C guard). Covers WG (fd43:43:45::/64) and AWG
	// (fd45:43:45::/64) shield subnets alike since it filters on the egress
	// interface, not the source prefix.
	if err := w.ensureNATMasqueradeIPv6(exitPeerIDInt, exitNamespace, "wireguard"); err != nil {
		note("Failed to setup IPv6 NAT MASQUERADE in %s: %v (non-fatal)", exitNamespace, err)
	}

	// Step 6: Add return route in namespace for client subnet (IPv4)
	clientSubnet := w.getClientSubnet(clientWGIP)
	if err := w.ensureNamespaceReturnRoute(exitNamespace, clientSubnet, vethGatewayIP); err != nil {
		note("Failed to setup namespace return route: %v", err)
		// Non-fatal - might already be set up
	}

	// Step 6a: Add the IPv6 return route in the namespace for the client's
	// IPv6 /64 subnet — the v6 counterpart of Step 6. Without it the
	// de-MASQUERADE'd reply (dst rewritten to the client's IPv6) takes the
	// namespace's v6 default route out the exit uplink instead of back through
	// the veth to the client, so the client sees no IPv6 reply traffic.
	//
	// Protocol-agnostic: getClientSubnetIPv6 + ensureNamespaceReturnRouteIPv6
	// work identically for WireGuard (fd43:43:45::/64) and AmneziaWG
	// (fd45:43:45::/64) shield clients. Before this, AWG-shielded clients had
	// IPv4 working (Step 6) but IPv6 silently dropped, because the only thing
	// that added the v6 return route was the periodic reconciler, whose
	// getVPNIPv6Subnets() matched ": wg" and skipped ": awg" interfaces.
	// Mirrors websocket_agent_cross_protocol_routing.go Step 4a.
	if clientIPv6 != "" {
		clientSubnetIPv6 := w.getClientSubnetIPv6(clientIPv6)
		if clientSubnetIPv6 != "" {
			if err := w.ensureNamespaceReturnRouteIPv6(exitNamespace, clientSubnetIPv6, exitPeerIDInt, "wireguard"); err != nil {
				note("Failed to setup IPv6 namespace return route for %s in %s: %v (non-fatal)",
					clientSubnetIPv6, exitNamespace, err)
			}
		}
	}

	// Step 6b: Ensure MASQUERADE for client subnet on ALL interfaces.
	// Domain routing (ip rules at priority 750) can route client traffic through
	// overlay exit namespaces (e.g., domain_route_1 for streaming services).
	// Without a catch-all MASQUERADE, the overlay namespace receives packets with
	// the original client source IP (e.g., 10.100.110.x) but has no return route
	// for that subnet — responses get lost. MASQUERADE in the main namespace
	// rewrites the source to the veth IP before the packet enters the namespace,
	// ensuring the return path works correctly.
	if err := w.ensureVIPSubnetMasquerade(clientSubnet); err != nil {
		note("Failed to setup client subnet MASQUERADE: %v", err)
	}

	// Step 7: Ensure host has route for client subnet via WireGuard interface
	if err := w.ensureHostRouteForClient(clientInterface, clientSubnet); err != nil {
		note("Failed to setup host route for client: %v", err)
		// Non-fatal - might already be set up
	}

	// Verify v4 and v6 defaults in this table point to the same dev.
	w.assertOverlayDefaultsAligned(tableNum)

	executionTime := time.Since(startTime).Milliseconds()
	if len(warnings) > 0 {
		// The critical path (routing table + ip rule) is in place, so the
		// command did its core job -- but it did NOT do all of it, and the
		// result says so instead of looking clean.
		logger.Warning("Overlay client routing setup for client_peer=%d completed with %d incomplete step(s): %s",
			clientPeerIDInt, len(warnings), strings.Join(warnings, "; "))
	} else {
		logger.Info("Overlay client routing setup complete: client_peer=%d -> %s via table %d in %dms",
			clientPeerIDInt, exitNamespace, tableNum, executionTime)
	}

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"client_peer_id":    clientPeerIDInt,
			"exit_peer_id":      exitPeerIDInt,
			"exit_namespace":    exitNamespace,
			"client_wg_ip":      clientWGIP,
			"routing_table":     tableNum,
			"veth_gateway":      vethGatewayIP,
			"warnings":          warnings,
			"execution_time_ms": executionTime,
		},
	}
}

// getClientWireGuardIP retrieves the WireGuard / AmneziaWG IP assigned to a client peer.
func (w *WebSocketAgent) getClientWireGuardIP(interfaceName string, peerID int) (string, error) {
	// Variant-aware: tries wg, falls back to awg for AmneziaWG interfaces.
	output, err := wgShowInterface("", interfaceName, "allowed-ips")
	if err != nil {
		return "", fmt.Errorf("wg/awg show failed: %w", err)
	}

	// Parse output to find the client's IP
	// Format: "pubkey\tIP1/32,IP2/32..."
	// For now, we need to look up the peer's allowed_ips from the database
	// The Gateway should provide this in the command args

	// Fallback: Try to get from interface address pool
	// Each client typically gets an IP from the interface's address range
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			// Take first IPv4 allowed-ip for simplicity
			for _, ip := range strings.Split(parts[1], ",") {
				ip = strings.TrimSpace(ip)
				if strings.Contains(ip, ".") && !strings.HasPrefix(ip, "0.0.0.0") {
					// Remove /32 suffix if present for rule matching
					if idx := strings.Index(ip, "/"); idx != -1 {
						return ip[:idx], nil
					}
					return ip, nil
				}
			}
		}
	}

	return "", fmt.Errorf("could not determine client WG IP for peer %d on %s", peerID, interfaceName)
}

// getVethGatewayIP returns the namespace-side veth IP to use as gateway for routing.
// Priority order:
//  1. Read live namespace-side veth IP (ground truth from running system)
//  2. Read host-side veth IP and convert (+1 to get namespace side)
//  3. Use Gateway-allocated VethSubnet from overlay state (may be stale after restart)
//  4. Last resort: calculate from peer ID (may be wrong)
func (w *WebSocketAgent) getVethGatewayIP(exitPeerID int) (string, error) {
	return w.getExitVethGatewayIP("wireguard", exitPeerID)
}

// getExitVethGatewayIP is getVethGatewayIP for an exit of any protocol. The ids
// of OpenVPN and WireGuard exits overlap, so without the protocol the address of
// another exit could come back.
func (w *WebSocketAgent) getExitVethGatewayIP(exitProtocol string, exitPeerID int) (string, error) {
	veth0, veth1 := exitVethNames(exitProtocol, exitPeerID)

	// Step 1: Read the actual namespace-side veth IP directly from the namespace.
	// This is the most reliable source because it reflects the running system state,
	// regardless of what the DB or overlay state says.
	linkCmd := execCommand("ip", "link", "show", veth0) // #nosec G204
	linkOut, linkErr := linkCmd.Output()
	if linkErr == nil {
		for _, line := range strings.Split(string(linkOut), "\n") {
			if idx := strings.Index(line, "link-netns "); idx != -1 {
				nsName := strings.TrimSpace(line[idx+len("link-netns "):])
				nsCmd := execCommand("ip", "netns", "exec", nsName, "ip", "-4", "addr", "show", veth1) // #nosec G204
				nsOut, nsErr := nsCmd.Output()
				if nsErr == nil {
					for _, nsLine := range strings.Split(string(nsOut), "\n") {
						nsLine = strings.TrimSpace(nsLine)
						if strings.HasPrefix(nsLine, "inet ") {
							parts := strings.Fields(nsLine)
							if len(parts) >= 2 {
								nsIP := parts[1]
								if idx := strings.Index(nsIP, "/"); idx != -1 {
									nsIP = nsIP[:idx]
								}
								logger.Debug("getVethGatewayIP: Read namespace-side IP %s from %s in %s for peer %d", nsIP, veth1, nsName, exitPeerID)
								return nsIP, nil
							}
						}
					}
				}
				break
			}
		}
	}

	// Step 2: Fallback - read host-side veth IP and convert to namespace-side (+1)
	cmd := execCommand("ip", "addr", "show", veth0) // #nosec G204
	output, err := cmd.Output()
	if err == nil {
		for _, line := range strings.Split(string(output), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "inet ") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					ip := parts[1]
					if idx := strings.Index(ip, "/"); idx != -1 {
						ip = ip[:idx]
					}
					logger.Debug("getVethGatewayIP: Using host-side veth IP conversion for peer %d", exitPeerID)
					return w.hostToNamespaceIP(ip), nil
				}
			}
		}
	}

	if exitProtocol == "openvpn" {
		return "", fmt.Errorf("no address on %s", veth0)
	}

	// Step 3: Try overlay state (Gateway-allocated subnet). This is less reliable than
	// reading from the running namespace because the DB value may be stale after a
	// namespace rebuild with a different subnet allocation.
	if entry, ok := w.overlayState.GetNamespaceByPeerID(exitPeerID); ok && entry.VethSubnet != "" {
		_, nsIPWithMask, _, _ := parseSubnetToVethIPs(entry.VethSubnet)
		nsIP := strings.Split(nsIPWithMask, "/")[0]
		logger.Warning("getVethGatewayIP: Veth not found for peer %d, using state subnet %s (ns IP: %s) - may be stale", exitPeerID, entry.VethSubnet, nsIP)
		return nsIP, nil
	}

	// Step 4: Last resort - calculate (may be wrong!)
	logger.Warning("getVethGatewayIP: No veth interface and no state for peer %d, using calculation (may be incorrect!)", exitPeerID)
	_, nsIPWithMask, _, _ := CalculateVethSubnet(exitPeerID)
	nsIP := strings.Split(nsIPWithMask, "/")[0]
	return nsIP, nil
}

// hostToNamespaceIP converts host-side veth IP to namespace-side IP
// For any subnet size: host IP is networkAddr+1, namespace IP is networkAddr+2
// Example: 10.200.5.145 (host) -> 10.200.5.146 (namespace)
func (w *WebSocketAgent) hostToNamespaceIP(hostIP string) string {
	parts := strings.Split(hostIP, ".")
	if len(parts) != 4 {
		return hostIP // Can't convert, return as-is
	}
	// Host IP is always networkAddr+1, namespace IP is always networkAddr+2
	// So we just add 1 to the last octet
	lastOctet := 0
	_, _ = fmt.Sscanf(parts[3], "%d", &lastOctet)
	parts[3] = fmt.Sprintf("%d", lastOctet+1) // Convert hostIP (+1) to nsIP (+2)
	return strings.Join(parts, ".")
}

// getClientIPv6FromPeer extracts the IPv6 address from a WireGuard peer's allowed_ips.
// Matches the peer by its IPv4 address, then returns the IPv6 from the same peer.
// wg show output: "<pubkey>\t10.100.113.6/32\tfd43:43:45::6/128\n"
func (w *WebSocketAgent) getClientIPv6FromPeer(interfaceName string, clientIPv4 string) string {
	if interfaceName == "" || clientIPv4 == "" {
		return ""
	}
	// Strip CIDR from search IP
	searchIP := clientIPv4
	if idx := strings.Index(searchIP, "/"); idx != -1 {
		searchIP = searchIP[:idx]
	}

	// Variant-aware: tries wg, falls back to awg.
	out, err := wgShowInterface("", interfaceName, "allowed-ips")
	if err != nil {
		return ""
	}
	// Find the line that contains the client's IPv4 address
	for _, line := range strings.Split(string(out), "\n") {
		// Compare whole addresses: as a substring, 10.100.113.1 also matched
		// the line of 10.100.113.13 and returned that client's IPv6 address.
		fields := strings.FieldsFunc(line, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' })
		if !slices.ContainsFunc(fields, func(f string) bool {
			addr, _, _ := strings.Cut(f, "/")
			return addr == searchIP
		}) {
			continue
		}
		// This peer's line — extract IPv6 from it
		for _, f := range fields {
			if isIPv6(f) {
				if idx := strings.Index(f, "/"); idx != -1 {
					return f[:idx]
				}
				return f
			}
		}
	}
	return ""
}

// getClientSubnet extracts the /24 subnet from a client IPv4 address
// e.g., 10.100.113.2 -> 10.100.113.0/24
func (w *WebSocketAgent) getClientSubnet(clientIP string) string {
	// Remove any CIDR suffix first
	if idx := strings.Index(clientIP, "/"); idx != -1 {
		clientIP = clientIP[:idx]
	}
	parts := strings.Split(clientIP, ".")
	if len(parts) != 4 {
		return clientIP + "/24" // Fallback
	}
	return fmt.Sprintf("%s.%s.%s.0/24", parts[0], parts[1], parts[2])
}

// getClientSubnetIPv6 extracts the /64 subnet from a client IPv6 address
// e.g., fd43:43:45::6 -> fd43:43:45::/64
func (w *WebSocketAgent) getClientSubnetIPv6(clientIPv6 string) string {
	if clientIPv6 == "" {
		return ""
	}
	// Remove any CIDR suffix
	if idx := strings.Index(clientIPv6, "/"); idx != -1 {
		clientIPv6 = clientIPv6[:idx]
	}
	ip := net.ParseIP(clientIPv6)
	if ip == nil || ip.To4() != nil {
		return "" // Not a valid IPv6 address
	}
	// Apply /64 mask to get the network address
	mask := net.CIDRMask(64, 128)
	network := ip.Mask(mask)
	return network.String() + "/64"
}

// isIPv6 checks if an IP string (with or without CIDR) is IPv6
func isIPv6(ip string) bool {
	if idx := strings.Index(ip, "/"); idx != -1 {
		ip = ip[:idx]
	}
	return strings.Contains(ip, ":")
}

// netmaskToCIDR converts "169.0.0.0" + "255.128.0.0" to "169.0.0.0/9"
func netmaskToCIDR(ip, mask string) string {
	ipAddr := net.ParseIP(ip)
	maskAddr := net.ParseIP(mask)
	if ipAddr == nil || maskAddr == nil {
		return ""
	}
	maskBytes := maskAddr.To4()
	if maskBytes == nil {
		return ""
	}
	ones, _ := net.IPv4Mask(maskBytes[0], maskBytes[1], maskBytes[2], maskBytes[3]).Size()
	return fmt.Sprintf("%s/%d", ip, ones)
}

// determineIPFlag returns "-6" for IPv6 addresses or "-4" for IPv4.
// Used as argument to ip command: ip -6 route add ... or ip -4 route add ...
func determineIPFlag(addr string) string {
	if isIPv6(addr) {
		return "-6"
	}
	return "-4"
}

// firstFE80 extracts the first fe80:: link-local address (without prefix
// length) from `ip -6 addr show ... scope link` output.
func firstFE80(out string) string {
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "inet6 fe80") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				addr := fields[1]
				if idx := strings.Index(addr, "/"); idx != -1 {
					addr = addr[:idx]
				}
				return addr
			}
		}
	}
	return ""
}

// getVethLinkLocalIPv6 reads — and if missing, deterministically assigns — the
// link-local IPv6 of a veth's HOST side.
//
// Root cause this guards: the veth setup runs `ip addr flush dev <veth>`,
// which also removes the kernel auto-generated fe80::; the kernel does NOT
// regenerate a link-local on an already-up interface. Without a link-local
// the consumers (overlay_startup Step 6a, cross-protocol, ipsec overlay)
// deliberately omit the IPv6 default + namespace return route ("v6 flushed"
// sinkhole), silently killing IPv6 for every shielded client on that exit.
//
// Ensuring it here (not only at veth-creation time) makes BOTH the cold
// namespace rebuild after a reboot AND the runtime routing re-sync reliably
// get a usable gateway. Idempotent (the add is a no-op if already present).
func getVethLinkLocalIPv6(ifaceName string) string {
	out, err := execCommand("ip", "-6", "addr", "show", "dev", ifaceName, "scope", "link").CombinedOutput()
	if err != nil {
		return ""
	}
	if ll := firstFE80(string(out)); ll != "" {
		return ll
	}
	// No link-local (stripped by `ip addr flush`) — assign a deterministic
	// one. fe80::1 is unambiguous: each veth pair is its own L2 link.
	_ = execCommand("ip", "-6", "addr", "add", "fe80::1/64", "dev", ifaceName, "scope", "link", "nodad").Run()
	out, err = execCommand("ip", "-6", "addr", "show", "dev", ifaceName, "scope", "link").CombinedOutput()
	if err != nil {
		return ""
	}
	return firstFE80(string(out))
}

// getNamespaceVethLinkLocalIPv6ForExit reads the link-local of the namespace-side
// veth in its namespace. The link-local is needed as gateway for IPv6 routing
// through the veth pair. Device names are protocol-aware (exitVethNames): a
// WireGuard exit uses v0-<id>/v1-<id>, an OpenVPN exit uses v0-ovpn-<id>/v1-ovpn-<id>.
func getNamespaceVethLinkLocalIPv6ForExit(exitProtocol string, exitPeerID int) string {
	hostVeth, veth1 := exitVethNames(exitProtocol, exitPeerID)
	// v1 is in the namespace — we need to find which namespace
	// Read link-local from the host perspective (the kernel knows it via the veth link)
	out, err := execCommand("ip", "-6", "addr", "show", "dev", hostVeth, "scope", "link").CombinedOutput()
	if err != nil {
		return ""
	}
	// We need the PEER's link-local, not our own. Read from the namespace.
	// Find the namespace for this veth
	linkOut, _ := execCommand("ip", "link", "show", hostVeth).CombinedOutput()
	nsName := ""
	for _, line := range strings.Split(string(linkOut), "\n") {
		if idx := strings.Index(line, "link-netns "); idx != -1 {
			nsName = strings.TrimSpace(line[idx+len("link-netns "):])
			break
		}
	}
	if nsName == "" {
		// Fallback: try reading our own link-local (the peer's will be different but same subnet)
		_ = out
		return ""
	}
	return getNamespaceVethLinkLocalIPv6(nsName, veth1)
}

// getNamespaceVethLinkLocalIPv6 reads — and if missing, deterministically
// assigns — the link-local IPv6 of a veth's NAMESPACE side. Same root cause
// and reasoning as getVethLinkLocalIPv6 (the per-side `ip addr flush` strips
// the kernel fe80::). Idempotent. Also covers getNamespaceVethLinkLocalIPv6-
// ForExit, which delegates here.
func getNamespaceVethLinkLocalIPv6(namespace, ifaceName string) string {
	read := func() string {
		out, err := execCommand("ip", "netns", "exec", namespace,
			"ip", "-6", "addr", "show", "dev", ifaceName, "scope", "link").CombinedOutput()
		if err != nil {
			return ""
		}
		return firstFE80(string(out))
	}
	if ll := read(); ll != "" {
		return ll
	}
	// fe80::2 on the namespace side (distinct from the host side's fe80::1).
	_ = execCommand("ip", "netns", "exec", namespace,
		"ip", "-6", "addr", "add", "fe80::2/64", "dev", ifaceName, "scope", "link", "nodad").Run()
	return read()
}

// ensureNamespaceReturnRoute adds routes in the namespace for return traffic to the client subnet
// Also adds DNS network routes so DNS queries go back to host instead of through VPN exit
func (w *WebSocketAgent) ensureNamespaceReturnRoute(namespace, clientSubnet, vethGatewayIP string) error {
	// Verify namespace exists before adding routes
	nsListCmd := execCommand("ip", "netns", "list")
	nsListOutput, nsListErr := nsListCmd.Output()
	if nsListErr != nil {
		return fmt.Errorf("failed to list network namespaces: %v", nsListErr)
	}
	if !strings.Contains(string(nsListOutput), namespace) {
		return fmt.Errorf("namespace %s does not exist, cannot add return routes", namespace)
	}

	// Calculate host-side veth IP from namespace-side gateway IP
	// vethGatewayIP is .2 (namespace side), we need .1 (host side) as the gateway for return traffic
	hostSideIP := w.namespaceToHostIP(vethGatewayIP)

	// Collect all subnets that need routes back to host
	subnetsToRoute := []string{clientSubnet}

	// Add DNS networks to the list
	dnsNetworks := w.GetDNSNetworks()
	subnetsToRoute = append(subnetsToRoute, dnsNetworks...)

	// Add routes for each subnet. Every route is attempted -- one failure must
	// not skip the rest -- but the failures are RETURNED, not just logged:
	// without its return route a client's replies never come back, and a nil
	// error here told the caller the return path was complete.
	var failures []string
	for _, subnet := range subnetsToRoute {
		if err := w.addSingleNamespaceRoute(namespace, subnet, hostSideIP); err != nil {
			logger.Warning("Failed to add route for %s in namespace %s: %v", subnet, namespace, err)
			failures = append(failures, fmt.Sprintf("%s: %v", subnet, err))
		}
	}

	if len(failures) > 0 {
		return fmt.Errorf("namespace %s: %d of %d return routes not installed: %s",
			namespace, len(failures), len(subnetsToRoute), strings.Join(failures, "; "))
	}
	return nil
}

// addSingleNamespaceRoute adds a single route in the namespace.
// Detects IPv4 vs IPv6 and uses the appropriate ip command.
func (w *WebSocketAgent) addSingleNamespaceRoute(namespace, subnet, hostSideIP string) error {
	// Determine IP family
	ipCmd := "ip"
	if isIPv6(subnet) {
		ipCmd = "ip -6"
	}

	// Check if route already exists
	checkCmd := execCommand("ip", "netns", "exec", namespace,
		"ip", determineIPFlag(subnet), "route", "show", subnet) // #nosec G204
	output, _ := checkCmd.Output()
	if strings.Contains(string(output), subnet) && strings.Contains(string(output), "via") {
		logger.Debug("Route for %s already exists in namespace %s (family: %s)", subnet, namespace, ipCmd)
		return nil
	}

	// Add route: subnet via hostSideIP
	addCmd := execCommand("ip", "netns", "exec", namespace,
		"ip", determineIPFlag(subnet), "route", "add", subnet, "via", hostSideIP) // #nosec G204
	if _, err := addCmd.CombinedOutput(); err != nil {
		// Try replace if add fails (route might exist with wrong gateway)
		replaceCmd := execCommand("ip", "netns", "exec", namespace,
			"ip", determineIPFlag(subnet), "route", "replace", subnet, "via", hostSideIP) // #nosec G204
		if output2, err2 := replaceCmd.CombinedOutput(); err2 != nil {
			return fmt.Errorf("failed to add/replace route: %v (%s)", err2, string(output2))
		}
		logger.Info("Replaced route in namespace %s: %s via %s", namespace, subnet, hostSideIP)
		return nil
	}

	logger.Info("Added route in namespace %s: %s via %s", namespace, subnet, hostSideIP)
	return nil
}

// ReconcileOVNIPv6ReturnRoutes is a startup-side backstop for Step 4a in
// cross_protocol_routing.go. The per-client logic only runs when the gateway
// emits a routing command, so already-connected OpenVPN clients at agent
// boot are missed. This iterates every v0-<peerID> veth on the host, finds
// its peer namespace, and ensures every OpenVPN-tunnel /64 prefix has a
// return route in that namespace. Idempotent: existing routes are skipped.
func (w *WebSocketAgent) ReconcileOVNIPv6ReturnRoutes() {
	prefixes := w.discoverOpenVPNTunIPv6Prefixes()
	if len(prefixes) == 0 {
		logger.Debug("OVN IPv6 reconciliation: no OpenVPN tun interfaces with global IPv6 found")
		return
	}

	out, err := execCommand("ip", "-br", "link").Output()
	if err != nil {
		logger.Warning("OVN IPv6 reconciliation: failed to list links: %v", err)
		return
	}

	added, skipped, errors := 0, 0, 0
	vethRe := regexp.MustCompile(`^v0-(\d+)@`)
	for _, line := range strings.Split(string(out), "\n") {
		m := vethRe.FindStringSubmatch(strings.TrimSpace(line))
		if len(m) != 2 {
			continue
		}
		peerID, _ := strconv.Atoi(m[1])

		linkOut, err := execCommand("ip", "link", "show", fmt.Sprintf("v0-%d", peerID)).CombinedOutput()
		if err != nil {
			continue
		}
		var nsName string
		for _, l := range strings.Split(string(linkOut), "\n") {
			if idx := strings.Index(l, "link-netns "); idx != -1 {
				nsName = strings.TrimSpace(l[idx+len("link-netns "):])
				break
			}
		}
		if nsName == "" {
			continue
		}

		for _, prefix := range prefixes {
			if err := w.ensureNamespaceReturnRouteIPv6(nsName, prefix, peerID, "wireguard"); err != nil {
				errors++
				logger.Debug("Reconcile %s in %s: %v", prefix, nsName, err)
			} else {
				added++
			}
		}
		_ = skipped
	}

	logger.Info("OVN IPv6 reconciliation complete: %d prefix×namespace pairs ensured, %d errors", added, errors)
}

// discoverOpenVPNTunIPv6Prefixes lists /64 prefixes of currently-up tun*
// interfaces with a global-scope IPv6 address. These correspond to
// OpenVPN-server interfaces that allocate IPv6 to clients from a pool.
func (w *WebSocketAgent) discoverOpenVPNTunIPv6Prefixes() []string {
	out, err := execCommand("ip", "-6", "-br", "addr", "show").Output()
	if err != nil {
		return nil
	}
	seen := make(map[string]struct{})
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		ifName := strings.SplitN(fields[0], "@", 2)[0]
		if !strings.HasPrefix(ifName, "tun") {
			continue
		}
		for _, addr := range fields[2:] {
			if !strings.Contains(addr, ":") {
				continue
			}
			ipPart := strings.SplitN(addr, "/", 2)[0]
			ip := net.ParseIP(ipPart)
			if ip == nil || ip.IsLinkLocalUnicast() || ip.IsLoopback() {
				continue
			}
			mask := net.CIDRMask(64, 128)
			prefix := ip.Mask(mask).String() + "/64"
			seen[prefix] = struct{}{}
		}
	}
	out6 := make([]string, 0, len(seen))
	for p := range seen {
		out6 = append(out6, p)
	}
	return out6
}

// ensureNamespaceReturnRouteIPv6 adds the IPv6 return route inside an exit
// namespace for the client's IPv6 /64 subnet, pointing back through the veth
// pair to the host.
//
// Mirrors ensureNamespaceReturnRoute (IPv4) but uses link-local next-hop +
// explicit dev specifier — IPv6 next-hops on link-local addresses require
// the dev or the kernel cannot route them.
//
// Without this route the namespace sends de-MASQUERADE'd reply packets out
// its WG default route (e.g., AT-VIE-MV-102) instead of back through the
// veth — looping to the upstream provider where they're dropped, leaving
// the client with no IPv6 reply traffic.
func (w *WebSocketAgent) ensureNamespaceReturnRouteIPv6(namespace, clientSubnetIPv6 string, exitPeerID int, exitProtocol string) error {
	if clientSubnetIPv6 == "" {
		return nil
	}

	nsListCmd := execCommand("ip", "netns", "list")
	nsListOutput, nsListErr := nsListCmd.Output()
	if nsListErr != nil {
		return fmt.Errorf("failed to list network namespaces: %v", nsListErr)
	}
	if !strings.Contains(string(nsListOutput), namespace) {
		return fmt.Errorf("namespace %s does not exist, cannot add IPv6 return route", namespace)
	}

	hostVeth, nsVeth := exitVethNames(exitProtocol, exitPeerID)

	// The nexthop MUST be the deterministic fe80::1, NOT "whatever link-local
	// the host veth happens to carry right now".
	//
	// Every overlay veth pair is its own L2 link, so the agent deliberately puts
	// fe80::1 (nodad) on the host side. But while the namespace is being built
	// the kernel's auto-generated EUI-64 link-local can still be present, and
	// getVethLinkLocalIPv6() returns the FIRST address it finds -- often that
	// EUI-64 one. The return route is then pinned to an address that later
	// disappears: the neighbour entry goes INCOMPLETE and EVERY IPv6 reply to
	// the shielded client is silently dropped ("no IPv6" while IPv4 works).
	// Observed 2026-07-12 on ns-AT-VIE-MV-102 and ns-BE-BRU-MV-102.
	//
	// Pinning fe80::1 makes the nexthop deterministic and reboot-stable. Safe
	// for every namespace: the host side of an overlay veth always carries it.
	const hostLL = "fe80::1"
	_ = execCommand("ip", "-6", "addr", "add", hostLL+"/64", "dev", hostVeth,
		"scope", "link", "nodad").Run() // no-op when already assigned

	// Skip ONLY when the route already points at the CORRECT nexthop. The old
	// check merely asked "does any route exist?" -- so a route carrying a stale
	// or unreachable nexthop was never corrected, not even across agent restarts
	// or a reboot. Checking the nexthop makes this self-healing.
	checkCmd := execCommand("ip", "netns", "exec", namespace,
		"ip", "-6", "route", "show", clientSubnetIPv6)
	output, _ := checkCmd.Output()
	if strings.Contains(string(output), "via "+hostLL) && strings.Contains(string(output), nsVeth) {
		logger.Debug("IPv6 return route for %s already correct in namespace %s", clientSubnetIPv6, namespace)
		return nil
	}

	// `replace` rather than `add`: a route with the wrong nexthop may already be
	// there, and that is exactly the case we must repair.
	replaceCmd := execCommand("ip", "netns", "exec", namespace,
		"ip", "-6", "route", "replace", clientSubnetIPv6, "via", hostLL, "dev", nsVeth)
	if out, err := replaceCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to set IPv6 return route: %v (%s)", err, string(out))
	}

	logger.Info("Set IPv6 return route in namespace %s: %s via %s dev %s",
		namespace, clientSubnetIPv6, hostLL, nsVeth)
	return nil
}

// namespaceToHostIP converts namespace-side veth IP to host-side IP
// For /28 subnets: namespace IP is networkAddr+2, host IP is networkAddr+1
// Examples: 10.200.130.34 -> 10.200.130.33, 10.200.220.130 -> 10.200.220.129
func (w *WebSocketAgent) namespaceToHostIP(nsIP string) string {
	parts := strings.Split(nsIP, ".")
	if len(parts) != 4 {
		return nsIP
	}
	lastOctet := 0
	_, _ = fmt.Sscanf(parts[3], "%d", &lastOctet)
	// Namespace IP is always networkAddr+2, host IP is networkAddr+1
	// So we subtract 1 from namespace IP to get host IP
	if lastOctet > 0 {
		parts[3] = fmt.Sprintf("%d", lastOctet-1)
	}
	return strings.Join(parts, ".")
}

// ensureHostRouteForClient ensures the host has a route for the client subnet via the WireGuard interface
// This is needed so return traffic from the namespace can reach the client
func (w *WebSocketAgent) ensureHostRouteForClient(wgInterface, clientSubnet string) error {
	// Check if route already exists
	checkCmd := execCommand("ip", "route", "show", clientSubnet, "dev", wgInterface) // #nosec G204
	output, _ := checkCmd.Output()
	if strings.TrimSpace(string(output)) != "" {
		logger.Debug("Host route for %s via %s already exists", clientSubnet, wgInterface)
		return nil
	}

	// Add route
	addCmd := execCommand("ip", "route", "add", clientSubnet, "dev", wgInterface) // #nosec G204
	if output, err := addCmd.CombinedOutput(); err != nil {
		// Try replace if add fails
		replaceCmd := execCommand("ip", "route", "replace", clientSubnet, "dev", wgInterface) // #nosec G204
		if output2, err2 := replaceCmd.CombinedOutput(); err2 != nil {
			return fmt.Errorf("failed to add host route: %w (%s), replace also failed: %v (%s)",
				err, string(output), err2, string(output2))
		}
	}

	logger.Info("Added host route: %s dev %s", clientSubnet, wgInterface)
	return nil
}

// setupClientRoutingTable creates/updates a routing table for client traffic.
//
// v0.8.2.1 model (unified across WG/IPSec/OpenVPN shielded clients):
//
//	veth subnet  →  pinned DNS /32 routes  →  default via VPN exit
//
// The table contains ONLY:
//  1. The veth subnet so the exit gateway IP is reachable.
//  2. /32 routes for each pushed-DNS server, with the egress dev resolved
//     from the host's main table. DNS must always reach the local resolver
//     regardless of the per-client Bypass list — without this, an empty
//     Bypass would send DNS queries out the exit namespace, where the
//     gateway DNS IP is unreachable, and the client would have no working
//     name resolution (= "internet dead").
//  3. The default route via the exit veth.
//
// Internal subnet reachability beyond DNS is NOT auto-injected. Admins must
// configure Bypass entries on the connection — those create priority-500
// `from <client> to <subnet> lookup 50` rules that consult the shared
// bypass routing table 50 (populated with local main-table routes by
// ensureBypassRoutingTable).
//
// This was a behavioural change in v0.8.2.1: prior versions auto-copied
// every directly-connected route from main into the per-client table,
// silently making internal LANs reachable for shielded clients regardless
// of intent. OpenVPN already worked the new way; WG/IPSec are aligned now.
func (w *WebSocketAgent) setupClientRoutingTable(tableNum int, gatewayIP string, exitPeerID int, pinnedDNS []string) error {
	tableName := fmt.Sprintf("overlay_client_%d", tableNum)

	// Ensure routing table is defined in /etc/iproute2/rt_tables
	w.ensureRoutingTableDefined(tableNum, tableName)

	veth0 := fmt.Sprintf("v0-%d", exitPeerID)
	table := strconv.Itoa(tableNum)

	// Validate veth interface exists and is UP before configuring routes.
	// If veth is DOWN or missing, routing through it will fail and traffic
	// could leak to the host's default route (eth0).
	linkCmd := execCommand("ip", "link", "show", veth0)
	linkOutput, linkErr := linkCmd.CombinedOutput()
	if linkErr != nil {
		return fmt.Errorf("veth interface %s does not exist (overlay namespace may not be ready): %v", veth0, linkErr)
	}
	if !strings.Contains(string(linkOutput), "state UP") && !strings.Contains(string(linkOutput), "state UNKNOWN") {
		return fmt.Errorf("veth interface %s is not UP (state: %s), refusing to set up routing to prevent traffic leak", veth0, strings.TrimSpace(string(linkOutput)))
	}

	// Calculate veth subnet from gateway IP (e.g., X.X.85.1 -> X.X.85.0/30)
	vethSubnet := w.calculateVethSubnet(gatewayIP)

	// Flush existing routes in the table
	flushCmd := execCommand("ip", "route", "flush", "table", table) // #nosec G204
	_ = flushCmd.Run()                                              // Ignore errors - table might be empty

	// Step 1: Add route to veth subnet (required for gateway to be reachable)
	subnetCmd := execCommand("ip", "route", "add", vethSubnet,
		"dev", veth0, "table", table) // #nosec G204
	if output, err := subnetCmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to add veth subnet route: %v (%s)", err, string(output))
	}

	// Step 2: DNS for the shielded client. The configured DNS server (the gateway
	// host's dnsmasq, e.g. 10.100.10.150) is reached centrally: clean up any stale
	// DNAT, then pin the pushed DNS server IP as a /32 route via its main-table
	// egress device (the s2s/backhaul to the gateway) so the query reaches the
	// central dnsmasq instead of following the default into the exit namespace.
	// The DNS-response RETURN path on the gateway host is the counterpart and is
	// handled by ensureVPNSubnetRoutesInTable100 (table 100 must carry a route to
	// this client's subnet, or dnsmasq's reply falls to the LAN default).
	w.cleanupCrossAgentDNSDNAT(pinnedDNS)
	w.pinPushedDNSRoutes(table, pinnedDNS)

	// Step 3: Add default route via veth gateway (must be AFTER the DNS pins
	// so the more-specific /32 wins on longest-prefix match).
	routeCmd := execCommand("ip", "route", "add", "default",
		"via", gatewayIP, "dev", veth0, "table", table) // #nosec G204
	if output, err := routeCmd.CombinedOutput(); err != nil {
		// Try replace if add fails (route might exist)
		replaceCmd := execCommand("ip", "route", "replace", "default",
			"via", gatewayIP, "dev", veth0, "table", table) // #nosec G204
		if output2, err2 := replaceCmd.CombinedOutput(); err2 != nil {
			return fmt.Errorf("add route failed: %v (%s), replace also failed: %v (%s)",
				err, string(output), err2, string(output2))
		}
	}

	logger.Debug("Setup routing table %d with default via %s dev %s (subnet %s, %d DNS pins)",
		tableNum, gatewayIP, veth0, vethSubnet, len(pinnedDNS))
	return nil
}

// parsePinnedDNS extracts a DNS-IP list from a setup-command arg. Accepts:
//   - []interface{} of strings (typical JSON unmarshal shape from the gateway)
//   - []string (paranoia path if the upstream caller already converted)
//   - string (comma- or space-separated)
//   - nil / unknown shape → empty list (DNS pinning silently skipped)
//
// Returns IPs as plain strings without /32 or /128 suffixes; pinPushedDNSRoutes
// re-adds the right host-mask depending on family.
func parsePinnedDNS(raw interface{}) []string {
	if raw == nil {
		return nil
	}
	collect := func(s string) []string {
		var out []string
		for _, p := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			if idx := strings.Index(p, "/"); idx != -1 {
				p = p[:idx]
			}
			out = append(out, p)
		}
		return out
	}
	switch v := raw.(type) {
	case []interface{}:
		var out []string
		for _, item := range v {
			if s, ok := item.(string); ok {
				out = append(out, collect(s)...)
			}
		}
		return out
	case []string:
		var out []string
		for _, s := range v {
			out = append(out, collect(s)...)
		}
		return out
	case string:
		return collect(v)
	}
	return nil
}

// ensureCrossAgentDNSDNAT installs PREROUTING DNAT rules for pushed DNS
// server IPs that don't live on this agent. The default DNS-pin path
// (pinPushedDNSRoutes below) works only when the DNS IP is local to the
// host — e.g. 10.100.10.150 IS a local IP on privycs-dev so a
// `10.100.10.150 dev lo scope link` pin keeps DNS queries on-box. On a
// twin-clone agent (host-b) the same IP routes via `eth0` toward
// the public internet, where a RFC1918 destination drops at the first
// hop. The DNAT shortcut catches dst=<dnsIP> port 53 on PREROUTING and
// rewrites it to 127.0.0.1:53 so the agent's local dnsmasq answers
// regardless of which host the operator picked as the DNS server in
// the interface config.
//
// Locality probe via `ip route get`: if the result starts with
// "local " the host owns the IP and DNAT is unnecessary. Otherwise
// the rule is installed for both UDP and TCP/53 (DNS over TCP needed
// for responses >512 B or zone transfers). Idempotent.
//
// This is the cross-agent counterpart of the existing per-veth
// REDIRECT-to-5353 path (overlay_startup.go / ovpn_overlay_health_
// recovery.go) which catches outbound DNS leaving the exit namespace —
// here we instead catch the inbound DNS *before* it would leave the
// agent at all.
// cleanupCrossAgentDNSDNAT is the deprecated-helper-replacement for
// ensureCrossAgentDNSDNAT below. The DNAT-to-127.0.0.1:53 design assumed
// every agent has a local dnsmasq listening on lo — false (only the
// gateway host runs dnsmasq). The new architecture routes DNS through
// the eth1 backhaul to the gateway's dnsmasq via pinPushedDNSRoutes
// (with via-token preservation + POSTROUTING MASQ). This function only
// REMOVES any stale PREROUTING DNAT / REDIRECT rules left over from the
// previous design, so they don't continue silently dropping traffic.
// Idempotent: missing rules are a no-op.
func (w *WebSocketAgent) cleanupCrossAgentDNSDNAT(dnsIPs []string) {
	for _, raw := range dnsIPs {
		ip := strings.TrimSpace(raw)
		if ip == "" {
			continue
		}
		if idx := strings.Index(ip, "/"); idx != -1 {
			ip = ip[:idx]
		}
		isV6 := strings.Contains(ip, ":")
		ipt := "iptables"
		if isV6 {
			ipt = "ip6tables"
		}
		for _, proto := range []string{"udp", "tcp"} {
			// Drop legacy DNAT-to-127.0.0.1:53 rule. The -D form silently
			// returns non-zero when the rule doesn't exist — that's the
			// idempotent case, so we don't log errors.
			_ = execCommand(ipt, "-t", "nat", "-D", "PREROUTING",
				"-d", ip, "-p", proto, "--dport", "53",
				"-j", "DNAT", "--to-destination", "127.0.0.1:53").Run() // #nosec G204
			// Drop legacy REDIRECT-to-port-53 rule.
			_ = execCommand(ipt, "-t", "nat", "-D", "PREROUTING",
				"-d", ip, "-p", proto, "--dport", "53",
				"-j", "REDIRECT", "--to-port", "53").Run() // #nosec G204
			// Drop the REDIRECT-to-local-resolver rules a prior build's
			// ensureLocalDNSRedirect installed (--to-ports 53/5353); the option
			// spelling differs from the legacy --to-port above so it needs its
			// own delete. Idempotent (-D no-ops when absent).
			for _, port := range []string{"53", "5353"} {
				_ = execCommand(ipt, "-t", "nat", "-D", "PREROUTING",
					"-d", ip, "-p", proto, "--dport", "53",
					"-j", "REDIRECT", "--to-ports", port).Run() // #nosec G204
			}
		}
		logger.Info("cleanupCrossAgentDNSDNAT: removed any stale %s PREROUTING DNAT/REDIRECT for %s (now using backhaul-pin via pinPushedDNSRoutes)", ipt, ip)
	}
}

// ensureCrossAgentDNSDNAT is the kept-name legacy entry-point for
// `ipsec_commands.go` and any other caller that may still reference it.
// All it does now is forward to the cleanup helper. The DNAT-installation
// code has been removed wholesale — see cleanupCrossAgentDNSDNAT docstring
// for why.
func (w *WebSocketAgent) ensureCrossAgentDNSDNAT(dnsIPs []string) {
	w.cleanupCrossAgentDNSDNAT(dnsIPs)
}

// pinPushedDNSRoutes installs /32 (IPv4) or /128 (IPv6) host routes for each
// pushed DNS server IP into the per-client routing table. The egress device
// is resolved from the host's main routing table — whichever local interface
// owns the route to that DNS IP. Idempotent: replace-on-conflict.
//
// Why this exists: the per-client overlay_client_<id> table contains only a
// default route to the exit namespace. Without these /32 pins, a DNS query
// from the client to the gateway's DNS IP (e.g., 10.100.10.150) would
// follow the default → into the exit namespace → out the public exit IP →
// fail (the gateway's internal DNS IP is unreachable from a third-party
// VPN provider's egress). The /32 pin keeps DNS traffic local-side while
// everything else continues to flow out the exit.
func (w *WebSocketAgent) pinPushedDNSRoutes(table string, dnsIPs []string) {
	for _, raw := range dnsIPs {
		ip := strings.TrimSpace(raw)
		if ip == "" {
			continue
		}
		// Strip any accidental CIDR suffix from caller — we always pin
		// as a host route.
		if idx := strings.Index(ip, "/"); idx != -1 {
			ip = ip[:idx]
		}
		isV6 := strings.Contains(ip, ":")
		hostCIDR := ip + "/32"
		family := []string{}
		if isV6 {
			hostCIDR = ip + "/128"
			family = []string{"-6"}
		}

		// Resolve the egress dev for this DNS IP from the main table.
		// `ip route get` gives the live routing decision; we capture the
		// `dev <name>` token. If lookup fails the DNS IP isn't reachable
		// from the host at all and pinning would be meaningless.
		getArgs := append([]string{}, family...)
		getArgs = append(getArgs, "route", "get", ip)
		getCmd := execCommand("ip", getArgs...) // #nosec G204
		getOut, err := getCmd.Output()
		if err != nil {
			logger.Warning("pinPushedDNSRoutes: cannot resolve egress dev for %s in main table: %v — skipping", ip, err)
			continue
		}
		// Walk tokens and take the value after "dev" AND "via". The next-hop
		// (`via X.X.X.X`) is critical for the L3-routed case where the DNS
		// server IP isn't on the same L2 segment as the local egress dev.
		// Example on the twin host: main table holds
		//   10.100.10.0/24 via 10.100.11.254 dev eth1
		// `ip route get 10.100.10.150` then returns
		//   10.100.10.150 via 10.100.11.254 dev eth1 src ...
		// Pinning only `dev eth1` (without the `via`) writes a scope-link
		// route which the kernel interprets as "10.100.10.150 is on the
		// same L2 segment as eth1" → kernel ARPs for it on eth1 → resolves
		// to nothing → DNS query silently drops. Preserving the `via`
		// keeps the next-hop semantics intact and the pin actually delivers.
		// For the same-host case (10.100.10.150 on lo on privycs-dev), the
		// `ip route get` output is `local 10.100.10.150 dev lo src ...` with
		// no `via` — and `dev lo` alone is correct, no next-hop needed.
		toks := strings.Fields(string(getOut))
		dev := ""
		via := ""
		for i, tok := range toks {
			if tok == "dev" && i+1 < len(toks) && dev == "" {
				dev = toks[i+1]
			}
			if tok == "via" && i+1 < len(toks) && via == "" {
				via = toks[i+1]
			}
		}
		if dev == "" {
			logger.Warning("pinPushedDNSRoutes: no dev in `ip route get %s` output (%q) — skipping", ip, strings.TrimSpace(string(getOut)))
			continue
		}

		// Refuse to pin via a veth that belongs to an overlay namespace —
		// that would create a routing loop where the DNS query bounces
		// into the exit namespace it was meant to skip.
		if strings.HasPrefix(dev, "v0-") || strings.HasPrefix(dev, "v1-") {
			logger.Warning("pinPushedDNSRoutes: refusing to pin %s via overlay veth %s — DNS would loop", hostCIDR, dev)
			continue
		}

		// Install the /32 route into the per-client table. Use `replace`
		// so the call is idempotent across re-setup (no add-then-fail).
		// When `via` was captured, include it so the kernel sends to the
		// proper next-hop instead of treating dev as a scope-link segment.
		addArgs := append([]string{}, family...)
		addArgs = append(addArgs, "route", "replace", hostCIDR)
		if via != "" {
			addArgs = append(addArgs, "via", via)
		}
		addArgs = append(addArgs, "dev", dev, "table", table)
		addCmd := execCommand("ip", addArgs...) // #nosec G204
		if output, err := addCmd.CombinedOutput(); err != nil {
			logger.Warning("pinPushedDNSRoutes: replace %s%s dev %s table %s failed: %v (%s)",
				hostCIDR, viaTraceFragment(via), dev, table, err, string(output))
			continue
		}
		logger.Info("pinPushedDNSRoutes: pinned %s%s dev %s in table %s", hostCIDR, viaTraceFragment(via), dev, table)

		// Companion MASQUERADE on the backhaul egress interface. Without
		// this, the query egresses with src=<VIP-pool-IP> (e.g. 10.101.126.x)
		// which the receiving host (privycs-dev) has no return route for —
		// the response gets dropped. Source-NAT-rewriting on the way out
		// makes the receiver see the twin host's own interface IP, which it
		// already knows how to route back to. Conntrack does the
		// reverse-translation on the response. Idempotent (-C check).
		// Scoped tightly: only traffic destined to THIS DNS IP, on the
		// backhaul interface, gets masqueraded. No catch-all NAT exposure.
		ipt := "iptables"
		if isV6 {
			ipt = "ip6tables"
		}
		checkMasq := execCommand(ipt, "-t", "nat", "-C", "POSTROUTING",
			"-d", ip, "-o", dev, "-j", "MASQUERADE") // #nosec G204
		if checkMasq.Run() == nil {
			logger.Info("pinPushedDNSRoutes: %s POSTROUTING MASQ -d %s -o %s already present", ipt, ip, dev)
		} else {
			addMasq := execAppendOnce(ipt, "-t", "nat", "-A", "POSTROUTING",
				"-d", ip, "-o", dev, "-j", "MASQUERADE") // #nosec G204
			if output, err := addMasq.CombinedOutput(); err != nil {
				logger.Warning("pinPushedDNSRoutes: %s -A POSTROUTING MASQ failed for %s/%s: %v (%s)",
					ipt, ip, dev, err, string(output))
			} else {
				logger.Info("pinPushedDNSRoutes: installed %s POSTROUTING MASQ -d %s -o %s (return-path SNAT for VIP-pool DNS queries)",
					ipt, ip, dev)
			}
		}
	}
}

// viaTraceFragment formats the next-hop token for a log message, returning
// " via X.X.X.X" when via is non-empty and the empty string otherwise.
// Keeps the pinPushedDNSRoutes log lines readable for both same-link and
// next-hop-routed cases.
func viaTraceFragment(via string) string {
	if via == "" {
		return ""
	}
	return " via " + via
}

// calculateVethSubnet calculates the veth subnet from a gateway IP using global config
// Uses overlayNetConfig.VethPrefixLength instead of hardcoded value
// e.g., with /28: X.X.85.1 -> X.X.80.0/28, with /30: X.X.85.1 -> X.X.84.0/30
func (w *WebSocketAgent) calculateVethSubnet(gatewayIP string) string {
	// Get prefix length from global config
	_, prefixLength := GetOverlayNetworkConfig()
	if prefixLength == 0 {
		prefixLength = 28 // Default to /28 if not configured
	}

	parts := strings.Split(gatewayIP, ".")
	if len(parts) != 4 {
		return fmt.Sprintf("%s/%d", gatewayIP, prefixLength)
	}

	lastOctet := 0
	_, _ = fmt.Sscanf(parts[3], "%d", &lastOctet)

	// Calculate network alignment based on prefix length
	// /28 = 16 addresses, align to multiples of 16
	// /30 = 4 addresses, align to multiples of 4
	hostsPerSubnet := 1 << (32 - prefixLength) // 2^(32-prefix)
	networkOctet := (lastOctet / hostsPerSubnet) * hostsPerSubnet

	return fmt.Sprintf("%s.%s.%s.%d/%d", parts[0], parts[1], parts[2], networkOctet, prefixLength)
}

// ensureRoutingTableDefined adds entry to /etc/iproute2/rt_tables if not present
// Creates the directory and file if they don't exist (uses sudo for all operations)
func (w *WebSocketAgent) ensureRoutingTableDefined(tableNum int, tableName string) {
	rtTablesPath := "/etc/iproute2/rt_tables"
	rtTablesDir := "/etc/iproute2"
	entry := fmt.Sprintf("%d %s", tableNum, tableName)

	// Ensure directory exists (using sudo test for permission-safe check)
	checkDirCmd := execCommand("test", "-d", rtTablesDir) // #nosec G204
	if checkDirCmd.Run() != nil {
		mkdirCmd := execCommand("mkdir", "-p", rtTablesDir) // #nosec G204
		if err := mkdirCmd.Run(); err != nil {
			logger.Warning("Failed to create iproute2 directory: %v", err)
			return
		}
		logger.Info("Created directory %s", rtTablesDir)
	}

	// Validate tableName to prevent shell injection
	if err := validateShellIdentifier(tableName); err != nil {
		logger.Warning("Invalid routing table name: %v", err)
		return
	}

	// Ensure file exists with default entries (using sudo test)
	checkFileCmd := execCommand("test", "-f", rtTablesPath) // #nosec G204
	if checkFileCmd.Run() != nil {
		defaultEntries := `#
# reserved values
#
255	local
254	main
253	default
0	unspec
#
# local
#
#1	inr.ruhep
`
		// Use writeFileWithSudo instead of shell cat heredoc
		if err := writeFileWithSudo(rtTablesPath, []byte(defaultEntries), 0644); err != nil {
			logger.Warning("Failed to create rt_tables file: %v", err)
			return
		}
		logger.Info("Created %s with default entries", rtTablesPath)
	}

	// Check if entry already defined (using sudo grep)
	// As a whole word: domain_route_1 is not defined by domain_route_10.
	checkCmd := execCommand("grep", "-qw", tableName, rtTablesPath) // #nosec G204
	if checkCmd.Run() == nil {
		return // Already defined
	}

	// Add entry using appendFileWithSudo instead of shell echo >>
	if err := appendFileWithSudo(rtTablesPath, []byte(entry+"\n")); err != nil {
		logger.Warning("Failed to add routing table entry: %v", err)
	}
}

// addClientRoutingRule adds ip rules and iptables marks for client traffic routing
// For forwarded traffic, we need fwmark-based routing since "from X" only works for local traffic
func (w *WebSocketAgent) addClientRoutingRule(clientIP string, tableNum int) error {
	table := strconv.Itoa(tableNum)
	mark := fmt.Sprintf("0x%x", tableNum) // Use table number as mark

	// Step 0: Clean up stale MARK rules for this table from previous VIPs.
	// When a client reconnects with a different VIP (e.g., .2 -> .3), the old
	// MARK rule (-s oldVIP -j MARK --set-mark 0xNN) stays because the check in
	// Step 1 only looks for the CURRENT clientIP. Remove ALL MARK rules that set
	// the same mark value, regardless of source IP. This prevents stale rules
	// from accumulating across VIP changes.
	w.cleanupStaleMarkRules(mark, clientIP)

	// Step 1: Add mangle PREROUTING rule to mark packets from this client.
	// Use -I (insert at top) instead of -A (append) to ensure source-based marks
	// always come BEFORE the PRIVYCS_DR jump at the chain's end. Domain routing
	// marks in PRIVYCS_DR must overwrite overlay marks (last write wins).
	checkMarkCmd := execCommand("iptables", "-t", "mangle", "-C", "PREROUTING",
		"-s", clientIP, "-j", "MARK", "--set-mark", mark) // #nosec G204
	if checkMarkCmd.Run() != nil {
		// Rule doesn't exist, INSERT at top (before PRIVYCS_DR jump)
		addMarkCmd := execCommand("iptables", "-t", "mangle", "-I", "PREROUTING",
			"-s", clientIP, "-j", "MARK", "--set-mark", mark) // #nosec G204
		if output, err := addMarkCmd.CombinedOutput(); err != nil {
			logger.Warning("Failed to add mangle mark rule: %v (%s)", err, string(output))
		} else {
			logger.Debug("Added mangle mark rule for %s -> mark %s (inserted before PRIVYCS_DR)", clientIP, mark)
		}
	}

	// Step 2: Add ip rule for fwmark (for forwarded traffic)
	fwmarkPriority := strconv.Itoa(overlayClientRulePriority - 1)                                // Higher priority than source-based rule
	delFwmarkCmd := execCommand("ip", "rule", "del", "fwmark", mark, "priority", fwmarkPriority) // #nosec G204
	_ = delFwmarkCmd.Run()                                                                       // Ignore errors

	addFwmarkCmd := execCommand("ip", "rule", "add", "fwmark", mark,
		"table", table, "priority", fwmarkPriority) // #nosec G204
	if output, err := addFwmarkCmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to add fwmark rule: %v (%s)", err, string(output))
	} else {
		logger.Debug("Added ip rule: fwmark %s lookup table %s priority %s", mark, table, fwmarkPriority)
	}

	// Step 3: Add source-based ip rule (for locally originated traffic, less common)
	srcPriority := strconv.Itoa(overlayClientRulePriority)
	delSrcCmd := execCommand("ip", "rule", "del", "from", clientIP+"/32", "priority", srcPriority) // #nosec G204
	_ = delSrcCmd.Run()                                                                            // Ignore errors

	addSrcCmd := execCommand("ip", "rule", "add", "from", clientIP+"/32",
		"table", table, "priority", srcPriority) // #nosec G204
	if output, err := addSrcCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ip rule add (source) failed: %w (%s)", err, string(output))
	}

	// Step 4: Disable rp_filter to allow asymmetric routing
	w.disableRpFilter()

	// Step 5: Ensure this shielded client's traffic is ACCEPTed in the FORWARD
	// chain BEFORE the per-client PRIVYCS-ACCESS default-deny ACL. Overlay
	// routing sends the client's non-bypass traffic into the exit namespace;
	// without this accept, a client that ALSO has LAN-access ACL rules has its
	// overlay/internet traffic dropped by `-s <client> -d 0.0.0.0/0 -j DROP`.
	// The OpenVPN-client path already did this; the WireGuard-exit path did not,
	// so WG-shielded clients lost internet the moment they had an ACL. The
	// shield itself is enforced by ROUTING (non-bypass -> exit namespace), not
	// by the ACL — so a blanket per-client accept here is safe.
	w.ensureClientForwardAccept(clientIP)

	// Step 6: The way through an exit carries smaller packets than the device's
	// own tunnel may announce. Many servers never see the ICMP message about it,
	// so their large answers (every TLS certificate) were lost.
	w.ensureMSSClamping()

	logger.Debug("Added routing rules for %s: mark=%s, table=%s", clientIP, mark, table)
	return nil
}

// ensureClientForwardAccept inserts an idempotent `-I FORWARD -s <ip> -j ACCEPT`
// (IPv4 or IPv6, auto-detected by the colon) ahead of the PRIVYCS-ACCESS ACL so
// an overlay client's routed traffic is not dropped by the per-client
// default-deny. Shared by the WireGuard-exit, cross-protocol and OpenVPN-client
// routing paths so every shielded client is handled identically.
func (w *WebSocketAgent) ensureClientForwardAccept(clientIP string) {
	if clientIP == "" {
		return
	}
	bin := "iptables"
	if strings.Contains(clientIP, ":") {
		bin = "ip6tables"
	}
	if execCommand(bin, "-C", "FORWARD", "-s", clientIP, "-j", "ACCEPT").Run() != nil { // #nosec G204
		if out, err := execCommand(bin, "-I", "FORWARD", "-s", clientIP, "-j", "ACCEPT").CombinedOutput(); err != nil { // #nosec G204
			logger.Warning("Failed to add FORWARD ACCEPT for shielded client %s (%s): %v (%s)", clientIP, bin, err, string(out))
		} else {
			logger.Info("Added FORWARD ACCEPT for shielded client %s (%s)", clientIP, bin)
		}
	}
}

// ensureAllOverlayClientForwardAccepts re-asserts the FORWARD internet-egress
// ACCEPT for every overlay client currently present in the kernel ip-rule set
// (source-based `from <ip> lookup overlay_client_*` / `xproto_client_*` rules,
// IPv4 and IPv6). The per-client setup path installs the accept on connect, but
// the kernel ip-rules PERSIST across an agent restart, so that path is not
// re-run for already-connected clients. Without this reconcile, an agent that
// gained the accept-fix would never apply it to existing shielded clients and
// their internet would stay dropped by the PRIVYCS-ACCESS default-deny. Runs on
// startup and on the periodic overlay tick; fully idempotent.
func (w *WebSocketAgent) ensureAllOverlayClientForwardAccepts() {
	seen := map[string]bool{}
	for _, fam := range []string{"-4", "-6"} {
		out, err := execCommand("ip", fam, "rule", "list").Output() // #nosec G204
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(out), "\n") {
			if !strings.Contains(line, "lookup overlay_client_") && !strings.Contains(line, "lookup xproto_client_") {
				continue
			}
			idx := strings.Index(line, "from ")
			if idx < 0 {
				continue
			}
			fields := strings.Fields(line[idx+len("from "):])
			if len(fields) == 0 {
				continue
			}
			ip := strings.SplitN(fields[0], "/", 2)[0]
			if ip == "" || ip == "all" || seen[ip] {
				continue
			}
			seen[ip] = true
			w.ensureClientForwardAccept(ip)
		}
	}
	if len(seen) > 0 {
		logger.Debug("ensureAllOverlayClientForwardAccepts: asserted FORWARD accept for %d overlay clients", len(seen))
	}
}

// cleanupStaleMarkRules removes iptables mangle PREROUTING MARK rules that are stale.
// It handles two scenarios:
//  1. Same mark, different IP: client reconnected with new VIP (e.g., .2 -> .3)
//  2. Same IP, different mark: client's exit changed (e.g., table 304 -> 301),
//     leaving a stale MARK rule from the old table that overwrites the new one
//     (iptables MARK targets don't terminate chain traversal)
func (w *WebSocketAgent) cleanupStaleMarkRules(mark, currentClientIP string) {
	// List all mangle PREROUTING rules
	listCmd := execCommand("iptables", "-t", "mangle", "-S", "PREROUTING") // #nosec G204
	output, err := listCmd.Output()
	if err != nil {
		return
	}

	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		if !strings.Contains(line, "MARK") {
			continue
		}
		// Extract source IP and mark value from the rule
		parts := strings.Fields(line)
		srcIP := ""
		ruleMark := ""
		for i, p := range parts {
			if p == "-s" && i+1 < len(parts) {
				srcIP = strings.TrimSuffix(parts[i+1], "/32")
			}
			if p == "--set-xmark" && i+1 < len(parts) {
				// iptables -S shows --set-xmark 0x12d/0xffffffff
				ruleMark = strings.Split(parts[i+1], "/")[0]
			}
			if p == "--set-mark" && i+1 < len(parts) {
				ruleMark = parts[i+1]
			}
		}
		if srcIP == "" || ruleMark == "" {
			continue
		}

		// Case 1: Same mark, different IP (old VIP for same table)
		if ruleMark == mark && srcIP != currentClientIP {
			logger.Info("Removing stale MARK rule for old VIP %s (mark=%s, current VIP=%s)", srcIP, mark, currentClientIP)
			delCmd := execCommand("iptables", "-t", "mangle", "-D", "PREROUTING",
				"-s", srcIP+"/32", "-j", "MARK", "--set-mark", ruleMark) // #nosec G204
			_ = delCmd.Run()

			// Also remove stale source-based ip rule for the old VIP
			srcPriority := strconv.Itoa(overlayClientRulePriority)
			delSrcCmd := execCommand("ip", "rule", "del", "from", srcIP+"/32", "priority", srcPriority) // #nosec G204
			if delSrcCmd.Run() == nil {
				logger.Info("Removed stale source-based ip rule for old VIP %s", srcIP)
			}
		}

		// Case 2: Same IP, different mark (exit changed, old table's mark rule left behind)
		if srcIP == currentClientIP && ruleMark != mark {
			logger.Info("Removing stale MARK rule for %s with old mark %s (new mark=%s, exit changed)", srcIP, ruleMark, mark)
			delCmd := execCommand("iptables", "-t", "mangle", "-D", "PREROUTING",
				"-s", srcIP+"/32", "-j", "MARK", "--set-mark", ruleMark) // #nosec G204
			_ = delCmd.Run()
		}
	}
}

// disableRpFilter disables reverse path filtering which can block policy-routed traffic
func (w *WebSocketAgent) disableRpFilter() {
	// Disable for all interfaces
	sysctls := []string{
		"net.ipv4.conf.all.rp_filter=0",
		"net.ipv4.conf.default.rp_filter=0",
	}
	for _, sysctl := range sysctls {
		cmd := execCommand("sysctl", "-w", sysctl) // #nosec G204
		_ = cmd.Run()                              // Ignore errors
	}
}

// ensureNATMasquerade ensures MASQUERADE is set up in the exit namespace
// Traffic from overlay clients needs to be masqueraded when exiting through the VPN tunnel
func (w *WebSocketAgent) ensureNATMasquerade(exitPeerID int, exitNamespace string) error {
	// Get the tunnel interface name (same as peer name, derived from namespace)
	// Namespace format: ns-<peer_name>, tunnel interface: <peer_name>
	tunnelInterface := strings.TrimPrefix(exitNamespace, "ns-")
	if tunnelInterface == exitNamespace {
		return fmt.Errorf("invalid namespace format: %s", exitNamespace)
	}

	// Check if MASQUERADE rule exists in namespace
	checkCmd := execCommand("ip", "netns", "exec", exitNamespace,
		"iptables", "-t", "nat", "-C", "POSTROUTING",
		"-o", tunnelInterface, "-j", "MASQUERADE") // #nosec G204
	if checkCmd.Run() == nil {
		logger.Debug("MASQUERADE rule already exists in namespace %s", exitNamespace)
		return nil // Already exists
	}

	// Add MASQUERADE rule in the namespace for traffic exiting through VPN tunnel
	addCmd := execAppendOnce("ip", "netns", "exec", exitNamespace,
		"iptables", "-t", "nat", "-A", "POSTROUTING",
		"-o", tunnelInterface, "-j", "MASQUERADE") // #nosec G204
	if output, err := addCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("iptables MASQUERADE in namespace %s failed: %w (%s)", exitNamespace, err, string(output))
	}

	logger.Info("Added NAT MASQUERADE in namespace %s on interface %s", exitNamespace, tunnelInterface)
	return nil
}

// ensureVIPSubnetMasquerade ensures a MASQUERADE rule exists for the given VIP
// subnet on ALL interfaces (not just eth0). This is required for bypass/split-tunnel
// traffic: when an IPSec client's bypass traffic goes to a non-overlay interface
// (e.g. eth1, wgRouter1, wgMobile1), the destination device doesn't know how to
// route replies back to the VIP address. MASQUERADE rewrites the source to the
// server's IP on the outgoing interface.
func (w *WebSocketAgent) ensureVIPSubnetMasquerade(subnet string) error {
	if subnet == "" {
		return fmt.Errorf("subnet required")
	}

	// Detect the external interface for NAT
	externalIf := detectExternalInterface()

	// Check if a MASQUERADE for this subnet on the external interface already exists
	checkCmd := execCommand("iptables", "-t", "nat", "-C", "POSTROUTING",
		"-s", subnet, "-o", externalIf, "-j", "MASQUERADE") // #nosec G204
	if checkCmd.Run() == nil {
		return nil // Already exists
	}

	// Add MASQUERADE bound to external interface only.
	// Without -o, MASQUERADE applies on ALL interfaces including the VPN interface
	// itself, which breaks NAT for VPN clients (replies go to wrong source).
	addCmd := execAppendOnce("iptables", "-t", "nat", "-A", "POSTROUTING",
		"-s", subnet, "-o", externalIf, "-j", "MASQUERADE") // #nosec G204
	if output, err := addCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("iptables MASQUERADE for %s on %s failed: %w (%s)", subnet, externalIf, err, string(output))
	}

	logger.Info("Added VIP subnet MASQUERADE for %s on %s", subnet, externalIf)
	return nil
}

// detectExternalInterface returns the outgoing network interface from the default route.
// Falls back to "eth0" if detection fails.
func detectExternalInterface() string {
	out, err := execCommand("ip", "route", "show", "default").CombinedOutput()
	if err == nil {
		fields := strings.Fields(string(out))
		for i, f := range fields {
			if f == "dev" && i+1 < len(fields) {
				return fields[i+1]
			}
		}
	}
	return "eth0"
}

// ============================================================================
// BYPASS NETWORKS (SPLIT TUNNELING)
// ============================================================================

// maxRuleDeleteAttempts bounds the delete-and-verify loop used when tearing
// down a client's priority-1000 routing rule. `ip rule add` does not
// deduplicate, so the same rule can be present more than once and a single
// `ip rule del` removes only one of them.
const maxRuleDeleteAttempts = 10

// bypassApplyReport records, network by network, what a bypass-apply loop
// actually did to the kernel.
//
// It exists because of the defect this file is being repaired for: the apply
// loop logged each failed `ip rule add` and then returned Success anyway. The
// database was right, the command arrived, the rules were never installed --
// and nobody could see it, because the agent said it had worked. A bypass rule
// that did not go in is not cosmetic: that traffic keeps flowing through the
// VPN exit, which is the exact opposite of what the operator configured.
type bypassApplyReport struct {
	applied     []string
	failed      []string
	reasons     []string // "<network>: <reason>", parallel to failed
	skipped     []string
	skipReasons []string // "<network>: <reason>", parallel to skipped
}

func newBypassApplyReport() *bypassApplyReport {
	return &bypassApplyReport{applied: []string{}, failed: []string{}, reasons: []string{}, skipped: []string{}, skipReasons: []string{}}
}

// markApplied records a network whose ip rule is now in the kernel.
func (r *bypassApplyReport) markApplied(network string) {
	r.applied = append(r.applied, network)
}

// markFailed records a network whose ip rule SHOULD be in the kernel but is not.
// This is a real failure: the peer can carry that traffic and it is not being
// bypassed, so it keeps flowing through the VPN exit -- the opposite of what the
// operator configured. Silently swallowing it is the defect this file repairs.
func (r *bypassApplyReport) markFailed(network, reason string) {
	r.failed = append(r.failed, network)
	r.reasons = append(r.reasons, fmt.Sprintf("%s: %s", network, reason))
}

// markSkipped records a network that is INAPPLICABLE to this peer, not one that
// failed to apply. The only case is an address-family mismatch the peer cannot
// carry: an IPv6 bypass network on a peer that has no IPv6 address at all. Such a
// peer sends no IPv6 traffic, so there is nothing to bypass and the absent v6 rule
// is correct, not a failure. Reporting it as failed (as this used to) turned a
// correct no-op on every v4-only peer into a Critical "routing not applied" alert
// every reconcile cycle. Skips stay visible in the result, but do NOT fail the
// command. NOTE: this is only for "peer lacks the family entirely" -- a v6 rule that
// fails for a peer that DOES have v6 is still markFailed.
func (r *bypassApplyReport) markSkipped(network, reason string) {
	r.skipped = append(r.skipped, network)
	r.skipReasons = append(r.skipReasons, fmt.Sprintf("%s: %s", network, reason))
}

// bypassFailureError renders the caller-visible failure text for a bypass
// command, or "" when everything the gateway asked for is actually in place.
//
// staleErrs are failures from removing the client's PREVIOUS rules. A stale
// rule that could not be deleted keeps bypassing a network the operator has
// since switched off, so it is a failure of this command too, not a warning.
func bypassFailureError(requested int, rep *bypassApplyReport, staleErrs []string) string {
	var parts []string
	if len(rep.failed) > 0 {
		parts = append(parts, fmt.Sprintf("%d of %d bypass networks NOT applied [%s]",
			len(rep.failed), requested, strings.Join(rep.reasons, "; ")))
	}
	parts = append(parts, staleErrs...)
	return strings.Join(parts, "; ")
}

// familyDigit renders the IP family as "4" or "6" for error messages.
func familyDigit(isV6 bool) string {
	if isV6 {
		return "6"
	}
	return "4"
}

// updatePeerBypassNetworksCommand configures bypass networks for a specific peer
// Handles the update_peer_bypass_networks command from Gateway
// Args: peer_id, interface_name, peer_allowed_ip, networks[]
//
// Contract: the command succeeds ONLY when every network the gateway asked for
// has an ip rule in the kernel and no stale rule was left behind. Anything else
// is reported as a failure that names the networks and the reason for each.
func (w *WebSocketAgent) updatePeerBypassNetworksCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	peerID, _ := args["peer_id"].(float64)
	interfaceName, _ := args["interface_name"].(string)
	peerAllowedIP, _ := args["peer_allowed_ip"].(string)

	// Parse networks array
	networksRaw, _ := args["networks"].([]interface{})
	var networks []string
	for _, n := range networksRaw {
		if network, ok := n.(string); ok {
			networks = append(networks, network)
		}
	}

	if peerID == 0 {
		return &CommandResult{Success: false, Error: "peer_id required"}
	}

	peerIDInt := int(peerID)

	logger.Info("Updating peer bypass networks: peer=%d, interface=%s, allowed_ip=%s, networks=%d",
		peerIDInt, interfaceName, peerAllowedIP, len(networks))

	// Extract client IP from allowed_ips (first IPv4 address without CIDR)
	clientIP := extractClientIP(peerAllowedIP)
	if clientIP == "" {
		// Try to get from WireGuard interface
		var err error
		clientIP, err = w.getClientWireGuardIP(interfaceName, peerIDInt)
		if err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("could not determine client IP: %v", err)}
		}
	}

	// Also pull the client's IPv6 address from allowed_ips so IPv6
	// bypass networks can be installed with a v6 source (mandatory
	// because ip rule requires matching family between source and
	// destination — mismatched v4 source + v6 network is silently
	// dropped by addBypassNetworkRule).
	clientIPv6 := extractClientIPv6(peerAllowedIP)

	// Remove existing bypass rules for this client (both families).
	defer lockBypassRules(clientIP)()
	staleErrs := w.removeStaleBypassRules(clientIP, clientIPv6)

	// Add bypass rules for each network, routing v6 networks through
	// the v6 source and v4 networks through the v4 source.
	tableNum := overlayClientTableBase + peerIDInt
	rep := newBypassApplyReport()
	for _, network := range networks {
		srcIP := clientIP
		if strings.Contains(network, ":") {
			if clientIPv6 == "" {
				rep.markSkipped(network,
					"peer has no IPv6 address (peer_allowed_ip carries none) - v6 network not applicable")
				continue
			}
			srcIP = clientIPv6
		}
		if err := w.addBypassNetworkRule(srcIP, network, tableNum); err != nil {
			rep.markFailed(network, err.Error())
		} else {
			rep.markApplied(network)
		}
	}

	executionTime := time.Since(startTime).Milliseconds()
	errMsg := bypassFailureError(len(networks), rep, staleErrs)
	if errMsg != "" {
		// Error, not Warning: this is the line that has to be visible the next
		// time someone asks why a client "lost" its bypass networks.
		logger.Error("update_peer_bypass_networks FAILED: peer=%d client_ip=%s: %s",
			peerIDInt, clientIP, errMsg)
	} else {
		logger.Info("Updated peer bypass networks: peer=%d, client_ip=%s, networks=%d/%d (%d skipped as N/A) in %dms",
			peerIDInt, clientIP, len(rep.applied), len(networks), len(rep.skipped), executionTime)
	}

	return &CommandResult{
		Success: errMsg == "",
		Error:   errMsg,
		Result: map[string]interface{}{
			"peer_id":           peerIDInt,
			"client_ip":         clientIP,
			"bypass_networks":   rep.applied,
			"failed_networks":   rep.failed,
			"failure_reasons":   rep.reasons,
			"skipped_networks":  rep.skipped,
			"skip_reasons":      rep.skipReasons,
			"stale_rule_errors": staleErrs,
			"network_count":     len(rep.applied),
			"requested_count":   len(networks),
			"execution_time_ms": executionTime,
		},
	}
}

// removeStaleBypassRules drops the client's previous bypass rules in both
// families and returns the problems that must be reported to the caller.
// A rule that could not be removed still bypasses the VPN for a network the
// operator may have just deleted from the list, so it is never swallowed.
func (w *WebSocketAgent) removeStaleBypassRules(clientIP, clientIPv6 string) []string {
	var staleErrs []string
	if err := w.removeBypassRulesForClient(clientIP); err != nil {
		logger.Error("Stale IPv4 bypass rules for %s could not be removed: %v", clientIP, err)
		staleErrs = append(staleErrs,
			fmt.Sprintf("stale IPv4 bypass rules for %s not removed: %v", clientIP, err))
	}
	if clientIPv6 != "" {
		if err := w.removeBypassRulesForClient(clientIPv6); err != nil {
			logger.Error("Stale IPv6 bypass rules for %s could not be removed: %v", clientIPv6, err)
			staleErrs = append(staleErrs,
				fmt.Sprintf("stale IPv6 bypass rules for %s not removed: %v", clientIPv6, err))
		}
	}
	return staleErrs
}

// updateOverlayClientBypassNetworksCommand configures bypass networks for overlay clients (WireGuard or OpenVPN)
// This is a unified handler that works with both protocols, accepting client_ip directly
// Handles the update_overlay_client_bypass_networks command from Gateway
// Args: client_id, client_protocol, interface_name, client_ip, networks[]
func (w *WebSocketAgent) updateOverlayClientBypassNetworksCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	clientID, _ := args["client_id"].(float64)
	clientProtocol, _ := args["client_protocol"].(string)
	interfaceName, _ := args["interface_name"].(string)
	clientIP, _ := args["client_ip"].(string)
	clientIPv6, _ := args["client_ipv6"].(string)

	// Parse networks array
	networksRaw, _ := args["networks"].([]interface{})
	var networks []string
	for _, n := range networksRaw {
		if network, ok := n.(string); ok {
			networks = append(networks, network)
		}
	}

	if clientID == 0 {
		return &CommandResult{Success: false, Error: "client_id required"}
	}

	if clientIP == "" {
		return &CommandResult{Success: false, Error: "client_ip required for overlay client bypass networks"}
	}

	clientIDInt := int(clientID)

	logger.Info("Updating overlay client bypass networks: client=%d, protocol=%s, interface=%s, ip=%s, ipv6=%s, networks=%d",
		clientIDInt, clientProtocol, interfaceName, clientIP, clientIPv6, len(networks))

	// Remove existing bypass rules for this client (both families).
	defer lockBypassRules(clientIP)()
	staleErrs := w.removeStaleBypassRules(clientIP, clientIPv6)

	// Calculate table number based on protocol and client ID
	// Use a different base for OpenVPN clients to avoid collision with WireGuard peers
	var tableNum int
	if clientProtocol == "openvpn" {
		// Use overlayClientTableBase + 10000 + clientID for OpenVPN clients
		tableNum = overlayClientTableBase + 10000 + clientIDInt
	} else {
		// Use standard overlayClientTableBase + clientID for WireGuard peers
		tableNum = overlayClientTableBase + clientIDInt
	}

	// Add bypass rules for each network, selecting the correct client-IP
	// family for the destination. An IPv6 network with no client_ipv6 (gateway
	// did not populate it, or the client is IPv4-only) CANNOT be installed --
	// that is a failure to report, not a Debug line to hide behind.
	rep := newBypassApplyReport()
	for _, network := range networks {
		isNetV6 := strings.Contains(network, ":")
		srcIP := clientIP
		if isNetV6 {
			if clientIPv6 == "" {
				rep.markSkipped(network,
					"no client_ipv6 supplied for an IPv6 bypass network - v6 network not applicable")
				continue
			}
			srcIP = clientIPv6
		}
		if err := w.addBypassNetworkRule(srcIP, network, tableNum); err != nil {
			rep.markFailed(network, err.Error())
		} else {
			rep.markApplied(network)
		}
	}

	executionTime := time.Since(startTime).Milliseconds()
	errMsg := bypassFailureError(len(networks), rep, staleErrs)
	if errMsg != "" {
		logger.Error("update_overlay_client_bypass_networks FAILED: client=%d protocol=%s client_ip=%s: %s",
			clientIDInt, clientProtocol, clientIP, errMsg)
	} else {
		logger.Info("Updated overlay client bypass networks: client=%d, protocol=%s, client_ip=%s, networks=%d/%d (%d skipped as N/A) in %dms",
			clientIDInt, clientProtocol, clientIP, len(rep.applied), len(networks), len(rep.skipped), executionTime)
	}

	return &CommandResult{
		Success: errMsg == "",
		// Without this the gateway's SendCommandAndWait turns a failure into
		// "agent command failed without error message" -- a failure nobody can
		// act on is only marginally better than a fake success.
		Error: errMsg,
		Result: map[string]interface{}{
			"client_id":         clientIDInt,
			"client_protocol":   clientProtocol,
			"client_ip":         clientIP,
			"bypass_networks":   rep.applied,
			"failed_networks":   rep.failed,
			"failure_reasons":   rep.reasons,
			"skipped_networks":  rep.skipped,
			"skip_reasons":      rep.skipReasons,
			"stale_rule_errors": staleErrs,
			"network_count":     len(rep.applied),
			"requested_count":   len(networks),
			"execution_time_ms": executionTime,
		},
	}
}

// extractClientIP extracts the first IPv4 address from allowed_ips string
func extractClientIP(allowedIPs string) string {
	if allowedIPs == "" {
		return ""
	}
	for _, ip := range strings.Split(allowedIPs, ",") {
		ip = strings.TrimSpace(ip)
		// Skip IPv6 addresses
		if strings.Contains(ip, ":") {
			continue
		}
		// Remove CIDR notation
		if idx := strings.Index(ip, "/"); idx != -1 {
			ip = ip[:idx]
		}
		// Validate it's a reasonable IP
		if strings.Count(ip, ".") == 3 {
			return ip
		}
	}
	return ""
}

// extractClientIPv6 extracts the first non-link-local IPv6 address from
// allowed_ips string (e.g. "10.100.113.4/32,fd43:43:45::4/128" -> "fd43:43:45::4").
// Returns empty string if no IPv6 address is present. Required so that
// IPv6 bypass rules can use the client's v6 source — an IPv4 source would
// make the ip rule a family mismatch and addBypassNetworkRule() would
// silently drop the v6 network (seen on wgShield1 shielded peers whose
// DB has v6 bypass nets configured but no v6 ip rules appeared at runtime).
func extractClientIPv6(allowedIPs string) string {
	if allowedIPs == "" {
		return ""
	}
	for _, ip := range strings.Split(allowedIPs, ",") {
		ip = strings.TrimSpace(ip)
		if !strings.Contains(ip, ":") {
			continue
		}
		// Remove CIDR notation
		if idx := strings.Index(ip, "/"); idx != -1 {
			ip = ip[:idx]
		}
		// Skip link-local addresses — they're not valid bypass sources
		if strings.HasPrefix(strings.ToLower(ip), "fe80:") {
			continue
		}
		// Sanity check: must parse as IP
		if parsed := net.ParseIP(ip); parsed != nil && parsed.To4() == nil {
			return ip
		}
	}
	return ""
}

// removeBypassRulesForClient removes all bypass rules for a client (both IPv4
// and IPv6).
//
// It used to discard every failure -- the `ip rule list` error AND every
// `ip rule del` error -- and unconditionally return nil, so a caller could not
// distinguish "the client has no bypass rules left" from "we could not read the
// kernel" or "the delete was rejected". A bypass rule that survives keeps
// steering traffic around the VPN for a network the operator may have just
// removed, so the failures are collected and returned.
func (w *WebSocketAgent) removeBypassRulesForClient(clientIP string) error {
	if clientIP == "" {
		return nil
	}

	// Strip any CIDR prefix from clientIP (e.g., "10.100.121.1/32" -> "10.100.121.1")
	if idx := strings.Index(clientIP, "/"); idx != -1 {
		clientIP = clientIP[:idx]
	}

	bypassPriority := strconv.Itoa(bypassNetworkRulePriority)
	var problems []string

	// Helper function to remove rules for a given IP version
	removeRulesForVersion := func(useIPv6 bool) {
		family := "IPv" + familyDigit(useIPv6)
		var listCmd *exec.Cmd
		if useIPv6 {
			listCmd = execCommand("ip", "-6", "rule", "list") // #nosec G204
		} else {
			listCmd = execCommand("ip", "rule", "list") // #nosec G204
		}
		output, err := listCmd.Output()
		if err != nil {
			// The kernel state could not be read, so whether stale bypass rules
			// remain is UNKNOWN. Never report an unverified clean removal.
			problems = append(problems, fmt.Sprintf("%s: ip rule list failed: %v", family, err))
			return
		}

		for _, line := range strings.Split(string(output), "\n") {
			// Match PRECISELY, not by substring. Two false matches used to fail the
			// removal -- and thus the whole command -- for clients that were in fact
			// routed correctly, flooding operators with "not routed as configured":
			//   * strings.Contains(line, clientIP): "10.104.113.2" matches a rule for
			//     "10.104.113.24", so we tried to delete another client's rule.
			//   * strings.Contains(line, "500"): "500" also appears in IP octets and
			//     table ids, so unrelated lines were picked up.
			// Format: "500: from X.X.X.X to Y.Y.Y.Y/Y lookup <table>"
			parts := strings.Fields(line)
			if len(parts) < 6 {
				continue
			}
			// The line must START with this exact priority ("500:").
			if strings.TrimSuffix(parts[0], ":") != bypassPriority {
				continue
			}
			var from, to string
			for i, p := range parts {
				if p == "from" && i+1 < len(parts) {
					from = parts[i+1]
				}
				if p == "to" && i+1 < len(parts) {
					to = parts[i+1]
				}
			}
			// The rule's source must be EXACTLY this client (ignoring any /prefix),
			// not a numeric-prefix neighbour.
			fromIP := from
			if idx := strings.Index(fromIP, "/"); idx != -1 {
				fromIP = fromIP[:idx]
			}
			if fromIP != clientIP || to == "" {
				continue
			}

			var delCmd *exec.Cmd
			if useIPv6 {
				delCmd = execCommand("ip", "-6", "rule", "del", "from", from, "to", to,
					"priority", bypassPriority) // #nosec G204
			} else {
				delCmd = execCommand("ip", "rule", "del", "from", from, "to", to,
					"priority", bypassPriority) // #nosec G204
			}
			if out, delErr := delCmd.CombinedOutput(); delErr != nil {
				outStr := strings.TrimSpace(string(out))
				// "No such file or directory" means the rule is already gone -- the
				// desired end state for a removal, not a failure. This happens
				// legitimately when a bypass rule exists several times over (the
				// kernel allows duplicates): the first del removes it, the del for the
				// next identical listed line then finds nothing. Only a DIFFERENT
				// error means a rule genuinely survived.
				if !strings.Contains(outStr, "No such file or directory") {
					problems = append(problems, fmt.Sprintf(
						"%s: ip rule del from %s to %s priority %s failed: %v (%s)",
						family, from, to, bypassPriority, delErr, outStr))
				}
			}
		}
	}

	// Probe ONLY the family clientIP belongs to.
	//
	// A bypass rule's source is always the client address of the SAME family as
	// its destination (addBypassNetworkRule enforces that; the kernel silently
	// drops a mismatched rule). So an IPv4 clientIP can never match a line in
	// `ip -6 rule list`, and an IPv6 one can never match `ip rule list`: the
	// cross-family probe could never remove anything.
	//
	// It could, however, FAIL: on a host booted with ipv6.disable=1 the IPv6
	// module is absent and `ip -6 rule list` exits non-zero. The callers now
	// turn any problem reported here into a HARD command failure (see
	// bypassFailureError), so that useless probe would report "bypass networks
	// not applied" -- and raise a critical operator alert -- for an IPv4-only
	// client whose rules all went in cleanly. A false alarm is its own kind of
	// lie, and it trains the operator to ignore the real ones.
	//
	// Callers that have both families call this once per address; see
	// removeStaleBypassRules. So both families still get cleaned, and a genuine
	// IPv6 failure for a client that HAS an IPv6 address is still reported.
	removeRulesForVersion(strings.Contains(clientIP, ":"))

	if len(problems) > 0 {
		return fmt.Errorf("bypass rule removal for %s incomplete: %s", clientIP, strings.Join(problems, "; "))
	}
	return nil
}

// orphanBypassSources returns the de-duplicated priority-500 bypass rule
// source IPs (CIDR suffix stripped) found in the given `ip rule list`
// lines whose source is NOT in the authoritative valid-client set. Pure
// for testability. A rule with source "all" or no source is never an
// orphan candidate.
func orphanBypassSources(ruleLines []string, valid map[string]struct{}) []string {
	bypassPrio := strconv.Itoa(bypassNetworkRulePriority) + ":"
	lookupTok := "lookup " + strconv.Itoa(bypassRoutingTable)
	seen := map[string]struct{}{}
	var orphans []string
	for _, line := range ruleLines {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, bypassPrio) || !strings.Contains(line, lookupTok) {
			continue
		}
		fields := strings.Fields(line)
		src := ""
		for i, f := range fields {
			if f == "from" && i+1 < len(fields) {
				src = fields[i+1]
				break
			}
		}
		if src == "" || src == "all" {
			continue
		}
		if idx := strings.Index(src, "/"); idx != -1 {
			src = src[:idx]
		}
		if _, ok := valid[src]; ok {
			continue
		}
		if _, dup := seen[src]; dup {
			continue
		}
		seen[src] = struct{}{}
		orphans = append(orphans, src)
	}
	return orphans
}

// pruneOrphanBypassRulesCommand removes priority-500 bypass rules whose
// source IP is no longer a valid client VIP on this agent. The gateway's
// OverlayCleanupWorker supplies the authoritative valid-VIP set
// (DB-derived). Each removal reuses removeBypassRulesForClient, which
// deletes by EXACT source -- never a broad sweep.
//
// Fail-safe: an empty valid set is treated as a no-op (a missing/empty
// set must never be interpreted as "everything is an orphan").
func (w *WebSocketAgent) pruneOrphanBypassRulesCommand(args map[string]interface{}) *CommandResult {
	rawValid, _ := args["valid_ips"].([]interface{})
	valid := make(map[string]struct{}, len(rawValid))
	for _, v := range rawValid {
		s, ok := v.(string)
		if !ok || s == "" {
			continue
		}
		if idx := strings.Index(s, "/"); idx != -1 {
			s = s[:idx]
		}
		valid[strings.TrimSpace(s)] = struct{}{}
	}
	if len(valid) == 0 {
		return &CommandResult{Success: true, Result: map[string]interface{}{"skipped": "empty valid set"}}
	}

	var allLines []string
	for _, v6 := range []bool{false, true} {
		var cmd *exec.Cmd
		if v6 {
			cmd = execCommand("ip", "-6", "rule", "list") // #nosec G204
		} else {
			cmd = execCommand("ip", "rule", "list") // #nosec G204
		}
		out, err := cmd.Output()
		if err != nil {
			continue
		}
		allLines = append(allLines, strings.Split(string(out), "\n")...)
	}

	orphans := orphanBypassSources(allLines, valid)
	removed := 0
	failures := []string{}
	for _, ip := range orphans {
		if err := w.removeBypassRulesForClient(ip); err != nil {
			logger.Error("prune_orphan_bypass_rules: remove for %s failed: %v", ip, err)
			failures = append(failures, fmt.Sprintf("%s: %v", ip, err))
			continue
		}
		removed++
	}
	if removed > 0 {
		logger.Info("prune_orphan_bypass_rules: removed bypass rules for %d orphan source IP(s): %v", removed, orphans)
	}

	// An orphan whose rules are still in the kernel is still bypassing the VPN
	// for a client that no longer exists. Counting it as a clean prune would
	// tell the cleanup worker the agent is tidy when it is not.
	errMsg := ""
	if len(failures) > 0 {
		errMsg = fmt.Sprintf("%d of %d orphan bypass sources could not be removed: %s",
			len(failures), len(orphans), strings.Join(failures, "; "))
	}
	return &CommandResult{
		Success: len(failures) == 0,
		Error:   errMsg,
		Result: map[string]interface{}{
			"orphans": orphans,
			"removed": removed,
			"failed":  failures,
		},
	}
}

// ensureBypassRoutingTable initializes the bypass routing table with local network routes
// This table is used for bypass rules and contains ONLY local network routes, NO default route
func (w *WebSocketAgent) ensureBypassRoutingTable() error {
	bypassTable := strconv.Itoa(bypassRoutingTable)

	// Check if bypass table already has routes
	checkCmd := execCommand("ip", "route", "show", "table", bypassTable)
	output, _ := checkCmd.Output()
	if len(output) > 10 {
		// Table already initialized - but still sync routing interface routes
		// This ensures new wgRouter peer routes are added
		if _, failures := w.syncRoutingInterfaceRoutesToBypassTable(); len(failures) > 0 {
			logger.Warning("Bypass table %s: %d route(s) could not be mirrored: %s",
				bypassTable, len(failures), strings.Join(failures, "; "))
		}
		return nil
	}

	logger.Info("Initializing bypass routing table %s with local network routes", bypassTable)

	// Copy local network routes from main table to bypass table
	// Get all routes from main table (excluding default route)
	mainRoutesCmd := execCommand("ip", "route", "show", "table", "main")
	mainOutput, err := mainRoutesCmd.Output()
	if err != nil {
		return fmt.Errorf("failed to get main routing table: %w", err)
	}

	// Parse and add each local network route to bypass table
	lines := strings.Split(string(mainOutput), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Skip default route - we ONLY want local network routes
		if strings.HasPrefix(line, "default") {
			continue
		}
		// Skip link-local routes
		if strings.Contains(line, "169.254.") {
			continue
		}
		// Add this route to bypass table
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		// Build route add command
		addRouteCmd := execCommand("ip", "route", "add", "table", bypassTable)
		addRouteCmd.Args = append(addRouteCmd.Args, parts...) // #nosec G204
		if output, err := addRouteCmd.CombinedOutput(); err != nil {
			// Ignore errors for routes that already exist
			if !strings.Contains(string(output), "File exists") {
				logger.Debug("Failed to add bypass route '%s': %v", line, err)
			}
		}
	}

	logger.Info("Bypass routing table %s initialized with local network routes (no default route)", bypassTable)
	return nil
}

// syncRoutingInterfaceRoutesToBypassTable syncs routes from routing interfaces (wgRouter*)
// to the bypass routing table (table 50). This ensures that site-to-site peer routes
// are available for overlay clients using bypass networks.
//
// Problem: When a wgRouter peer connects, the kernel adds a route like:
//
//	10.10.10.0/24 dev wgRouter1 scope link
//
// This route is added to the main table, but NOT to table 50.
// Overlay clients with bypass rules use table 50, so they can't reach these networks.
//
// Solution: Periodically sync routes from routing interfaces to table 50.
//
// Returns the number of routes mirrored and the routes that could NOT be
// mirrored (each with the reason). The failures used to be Debug-logged and
// dropped; a bypass network whose route never made it into table 50 dead-ends,
// so the caller has to be able to see which ones those are.
func (w *WebSocketAgent) syncRoutingInterfaceRoutesToBypassTable() (int, []string) {
	// Sync BOTH IPv4 and IPv6 main-table routes to the bypass table (no interface hardcoding).
	// Without the IPv6 branch, traffic from a client (with a tunnel-IPv6
	// source) destined to an IPv6 LAN prefix reachable via wgRouter1
	// would hit the bypass-rule -> table 50 -> no IPv6 route in table 50
	// -> fall through to main (which also has no specific route because
	// the remote WG peer's AllowedIPs might not include it) -> default
	// eth0 -> internet -> Fritz!Box drops external. By pulling IPv6
	// wgRouter* routes from the main table into table 50 we mirror the
	// IPv4 pattern and the rule-based routing works the same way.
	synced4, failed4 := w.syncRoutingInterfaceRoutesFamily("4")
	synced6, failed6 := w.syncRoutingInterfaceRoutesFamily("6")
	return synced4 + synced6, append(failed4, failed6...)
}

// withoutRouteLifetime drops "expires 86391sec" from a listed route. Routes
// learned from router advertisements carry it, and ip refuses it on add
// ("expires value is invalid"), so such a network was missing for bypass
// clients.
func withoutRouteLifetime(route []string) []string {
	args := make([]string, 0, len(route))
	for i := 0; i < len(route); i++ {
		if route[i] == "expires" {
			i++ // and its value
			continue
		}
		args = append(args, route[i])
	}
	return args
}

// syncRoutingInterfaceRoutesFamily copies every route that traverses a
// wgRouter* interface from the main table into the bypass table for
// the given family ("4" or "6"). Extracted from the old all-in-one
// function so the IPv4/IPv6 paths don't duplicate logic.
//
// Returns the number of routes mirrored and a description of each route that
// could not be mirrored.
func (w *WebSocketAgent) syncRoutingInterfaceRoutesFamily(family string) (int, []string) {
	bypassTable := strconv.Itoa(bypassRoutingTable)

	// Get all routes from the main table (every non-default route is mirrored)
	var mainRoutesCmd *exec.Cmd
	if family == "6" {
		mainRoutesCmd = execCommand("ip", "-6", "route", "show", "table", "main")
	} else {
		mainRoutesCmd = execCommand("ip", "route", "show", "table", "main")
	}
	mainOutput, err := mainRoutesCmd.Output()
	if err != nil {
		logger.Warning("Failed to get main routing table (v%s) for sync: %v", family, err)
		return 0, []string{fmt.Sprintf("IPv%s: ip route show table main failed: %v", family, err)}
	}

	// Get existing routes in bypass table to avoid duplicates
	var bypassRoutesCmd *exec.Cmd
	if family == "6" {
		bypassRoutesCmd = execCommand("ip", "-6", "route", "show", "table", bypassTable)
	} else {
		bypassRoutesCmd = execCommand("ip", "route", "show", "table", bypassTable)
	}
	bypassOutput, _ := bypassRoutesCmd.Output()
	existingRoutes := make(map[string]bool)
	for _, line := range strings.Split(string(bypassOutput), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			// Extract just the destination network
			parts := strings.Fields(line)
			if len(parts) > 0 {
				existingRoutes[parts[0]] = true
			}
		}
	}

	// Parse main table and mirror every (non-default, non-link-local) route into table 50
	syncedCount := 0
	failures := []string{}
	for _, line := range strings.Split(string(mainOutput), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Skip default routes -- the bypass table must NEVER carry a default route
		// (a bypass client must only reach the agent's KNOWN networks via table 50,
		// never get a catch-all that would hijack its traffic).
		if strings.HasPrefix(line, "default") {
			continue
		}
		// Skip link-local noise (mirrors initializeBypassTable's exclusions).
		if strings.Contains(line, "169.254.") {
			continue
		}
		// Skip routes whose device is down. A "linkdown" main-table route (e.g. an
		// unused docker0 bridge, 172.17.0.0/16) carries the literal "linkdown" flag,
		// and `ip route add ... linkdown` is rejected ("linkdown is garbage", exit
		// 255). Mirroring a down interface's subnet is pointless anyway -- nothing is
		// reachable there -- and the failure recurred every reconcile cycle, each one
		// firing a Critical "routing not applied" alert that flooded admin inboxes.
		// When the interface comes back up the flag clears and the route mirrors on the
		// next sync, so this self-corrects.
		if strings.Contains(line, "linkdown") {
			continue
		}
		// Mirror EVERY remaining main-table route into table 50 -- NOT just hardcoded
		// "wgRouter*" interfaces (no-hardcoding rule). A bypass network reachable via ANY
		// path -- a site-to-site link (e.g. wg_DC1_US), an overlay exit, OpenVPN tun*, etc.
		// -- must be present in table 50, otherwise the bypass ip-rule
		// "from <client> to <net> lookup 50" finds no route and the traffic dead-ends
		// (exactly the wgShieldUS -> 10.10.10.0/24-via-wg_DC1_US case). initializeBypassTable
		// already copies all main routes at init; this keeps table 50 in sync as new routes
		// (e.g. s2s peer subnets that come up after init) appear in the main table.

		// Extract destination network
		parts := strings.Fields(line)
		if len(parts) < 1 {
			continue
		}
		destNetwork := parts[0]

		// Skip if already exists in bypass table
		if existingRoutes[destNetwork] {
			continue
		}

		// Add this route to bypass table (respecting family).
		var addRouteCmd *exec.Cmd
		if family == "6" {
			addRouteCmd = execCommand("ip", "-6", "route", "add", "table", bypassTable) // #nosec G204
		} else {
			addRouteCmd = execCommand("ip", "route", "add", "table", bypassTable) // #nosec G204
		}
		addRouteCmd.Args = append(addRouteCmd.Args, withoutRouteLifetime(parts)...)
		if output, err := addRouteCmd.CombinedOutput(); err != nil {
			// "File exists" means the route is already there -- that is the
			// desired end state, not a failure. Anything else is a route the
			// bypass table does NOT have, and the caller gets to hear about it.
			if !strings.Contains(string(output), "File exists") {
				failures = append(failures, fmt.Sprintf("IPv%s %s: %v (%s)",
					family, destNetwork, err, strings.TrimSpace(string(output))))
			}
		} else {
			syncedCount++
			logger.Debug("Synced route to bypass table 50: %s", line)
		}
	}

	if syncedCount > 0 {
		logger.Info("Synced %d routing interface routes to bypass table %s", syncedCount, bypassTable)
	}
	return syncedCount, failures
}

// syncBypassRoutingTableCommand handles the sync_bypass_routing_table command from Gateway
// This is called when peers connect/disconnect on routing interfaces to ensure
// bypass table 50 has all necessary routes for overlay client bypass networks.
func (w *WebSocketAgent) syncBypassRoutingTableCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	logger.Info("Syncing bypass routing table on Gateway request")

	// First ensure table is initialized. Without the bypass table there is no
	// table for the priority-500 rules to look up, so every bypass network on
	// this agent is dead -- that is a failed sync, not a warning to log and
	// then report as success.
	if err := w.ensureBypassRoutingTable(); err != nil {
		logger.Error("sync_bypass_routing_table: bypass table %d could not be ensured: %v",
			bypassRoutingTable, err)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("bypass routing table %d not ensured: %v", bypassRoutingTable, err),
		}
	}

	// Then sync routing interface routes. This mirrors the main table into the
	// bypass table; individual routes can legitimately be unmirrorable (e.g.
	// multi-path or blackhole entries), so a rejected route does not fail the
	// command -- but every one of them is NAMED in the result instead of
	// vanishing into a Debug line.
	synced, failures := w.syncRoutingInterfaceRoutesToBypassTable()
	if len(failures) > 0 {
		logger.Warning("sync_bypass_routing_table: %d route(s) could not be mirrored into table %d: %s",
			len(failures), bypassRoutingTable, strings.Join(failures, "; "))
	}

	executionTime := time.Since(startTime).Milliseconds()
	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"message":           "Bypass routing table synced",
			"synced_routes":     synced,
			"route_failures":    failures,
			"execution_time_ms": executionTime,
		},
	}
}

// addBypassNetworkRule adds a rule to bypass VPN for a specific destination network
func (w *WebSocketAgent) addBypassNetworkRule(clientIP, network string, clientTable int) error {
	if clientIP == "" || network == "" {
		return fmt.Errorf("client_ip and network required")
	}

	// Strip any CIDR prefix from clientIP (e.g., "10.100.121.1/32" -> "10.100.121.1")
	// This prevents double-suffix issues like "10.100.121.1/32/32"
	if idx := strings.Index(clientIP, "/"); idx != -1 {
		clientIP = clientIP[:idx]
	}

	priority := strconv.Itoa(bypassNetworkRulePriority)

	// Ensure bypass routing table is initialized with local network routes
	if err := w.ensureBypassRoutingTable(); err != nil {
		logger.Warning("Failed to initialize bypass routing table: %v", err)
	}

	// Convert netmask notation (e.g. "169.0.0.0 255.128.0.0") to CIDR (e.g. "169.0.0.0/9")
	// The ip rule command requires CIDR notation.
	if strings.Contains(network, " ") && !strings.Contains(network, "/") {
		parts := strings.Fields(network)
		if len(parts) == 2 {
			cidr := netmaskToCIDR(parts[0], parts[1])
			if cidr != "" {
				network = cidr
			}
		}
	}

	// Detect if network is IPv6 (contains :)
	isNetworkIPv6 := strings.Contains(network, ":")
	// Detect if client IP is IPv6 (contains :)
	isClientIPv6 := strings.Contains(clientIP, ":")

	// CRITICAL: Cannot mix IPv4 and IPv6 in the same ip rule!
	//
	// This used to `return nil` -- i.e. tell the caller "rule installed" for a
	// rule that the kernel cannot even express, so the caller counted the
	// network among the applied ones and reported success. The mismatch is a
	// caller-side defect (it must pick the source address in the destination's
	// family); it is reported so it cannot hide.
	if isNetworkIPv6 != isClientIPv6 {
		return fmt.Errorf("address family mismatch: client %s is IPv%s but network %s is IPv%s - no ip rule installed",
			clientIP, familyDigit(isClientIPv6), network, familyDigit(isNetworkIPv6))
	}

	// Add rule to use bypass table (not main!) for traffic to bypass network
	// Bypass table contains ONLY local network routes, NO default route
	// Priority is lower (checked first) than the default overlay routing rule
	bypassTable := strconv.Itoa(bypassRoutingTable)

	var addCmd *exec.Cmd
	if isNetworkIPv6 {
		// IPv6: use ip -6 rule and /128 prefix for single host
		addCmd = execCommand("ip", "-6", "rule", "add", "from", clientIP+"/128",
			"to", network, "lookup", bypassTable, "priority", priority) // #nosec G204
	} else {
		// IPv4: use standard ip rule and /32 prefix
		addCmd = execCommand("ip", "rule", "add", "from", clientIP+"/32",
			"to", network, "lookup", bypassTable, "priority", priority) // #nosec G204
	}

	if output, err := addCmd.CombinedOutput(); err != nil {
		// Check if rule already exists
		if strings.Contains(string(output), "File exists") {
			logger.Debug("Bypass rule already exists: from %s to %s", clientIP, network)
		} else {
			return fmt.Errorf("ip rule add bypass failed: %w (%s)", err, string(output))
		}
	} else {
		logger.Debug("Added bypass rule: from %s to %s lookup table %s priority %s (ipv6=%v)", clientIP, network, bypassTable, priority, isNetworkIPv6)
	}

	// For IPv6 bypass destinations: Table 50 must contain a matching route,
	// otherwise the kernel's rule-list fallthrough lands on the next per-client
	// rule (priority 1000 "from <clientV6> lookup xproto_client_*" /
	// overlay_client_*) and the packet is wrongly sent through the overlay
	// exit instead of being bypassed via eth0. ensureBypassRoutingTable() only
	// copies LOCAL main-table routes into table 50, so the same holds for
	// public IPv4 destinations (e.g. the operator's own servers that block the
	// exit provider's address). Add the destination explicitly here, resolved
	// to the current default gateway of its family.
	// Protocol/interface agnostic - applies to WG (shielded + non-shielded),
	// OpenVPN (tun*) and IPSec (xfrm) bypass rules alike.
	if isNetworkIPv6 {
		if err := ensureBypassRouteIPv6(network); err != nil {
			logger.Warning("Bypass route for %s in table %s not installed: %v (rule kept, route may be missing)", network, bypassTable, err)
		}
	} else if err := ensureBypassRouteIPv4(network); err != nil {
		logger.Warning("Bypass route for %s in table %s not installed: %v (rule kept, route may be missing)", network, bypassTable, err)
	}

	// Ensure the bypass RETURN path works. The upstream of a bypass
	// destination (a next-hop gateway, or the far side of a site-to-site
	// tunnel) generally has no route back for the client VIP, so replies
	// are lost. SNAT the client's bypass packets on the egress device the
	// bypass table actually uses -- universally, for any uplink/site2site
	// device -- excluding only overlay veths, the client shield/mobile
	// tunnel and the OpenVPN exit (see isBypassSnatEligibleDevice).
	// Protocol/interface agnostic: keyed on the resolved egress device,
	// shared by WG/AmneziaWG/OpenVPN bypass.
	w.ensureBypassEgressMasquerade(clientIP, network, isNetworkIPv6)

	return nil
}

// parseBypassEgressDevice extracts the "dev X" egress device from an
// `ip route show table <bypass> <network>` line. Returns "" if absent.
func parseBypassEgressDevice(routeOutput string) string {
	fields := strings.Fields(routeOutput)
	for i, f := range fields {
		if f == "dev" && i+1 < len(fields) {
			return fields[i+1]
		}
	}
	return ""
}

// isBypassSnatEligibleDevice reports whether dev is a legitimate bypass
// EGRESS device that should receive the client return-SNAT.
//
// The bypass routing table only ever resolves a destination to a
// forwarding device TOWARD that destination -- a plain uplink
// (eth*/en*), a site-to-site router (wgRouter*/any wg uplink), a
// bridge/bond/vlan, etc. -- never the client's own tunnel or the
// overlay exit. So we SNAT UNIVERSALLY (not limited to a specific
// interface name) and exclude only the devices where SNAT is provably
// wrong:
//   - overlay exit veths (v0-*/v1-*): the exit namespace owns its NAT
//   - client-facing shield/mobile tunnels (*Shield*, [a]wgMobile*):
//     these are ingress, never a bypass egress -- defensive
//   - the OpenVPN exit tunnel (tun*): bypass must never leave via the VPN
//   - loopback (lo)
//
// Everything else -- eth*, en*, wgRouter* and any other site-to-site
// uplink regardless of name, br*, bond*, vlan*, ... -- is eligible.
// This is intentionally universal: the previous eth*/en* allowlist left
// site-to-site-tunnel egress (and any other non-eth uplink) without a
// return path.
func isBypassSnatEligibleDevice(dev string) bool {
	if dev == "" || dev == "lo" {
		return false
	}
	if strings.HasPrefix(dev, "v0-") || strings.HasPrefix(dev, "v1-") {
		return false
	}
	if strings.HasPrefix(dev, "tun") {
		return false
	}
	if strings.HasPrefix(dev, "wgMobile") || strings.HasPrefix(dev, "awgMobile") {
		return false
	}
	if strings.Contains(dev, "Shield") {
		return false
	}
	return true
}

// ensureBypassEgressMasquerade installs an idempotent POSTROUTING
// MASQUERADE for the client's bypass packets on the egress device the
// bypass table actually uses for this destination, for any eligible
// device (see isBypassSnatEligibleDevice -- universal: every uplink and
// site-to-site router, excluding only overlay veths, the client tunnel
// and the OpenVPN exit). This makes the bypass return path work whether
// the destination is reached via a next-hop gateway or a site-to-site
// tunnel, since neither is guaranteed to route the client VIP back.
func (w *WebSocketAgent) ensureBypassEgressMasquerade(clientIP, network string, isIPv6 bool) {
	if clientIP == "" || network == "" {
		return
	}
	table := strconv.Itoa(bypassRoutingTable)

	var showCmd *exec.Cmd
	if isIPv6 {
		showCmd = execCommand("ip", "-6", "route", "show", "table", table, network) // #nosec G204
	} else {
		showCmd = execCommand("ip", "route", "show", "table", table, network) // #nosec G204
	}
	out, err := showCmd.CombinedOutput()
	if err != nil || len(out) == 0 {
		return
	}
	dev := parseBypassEgressDevice(string(out))
	if !isBypassSnatEligibleDevice(dev) {
		return // overlay veth / client tunnel / OpenVPN exit / lo
	}

	bin := "iptables"
	src := clientIP + "/32"
	if isIPv6 {
		bin = "ip6tables"
		src = clientIP + "/128"
	}
	checkCmd := execCommand(bin, "-t", "nat", "-C", "POSTROUTING",
		"-s", src, "-o", dev, "-j", "MASQUERADE") // #nosec G204
	if checkCmd.Run() == nil {
		return // already present
	}
	addCmd := execAppendOnce(bin, "-t", "nat", "-A", "POSTROUTING",
		"-s", src, "-o", dev, "-j", "MASQUERADE") // #nosec G204
	if output, err := addCmd.CombinedOutput(); err != nil {
		logger.Warning("Bypass egress MASQUERADE for %s -o %s failed: %v (%s)",
			src, dev, err, string(output))
		return
	}
	logger.Info("Added bypass egress MASQUERADE: %s -o %s (shielded bypass return path)", src, dev)
}

// ensureBypassRouteIPv6 installs a route for the given IPv6 destination
// network into the bypass routing table via the system's default IPv6
// gateway. Idempotent: returns nil if the route already exists.
//
// Why this exists:
//   - addBypassNetworkRule() sets up "from <clientV6>/128 to <network>
//     lookup 50 priority 500"
//   - Table 50 (bypass) contains only local / wgRouter* routes — no IPv6
//     default and no entries for public v6 destinations
//   - If the destination isn't in table 50, the kernel's rule-list walker
//     moves to the NEXT rule for that source, which for shielded clients
//     is priority 1000 "from <clientV6> lookup overlay_client_*/xproto_*"
//   - That per-client table has a v6 default via the overlay exit, so the
//     packet is wrongly routed through the exit namespace instead of
//     bypassed directly via eth0
//
// Adding a destination-specific route into table 50 ensures the lookup
// succeeds, letting the existing ip6tables MASQUERADE POSTROUTING rules
// on eth0 source-NAT the packet out the server's public v6.
//
// Non-breaking: the function only adds routes that don't exist; it never
// removes or modifies routes. IPv4 bypass behavior is untouched.
func ensureBypassRouteIPv6(network string) error {
	bypassTable := strconv.Itoa(bypassRoutingTable)

	// Skip if route already present in table 50 for this exact destination.
	checkCmd := execCommand("ip", "-6", "route", "show", network, "table", bypassTable) // #nosec G204
	if out, err := checkCmd.Output(); err == nil && len(strings.TrimSpace(string(out))) > 0 {
		logger.Debug("Bypass IPv6 route for %s already present in table %s", network, bypassTable)
		return nil
	}

	// Resolve the system's IPv6 default gateway dynamically.
	// No hardcoded values — must work regardless of hosting provider.
	gateway, outDev, err := getDefaultIPv6Gateway()
	if err != nil {
		return fmt.Errorf("default IPv6 gateway unresolved: %w", err)
	}
	if gateway == "" || outDev == "" {
		return fmt.Errorf("default IPv6 gateway empty (gw=%q, dev=%q)", gateway, outDev)
	}

	addCmd := execCommand("ip", "-6", "route", "add", network,
		"via", gateway, "dev", outDev, "table", bypassTable) // #nosec G204
	if output, err := addCmd.CombinedOutput(); err != nil {
		if strings.Contains(string(output), "File exists") {
			return nil
		}
		return fmt.Errorf("ip -6 route add %s via %s dev %s table %s failed: %w (%s)",
			network, gateway, outDev, bypassTable, err, strings.TrimSpace(string(output)))
	}

	logger.Info("Added IPv6 bypass route: %s via %s dev %s table %s", network, gateway, outDev, bypassTable)
	return nil
}

// ensureBypassRouteIPv4 is the IPv4 counterpart of ensureBypassRouteIPv6:
// it installs a route for a PUBLIC IPv4 bypass destination into the bypass
// routing table via the system's default IPv4 gateway. Idempotent.
//
// Private, shared (100.64.0.0/10), loopback and link-local destinations are
// left alone: they belong to a LAN or site-to-site router whose route
// ensureBypassRoutingTable() mirrors into table 50, and sending them to the
// internet gateway while that router is down would leak them. A destination
// that table 50 already covers (exact or wider route) is left alone too.
func ensureBypassRouteIPv4(network string) error {
	prefix, err := netip.ParsePrefix(network)
	if err != nil {
		addr, addrErr := netip.ParseAddr(network)
		if addrErr != nil {
			return fmt.Errorf("invalid IPv4 bypass network %q: %w", network, err)
		}
		prefix = netip.PrefixFrom(addr, addr.BitLen())
	}
	addr := prefix.Masked().Addr()
	if !addr.Is4() || !addr.IsGlobalUnicast() || addr.IsPrivate() ||
		netip.MustParsePrefix("100.64.0.0/10").Contains(addr) {
		return nil
	}
	network = prefix.Masked().String()
	bypassTable := strconv.Itoa(bypassRoutingTable)

	checkCmd := execCommand("ip", "-4", "route", "show", "table", bypassTable, "match", network) // #nosec G204
	if out, err := checkCmd.Output(); err == nil && len(strings.TrimSpace(string(out))) > 0 {
		logger.Debug("Bypass IPv4 route covering %s already present in table %s", network, bypassTable)
		return nil
	}

	gateway, outDev, onlink, err := getDefaultIPv4Gateway()
	if err != nil {
		return fmt.Errorf("default IPv4 gateway unresolved: %w", err)
	}

	args := []string{"-4", "route", "add", network, "via", gateway, "dev", outDev}
	if onlink {
		args = append(args, "onlink")
	}
	args = append(args, "table", bypassTable)
	addCmd := execCommand("ip", args...) // #nosec G204
	if output, err := addCmd.CombinedOutput(); err != nil {
		if strings.Contains(string(output), "File exists") {
			return nil
		}
		return fmt.Errorf("ip %s failed: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(string(output)))
	}

	logger.Info("Added IPv4 bypass route: %s via %s dev %s table %s", network, gateway, outDev, bypassTable)
	return nil
}

// getDefaultIPv4Gateway parses `ip -4 route show default` and returns the
// gateway, outbound device and onlink flag of the first default route.
// The onlink flag matters on hosts whose gateway is outside the interface
// subnet (common at hosting providers): copying the route without it fails.
func getDefaultIPv4Gateway() (gateway string, outDev string, onlink bool, err error) {
	cmd := execCommand("ip", "-4", "route", "show", "default") // #nosec G204
	output, err := cmd.Output()
	if err != nil {
		return "", "", false, fmt.Errorf("ip -4 route show default failed: %w", err)
	}
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "default" {
			continue
		}
		gateway, outDev, onlink = "", "", false
		for i, f := range fields {
			switch {
			case f == "via" && i+1 < len(fields):
				gateway = fields[i+1]
			case f == "dev" && i+1 < len(fields):
				outDev = fields[i+1]
			case f == "onlink":
				onlink = true
			}
		}
		if gateway != "" && outDev != "" {
			return gateway, outDev, onlink, nil
		}
	}
	return "", "", false, fmt.Errorf("no IPv4 default route found")
}

// getDefaultIPv6Gateway parses `ip -6 route show default` and returns the
// gateway IP and outbound device of the first (lowest-metric) default
// route. Returns error if no default route is configured.
func getDefaultIPv6Gateway() (gateway string, outDev string, err error) {
	cmd := execCommand("ip", "-6", "route", "show", "default") // #nosec G204
	output, err := cmd.Output()
	if err != nil {
		return "", "", fmt.Errorf("ip -6 route show default failed: %w", err)
	}

	// Example output: "default via 2001:db8:a:1c61::2 dev eth0 metric 1024 pref medium"
	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "default") {
			continue
		}
		fields := strings.Fields(line)
		for i := 0; i < len(fields)-1; i++ {
			switch fields[i] {
			case "via":
				gateway = fields[i+1]
			case "dev":
				outDev = fields[i+1]
			}
		}
		if gateway != "" && outDev != "" {
			return gateway, outDev, nil
		}
	}

	return "", "", fmt.Errorf("no IPv6 default route found")
}

// ============================================================================
// ROUTING REMOVAL
// ============================================================================

// removeOverlayClientRoutingCommand removes routing rules for a client peer
func (w *WebSocketAgent) removeOverlayClientRoutingCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	clientPeerID, _ := args["client_peer_id"].(float64)
	clientIP, _ := args["client_ip"].(string)

	if clientPeerID == 0 {
		return &CommandResult{Success: false, Error: "client_peer_id required"}
	}

	clientPeerIDInt := int(clientPeerID)
	tableNum := overlayClientTableBase + clientPeerIDInt

	logger.Info("Removing overlay client routing for peer %d", clientPeerIDInt)

	// Every step below used to discard its error ("Ignore errors") and the
	// command reported Success unconditionally: a client whose rules could not
	// be deleted stayed routed through the exit while the gateway recorded the
	// routing as removed. Removal is idempotent, so a delete that fails because
	// the rule is already gone must not be called a failure either -- hence the
	// verdict is the VERIFIED END STATE, not the exit code of each command.
	problems := []string{}

	// Step 1: Remove bypass rules
	if clientIP != "" {
		if err := w.removeBypassRulesForClient(clientIP); err != nil {
			problems = append(problems, err.Error())
		}
	}

	// Step 2: Remove main routing rule (delete-and-verify; duplicates possible)
	if clientIP != "" {
		problems = append(problems, w.removeClientRoutingRule(clientIP)...)
	}

	// Step 3: Flush routing table. An empty or never-materialised table makes
	// `flush` exit non-zero on some kernels, so the flush's own exit code is
	// not the verdict -- the leftover-routes check is.
	flushCmd := execCommand("ip", "route", "flush", "table", strconv.Itoa(tableNum)) // #nosec G204
	if out, err := flushCmd.CombinedOutput(); err != nil {
		logger.Debug("route flush table %d: %v (%s)", tableNum, err, strings.TrimSpace(string(out)))
	}
	left, err := routesInTable(tableNum)
	switch {
	case err != nil:
		problems = append(problems, fmt.Sprintf("cannot verify routing table %d is empty: %v", tableNum, err))
	case left != "":
		problems = append(problems, fmt.Sprintf("routing table %d still holds routes after flush: %s",
			tableNum, strings.Join(strings.Fields(left), " ")))
	}

	executionTime := time.Since(startTime).Milliseconds()
	errMsg := ""
	if len(problems) > 0 {
		errMsg = fmt.Sprintf("overlay client routing for peer %d NOT fully removed: %s",
			clientPeerIDInt, strings.Join(problems, "; "))
		logger.Error("remove_overlay_client_routing FAILED: %s", errMsg)
	} else {
		logger.Info("Removed overlay client routing for peer %d in %dms", clientPeerIDInt, executionTime)
	}

	return &CommandResult{
		Success: errMsg == "",
		Error:   errMsg,
		Result: map[string]interface{}{
			"client_peer_id":    clientPeerIDInt,
			"routing_table":     tableNum,
			"problems":          problems,
			"execution_time_ms": executionTime,
		},
	}
}

// removeClientRoutingRule deletes the client's priority-1000 routing rules and
// VERIFIES they are gone. `ip rule add` does not deduplicate, so the same rule
// can exist several times over and a single `ip rule del` removes only one of
// them -- leaving the client routed through the exit. Returns the problems that
// must be reported; an empty slice means the kernel holds no such rule any more.
func (w *WebSocketAgent) removeClientRoutingRule(clientIP string) []string {
	priority := strconv.Itoa(overlayClientRulePriority)

	for attempt := 0; attempt <= maxRuleDeleteAttempts; attempt++ {
		residue, err := clientRuleResidue(clientIP, priority)
		if err != nil {
			return []string{fmt.Sprintf("cannot verify removal of routing rules for %s: %v", clientIP, err)}
		}
		if len(residue) == 0 {
			return nil
		}
		if attempt == maxRuleDeleteAttempts {
			return []string{fmt.Sprintf("routing rule(s) for %s still present after %d delete attempts: %s",
				clientIP, maxRuleDeleteAttempts, strings.Join(residue, " | "))}
		}
		delCmd := execCommand("ip", "rule", "del", "from", clientIP+"/32",
			"priority", priority) // #nosec G204
		if out, err := delCmd.CombinedOutput(); err != nil {
			return []string{fmt.Sprintf("ip rule del from %s priority %s failed: %v (%s)",
				clientIP, priority, err, strings.TrimSpace(string(out)))}
		}
	}
	return nil
}

// clientRuleResidue returns the ip-rule lines that still reference clientIP at
// the given priority. A non-nil error means the kernel state could not be read
// at all -- which must be reported, never assumed clean.
func clientRuleResidue(clientIP, priority string) ([]string, error) {
	out, err := execCommand("ip", "rule", "list").Output() // #nosec G204
	if err != nil {
		return nil, fmt.Errorf("ip rule list failed: %w", err)
	}
	var lines []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, priority+":") && strings.Contains(line, clientIP) {
			lines = append(lines, line)
		}
	}
	return lines, nil
}

// routesInTable returns the (trimmed) contents of a routing table, or an error
// when the table cannot be read.
func routesInTable(tableNum int) (string, error) {
	out, err := execCommand("ip", "route", "show", "table", strconv.Itoa(tableNum)).Output() // #nosec G204
	if err != nil {
		return "", fmt.Errorf("ip route show table %d failed: %w", tableNum, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// ============================================================================
// STATUS AND DIAGNOSTICS
// ============================================================================

// getOverlayClientRoutingStatusCommand returns routing status for a client
func (w *WebSocketAgent) getOverlayClientRoutingStatusCommand(args map[string]interface{}) *CommandResult {
	clientPeerID, _ := args["client_peer_id"].(float64)

	if clientPeerID == 0 {
		return &CommandResult{Success: false, Error: "client_peer_id required"}
	}

	clientPeerIDInt := int(clientPeerID)
	tableNum := overlayClientTableBase + clientPeerIDInt

	status := map[string]interface{}{
		"client_peer_id": clientPeerIDInt,
		"routing_table":  tableNum,
	}

	// Get routing table contents
	routeCmd := execCommand("ip", "route", "show", "table", strconv.Itoa(tableNum)) // #nosec G204
	if output, err := routeCmd.Output(); err == nil {
		status["routes"] = strings.TrimSpace(string(output))
	}

	// Get ip rules for this table
	ruleCmd := execCommand("ip", "rule", "list") // #nosec G204
	if output, err := ruleCmd.Output(); err == nil {
		var clientRules []string
		tableStr := fmt.Sprintf("lookup %d", tableNum)
		for _, line := range strings.Split(string(output), "\n") {
			if strings.Contains(line, tableStr) {
				clientRules = append(clientRules, strings.TrimSpace(line))
			}
		}
		status["rules"] = clientRules
	}

	// Get bypass rules
	priority := strconv.Itoa(bypassNetworkRulePriority)
	ruleCmd2 := execCommand("ip", "rule", "list") // #nosec G204
	if output, err := ruleCmd2.Output(); err == nil {
		var bypassRules []string
		for _, line := range strings.Split(string(output), "\n") {
			if strings.Contains(line, priority+":") {
				bypassRules = append(bypassRules, strings.TrimSpace(line))
			}
		}
		status["bypass_rules"] = bypassRules
	}

	return &CommandResult{
		Success: true,
		Result:  status,
	}
}

// ============================================================================
// IPV6 ROUTING SUPPORT
// ============================================================================
//
// Dual-stack VIP routing for IPSec clients with both IPv4 and IPv6 virtual IPs.
// Mirrors the IPv4 routing primitives using ip -6, ip6tables, and IPv6 addresses.

// setupClientRoutingTableIPv6 sets up an IPv6 default route in the routing table.
// Reuses the same table number as IPv4 - Linux supports dual-stack in a single table.
func (w *WebSocketAgent) setupClientRoutingTableIPv6(tableNum int, gatewayIPv4 string, exitPeerID int) error {
	table := strconv.Itoa(tableNum)
	veth0 := fmt.Sprintf("v0-%d", exitPeerID)

	// Get the link-local IPv6 address of the namespace-side veth.
	// Without a gateway, the kernel sends NDP for the destination IP on the link,
	// which never resolves because internet IPs aren't on the local link.
	// Using the link-local as gateway makes the kernel send to the veth peer
	// which then routes inside the namespace.
	nsVethLL := getNamespaceVethLinkLocalIPv6ForExit("wireguard", exitPeerID)
	if nsVethLL != "" {
		routeCmd := execCommand("ip", "-6", "route", "replace", "default",
			"via", nsVethLL, "dev", veth0, "table", table) // #nosec G204
		if output, err := routeCmd.CombinedOutput(); err != nil {
			// Fallback to device-only route
			logger.Warning("IPv6 route via link-local failed (%v: %s), falling back to dev-only", err, string(output))
			_ = execCommand("ip", "-6", "route", "replace", "default",
				"dev", veth0, "table", table).Run()
		} else {
			logger.Debug("Setup IPv6 routing table %d: default via %s dev %s", tableNum, nsVethLL, veth0)
			return nil
		}
	} else {
		// No link-local found, use device-only (may not work for all destinations)
		_ = execCommand("ip", "-6", "route", "replace", "default",
			"dev", veth0, "table", table).Run()
	}

	logger.Debug("Setup IPv6 routing table %d with default dev %s", tableNum, veth0)
	return nil
}

// addClientRoutingRuleIPv6 adds IPv6 policy routing rules for a client's IPv6 VIP.
func (w *WebSocketAgent) addClientRoutingRuleIPv6(clientIPv6 string, tableNum int) error {
	table := strconv.Itoa(tableNum)
	mark := fmt.Sprintf("0x%x", tableNum)

	// Step 0: Clean up stale IPv6 MARK rules (same logic as IPv4 cleanupStaleMarkRules).
	// Handles both same-mark-different-IP and same-IP-different-mark scenarios.
	w.cleanupStaleMarkRulesIPv6(mark, clientIPv6)

	// Step 1: ip6tables mangle PREROUTING rule to mark IPv6 packets from this client.
	// Use -I (insert) to keep source marks before any domain routing jump.
	checkMarkCmd := execCommand("ip6tables", "-t", "mangle", "-C", "PREROUTING",
		"-s", clientIPv6, "-j", "MARK", "--set-mark", mark) // #nosec G204
	if checkMarkCmd.Run() != nil {
		addMarkCmd := execCommand("ip6tables", "-t", "mangle", "-I", "PREROUTING",
			"-s", clientIPv6, "-j", "MARK", "--set-mark", mark) // #nosec G204
		if output, err := addMarkCmd.CombinedOutput(); err != nil {
			logger.Warning("Failed to add ip6tables mangle mark rule: %v (%s)", err, string(output))
		} else {
			logger.Debug("Added ip6tables mangle mark rule for %s -> mark %s (inserted before DR jump)", clientIPv6, mark)
		}
	}

	// Step 2: IPv6 fwmark ip rule
	fwmarkPriority := strconv.Itoa(overlayClientRulePriority - 1)
	delFwmarkCmd := execCommand("ip", "-6", "rule", "del", "fwmark", mark, "priority", fwmarkPriority) // #nosec G204
	_ = delFwmarkCmd.Run()

	addFwmarkCmd := execCommand("ip", "-6", "rule", "add", "fwmark", mark,
		"table", table, "priority", fwmarkPriority) // #nosec G204
	if output, err := addFwmarkCmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to add IPv6 fwmark rule: %v (%s)", err, string(output))
	}

	// Step 3: IPv6 source-based ip rule
	srcPriority := strconv.Itoa(overlayClientRulePriority)
	delSrcCmd := execCommand("ip", "-6", "rule", "del", "from", clientIPv6+"/128", "priority", srcPriority) // #nosec G204
	_ = delSrcCmd.Run()

	addSrcCmd := execCommand("ip", "-6", "rule", "add", "from", clientIPv6+"/128",
		"table", table, "priority", srcPriority) // #nosec G204
	if output, err := addSrcCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ip -6 rule add (source) failed: %w (%s)", err, string(output))
	}

	// Ensure the v6 source is ACCEPTed in FORWARD ahead of the default-deny ACL
	// (same rationale as the IPv4 path — see ensureClientForwardAccept).
	w.ensureClientForwardAccept(clientIPv6)

	logger.Debug("Added IPv6 routing rules for %s: mark=%s, table=%s", clientIPv6, mark, table)
	return nil
}

// ensureNATMasqueradeIPv6 ensures IPv6 MASQUERADE is set up in the exit namespace.
func (w *WebSocketAgent) ensureNATMasqueradeIPv6(exitPeerID int, exitNamespace, exitProtocol string) error {
	tunnelInterface, err := w.resolveExitTunnelInterface(exitNamespace, exitProtocol)
	if err != nil {
		return err
	}

	checkCmd := execCommand("ip", "netns", "exec", exitNamespace,
		"ip6tables", "-t", "nat", "-C", "POSTROUTING",
		"-o", tunnelInterface, "-j", "MASQUERADE") // #nosec G204
	if checkCmd.Run() == nil {
		return nil
	}

	addCmd := execAppendOnce("ip", "netns", "exec", exitNamespace,
		"ip6tables", "-t", "nat", "-A", "POSTROUTING",
		"-o", tunnelInterface, "-j", "MASQUERADE") // #nosec G204
	if output, err := addCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ip6tables MASQUERADE in namespace %s failed: %w (%s)", exitNamespace, err, string(output))
	}

	logger.Info("Added IPv6 NAT MASQUERADE in namespace %s on interface %s", exitNamespace, tunnelInterface)
	return nil
}

// ensureVIPSubnetMasqueradeIPv6 ensures an ip6tables MASQUERADE rule for the given IPv6 VIP.
// Derives the actual pool prefix from swanctl instead of hardcoding /112.
//
// Two rules are installed (RETURN before MASQUERADE):
//  1. RETURN when output interface is v0-* (overlay veth). This prevents
//     pre-MASQUERADE for traffic destined into an overlay namespace. Without
//     this, packets going to an overlay exit would be rewritten to the main
//     netns eth0 IPv6 before entering the namespace, causing the namespace's
//     own MASQUERADE + return-route logic to fail (reply un-NAT'd to the eth0
//     IPv6 has no specific route in the namespace and falls through to the
//     overlay tunnel default route — silent drop, 30s TCP hang).
//  2. MASQUERADE without -o for all other output interfaces. This catches both
//     policy-based and xfrmi-based IPSec paths on Proxmox LXC, where
//     xfrm-decapsulated packets may traverse nat POSTROUTING without an
//     explicit output interface set.
func (w *WebSocketAgent) ensureVIPSubnetMasqueradeIPv6(ipv6VIP string) error {
	if ipv6VIP == "" {
		return nil
	}

	subnet := w.getIPv6VIPSubnet(ipv6VIP)
	if subnet == "" {
		return fmt.Errorf("cannot derive IPv6 subnet from VIP %s", ipv6VIP)
	}

	// Rule 1: RETURN for overlay veth output (v0-*).
	checkReturn := execCommand("ip6tables", "-t", "nat", "-C", "POSTROUTING",
		"-s", subnet, "-o", "v0-+", "-j", "RETURN") // #nosec G204
	if checkReturn.Run() != nil {
		addReturn := execCommand("ip6tables", "-t", "nat", "-I", "POSTROUTING", "1",
			"-s", subnet, "-o", "v0-+", "-j", "RETURN") // #nosec G204
		if output, err := addReturn.CombinedOutput(); err != nil {
			return fmt.Errorf("ip6tables RETURN for %s (v0-*) failed: %w (%s)", subnet, err, string(output))
		}
		logger.Info("Added IPv6 VIP subnet RETURN for %s on v0-* (skip pre-MASQUERADE into overlay namespaces)", subnet)
	}

	// Rule 2: MASQUERADE for everything else.
	checkMasq := execCommand("ip6tables", "-t", "nat", "-C", "POSTROUTING",
		"-s", subnet, "-j", "MASQUERADE") // #nosec G204
	if checkMasq.Run() == nil {
		return nil
	}

	addMasq := execAppendOnce("ip6tables", "-t", "nat", "-A", "POSTROUTING",
		"-s", subnet, "-j", "MASQUERADE") // #nosec G204
	if output, err := addMasq.CombinedOutput(); err != nil {
		return fmt.Errorf("ip6tables MASQUERADE for %s failed: %w (%s)", subnet, err, string(output))
	}

	logger.Info("Added IPv6 VIP subnet MASQUERADE for %s (no -o for xfrm compat)", subnet)
	return nil
}

// ensureVPNPoolMasqueradeIPv6 ensures pool-wide ip6tables MASQUERADE for
// a VPN server interface's IPv6 virtual-IP pool. Called at interface
// start (both IPSec and OpenVPN) so the rule exists BEFORE the first
// client connects -- previously NAT was only created lazily by
// ensureVIPSubnetMasqueradeIPv6 once a client with an actual v6 VIP
// completed its overlay-routing setup, which left freshly-deployed
// twins with no v6 NAT until the first client connected (observable as
// "tunnel up but whatismyip shows home IPv6" on the twin until the
// first lucky client triggered the lazy installer).
//
// Two-rule structure mirrors ensureVIPSubnetMasqueradeIPv6:
//  1. RETURN for overlay veth output (v0-*) so pre-MASQUERADE does not
//     rewrite packets entering an overlay-exit namespace.
//  2. MASQUERADE without -o catch-all for the IPSec/xfrm-decapsulated
//     path on Proxmox LXC where the output interface is not set when
//     packets traverse nat POSTROUTING.
func (w *WebSocketAgent) ensureVPNPoolMasqueradeIPv6(poolCIDR string) error {
	poolCIDR = strings.TrimSpace(poolCIDR)
	if poolCIDR == "" || !strings.Contains(poolCIDR, ":") {
		return nil
	}

	// Rule 1: RETURN for overlay veth.
	checkReturn := execCommand("ip6tables", "-t", "nat", "-C", "POSTROUTING",
		"-s", poolCIDR, "-o", "v0-+", "-j", "RETURN") // #nosec G204
	if checkReturn.Run() != nil {
		addReturn := execCommand("ip6tables", "-t", "nat", "-I", "POSTROUTING", "1",
			"-s", poolCIDR, "-o", "v0-+", "-j", "RETURN") // #nosec G204
		if output, err := addReturn.CombinedOutput(); err != nil {
			return fmt.Errorf("ip6tables RETURN for %s (v0-*) failed: %w (%s)", poolCIDR, err, string(output))
		}
		logger.Info("[IPSecPoolMasqV6] RETURN for %s on v0-* installed", poolCIDR)
	}

	// Rule 2: MASQUERADE catch-all.
	checkMasq := execCommand("ip6tables", "-t", "nat", "-C", "POSTROUTING",
		"-s", poolCIDR, "-j", "MASQUERADE") // #nosec G204
	if checkMasq.Run() == nil {
		return nil
	}
	addMasq := execAppendOnce("ip6tables", "-t", "nat", "-A", "POSTROUTING",
		"-s", poolCIDR, "-j", "MASQUERADE") // #nosec G204
	if output, err := addMasq.CombinedOutput(); err != nil {
		return fmt.Errorf("ip6tables MASQUERADE for %s failed: %w (%s)", poolCIDR, err, string(output))
	}
	logger.Info("[IPSecPoolMasqV6] MASQUERADE for %s installed", poolCIDR)
	return nil
}

// getIPv6VIPSubnet derives the IPv6 subnet from a VIP address by querying
// the strongSwan pool configuration for the actual prefix length.
// Falls back to /112 only if the pool cannot be determined.
func (w *WebSocketAgent) getIPv6VIPSubnet(ipv6VIP string) string {
	ip := net.ParseIP(ipv6VIP)
	if ip == nil {
		return ""
	}

	// Try to find the actual pool prefix from swanctl --list-pools
	poolCmd := execCommand("swanctl", "--list-pools")
	if output, err := poolCmd.Output(); err == nil {
		for _, line := range strings.Split(string(output), "\n") {
			fields := strings.Fields(strings.TrimSpace(line))
			if len(fields) < 2 {
				continue
			}
			poolBase := net.ParseIP(fields[1])
			if poolBase == nil || poolBase.To4() != nil {
				continue // skip IPv4 pools
			}
			// Check if the VIP belongs to this pool's network
			// Determine prefix from pool size (last number in "1 / 0 / 2147483646")
			poolSize := 0
			for i := len(fields) - 1; i >= 0; i-- {
				if n, pErr := fmt.Sscanf(fields[i], "%d", &poolSize); n == 1 && pErr == nil && poolSize > 0 {
					break
				}
			}
			prefix := 112
			if poolSize > 65534 {
				prefix = 64
			}
			_, poolNet, pErr := net.ParseCIDR(fmt.Sprintf("%s/%d", poolBase.String(), prefix))
			if pErr != nil {
				continue
			}
			if poolNet.Contains(ip) {
				return poolNet.String()
			}
		}
	}

	// Fallback: /112 (conservative default for small pools)
	ip16 := ip.To16()
	if ip16 == nil {
		return ""
	}
	ip16[14] = 0
	ip16[15] = 0
	return ip16.String() + "/112"
}

// cleanupStaleMarkRulesIPv6 is the IPv6 equivalent of cleanupStaleMarkRules.
// Removes stale ip6tables mangle PREROUTING MARK rules for:
//  1. Same mark, different IP (VIP changed)
//  2. Same IP, different mark (exit/table changed)
func (w *WebSocketAgent) cleanupStaleMarkRulesIPv6(mark, currentClientIPv6 string) {
	listCmd := execCommand("ip6tables", "-t", "mangle", "-S", "PREROUTING") // #nosec G204
	output, err := listCmd.Output()
	if err != nil {
		return
	}

	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		if !strings.Contains(line, "MARK") {
			continue
		}
		parts := strings.Fields(line)
		srcIP := ""
		ruleMark := ""
		for i, p := range parts {
			if p == "-s" && i+1 < len(parts) {
				srcIP = strings.TrimSuffix(parts[i+1], "/128")
			}
			if p == "--set-xmark" && i+1 < len(parts) {
				ruleMark = strings.Split(parts[i+1], "/")[0]
			}
			if p == "--set-mark" && i+1 < len(parts) {
				ruleMark = parts[i+1]
			}
		}
		if srcIP == "" || ruleMark == "" {
			continue
		}

		if ruleMark == mark && srcIP != currentClientIPv6 {
			logger.Info("Removing stale IPv6 MARK rule for old VIP %s (mark=%s)", srcIP, mark)
			delCmd := execCommand("ip6tables", "-t", "mangle", "-D", "PREROUTING",
				"-s", srcIP, "-j", "MARK", "--set-mark", ruleMark) // #nosec G204
			_ = delCmd.Run()
		}

		if srcIP == currentClientIPv6 && ruleMark != mark {
			logger.Info("Removing stale IPv6 MARK rule for %s with old mark %s (new mark=%s)", srcIP, ruleMark, mark)
			delCmd := execCommand("ip6tables", "-t", "mangle", "-D", "PREROUTING",
				"-s", srcIP, "-j", "MARK", "--set-mark", ruleMark) // #nosec G204
			_ = delCmd.Run()
		}
	}
}

// removeAllMarkRulesForMarkIPv6 removes ALL ip6tables mangle PREROUTING rules that set
// the given mark value, regardless of source IP.
func (w *WebSocketAgent) removeAllMarkRulesForMarkIPv6(mark string) {
	listCmd := execCommand("ip6tables", "-t", "mangle", "-S", "PREROUTING") // #nosec G204
	output, err := listCmd.Output()
	if err != nil {
		return
	}

	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		if !strings.Contains(line, mark) || !strings.Contains(line, "MARK") {
			continue
		}
		parts := strings.Fields(line)
		srcIP := ""
		for i, p := range parts {
			if p == "-s" && i+1 < len(parts) {
				srcIP = parts[i+1]
				break
			}
		}
		if srcIP == "" {
			continue
		}
		logger.Info("Removing IPv6 MARK rule for %s (mark=%s)", srcIP, mark)
		delCmd := execCommand("ip6tables", "-t", "mangle", "-D", "PREROUTING",
			"-s", srcIP, "-j", "MARK", "--set-mark", mark) // #nosec G204
		_ = delCmd.Run()
	}
}

// removeIPv6RulesForTable removes all IPv6 ip rules referencing the given routing table.
func (w *WebSocketAgent) removeIPv6RulesForTable(tableNum int) {
	table := strconv.Itoa(tableNum)
	listCmd := execCommand("ip", "-6", "rule", "show") // #nosec G204
	output, err := listCmd.Output()
	if err != nil {
		return
	}

	for _, line := range strings.Split(string(output), "\n") {
		if !strings.Contains(line, "lookup "+table) {
			continue
		}
		// Parse priority from the line (format: "999:  from ...")
		parts := strings.SplitN(strings.TrimSpace(line), ":", 2)
		if len(parts) < 2 {
			continue
		}
		priority := strings.TrimSpace(parts[0])
		logger.Info("Removing IPv6 ip rule for table %s (priority %s)", table, priority)

		// Extract "from" clause if present
		fromIdx := strings.Index(line, "from ")
		if fromIdx >= 0 {
			rest := line[fromIdx+5:]
			from := strings.Fields(rest)[0]
			delCmd := execCommand("ip", "-6", "rule", "del", "from", from,
				"priority", priority) // #nosec G204
			_ = delCmd.Run()
		} else if strings.Contains(line, "fwmark") {
			// fwmark rule
			fwmarkIdx := strings.Index(line, "fwmark ")
			if fwmarkIdx >= 0 {
				rest := line[fwmarkIdx+7:]
				fwmark := strings.Fields(rest)[0]
				delCmd := execCommand("ip", "-6", "rule", "del", "fwmark", fwmark,
					"priority", priority) // #nosec G204
				_ = delCmd.Run()
			}
		}
	}
}

// ============================================================================
// OVERLAY CLIENT ROUTING INVENTORY (ADR-008)
// ============================================================================
//
// listOverlayClientRoutingCommand enumerates the kernel-level overlay-client
// routing artefacts the agent currently holds. Read-only — this is the
// observation side of the cleanup-worker design in ADR-008. The agent never
// accesses the gateway database; it reports only what it can see locally
// via `ip rule` and `ip route`. The gateway worker then diffs this report
// against its own DB-derived expected set and decides which entries are
// orphans. This preserves the single-responsibility split: gateway owns
// DB, agent owns system integration.
//
// The returned payload has three top-level keys:
//   - ip_rules     — priority-1000 rules (the per-client source-based
//                    rules installed by setup_overlay_client_routing and
//                    apply_cross_protocol_routing). Both IPv4 and IPv6.
//                    Each entry captures the source IP (or fwmark) and
//                    the target table name.
//   - tables       — every `overlay_client_<N>` / `xproto_client_<N>`
//                    table present in the kernel, with a one-line summary
//                    of its contents (we return the default route plus
//                    one representative on-link route so the gateway can
//                    sanity-check the exit-namespace veth pointer).
//   - collected_at — agent-local timestamp for staleness accounting on
//                    the gateway side.

func (w *WebSocketAgent) listOverlayClientRoutingCommand(args map[string]interface{}) *CommandResult {
	_ = args // no input arguments

	startTime := time.Now()
	result := map[string]interface{}{
		"collected_at": startTime.UTC().Format(time.RFC3339),
	}

	// Collect IPv4 + IPv6 priority-1000 rules.
	ipRules := []map[string]interface{}{}
	for _, family := range []string{"4", "6"} {
		var cmd *exec.Cmd
		if family == "6" {
			cmd = execCommand("ip", "-6", "rule", "list")
		} else {
			cmd = execCommand("ip", "rule", "list")
		}
		out, err := cmd.Output()
		if err != nil {
			logger.Debug("list_overlay_client_routing: failed to list ip rules (family=%s): %v", family, err)
			continue
		}
		for _, line := range strings.Split(string(out), "\n") {
			line = strings.TrimSpace(line)
			// We only care about priority 1000 entries that lookup a
			// per-client table. Priority 500 (bypass) and 999 (fwmark)
			// are unrelated and stay out of this report.
			// Accept both priority-1000 (overlay client routing) and
			// priority-500 (bypass-network split-tunnel exceptions).
			// Bypass rules are critical for verifying that client→internal-
			// LAN traffic bypasses the overlay namespace and goes via the
			// agent's main routing table (e.g. eth1 backhaul). Without
			// dumping them we couldn't see why a "bypass" config didn't
			// take effect.
			isOverlay := strings.HasPrefix(line, strconv.Itoa(overlayClientRulePriority)+":")
			isBypass := strings.HasPrefix(line, strconv.Itoa(bypassNetworkRulePriority)+":")
			if !isOverlay && !isBypass {
				continue
			}
			if isOverlay && !strings.Contains(line, "overlay_client_") && !strings.Contains(line, "xproto_client_") {
				continue
			}
			if isBypass && !strings.Contains(line, strconv.Itoa(bypassRoutingTable)) {
				continue
			}
			entry := parseRulePriority1000(line, family)
			if entry != nil {
				ipRules = append(ipRules, entry)
			}
		}
	}
	result["ip_rules"] = ipRules

	// Collect overlay_client_* / xproto_client_* tables. The kernel keeps
	// only named tables it has actually written to; after a flush the
	// kernel drops the table entry even though /etc/iproute2/rt_tables
	// may still carry the alias. We enumerate from `ip route show table all`
	// which reflects only live tables, then query each by name.
	tables := map[string]map[string]interface{}{}
	for _, family := range []string{"4", "6"} {
		var cmd *exec.Cmd
		if family == "6" {
			cmd = execCommand("ip", "-6", "route", "show", "table", "all")
		} else {
			cmd = execCommand("ip", "route", "show", "table", "all")
		}
		out, err := cmd.Output()
		if err != nil {
			logger.Debug("list_overlay_client_routing: failed to list routes (family=%s): %v", family, err)
			continue
		}
		for _, line := range strings.Split(string(out), "\n") {
			line = strings.TrimSpace(line)
			idx := strings.Index(line, "table ")
			if idx < 0 {
				continue
			}
			tableName := strings.Fields(line[idx+len("table "):])[0]
			// Accept overlay client tables (per-VIP) and the bypass-
			// routing table (`50`) which holds the main-table snapshot
			// every bypass-network rule looks up against.
			if !strings.HasPrefix(tableName, "overlay_client_") &&
				!strings.HasPrefix(tableName, "xproto_client_") &&
				tableName != strconv.Itoa(bypassRoutingTable) {
				continue
			}
			// Key by name+family so v4 and v6 entries for the same table
			// coexist in the report. The previous name-only key let the
			// v4 iteration claim the slot and silently dropped every v6
			// route — making it look like overlay tables had no v6 default
			// even when the kernel actually held one. That false negative
			// led us to chase a phantom IPv6 bug; the bug was here.
			tableKey := tableName + ":" + family
			if _, exists := tables[tableKey]; exists {
				continue
			}
			// Query the table body so the gateway can see what the
			// default route currently points at (useful to distinguish
			// stale from current tables that share the same name).
			var bodyCmd *exec.Cmd
			if family == "6" {
				bodyCmd = execCommand("ip", "-6", "route", "show", "table", tableName)
			} else {
				bodyCmd = execCommand("ip", "route", "show", "table", tableName)
			}
			bodyOut, _ := bodyCmd.Output()
			body := strings.TrimSpace(string(bodyOut))
			tables[tableKey] = map[string]interface{}{
				"name":    tableName,
				"family":  "ipv" + family,
				"body":    body,
				"default": extractDefaultRouteLine(body),
			}
		}
	}
	tableList := make([]map[string]interface{}, 0, len(tables))
	for _, t := range tables {
		tableList = append(tableList, t)
	}
	result["tables"] = tableList

	// iptables nat PREROUTING + OUTPUT dumps with packet counters so we can
	// see live whether the cross-agent DNS-DNAT rules are actually being
	// hit. Needed to debug the IPSec/xfrm case where it's unclear whether
	// post-decap inner packets re-enter PREROUTING. Counters in hex via -x.
	natDumps := map[string]string{}
	for _, fam := range []struct {
		name string
		tool string
	}{
		{"ipv4_nat_prerouting", "iptables"},
		{"ipv6_nat_prerouting", "ip6tables"},
	} {
		out, err := execCommand(fam.tool, "-t", "nat", "-L", "PREROUTING", "-nvx", "--line-numbers").Output() // #nosec G204
		if err != nil {
			natDumps[fam.name] = fmt.Sprintf("error: %v", err)
			continue
		}
		natDumps[fam.name] = strings.TrimSpace(string(out))
	}
	for _, fam := range []struct {
		name string
		tool string
	}{
		{"ipv4_nat_output", "iptables"},
		{"ipv6_nat_output", "ip6tables"},
	} {
		out, err := execCommand(fam.tool, "-t", "nat", "-L", "OUTPUT", "-nvx", "--line-numbers").Output() // #nosec G204
		if err != nil {
			natDumps[fam.name] = fmt.Sprintf("error: %v", err)
			continue
		}
		natDumps[fam.name] = strings.TrimSpace(string(out))
	}
	result["nat_chains"] = natDumps

	executionMs := time.Since(startTime).Milliseconds()
	result["execution_time_ms"] = executionMs

	logger.Debug("list_overlay_client_routing: returned %d rules + %d tables in %dms",
		len(ipRules), len(tables), executionMs)

	return &CommandResult{
		Success: true,
		Result:  result,
	}
}

// parseRulePriority1000 pulls the source / fwmark identifier and the
// target table name out of one `ip rule list` line. Returns nil if the
// line is not a shape we understand, so the caller can skip it.
//
// Shapes we accept (examples):
//
//	1000:	from 10.100.113.4 lookup overlay_client_18961
//	1000:	from fd43:43:45::4 lookup overlay_client_18961
//	1000:	from all fwmark 0x4a11 lookup overlay_client_18961
func parseRulePriority1000(line, family string) map[string]interface{} {
	// Strip the priority prefix and any leading tab/space so the rest
	// of the parser can ignore it.
	colonIdx := strings.Index(line, ":")
	if colonIdx < 0 {
		return nil
	}
	rest := strings.TrimSpace(line[colonIdx+1:])

	fields := strings.Fields(rest)
	entry := map[string]interface{}{
		"family":   "ipv" + family,
		"raw_line": line,
	}

	for i := 0; i < len(fields); i++ {
		switch fields[i] {
		case "from":
			if i+1 < len(fields) {
				entry["source"] = fields[i+1]
			}
		case "fwmark":
			if i+1 < len(fields) {
				entry["fwmark"] = fields[i+1]
			}
		case "lookup":
			if i+1 < len(fields) {
				entry["table"] = fields[i+1]
			}
		}
	}

	if _, ok := entry["table"]; !ok {
		return nil
	}
	return entry
}

// extractDefaultRouteLine returns the "default via ..." line from a
// routing-table body if present, or empty. Used by the gateway worker
// to verify the exit-namespace pointer without parsing the full body.
func extractDefaultRouteLine(body string) string {
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "default ") {
			return line
		}
	}
	return ""
}

// ============================================================================
// ORPHAN ROUTING ARTEFACT REMOVAL (ADR-008 enforcement)
// ============================================================================
//
// removeOrphanRoutingArtefactsCommand is the enforcement counterpart to
// listOverlayClientRoutingCommand. The gateway's OverlayCleanupWorker
// decides which artefacts are orphans (peers/clients that no longer
// exist in the DB or have been disconnected past the grace period) and
// asks the agent to remove them by table name.
//
// Design notes:
//   - Indexed by table name, NOT by peer_id. True orphans have lost
//     their peer/client row, so peer_id is meaningless. The existing
//     removeOverlayClientRoutingCommand requires client_peer_id and
//     cannot serve this case.
//   - Accepts an optional "source_ip" so we can also drop the ip rule
//     that referenced the table. The worker supplies this when it has
//     one; when it does not (the rule was already gone), the flush of
//     the table still completes cleanly.
//   - Safety: only acts on tables whose name starts with
//     "overlay_client_" or "xproto_client_". Any other name is rejected
//     so a misaddressed command cannot flush, e.g., "main" or "local".
//   - Idempotent: runs flush for IPv4 and IPv6 families; "nothing to
//     flush" is treated as success.
//
// Required args:
//   - table_name (string): target routing table, must start with
//     "overlay_client_" or "xproto_client_"
//
// Optional args:
//   - source_ip (string): if present, the agent also deletes the
//     priority-1000 ip rule with this source that points at the table
//   - protocol (string): "wireguard" or "openvpn", for logging only

func (w *WebSocketAgent) removeOrphanRoutingArtefactsCommand(args map[string]interface{}) *CommandResult {
	tableName, _ := args["table_name"].(string)
	sourceIP, _ := args["source_ip"].(string)
	protocol, _ := args["protocol"].(string)

	if tableName == "" {
		return &CommandResult{Success: false, Error: "table_name required"}
	}
	// Whitelist enforcement: only our own per-client table naming shapes
	// are accepted. Prevents accidental damage to main/local/default
	// tables via a crafted or miswired command.
	if !strings.HasPrefix(tableName, "overlay_client_") && !strings.HasPrefix(tableName, "xproto_client_") {
		return &CommandResult{Success: false, Error: fmt.Sprintf("table_name %q is not an overlay-client table", tableName)}
	}

	startTime := time.Now()
	report := map[string]interface{}{
		"table_name": tableName,
		"protocol":   protocol,
		"source_ip":  sourceIP,
	}

	// Flush routing table for both address families. A table the kernel
	// never materialised is not an error: "Error: Cannot find device"-
	// style messages surface as command failures on some kernels, others
	// return silently. We swallow the error and record whether output
	// was produced for audit purposes.
	for _, family := range []string{"4", "6"} {
		var cmd *exec.Cmd
		if family == "6" {
			cmd = execCommand("ip", "-6", "route", "flush", "table", tableName) // #nosec G204
		} else {
			cmd = execCommand("ip", "route", "flush", "table", tableName) // #nosec G204
		}
		if output, err := cmd.CombinedOutput(); err != nil {
			report["flush_ipv"+family+"_err"] = fmt.Sprintf("%v (%s)", err, strings.TrimSpace(string(output)))
		}
	}

	// If the worker passed a source IP, also delete the priority-1000
	// rule. Family is inferred from the presence of a colon. The rule
	// may already be gone (partial-cleanup case from before this fix
	// shipped) — errors here are logged but do not fail the command,
	// because the primary goal (stop the table from holding stale
	// routes) has already succeeded above.
	if sourceIP != "" {
		priority := strconv.Itoa(overlayClientRulePriority)
		isV6 := strings.Contains(sourceIP, ":")

		var delCmd *exec.Cmd
		if isV6 {
			delCmd = execCommand("ip", "-6", "rule", "del",
				"from", sourceIP+"/128",
				"lookup", tableName,
				"priority", priority) // #nosec G204
		} else {
			delCmd = execCommand("ip", "rule", "del",
				"from", sourceIP+"/32",
				"lookup", tableName,
				"priority", priority) // #nosec G204
		}
		if output, err := delCmd.CombinedOutput(); err != nil {
			// "File not found" / "rule does not exist" is expected on
			// the partial-cleanup path — log at debug, not error.
			msg := strings.TrimSpace(string(output))
			if strings.Contains(msg, "No such") || strings.Contains(msg, "does not exist") {
				logger.Debug("orphan cleanup: rule for %s/%s already absent", sourceIP, tableName)
			} else {
				report["rule_del_err"] = fmt.Sprintf("%v (%s)", err, msg)
				logger.Warning("orphan cleanup: ip rule del failed for %s -> %s: %v (%s)",
					sourceIP, tableName, err, msg)
			}
		}
	}

	report["execution_time_ms"] = time.Since(startTime).Milliseconds()
	logger.Info("Orphan routing cleanup: table=%s source_ip=%s protocol=%s done in %dms",
		tableName, sourceIP, protocol, time.Since(startTime).Milliseconds())

	// rule_del_err is set ONLY for a genuine delete failure -- the expected
	// "rule is already gone" case is filtered out above. A rule that is still
	// in the kernel is still routing an orphaned client through the exit, so
	// this cannot be reported as a completed cleanup.
	if delErr, failed := report["rule_del_err"].(string); failed {
		return &CommandResult{
			Success: false,
			Error: fmt.Sprintf("orphan rule for %s -> %s could not be removed: %s",
				sourceIP, tableName, delErr),
			Result: report,
		}
	}

	return &CommandResult{
		Success: true,
		Result:  report,
	}
}
