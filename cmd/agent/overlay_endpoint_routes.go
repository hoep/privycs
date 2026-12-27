package main

import (
	"fmt"
	"net"
	"regexp"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// AddEndpointRouteToConfig modifies the WireGuard config content to include
// PostUp/PreDown commands for the endpoint route via veth gateway.
// This ensures the route persists across WireGuard restarts.
//
// Parameters:
//   - configContent: The original WireGuard config content
//   - peerID: The peer ID used to calculate veth subnet and interface name
//   - peerName: The peer name (used for interface name in route commands)
//   - vethSubnet: Optional Gateway-allocated subnet (e.g., "10.200.220.128/28") - if empty, falls back to calculation
//
// Returns the modified config content with endpoint route commands added.
func AddEndpointRouteToConfig(configContent string, peerID int, peerName string, vethSubnet string) string {
	// Extract endpoint IP from config
	endpointIP := extractEndpointIPFromConfig(configContent)
	if endpointIP == "" {
		logger.Warning("Could not extract endpoint IP from config for %s, skipping route persistence", peerName)
		return configContent
	}

	// Get veth gateway IP from Gateway-allocated subnet or fall back to calculation
	var vethGatewayIP string
	if vethSubnet != "" {
		_, _, vethGatewayIP, _ = parseSubnetToVethIPs(vethSubnet)
		logger.Debug("Using Gateway-allocated subnet %s for endpoint route config (gateway: %s)", vethSubnet, vethGatewayIP)
	} else {
		// Fallback: calculate (may be wrong for some deployments!)
		_, _, vethGatewayIP, _ = CalculateVethSubnet(peerID)
		logger.Warning("No VethSubnet provided for %s, using calculated gateway %s (may be incorrect!)", peerName, vethGatewayIP)
	}

	// Calculate veth interface name
	vethInterface := fmt.Sprintf("v1-%d", peerID)

	// Check if endpoint route PostUp already exists in config
	if strings.Contains(configContent, fmt.Sprintf("ip route add %s", endpointIP)) {
		logger.Debug("Endpoint route for %s already in config", endpointIP)
		return configContent
	}

	// Build the new PostUp/PreDown commands for endpoint route
	// These must be the FIRST PostUp and LAST PreDown to ensure proper ordering
	endpointPostUp := fmt.Sprintf("PostUp = ip route add %s via %s dev %s 2>/dev/null || true",
		endpointIP, vethGatewayIP, vethInterface)
	endpointPreDown := fmt.Sprintf("PreDown = ip route del %s 2>/dev/null || true", endpointIP)

	// Insert the endpoint route commands into the config
	// Strategy: Find the [Interface] section and add after Table = off (if exists) or before [Peer]
	// FIXED: Previous bug placed PreDown after [Peer] when PreDown was immediately before [Peer]
	lines := strings.Split(configContent, "\n")
	var result []string
	var insertedPostUp bool
	var insertedPreDowns bool
	var otherPreDowns []string

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		// Check if this is the start of [Peer] section
		if strings.HasPrefix(trimmedLine, "[Peer]") {
			// Insert PostUp before [Peer] if not done
			if !insertedPostUp {
				result = append(result, endpointPostUp)
				insertedPostUp = true
			}
			// Insert all collected PreDowns before [Peer]
			if len(otherPreDowns) > 0 && !insertedPreDowns {
				// Add our endpoint PreDown first (should execute last when stopping)
				result = append(result, endpointPreDown)
				// Then add other PreDowns
				result = append(result, otherPreDowns...)
				insertedPreDowns = true
			} else if !insertedPreDowns && !strings.Contains(configContent, "PreDown") {
				// No existing PreDowns - add our endpoint PreDown
				result = append(result, endpointPreDown)
				insertedPreDowns = true
			}
		}

		// Collect PreDown lines to reorder them (don't add to result yet)
		if strings.HasPrefix(trimmedLine, "PreDown") {
			otherPreDowns = append(otherPreDowns, line)
			continue
		}

		result = append(result, line)

		// Insert PostUp after "Table = off" line (best location for route)
		if strings.HasPrefix(trimmedLine, "Table") && strings.Contains(trimmedLine, "off") && !insertedPostUp {
			result = append(result, endpointPostUp)
			insertedPostUp = true
		}
	}

	// If we collected PreDowns but haven't output them (config without [Peer] section - edge case)
	if len(otherPreDowns) > 0 && !insertedPreDowns {
		result = append(result, endpointPreDown)
		result = append(result, otherPreDowns...)
	}

	// If PostUp still not inserted (edge case - no Table=off and no [Peer])
	if !insertedPostUp {
		// Insert before first [Peer] if exists
		var finalResult []string
		inserted := false
		for _, line := range result {
			if strings.HasPrefix(strings.TrimSpace(line), "[Peer]") && !inserted {
				finalResult = append(finalResult, endpointPostUp)
				inserted = true
			}
			finalResult = append(finalResult, line)
		}
		if inserted {
			result = finalResult
		} else {
			// No [Peer] found, append at end
			result = append(result, endpointPostUp)
		}
	}

	modifiedConfig := strings.Join(result, "\n")
	logger.Info("Added endpoint route to config for %s: %s via %s dev %s", peerName, endpointIP, vethGatewayIP, vethInterface)
	return modifiedConfig
}

// extractEndpointIPFromConfig extracts the endpoint IP address from WireGuard config content.
// It looks for the Endpoint line in the [Peer] section.
func extractEndpointIPFromConfig(configContent string) string {
	// Match Endpoint = IP:port or Endpoint = hostname:port
	// We need to handle both IP addresses and hostnames
	endpointRegex := regexp.MustCompile(`(?m)^Endpoint\s*=\s*([^:\s]+):(\d+)`)
	matches := endpointRegex.FindStringSubmatch(configContent)
	if len(matches) >= 2 {
		endpoint := matches[1]
		// Check if it's an IP address (simple check for dot-separated numbers)
		if isIPAddress(endpoint) {
			return endpoint
		}
		// If it's a hostname, we can't persist the route in config
		// (the IP will be resolved at runtime and may change)
		logger.Warning("Endpoint is a hostname (%s), cannot persist route in config", endpoint)
		return ""
	}
	return ""
}

// isIPAddress checks if the given string looks like an IP address
func isIPAddress(s string) bool {
	// Simple check: contains dots and each part is numeric
	parts := strings.Split(s, ".")
	if len(parts) != 4 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		for _, c := range part {
			if c < '0' || c > '9' {
				return false
			}
		}
	}
	return true
}

// ensureEndpointRouteForRunningNamespace checks and adds endpoint route for an already running namespace
// This is called during startup to fix namespaces that survived a reboot but lost their routes
// Also restores DNS network routes and NAT MASQUERADE rules
func (m *OverlayStartupManager) ensureEndpointRouteForRunningNamespace(peerName string, peerID int) {
	namespace := namespacePrefix + peerName

	// CRITICAL: ALWAYS read actual veth IP from system FIRST
	// This is the most reliable source - the veth might have a different IP than stored in state
	// (e.g., after settings change or if state was never updated)
	var vethHostIPNoMask string
	vethHostIPNoMask = m.getVethHostIPFromSystem(peerID)
	if vethHostIPNoMask != "" {
		logger.Debug("Using actual veth IP from system for reboot recovery of %s: %s", peerName, vethHostIPNoMask)
	} else {
		// Fallback: try state (Gateway-allocated subnet)
		if entry, ok := m.state.GetNamespace(peerName); ok && entry.VethSubnet != "" {
			_, _, vethHostIPNoMask, _ = parseSubnetToVethIPs(entry.VethSubnet)
			logger.Warning("veth not found for %s, using state subnet %s (gateway: %s)", peerName, entry.VethSubnet, vethHostIPNoMask)
		} else {
			// Last resort: calculate (may be wrong!)
			_, _, vethHostIPNoMask, _ = CalculateVethSubnet(peerID)
			logger.Warning("No veth and no VethSubnet in state for %s, using calculated IP %s (may be incorrect!)", peerName, vethHostIPNoMask)
		}
	}

	// Step 1: Ensure endpoint route exists
	m.ensureEndpointRoute(namespace, peerName, vethHostIPNoMask)

	// Step 2: Ensure DNS network routes exist (critical for DNS resolution)
	m.ensureDNSRoutes(namespace, vethHostIPNoMask)

	// Step 3: Ensure NAT MASQUERADE rule exists (IPv4 + IPv6)
	m.ensureNamespaceNAT(namespace, peerName)

	// Step 4: Ensure IPv6 return routes and FORWARD rules
	m.ensureNamespaceIPv6Routing(namespace, peerName, peerID)

	// Step 5: Ensure IPv4 return routes for all VPN client subnets.
	// Without these, reply packets (un-NAT'd to a VPN client IP like 10.100.113.2)
	// fall back to the namespace default route and get sent out through the exit
	// tunnel instead of the veth — causing silent drops and 30s TCP timeouts.
	m.ensureNamespaceIPv4Routing(namespace, vethHostIPNoMask)

	logger.Info("Reboot recovery completed for namespace %s", namespace)
}

// ensureEndpointRoute ensures the VPN endpoint route exists
func (m *OverlayStartupManager) ensureEndpointRoute(namespace, peerName, vethHostIPNoMask string) {
	// Sanity check - vethHostIPNoMask must not be empty
	if vethHostIPNoMask == "" {
		logger.Warning("ensureEndpointRoute: vethHostIPNoMask is empty for %s, skipping", peerName)
		return
	}

	// Check if endpoint route already exists. Variant-aware.
	output, err := wgShowInterface(namespace, peerName, "endpoints")
	if err != nil {
		logger.Debug("ensureEndpointRoute: wg/awg show endpoints failed for %s: %v", peerName, err)
		return // WireGuard/AmneziaWG not running or error
	}

	// Parse endpoint
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		parts := strings.Split(line, "\t")
		if len(parts) >= 2 {
			endpoint := parts[1]
			if colonIdx := strings.Index(endpoint, ":"); colonIdx != -1 {
				endpointIP := endpoint[:colonIdx]

				// Check if route already exists with CORRECT gateway
				// #nosec G204 -- namespace and endpoint IP are derived from validated data
				routeCheckCmd := execCommand("ip", "netns", "exec", namespace,
					"ip", "route", "get", endpointIP)
				routeOutput, routeErr := routeCheckCmd.Output()
				if routeErr != nil {
					logger.Debug("ensureEndpointRoute: ip route get failed for %s -> %s: %v", peerName, endpointIP, routeErr)
				}

				// Check if route goes via the CORRECT gateway (not just any gateway)
				// Old configs may have wrong gateway IPs that need to be replaced
				expectedRoute := fmt.Sprintf("via %s", vethHostIPNoMask)
				routeOutputStr := string(routeOutput)
				logger.Debug("ensureEndpointRoute: checking %s -> %s, route output: '%s', expected: '%s'",
					peerName, endpointIP, strings.TrimSpace(routeOutputStr), expectedRoute)
				if strings.Contains(routeOutputStr, expectedRoute) {
					logger.Debug("ensureEndpointRoute: route already correct for %s -> %s", peerName, endpointIP)
					return // Route already exists and goes via correct gateway
				}

				// Route is missing or incorrect - use replace to override any existing wrong route
				// This is critical because WireGuard configs may have old/wrong gateway IPs in PostUp
				// #nosec G204 -- namespace, endpoint IP, and gateway IP are derived from validated data
				replaceRouteCmd := execCommand("ip", "netns", "exec", namespace,
					"ip", "route", "replace", endpointIP, "via", vethHostIPNoMask)
				if replaceErr := replaceRouteCmd.Run(); replaceErr != nil {
					logger.Warning("Failed to replace endpoint route for %s via %s: %v", endpointIP, vethHostIPNoMask, replaceErr)
				} else {
					logger.Info("Replaced endpoint route: %s via %s in namespace %s", endpointIP, vethHostIPNoMask, namespace)
				}
				// Flush route cache to ensure the new route takes effect immediately
				flushCmd := execCommand("ip", "netns", "exec", namespace, "ip", "route", "flush", "cache")
				_ = flushCmd.Run()
				return
			}
		}
	}
}

// ensureDNSRoutes ensures DNS network routes exist in the namespace
// These routes are needed so DNS queries go back to host instead of through VPN exit
func (m *OverlayStartupManager) ensureDNSRoutes(namespace, vethHostIPNoMask string) {
	// Get DNS networks from agent config (received from Gateway)
	// Falls back to defaults if not configured
	var dnsNetworks []string
	if m.agent != nil {
		dnsNetworks = m.agent.GetDNSNetworks()
	}
	if len(dnsNetworks) == 0 {
		// Fail closed: the gateway has not supplied DNS networks for this agent.
		// Baking in a specific deployment's subnets (the dev site's 10.100.10/11)
		// would install wrong namespace routes on any other deployment, so skip.
		logger.Warning("ensureDNSRoutes: no DNS networks provided by gateway for namespace %s; skipping DNS route setup", namespace)
		return
	}

	for _, dnsNetwork := range dnsNetworks {
		// Check if route exists
		// #nosec G204 -- namespace and dnsNetwork are validated data
		checkCmd := execCommand("ip", "netns", "exec", namespace,
			"ip", "route", "show", dnsNetwork)
		output, _ := checkCmd.Output()

		// If route already exists and goes via veth, skip
		if strings.Contains(string(output), dnsNetwork) && strings.Contains(string(output), "via") {
			continue
		}

		// Add route for DNS network
		// #nosec G204 -- namespace, dnsNetwork, and gateway IP are validated data
		addCmd := execCommand("ip", "netns", "exec", namespace,
			"ip", "route", "add", dnsNetwork, "via", vethHostIPNoMask)
		if err := addCmd.Run(); err != nil {
			// Try replace if add fails
			replaceCmd := execCommand("ip", "netns", "exec", namespace,
				"ip", "route", "replace", dnsNetwork, "via", vethHostIPNoMask)
			if replaceErr := replaceCmd.Run(); replaceErr != nil {
				logger.Warning("Failed to add DNS route %s in namespace %s: %v", dnsNetwork, namespace, replaceErr)
			} else {
				logger.Info("Replaced DNS route in namespace %s: %s via %s", namespace, dnsNetwork, vethHostIPNoMask)
			}
		} else {
			logger.Info("Added DNS route in namespace %s: %s via %s", namespace, dnsNetwork, vethHostIPNoMask)
		}
	}
}

// ensureNamespaceNAT ensures NAT MASQUERADE rules exist for the WireGuard interface (IPv4 + IPv6)
func (m *OverlayStartupManager) ensureNamespaceNAT(namespace, peerName string) {
	// IPv4 MASQUERADE
	// #nosec G204 -- namespace and peerName are derived from validated data
	checkCmd := execCommand("ip", "netns", "exec", namespace,
		"iptables", "-t", "nat", "-C", "POSTROUTING", "-o", peerName, "-j", "MASQUERADE")
	if checkCmd.Run() != nil {
		// #nosec G204 -- namespace and peerName are derived from validated data
		addCmd := execAppendOnce("ip", "netns", "exec", namespace,
			"iptables", "-t", "nat", "-A", "POSTROUTING", "-o", peerName, "-j", "MASQUERADE")
		if err := addCmd.Run(); err != nil {
			logger.Warning("Failed to add IPv4 MASQUERADE rule in namespace %s: %v", namespace, err)
		} else {
			logger.Info("Added IPv4 MASQUERADE rule in namespace %s for interface %s", namespace, peerName)
		}
	}

	enableNamespaceForwarding(namespace)

	// IPv6: Enable forwarding + MASQUERADE + FORWARD ACCEPT
	_ = execCommand("ip", "netns", "exec", namespace,
		"sysctl", "-w", "net.ipv6.conf.all.forwarding=1").Run()

	checkV6 := execCommand("ip", "netns", "exec", namespace,
		"ip6tables", "-t", "nat", "-C", "POSTROUTING", "-o", peerName, "-j", "MASQUERADE")
	if checkV6.Run() != nil {
		addV6 := execAppendOnce("ip", "netns", "exec", namespace,
			"ip6tables", "-t", "nat", "-A", "POSTROUTING", "-o", peerName, "-j", "MASQUERADE")
		if err := addV6.Run(); err != nil {
			logger.Warning("Failed to add IPv6 MASQUERADE rule in namespace %s: %v", namespace, err)
		}
	}

	checkFwdV6 := execCommand("ip", "netns", "exec", namespace,
		"ip6tables", "-C", "FORWARD", "-j", "ACCEPT")
	if checkFwdV6.Run() != nil {
		_ = execAppendOnce("ip", "netns", "exec", namespace,
			"ip6tables", "-A", "FORWARD", "-j", "ACCEPT").Run()
	}
}

// ensureNamespaceIPv6Routing adds IPv6 return routes and FORWARD rules for overlay clients.
// Without the return route, reply packets (e.g. ping reply from Cloudflare) get routed
// back through the WG exit (default route) instead of through the veth to the host.
// Without the FORWARD rules, ip6tables blocks forwarded IPv6 between wgShield and veth.
func (m *OverlayStartupManager) ensureNamespaceIPv6Routing(namespace, peerName string, peerID int) {
	veth0 := fmt.Sprintf("v0-%d", peerID)
	veth1 := fmt.Sprintf("v1-%d", peerID)

	// Step 1: Add IPv6 return routes for all VPN client subnets through the veth.
	//
	// The nexthop MUST be the deterministic fe80::1 -- NOT "whatever link-local
	// the host veth happens to carry right now". Each overlay veth pair is its
	// own L2 link, so the agent deliberately assigns fe80::1 (nodad) to the host
	// side. But while the namespace is being built the kernel's auto-generated
	// EUI-64 link-local can still be present, and getVethLinkLocalIPv6() returns
	// the FIRST address it finds -- often that EUI-64 one. The return routes are
	// then pinned to an address that later disappears: the neighbour entry goes
	// INCOMPLETE and EVERY IPv6 reply to a shielded client is silently dropped
	// ("no IPv6" while IPv4 still works). Observed 2026-07-12 on ns-AT-VIE-MV-102
	// and ns-BE-BRU-MV-102 -- 8 client subnets each pinned to a dead nexthop.
	//
	// Pinning fe80::1 makes the nexthop deterministic and reboot-stable; the host
	// side of an overlay veth always carries it.
	const hostLL = "fe80::1"
	_ = execCommand("ip", "-6", "addr", "add", hostLL+"/64", "dev", veth0,
		"scope", "link", "nodad").Run() // no-op when already assigned

	// Collect VPN IPv6 subnets from WireGuard interfaces on this agent
	vpnSubnets := m.getVPNIPv6Subnets()
	for _, subnet := range vpnSubnets {
		// Skip ONLY when the route already points at the CORRECT nexthop. The old
		// check merely asked "does the route mention the veth?" -- so a route
		// carrying a stale or unreachable nexthop was never repaired, neither on
		// agent restart nor across a reboot. Comparing the nexthop makes this
		// self-healing: a namespace that came up with a bad route is corrected on
		// the next overlay startup.
		checkCmd := execCommand("ip", "netns", "exec", namespace,
			"ip", "-6", "route", "show", subnet)
		out, _ := checkCmd.Output()
		if strings.Contains(string(out), "via "+hostLL) && strings.Contains(string(out), veth1) {
			continue // already correct
		}
		// `replace` rather than `add`: a route with the WRONG nexthop may already
		// exist, and repairing exactly that case is the whole point.
		addCmd := execCommand("ip", "netns", "exec", namespace,
			"ip", "-6", "route", "replace", subnet, "via", hostLL, "dev", veth1)
		if output, err := addCmd.CombinedOutput(); err != nil {
			logger.Warning("Failed to set IPv6 return route %s in namespace %s: %v (%s)", subnet, namespace, err, string(output))
		} else {
			logger.Info("Set IPv6 return route %s via %s dev %s in namespace %s", subnet, hostLL, veth1, namespace)
		}
	}

	// Step 2: Ensure IPv6 FORWARD rules on the HOST for wgShield <-> veth
	// Find which WireGuard shield/client interfaces exist
	wgInterfaces := m.getWireGuardClientInterfaces()
	for _, wgIface := range wgInterfaces {
		// wgIface -> veth (outbound)
		checkFwd := execCommand("ip6tables", "-C", "FORWARD", "-i", wgIface, "-o", veth0, "-j", "ACCEPT")
		if checkFwd.Run() != nil {
			_ = execCommand("ip6tables", "-I", "FORWARD", "2", "-i", wgIface, "-o", veth0, "-j", "ACCEPT").Run()
		}
		// veth -> wgIface (return)
		checkRet := execCommand("ip6tables", "-C", "FORWARD", "-i", veth0, "-o", wgIface, "-j", "ACCEPT")
		if checkRet.Run() != nil {
			_ = execCommand("ip6tables", "-I", "FORWARD", "3", "-i", veth0, "-o", wgIface, "-j", "ACCEPT").Run()
		}
	}
}

// findNamespaceVeth1 discovers the `v1-*` veth interface name inside a namespace.
// WireGuard overlay namespaces use `v1-<peerID>`, OpenVPN overlay namespaces
// use `v1-ovpn-<exitID>`. Each namespace has exactly one v1-* interface, so
// scanning is unambiguous and protocol-agnostic.
func (m *OverlayStartupManager) findNamespaceVeth1(namespace string) string {
	// #nosec G204 -- namespace name is derived from validated data
	out, err := execCommand("ip", "netns", "exec", namespace, "ip", "-o", "link", "show").CombinedOutput()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		name := strings.TrimSuffix(fields[1], ":")
		if atIdx := strings.Index(name, "@"); atIdx != -1 {
			name = name[:atIdx]
		}
		if strings.HasPrefix(name, "v1-") {
			return name
		}
	}
	return ""
}

// getVethHostIPForNamespace reads the IPv4 address of the host-side veth (v0-*)
// for a given namespace by pairing its v1-* name (e.g. v1-ovpn-83 → v0-ovpn-83).
// Returns empty string if the namespace has no v1-* interface or no IP on v0.
func (m *OverlayStartupManager) getVethHostIPForNamespace(namespace string) string {
	veth1 := m.findNamespaceVeth1(namespace)
	if veth1 == "" {
		return ""
	}
	veth0 := "v0-" + strings.TrimPrefix(veth1, "v1-")
	// #nosec G204 -- veth0 name is derived from discovered v1-* name
	out, err := execCommand("ip", "-4", "-o", "addr", "show", "dev", veth0).CombinedOutput()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 4 {
			parts := strings.Split(fields[3], "/")
			if len(parts) == 2 {
				return parts[0]
			}
		}
	}
	return ""
}

// ensureNamespaceIPv4Routing adds IPv4 return routes for all VPN client subnets
// into the namespace, pointing back through the veth to the host.
//
// Background: Every overlay namespace (WG exit, OpenVPN exit, or domain-routing
// target) can receive reply packets whose destination is a VPN client IP (e.g.
// 10.100.113.2 from wgShield1, after conntrack un-NATs from the namespace's
// outward-NAT source). Without a specific return route, the namespace falls
// back to its default route (the overlay tunnel) and sends the reply out
// instead of handing it back to the veth. This causes silent drops and 30s TCP
// timeouts — especially when domain routing sends traffic from one peer
// through an exit not configured as that peer's overlay.
//
// Idempotent: `ip route replace`. Protocol-agnostic: discovers v1-* veth name
// from the namespace itself (v1-<peerID> for WG, v1-ovpn-<exitID> for OpenVPN).
func (m *OverlayStartupManager) ensureNamespaceIPv4Routing(namespace string, vethHostIPNoMask string) {
	veth1 := m.findNamespaceVeth1(namespace)
	if veth1 == "" {
		logger.Debug("ensureNamespaceIPv4Routing: no v1-* veth found in %s, skipping", namespace)
		return
	}
	if vethHostIPNoMask == "" {
		// Fallback: discover from the paired host-side veth interface. Allows
		// callers (e.g. OpenVPN recovery) to call us without recomputing.
		vethHostIPNoMask = m.getVethHostIPForNamespace(namespace)
		if vethHostIPNoMask == "" {
			logger.Debug("ensureNamespaceIPv4Routing: cannot resolve vethHostIP for %s, skipping", namespace)
			return
		}
	}

	vpnSubnets := m.getVPNIPv4Subnets()
	for _, subnet := range vpnSubnets {
		// Check if route already points to the veth — skip if correct.
		checkCmd := execCommand("ip", "netns", "exec", namespace,
			"ip", "route", "show", subnet)
		out, _ := checkCmd.Output()
		if strings.Contains(string(out), "dev "+veth1) {
			continue
		}

		// Add or replace the return route.
		// #nosec G204 -- namespace, subnet, gateway IP, veth name are derived from validated data
		addCmd := execCommand("ip", "netns", "exec", namespace,
			"ip", "route", "replace", subnet, "via", vethHostIPNoMask, "dev", veth1)
		if output, err := addCmd.CombinedOutput(); err != nil {
			logger.Warning("Failed to add IPv4 return route %s in namespace %s: %v (%s)",
				subnet, namespace, err, strings.TrimSpace(string(output)))
		} else {
			logger.Debug("Added IPv4 return route %s via %s dev %s in namespace %s",
				subnet, vethHostIPNoMask, veth1, namespace)
		}
	}
}

// getVPNIPv4Subnets returns IPv4 subnets of all VPN client interfaces on this
// agent: WireGuard (wg*), OpenVPN (tun*), and IPSec VIP pools (via swanctl).
// These are the subnets overlay namespaces need return routes for.
//
// Uses WebSocketAgent.ipToSubnet() to normalize interface IPs to their
// containing subnet — critical for WireGuard gateway IPs bound as /32
// (privycs convention), which must be rounded to the conventional /24
// client subnet.
func (m *OverlayStartupManager) getVPNIPv4Subnets() []string {
	if m.agent == nil {
		return nil
	}
	var subnets []string
	seen := make(map[string]bool)

	// Phase 1: WireGuard / OpenVPN tunnel interfaces in main netns.
	out, err := execCommand("ip", "-4", "-o", "addr", "show").CombinedOutput()
	if err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 4 {
				continue
			}
			ifName := strings.TrimRight(fields[1], ":")
			// WireGuard (wg*), AmneziaWG (awg*) and OpenVPN (tun*) client
			// interfaces. "awg" must be listed explicitly — HasPrefix(ifName,
			// "wg") is false for "awgShield1" — otherwise the reconciler's IPv4
			// self-heal would skip AmneziaWG shield subnets (the per-client
			// setup path still adds them, so v4 works, but parity/robustness
			// after a netns rebuild requires them here too).
			if !strings.HasPrefix(ifName, "wg") && !strings.HasPrefix(ifName, "awg") && !strings.HasPrefix(ifName, "tun") {
				continue
			}
			parts := strings.Split(fields[3], "/")
			if len(parts) != 2 {
				continue
			}
			subnet := m.agent.ipToSubnet(parts[0], parts[1])
			if subnet == "" {
				continue
			}
			if !seen[subnet] {
				seen[subnet] = true
				subnets = append(subnets, subnet)
			}
		}
	}

	// Phase 2: IPSec VIP pool subnets (xfrm-based, no tun/wg interface).
	for _, subnet := range m.agent.detectIPSecPoolSubnets() {
		ip, _, parseErr := net.ParseCIDR(subnet)
		if parseErr != nil || ip.To4() == nil {
			continue
		}
		if !seen[subnet] {
			seen[subnet] = true
			subnets = append(subnets, subnet)
		}
	}

	return subnets
}

// getVPNIPv6Subnets returns IPv6 subnets of all VPN client interfaces on this
// agent: WireGuard/AmneziaWG (wg*/awg*) interfaces in main netns, IPSec VIP
// pools (via swanctl), and OpenVPN (tun*) /64 prefixes. These are the subnets
// overlay namespaces need return routes for, across all four protocols.
//
// Mirror of getVPNIPv4Subnets. IPSec has no kernel interface (xfrm-based), so
// its IPv6 VIP pool must be read from swanctl. Without this, overlay namespaces
// lack a return route for fd63:43:45::/64 (ipsShield pool), which causes
// decapsulated reply packets destined for IPSec-assigned client IPv6 addresses
// to fall back to the namespace default route and get sent out through the
// overlay tunnel instead of via the veth — silent drop, TCP 30s hang.
func (m *OverlayStartupManager) getVPNIPv6Subnets() []string {
	var subnets []string
	seen := make(map[string]bool)

	// Phase 1: IPv6 addresses from WireGuard (wgShield*, wgMobile*, ...) AND
	// AmneziaWG (awgShield*, awgMobile*, ...) interfaces. Matching ": awg" in
	// addition to ": wg" is REQUIRED: without it, AmneziaWG shield subnets
	// (fd45:43:45::/64) are never added to the desired set, so the periodic
	// reconciler never installs/heals their /64 return route in the exit
	// namespaces — AWG-shielded clients get IPv4 but no IPv6.
	out, err := execCommand("ip", "-6", "addr", "show").CombinedOutput()
	if err == nil {
		currentIface := ""
		for _, line := range strings.Split(string(out), "\n") {
			line = strings.TrimSpace(line)
			// Interface header: "123: wgShield1: <...>" or "124: awgShield2: <...>"
			if !strings.HasPrefix(line, "inet6") && (strings.Contains(line, ": wg") || strings.Contains(line, ": awg")) {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					currentIface = strings.TrimSuffix(fields[1], ":")
				}
				continue
			}
			// IPv6 address line: "inet6 fd43:43:45::ffff:ffff:ffff:ffff/64 scope global"
			if strings.HasPrefix(line, "inet6 fd") && strings.Contains(line, "scope global") && currentIface != "" {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					addr := fields[1]
					ip, ipNet, err := net.ParseCIDR(addr)
					if err != nil || ip.To4() != nil {
						continue
					}
					subnet := ipNet.String()
					if !seen[subnet] {
						seen[subnet] = true
						subnets = append(subnets, subnet)
					}
				}
			}
		}
	}

	// Phase 2: IPSec IPv6 VIP pool subnets (xfrm-based, no wg/tun interface).
	if m.agent != nil {
		for _, subnet := range m.agent.detectIPSecPoolSubnets() {
			ip, _, parseErr := net.ParseCIDR(subnet)
			if parseErr != nil || ip.To4() != nil {
				continue // IPv4 pool subnets are handled by getVPNIPv4Subnets
			}
			if !seen[subnet] {
				seen[subnet] = true
				subnets = append(subnets, subnet)
			}
		}
	}

	// Phase 3: OpenVPN tun* IPv6 /64 prefixes. Without this, the periodic
	// RefreshAllNamespaceReturnRoutes never self-heals OpenVPN v6 return
	// routes -- Phase 1 enumerates only wg/awg, Phase 2 only the IPSec pool,
	// and ReconcileOVNIPv6ReturnRoutes runs once at startup (no ticker). So an
	// OpenVPN v6 return route lost mid-run (e.g. namespace rebuilt by health
	// recovery without the gateway re-emitting the cross-protocol command)
	// previously stayed missing until the next agent restart. Adding the tun
	// prefixes here brings OpenVPN to parity with wg/awg/IPSec: the existing
	// 5-minute reconciler now re-installs them idempotently (ip route replace,
	// never del). discoverOpenVPNTunIPv6Prefixes already returns /64 prefixes.
	if m.agent != nil {
		for _, prefix := range m.agent.discoverOpenVPNTunIPv6Prefixes() {
			if !seen[prefix] {
				seen[prefix] = true
				subnets = append(subnets, prefix)
			}
		}
	}

	return subnets
}

// getWireGuardClientInterfaces returns WireGuard / AmneziaWG interface names
// that serve clients (wgShield*, wgMobile*, awgShield*, awgMobile* — not
// wgVPNProviders or wgRouter). The AmneziaWG prefixes are required so the IPv6
// FORWARD rules (wgIface <-> veth) are also installed for awgShield* clients;
// without them, forwarded IPv6 between an AmneziaWG shield interface and the
// overlay veth is dropped on the host.
func (m *OverlayStartupManager) getWireGuardClientInterfaces() []string {
	var interfaces []string
	out, _ := execCommand("ip", "link", "show").CombinedOutput()
	// Extract the real interface name from the header line and match with
	// HasPrefix. A substring search (strings.Index) is unsafe here because
	// "awgShield1" CONTAINS "wgShield" — it would yield a phantom "wgShield1".
	// HasPrefix on the parsed name avoids that: "awgShield1" matches only the
	// "awgShield" prefix, never "wgShield".
	prefixes := []string{"wgShield", "wgMobile", "awgShield", "awgMobile"}
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		// Interface header line: "124: awgShield1: <...>" -> fields[1] = "awgShield1:"
		name := strings.TrimSuffix(fields[1], ":")
		if atIdx := strings.Index(name, "@"); atIdx != -1 {
			name = name[:atIdx]
		}
		for _, prefix := range prefixes {
			if strings.HasPrefix(name, prefix) {
				interfaces = append(interfaces, name)
				break
			}
		}
	}
	return interfaces
}

// addEndpointRouteAfterWGStart adds a route for the VPN endpoint via veth gateway
// This is critical for AllowedIPs=0.0.0.0/0 configs where WG sets default route
// Without this route, traffic to the endpoint would loop through the WG tunnel
func (m *OverlayStartupManager) addEndpointRouteAfterWGStart(namespace, peerName, vethGatewayIP string) error {
	// Get endpoint. Variant-aware: tries wg, falls back to awg.
	output, err := wgShowInterface(namespace, peerName, "endpoints")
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

				// Replace route for endpoint via veth gateway (use replace to override any wrong PostUp routes)
				// #nosec G204 -- namespace, endpoint IP, and gateway IP are derived from validated data
				routeCmd := execCommand("ip", "netns", "exec", namespace,
					"ip", "route", "replace", endpointIP, "via", vethGatewayIP)
				if routeErr := routeCmd.Run(); routeErr != nil {
					logger.Warning("Failed to replace endpoint route for %s via %s: %v", endpointIP, vethGatewayIP, routeErr)
				} else {
					logger.Info("Replaced endpoint route: %s via %s in namespace %s", endpointIP, vethGatewayIP, namespace)
				}
				// Flush route cache to ensure the new route takes effect immediately
				flushCmd := execCommand("ip", "netns", "exec", namespace, "ip", "route", "flush", "cache")
				_ = flushCmd.Run()
				return nil
			}
		}
	}

	return fmt.Errorf("no endpoint found in wg show output")
}

// getVethHostIPFromSystem reads the actual veth host IP from the running system
// This is more reliable than calculation as it reads the actual configured IP
func (m *OverlayStartupManager) getVethHostIPFromSystem(peerID int) string {
	vethHost := fmt.Sprintf("v0-%d", peerID)

	// Get IP address from veth interface
	// #nosec G204 -- veth interface name is calculated from validated peer ID
	cmd := execCommand("ip", "addr", "show", vethHost)
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	// Parse output for inet address (e.g., "inet 10.200.220.129/28")
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "inet ") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				ipWithMask := parts[1]
				// Remove the mask to get just the IP
				if slashIdx := strings.Index(ipWithMask, "/"); slashIdx != -1 {
					ip := ipWithMask[:slashIdx]
					logger.Debug("Found veth host IP from system: %s for peer %d", ip, peerID)
					return ip
				}
			}
		}
	}

	return ""
}

// RefreshAllNamespaceReturnRoutes iterates every running overlay namespace
// (ns-*) on the host and refreshes its IPv4 + IPv6 return routes for all
// current VPN client subnets.
//
// Called after events that may add/change VPN interfaces (new WireGuard /
// OpenVPN / IPSec interface created by admin) so existing namespaces learn
// about the new subnet and can un-NAT replies back through the veth.
//
// Reads each namespace's routes and only touches one that lacks some: this runs
// every few minutes, and a site can have more than a hundred exits.
func (m *OverlayStartupManager) RefreshAllNamespaceReturnRoutes() {
	// Plain text: with -j everything comes on a single line.
	out, err := execCommand("ip", "netns", "list").Output()
	if err != nil {
		logger.Warning("RefreshAllNamespaceReturnRoutes: ip netns list failed: %v", err)
		return
	}
	subnets4, subnets6 := m.getVPNIPv4Subnets(), m.getVPNIPv6Subnets()

	refreshed := 0
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line) // "ns-X" or "ns-X (id: N)"
		if len(fields) == 0 || !strings.HasPrefix(fields[0], namespacePrefix) {
			continue
		}
		ns := fields[0]
		missing := false
		if namespaceLacksRoute(ns, "-4", subnets4, "dev v1-") {
			m.ensureNamespaceIPv4Routing(ns, "")
			missing = true
		}
		if namespaceLacksRoute(ns, "-6", subnets6, "via fe80::1 ") {
			// 0 for OpenVPN exits: ReconcileOVNIPv6ReturnRoutes looks after them.
			peerName := strings.TrimPrefix(ns, namespacePrefix)
			if peerID := m.getPeerIDFromNamespace(peerName); peerID != 0 {
				m.ensureNamespaceIPv6Routing(ns, peerName, peerID)
				missing = true
			}
		}
		if missing {
			refreshed++
		}
	}

	if refreshed > 0 {
		logger.Info("Refreshed VPN return routes in %d overlay namespaces", refreshed)
	}
}

// namespaceLacksRoute reports whether one of the subnets has no route in the
// namespace that contains want. A namespace that cannot be read lacks nothing.
func namespaceLacksRoute(namespace, family string, subnets []string, want string) bool {
	if len(subnets) == 0 {
		return false
	}
	// #nosec G204 -- namespace comes from ip netns list, family is a constant
	out, err := execCommand("ip", "netns", "exec", namespace, "ip", family, "route", "show").Output()
	if err != nil {
		return false
	}
	have := map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		if fields := strings.Fields(line); len(fields) > 0 && strings.Contains(line, want) {
			have[fields[0]] = true
		}
	}
	for _, subnet := range subnets {
		// ip shows a single address without its length
		if !have[strings.TrimSuffix(strings.TrimSuffix(subnet, "/128"), "/32")] {
			return true
		}
	}
	return false
}
