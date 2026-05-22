package wireguard

import (
	"os/exec"
	"strings"
)

// isInterfaceActive checks if a WireGuard or AmneziaWG interface is active.
// `wg show` and `awg show` use separate netlink families so we try both.
func (m *WireGuardMonitor) isInterfaceActive(interfaceName string) bool {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	if exec.Command("sudo", "wg", "show", interfaceName).Run() == nil {
		return true
	}
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	return exec.Command("sudo", "awg", "show", interfaceName).Run() == nil
}

// determineInterfaceType determines if interface is server, client, or routing
func (m *WireGuardMonitor) determineInterfaceType(iface *Interface) string {
	hasListenPort := iface.ListenPort != nil
	hasRoutingPeers := false

	for _, peer := range iface.Peers {
		for _, allowedIP := range peer.AllowedIPs {
			// Check if it's a subnet (not a /32 address)
			if !strings.HasSuffix(allowedIP, "/32") {
				hasRoutingPeers = true
				break
			}
		}
	}

	if hasRoutingPeers {
		return "routing"
	} else if hasListenPort {
		return "server"
	} else {
		return "client"
	}
}

// determinePeerType determines the type of a peer
func (m *WireGuardMonitor) determinePeerType(peer *Peer) string {
	hasSubnets := false

	for _, allowedIP := range peer.AllowedIPs {
		if !strings.HasSuffix(allowedIP, "/32") {
			hasSubnets = true
			break
		}
	}

	if hasSubnets {
		return "routing"
	} else if peer.Endpoint != "" {
		return "server"
	} else {
		return "client"
	}
}

// extractIPFromEndpoint extracts the IP address from a WireGuard endpoint string
// Supports both IPv4 and IPv6 formats:
// - IPv4: "192.168.1.1:51820" -> "192.168.1.1"
// - IPv6: "[2001:db8::1]:51820" -> "2001:db8::1"
// - Hostnames: "example.com:51820" -> "" (empty, as we need actual IP)
func (m *WireGuardMonitor) extractIPFromEndpoint(endpoint string) string {
	if endpoint == "" || endpoint == "(none)" {
		return ""
	}

	// Handle IPv6 format: [2001:db8::1]:51820
	if strings.HasPrefix(endpoint, "[") {
		closeBracketPos := strings.Index(endpoint, "]")
		if closeBracketPos > 1 {
			return endpoint[1:closeBracketPos] // Extract IPv6 without brackets
		}
		return ""
	}

	// Handle IPv4 format: 192.168.1.1:51820
	colonPos := strings.LastIndex(endpoint, ":")
	if colonPos > 0 {
		potentialIP := endpoint[:colonPos]
		// Basic check if it's an IP (contains only digits, dots, or colons)
		if m.isValidIPFormat(potentialIP) {
			return potentialIP
		}
	}

	return "" // Hostname or invalid format - return empty
}

// isValidIPFormat checks if a string looks like an IP address (IPv4 or IPv6)
func (m *WireGuardMonitor) isValidIPFormat(ip string) bool {
	// Quick format check - contains only valid IP characters
	for _, char := range ip {
		if !((char >= '0' && char <= '9') ||
			(char >= 'a' && char <= 'f') ||
			(char >= 'A' && char <= 'F') ||
			char == '.' || char == ':') {
			return false // Contains invalid characters for IP
		}
	}

	// Basic format validation
	if strings.Contains(ip, ".") {
		// Likely IPv4 - should have 3 dots
		return strings.Count(ip, ".") == 3
	} else if strings.Contains(ip, ":") {
		// Likely IPv6 - should have at least 2 colons
		return strings.Count(ip, ":") >= 2
	}

	return false
}
