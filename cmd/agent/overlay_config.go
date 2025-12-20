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
// DEPRECATED: Use CalculateVethSubnetFromIndex for new code
func CalculateVethSubnet(peerID int) (string, string, string, string) {
	// For backwards compatibility, calculate index from peerID using new formula
	// This matches the gateway's calculation: thirdOctet * 256 + fourthOctet
	// Use modulo 9984 to wrap around (156 * 64 = 9984 unique subnets)
	uniqueIndex := peerID % 9984
	thirdOctet := 100 + (uniqueIndex / 64)
	fourthOctet := (uniqueIndex % 64) * 4
	encodedIndex := thirdOctet*256 + fourthOctet
	return CalculateVethSubnetFromIndex(encodedIndex)
}

// CalculateVethSubnetFromIndex calculates veth subnet IPs from an encoded subnet index
// The index is encoded as: thirdOctet * 256 + fourthOctet
// Returns: hostIP (with mask), nsIP (with mask), hostIPNoMask, subnetCIDR
func CalculateVethSubnetFromIndex(encodedIndex int) (string, string, string, string) {
	overlayNetConfig.mutex.RLock()
	prefixLength := overlayNetConfig.VethPrefixLength
	overlayNetConfig.mutex.RUnlock()

	// Decode the subnet index
	// Format: 10.thirdOctet.fourthOctet.{1,2}/30
	// encodedIndex = thirdOctet * 256 + fourthOctet
	thirdOctet := encodedIndex / 256
	fourthOctet := encodedIndex % 256

	// Ensure valid range
	if thirdOctet < 100 {
		thirdOctet = 100
	}
	if thirdOctet > 255 {
		thirdOctet = 255
	}
	// Ensure fourthOctet is aligned to /30 (multiples of 4)
	fourthOctet = (fourthOctet / 4) * 4

	// Build the veth IPs
	// Format: 10.thirdOctet.fourthOctet.{0,1,2,3}/prefixLength
	// For /30: .0 = network, .1 = host, .2 = namespace, .3 = broadcast
	hostIP := fmt.Sprintf("10.%d.%d.1/%d", thirdOctet, fourthOctet, prefixLength)
	nsIP := fmt.Sprintf("10.%d.%d.2/%d", thirdOctet, fourthOctet, prefixLength)
	hostIPNoMask := fmt.Sprintf("10.%d.%d.1", thirdOctet, fourthOctet)
	subnetCIDR := fmt.Sprintf("10.%d.%d.0/%d", thirdOctet, fourthOctet, prefixLength)

	return hostIP, nsIP, hostIPNoMask, subnetCIDR
}

// GetVethBasePrefix returns the base prefix for overlay veth subnets (e.g., "10.")
// Used for filtering in route discovery
// Note: Our veth subnets span 10.100.x.x to 10.255.x.x, so we use "10." as prefix
func GetVethBasePrefix() string {
	overlayNetConfig.mutex.RLock()
	baseSubnet := overlayNetConfig.VethBaseSubnet
	overlayNetConfig.mutex.RUnlock()

	// Parse base subnet to extract first octet only
	// Our subnets span 10.100.x.x to 10.255.x.x so we match on first octet
	baseIP, _, err := net.ParseCIDR(baseSubnet)
	if err != nil {
		return "10."
	}

	baseOctets := baseIP.To4()
	if baseOctets == nil {
		return "10."
	}

	// Return only first octet prefix since our subnets span multiple /16 ranges
	return fmt.Sprintf("%d.", baseOctets[0])
}

// IsOverlayVethSubnet checks if a CIDR is part of the overlay veth infrastructure
func IsOverlayVethSubnet(cidr string) bool {
	prefix := GetVethBasePrefix()
	return strings.HasPrefix(cidr, prefix)
}
