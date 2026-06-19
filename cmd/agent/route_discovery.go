package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// DiscoveredNetwork represents a network discovered from kernel routing table
type DiscoveredNetwork struct {
	NetworkCIDR  string `json:"network_cidr"`
	NetworkName  string `json:"network_name"`
	NetworkType  string `json:"network_type"`
	Interface    string `json:"interface_name"`
	Gateway      string `json:"gateway"`
	Metric       int    `json:"metric"`
	IsActive     bool   `json:"is_active"`
	DiscoveredAt int64  `json:"discovered_at"`
}

// RouteDiscoveryMessage represents the complete route discovery payload
type RouteDiscoveryMessage struct {
	AgentID          string              `json:"agent_id"`
	DiscoveredRoutes []RouteEntry        `json:"discovered_routes"`
	Networks         []DiscoveredNetwork `json:"networks"`
	Timestamp        int64               `json:"timestamp"`
}

// discoverAndSendRoutes discovers existing kernel routes and sends to Gateway
// This is called immediately after successful authentication
func (w *WebSocketAgent) discoverAndSendRoutes() {
	logger.Info("Starting route discovery for agent %s", w.config.AgentID)

	// Get current kernel routes
	currentRoutes, err := w.getCurrentKernelRoutes()
	if err != nil {
		logger.Error("Failed to discover kernel routes: %v", err)
		w.sendRouteDiscoveryError(err.Error())
		return
	}

	logger.Info("Discovered %d kernel routes", len(currentRoutes))

	// Extract unique networks from discovered routes
	networks := w.extractNetworksFromRoutes(currentRoutes)
	logger.Info("Extracted %d unique networks from discovered routes", len(networks))

	// Build route discovery message
	discoveryMsg := RouteDiscoveryMessage{
		AgentID:          w.config.AgentID,
		DiscoveredRoutes: currentRoutes,
		Networks:         networks,
		Timestamp:        time.Now().Unix(),
	}

	// Send route discovery to Gateway
	gatewayMsg := GatewayMessage{
		Type:      "route_discovery",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"agent_id":          discoveryMsg.AgentID,
			"discovered_routes": discoveryMsg.DiscoveredRoutes,
			"networks":          discoveryMsg.Networks,
			"timestamp":         discoveryMsg.Timestamp,
			"route_count":       len(currentRoutes),
			"network_count":     len(networks),
		},
	}

	if err := w.sendMessage(gatewayMsg); err != nil {
		logger.Error("Failed to send route discovery to Gateway: %v", err)
		return
	}

	logger.Info("Route discovery sent to Gateway: %d routes, %d networks", len(currentRoutes), len(networks))
}

// extractNetworksFromRoutes extracts unique networks from discovered routes
// This creates network catalog entries from kernel routing table
func (w *WebSocketAgent) extractNetworksFromRoutes(routes []RouteEntry) []DiscoveredNetwork {
	networksMap := make(map[string]*DiscoveredNetwork)

	for _, route := range routes {
		// Skip default route, loopback, link-local (not useful as network definitions)
		if !w.isRelevantNetwork(route.DestinationCIDR) {
			continue
		}

		// Skip veth interfaces (overlay namespace infrastructure)
		// These have names like v0-17483, v1-17483, veth0-p17483, etc.
		if strings.HasPrefix(route.Interface, "v0-") || strings.HasPrefix(route.Interface, "v1-") ||
			strings.HasPrefix(route.Interface, "veth") {
			continue
		}

		// Check if we already have this network
		if _, exists := networksMap[route.DestinationCIDR]; exists {
			continue
		}

		// Generate network name from CIDR and interface
		networkName := w.generateNetworkName(route.DestinationCIDR, route.Interface)

		// Detect network type based on CIDR and interface name
		networkType := w.detectNetworkType(route.DestinationCIDR, route.Interface)

		// Create discovered network entry
		network := &DiscoveredNetwork{
			NetworkCIDR:  route.DestinationCIDR,
			NetworkName:  networkName,
			NetworkType:  networkType,
			Interface:    route.Interface,
			Gateway:      route.Gateway,
			Metric:       route.Metric,
			IsActive:     true,
			DiscoveredAt: time.Now().Unix(),
		}

		networksMap[route.DestinationCIDR] = network
	}

	// Convert map to slice
	networks := make([]DiscoveredNetwork, 0, len(networksMap))
	for _, network := range networksMap {
		networks = append(networks, *network)
	}

	return networks
}

// isRelevantNetwork checks if network CIDR is relevant for network catalog
// Filters out default route, loopback, link-local, host routes, and other system routes
func (w *WebSocketAgent) isRelevantNetwork(cidr string) bool {
	// Skip default route
	if cidr == "0.0.0.0/0" || cidr == "::/0" {
		return false
	}

	// Skip host routes (/32 for IPv4, /128 for IPv6)
	// These are individual peer/client addresses, not networks
	if strings.HasSuffix(cidr, "/32") || strings.HasSuffix(cidr, "/128") {
		return false
	}

	// Skip loopback (127.0.0.0/8, ::1/128)
	if strings.HasPrefix(cidr, "127.") || strings.HasPrefix(cidr, "::1") {
		return false
	}

	// Skip link-local (169.254.0.0/16, fe80::/10)
	if strings.HasPrefix(cidr, "169.254.") || strings.HasPrefix(cidr, "fe80:") {
		return false
	}

	// Skip multicast (224.0.0.0/4, ff00::/8)
	if strings.HasPrefix(cidr, "224.") || strings.HasPrefix(cidr, "ff") {
		return false
	}

	// Skip overlay namespace infrastructure (configurable base subnet)
	// These are internal subnets for VPN exit namespaces and veth pairs
	if w.isOverlayVethSubnet(cidr) {
		return false
	}

	return true
}

// generateNetworkName creates descriptive network name from CIDR and interface
func (w *WebSocketAgent) generateNetworkName(cidr string, interfaceName string) string {
	// Extract base name from CIDR (e.g., "10.0.0.0/8" -> "10.0.0.0_8")
	cidrClean := strings.ReplaceAll(cidr, "/", "_")
	cidrClean = strings.ReplaceAll(cidrClean, ":", "_")

	// Generate name based on interface type
	if interfaceName != "" {
		// Check for WireGuard interfaces (wg0, wg1, etc.)
		if strings.HasPrefix(interfaceName, "wg") {
			return fmt.Sprintf("WireGuard_%s_%s", interfaceName, cidrClean)
		}

		// Check for VPN interfaces (tun0, tap0, etc.)
		if strings.HasPrefix(interfaceName, "tun") || strings.HasPrefix(interfaceName, "tap") {
			return fmt.Sprintf("VPN_%s_%s", interfaceName, cidrClean)
		}

		// Check for Docker/Container interfaces
		if strings.HasPrefix(interfaceName, "docker") || strings.HasPrefix(interfaceName, "br-") {
			return fmt.Sprintf("Container_%s_%s", interfaceName, cidrClean)
		}

		// Check for physical interfaces (eth0, enp0s3, etc.)
		if strings.HasPrefix(interfaceName, "eth") || strings.HasPrefix(interfaceName, "en") {
			return fmt.Sprintf("LAN_%s_%s", interfaceName, cidrClean)
		}

		// Generic interface name
		return fmt.Sprintf("Network_%s_%s", interfaceName, cidrClean)
	}

	// Fallback: Use CIDR-based naming
	// Detect RFC1918 private networks
	if strings.HasPrefix(cidr, "10.") {
		return fmt.Sprintf("Private_10_Network_%s", cidrClean)
	}
	if strings.HasPrefix(cidr, "172.16.") || strings.HasPrefix(cidr, "172.17.") ||
		strings.HasPrefix(cidr, "172.18.") || strings.HasPrefix(cidr, "172.19.") ||
		strings.HasPrefix(cidr, "172.20.") || strings.HasPrefix(cidr, "172.21.") ||
		strings.HasPrefix(cidr, "172.22.") || strings.HasPrefix(cidr, "172.23.") ||
		strings.HasPrefix(cidr, "172.24.") || strings.HasPrefix(cidr, "172.25.") ||
		strings.HasPrefix(cidr, "172.26.") || strings.HasPrefix(cidr, "172.27.") ||
		strings.HasPrefix(cidr, "172.28.") || strings.HasPrefix(cidr, "172.29.") ||
		strings.HasPrefix(cidr, "172.30.") || strings.HasPrefix(cidr, "172.31.") {
		return fmt.Sprintf("Private_172_Network_%s", cidrClean)
	}
	if strings.HasPrefix(cidr, "192.168.") {
		return fmt.Sprintf("Private_192_Network_%s", cidrClean)
	}

	// Public/Other networks
	return fmt.Sprintf("Network_%s", cidrClean)
}

// detectNetworkType determines network type based on CIDR and interface
// Returns one of the database-allowed values: datacenter, office, remote_office, cloud_vpc, vpn_subnet, management, dmz, customer_network, partner_network, other
func (w *WebSocketAgent) detectNetworkType(cidr string, interfaceName string) string {
	// Detect based on interface name
	if interfaceName != "" {
		if strings.HasPrefix(interfaceName, "wg") {
			return "vpn_subnet" // WireGuard VPN
		}
		if strings.HasPrefix(interfaceName, "tun") || strings.HasPrefix(interfaceName, "tap") {
			return "vpn_subnet" // OpenVPN
		}
		if strings.HasPrefix(interfaceName, "ips") || strings.HasPrefix(interfaceName, "xfrm") {
			return "vpn_subnet" // IPSec VPN
		}
		if strings.HasPrefix(interfaceName, "docker") || strings.HasPrefix(interfaceName, "br-") {
			return "datacenter" // Container networks
		}
		if strings.HasPrefix(interfaceName, "eth") || strings.HasPrefix(interfaceName, "en") {
			return "office" // Physical LAN
		}
	}

	// Detect based on CIDR range
	// RFC1918 Private Networks
	if strings.HasPrefix(cidr, "10.") || strings.HasPrefix(cidr, "172.16.") ||
		strings.HasPrefix(cidr, "172.17.") || strings.HasPrefix(cidr, "172.18.") ||
		strings.HasPrefix(cidr, "172.19.") || strings.HasPrefix(cidr, "172.20.") ||
		strings.HasPrefix(cidr, "172.21.") || strings.HasPrefix(cidr, "172.22.") ||
		strings.HasPrefix(cidr, "172.23.") || strings.HasPrefix(cidr, "172.24.") ||
		strings.HasPrefix(cidr, "172.25.") || strings.HasPrefix(cidr, "172.26.") ||
		strings.HasPrefix(cidr, "172.27.") || strings.HasPrefix(cidr, "172.28.") ||
		strings.HasPrefix(cidr, "172.29.") || strings.HasPrefix(cidr, "172.30.") ||
		strings.HasPrefix(cidr, "172.31.") || strings.HasPrefix(cidr, "192.168.") {
		return "office"
	}

	// IPv6 Unique Local Addresses (fc00::/7)
	if strings.HasPrefix(cidr, "fc") || strings.HasPrefix(cidr, "fd") {
		return "office"
	}

	// Fallback to "other" for public/unknown networks
	return "other"
}

// sendRouteDiscoveryError sends route discovery error to Gateway
func (w *WebSocketAgent) sendRouteDiscoveryError(errorMsg string) {
	errorResponse := GatewayMessage{
		Type:      "route_discovery_error",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"error":     errorMsg,
			"timestamp": time.Now().Unix(),
		},
	}

	if err := w.sendMessage(errorResponse); err != nil {
		logger.Error("Failed to send route discovery error to Gateway: %v", err)
	}
}
