package main

import (
	"fmt"
	"net"
	"strings"
	"sync"
)

// OverlayNetworkConfig holds the configurable overlay network settings
type OverlayNetworkConfig struct {
	VethBaseSubnet   string // Base subnet for veth pairs (e.g., "10.200.0.0/16")
	VethPrefixLength int    // Prefix length for individual veth subnets (e.g., 30 for /30)
	mutex            sync.RWMutex
}

// Global overlay network configuration
var overlayNetConfig = &OverlayNetworkConfig{
	VethBaseSubnet:   "10.200.0.0/16",
	VethPrefixLength: 30,
}

// SetOverlayNetworkConfig updates the global overlay network configuration
func SetOverlayNetworkConfig(baseSubnet string, prefixLength int) {
	overlayNetConfig.mutex.Lock()
	defer overlayNetConfig.mutex.Unlock()

	if baseSubnet != "" {
		overlayNetConfig.VethBaseSubnet = baseSubnet
	}
	if prefixLength > 0 {
		overlayNetConfig.VethPrefixLength = prefixLength
	}
}

// GetOverlayNetworkConfig returns the current overlay network configuration
func GetOverlayNetworkConfig() (string, int) {
	overlayNetConfig.mutex.RLock()
	defer overlayNetConfig.mutex.RUnlock()

	return overlayNetConfig.VethBaseSubnet, overlayNetConfig.VethPrefixLength
}

// CalculateVethSubnet calculates the veth subnet IPs for a given peer ID
// Returns: hostIP (with mask), nsIP (with mask), hostIPNoMask, subnetCIDR
func CalculateVethSubnet(peerID int) (string, string, string, string) {
	overlayNetConfig.mutex.RLock()
	baseSubnet := overlayNetConfig.VethBaseSubnet
	prefixLength := overlayNetConfig.VethPrefixLength
	overlayNetConfig.mutex.RUnlock()

	// Parse base subnet to extract network portion
	// e.g., "10.200.0.0/16" -> base octets are 10.200
	baseIP, _, err := net.ParseCIDR(baseSubnet)
	if err != nil {
		// Fallback to default if parsing fails
		baseIP = net.ParseIP("10.200.0.0")
	}

	// Get the base octets (first two octets for a /16)
	baseOctets := baseIP.To4()
	if baseOctets == nil {
		baseOctets = net.ParseIP("10.200.0.0").To4()
	}

	// Calculate subnet index based on peer ID
	// For /30 subnets within a /16, we have 16384 possible subnets
	// subnetIndex determines the third octet and fourth octet base
	subnetIndex := (peerID % 250) + 1

	// Build the veth IPs
	// Format: baseOctet1.baseOctet2.subnetIndex.{1,2}/prefixLength
	hostIP := fmt.Sprintf("%d.%d.%d.1/%d", baseOctets[0], baseOctets[1], subnetIndex, prefixLength)
	nsIP := fmt.Sprintf("%d.%d.%d.2/%d", baseOctets[0], baseOctets[1], subnetIndex, prefixLength)
	hostIPNoMask := fmt.Sprintf("%d.%d.%d.1", baseOctets[0], baseOctets[1], subnetIndex)
	subnetCIDR := fmt.Sprintf("%d.%d.%d.0/%d", baseOctets[0], baseOctets[1], subnetIndex, prefixLength)

	return hostIP, nsIP, hostIPNoMask, subnetCIDR
}

// GetVethBasePrefix returns the base prefix for overlay veth subnets (e.g., "10.200.")
// Used for filtering in route discovery
func GetVethBasePrefix() string {
	overlayNetConfig.mutex.RLock()
	baseSubnet := overlayNetConfig.VethBaseSubnet
	overlayNetConfig.mutex.RUnlock()

	// Parse base subnet to extract prefix
	baseIP, _, err := net.ParseCIDR(baseSubnet)
	if err != nil {
		return "10.200."
	}

	baseOctets := baseIP.To4()
	if baseOctets == nil {
		return "10.200."
	}

	return fmt.Sprintf("%d.%d.", baseOctets[0], baseOctets[1])
}

// IsOverlayVethSubnet checks if a CIDR is part of the overlay veth infrastructure
func IsOverlayVethSubnet(cidr string) bool {
	prefix := GetVethBasePrefix()
	return strings.HasPrefix(cidr, prefix)
}
