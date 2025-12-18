package main

import (
	"fmt"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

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
