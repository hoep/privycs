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

	logger.Info("Reboot recovery completed for namespace %s", namespace)
}

// ensureEndpointRoute ensures the VPN endpoint route exists
func (m *OverlayStartupManager) ensureEndpointRoute(namespace, peerName, vethHostIPNoMask string) {
	// Sanity check - vethHostIPNoMask must not be empty
	if vethHostIPNoMask == "" {
		logger.Warning("ensureEndpointRoute: vethHostIPNoMask is empty for %s, skipping", peerName)
		return
	}

	// Check if endpoint route already exists
	// #nosec G204 -- namespace and peer name are derived from validated data
	checkCmd := execCommand("ip", "netns", "exec", namespace, "wg", "show", peerName, "endpoints")
	output, err := checkCmd.Output()
	if err != nil {
		logger.Debug("ensureEndpointRoute: wg show endpoints failed for %s: %v", peerName, err)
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
		// Default DNS networks - these are the standard Privycs DNS server networks
		dnsNetworks = []string{"10.100.10.0/24", "10.100.11.0/24"}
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
		addCmd := execCommand("ip", "netns", "exec", namespace,
			"iptables", "-t", "nat", "-A", "POSTROUTING", "-o", peerName, "-j", "MASQUERADE")
		if err := addCmd.Run(); err != nil {
			logger.Warning("Failed to add IPv4 MASQUERADE rule in namespace %s: %v", namespace, err)
		} else {
			logger.Info("Added IPv4 MASQUERADE rule in namespace %s for interface %s", namespace, peerName)
		}
	}

	// IPv6: Enable forwarding + MASQUERADE + FORWARD ACCEPT
	_ = execCommand("ip", "netns", "exec", namespace,
		"sysctl", "-w", "net.ipv6.conf.all.forwarding=1").Run()

	checkV6 := execCommand("ip", "netns", "exec", namespace,
		"ip6tables", "-t", "nat", "-C", "POSTROUTING", "-o", peerName, "-j", "MASQUERADE")
	if checkV6.Run() != nil {
		addV6 := execCommand("ip", "netns", "exec", namespace,
			"ip6tables", "-t", "nat", "-A", "POSTROUTING", "-o", peerName, "-j", "MASQUERADE")
		if err := addV6.Run(); err != nil {
			logger.Warning("Failed to add IPv6 MASQUERADE rule in namespace %s: %v", namespace, err)
		}
	}

	checkFwdV6 := execCommand("ip", "netns", "exec", namespace,
		"ip6tables", "-C", "FORWARD", "-j", "ACCEPT")
	if checkFwdV6.Run() != nil {
		_ = execCommand("ip", "netns", "exec", namespace,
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
	// Get the host-side link-local address (the veth peer seen from the namespace).
	hostLL := getVethLinkLocalIPv6(veth0)
	if hostLL == "" {
		return // No link-local means veth has no IPv6
	}

	// Collect VPN IPv6 subnets from WireGuard interfaces on this agent
	vpnSubnets := m.getVPNIPv6Subnets()
	for _, subnet := range vpnSubnets {
		// Check if route already exists
		checkCmd := execCommand("ip", "netns", "exec", namespace,
			"ip", "-6", "route", "show", subnet)
		out, _ := checkCmd.Output()
		if strings.Contains(string(out), veth1) {
			continue // Route already points to veth
		}
		// Add/replace return route: client subnet via host link-local through veth
		addCmd := execCommand("ip", "netns", "exec", namespace,
			"ip", "-6", "route", "replace", subnet, "via", hostLL, "dev", veth1)
		if output, err := addCmd.CombinedOutput(); err != nil {
			logger.Warning("Failed to add IPv6 return route %s in namespace %s: %v (%s)", subnet, namespace, err, string(output))
		} else {
			logger.Debug("Added IPv6 return route %s via %s dev %s in namespace %s", subnet, hostLL, veth1, namespace)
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

// getVPNIPv6Subnets returns the IPv6 subnets of all WireGuard client interfaces.
// These are the subnets that need return routes in overlay namespaces.
func (m *OverlayStartupManager) getVPNIPv6Subnets() []string {
	var subnets []string
	seen := make(map[string]bool)

	// Read IPv6 addresses from WireGuard interfaces (wgShield*, wgMobile*, etc.)
	out, err := execCommand("ip", "-6", "addr", "show").CombinedOutput()
	if err != nil {
		return nil
	}

	currentIface := ""
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		// Interface header: "123: wgShield1: <...>"
		if !strings.HasPrefix(line, "inet6") && strings.Contains(line, ": wg") {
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
				// Extract /64 network from the address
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
	return subnets
}

// getWireGuardClientInterfaces returns WireGuard interface names that serve clients
// (wgShield*, wgMobile*, etc. — not wgVPNProviders or wgRouter)
func (m *OverlayStartupManager) getWireGuardClientInterfaces() []string {
	var interfaces []string
	out, _ := execCommand("ip", "link", "show").CombinedOutput()
	for _, line := range strings.Split(string(out), "\n") {
		for _, prefix := range []string{"wgShield", "wgMobile"} {
			if idx := strings.Index(line, prefix); idx != -1 {
				fields := strings.Fields(line[idx:])
				if len(fields) > 0 {
					name := strings.TrimSuffix(fields[0], ":")
					interfaces = append(interfaces, name)
				}
			}
		}
	}
	return interfaces
}

// addEndpointRouteAfterWGStart adds a route for the VPN endpoint via veth gateway
// This is critical for AllowedIPs=0.0.0.0/0 configs where WG sets default route
// Without this route, traffic to the endpoint would loop through the WG tunnel
func (m *OverlayStartupManager) addEndpointRouteAfterWGStart(namespace, peerName, vethGatewayIP string) error {
	// Get endpoint from wg show
	// #nosec G204 -- namespace and peer name are derived from validated data
	cmd := execCommand("ip", "netns", "exec", namespace, "wg", "show", peerName, "endpoints")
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
