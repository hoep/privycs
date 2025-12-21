package main

import (
	"fmt"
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
//
// Returns the modified config content with endpoint route commands added.
func AddEndpointRouteToConfig(configContent string, peerID int, peerName string) string {
	// Extract endpoint IP from config
	endpointIP := extractEndpointIPFromConfig(configContent)
	if endpointIP == "" {
		logger.Warning("Could not extract endpoint IP from config for %s, skipping route persistence", peerName)
		return configContent
	}

	// Calculate veth gateway IP from peer ID
	_, _, vethGatewayIP, _ := CalculateVethSubnet(peerID)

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
	lines := strings.Split(configContent, "\n")
	var result []string
	var insertedPostUp bool
	var preDownLines []string
	var otherPreDowns []string

	for i, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		// Check if this is the start of [Peer] section - insert PostUp before it if not done
		if strings.HasPrefix(trimmedLine, "[Peer]") && !insertedPostUp {
			// Insert endpoint PostUp before [Peer]
			result = append(result, endpointPostUp)
			insertedPostUp = true
		}

		// Collect PreDown lines to reorder them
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

		// Check if next line is [Peer] - need to insert PreDowns before it
		if i+1 < len(lines) {
			nextLine := strings.TrimSpace(lines[i+1])
			if strings.HasPrefix(nextLine, "[Peer]") && len(otherPreDowns) > 0 {
				// Add our endpoint PreDown first (should execute last when stopping)
				preDownLines = append(preDownLines, endpointPreDown)
				// Then add other PreDowns
				preDownLines = append(preDownLines, otherPreDowns...)
				result = append(result, preDownLines...)
				preDownLines = nil
				otherPreDowns = nil
			}
		}
	}

	// If we collected PreDowns but haven't output them (config ended without [Peer])
	if len(otherPreDowns) > 0 {
		result = append(result, endpointPreDown)
		result = append(result, otherPreDowns...)
	} else if !strings.Contains(configContent, "PreDown") {
		// No existing PreDowns - find where to insert ours
		// Insert before [Peer] section
		var finalResult []string
		for _, line := range result {
			if strings.HasPrefix(strings.TrimSpace(line), "[Peer]") {
				finalResult = append(finalResult, endpointPreDown)
			}
			finalResult = append(finalResult, line)
		}
		result = finalResult
	}

	// If PostUp still not inserted (edge case), add before [Peer]
	if !insertedPostUp {
		var finalResult []string
		for _, line := range result {
			if strings.HasPrefix(strings.TrimSpace(line), "[Peer]") {
				finalResult = append(finalResult, endpointPostUp)
			}
			finalResult = append(finalResult, line)
		}
		result = finalResult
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
