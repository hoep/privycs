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
// Uses a hash-based approach to avoid modulo collisions with large peer IDs
func CalculateVethSubnet(peerID int) (string, string, string, string) {
	// Use a hash-based approach to distribute peer IDs across the subnet space
	// This avoids collisions that occur with simple modulo when peer IDs differ by N*9984
	//
	// Address space: 10.100-255.0-252.0/30 (156 * 64 = 9984 unique /30 subnets)
	// We use a combination of multiplication and modulo with a large prime to spread values
	//
	// Algorithm:
	// 1. Multiply peerID by a large prime to spread consecutive IDs
	// 2. XOR with shifted value to mix bits
	// 3. Use the result to calculate third and fourth octets

	// Large prime multiplier to spread values
	const primeMult uint64 = 2654435761 // Knuth's multiplicative hash constant

	// Hash the peer ID to get a well-distributed value
	hash := uint64(peerID) * primeMult
	hash ^= (hash >> 16) // Mix high bits into low bits

	// Calculate unique index from hash (use modulo with the total subnet count)
	// With 9984 subnets (156 third octets * 64 fourth octet positions)
	uniqueIndex := int(hash % 9984)

	// Map to third and fourth octets
	// Third octet: 100-255 (156 values)
	// Fourth octet: 0, 4, 8, ..., 252 (64 values, multiples of 4 for /30 alignment)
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

// GetVethSubnetForPeer returns the veth subnet for a peer, using Gateway-allocated subnet if available
// This is the preferred function to use - it checks the overlay state first before calculating locally
// overlayState can be nil, in which case it falls back to local calculation
func GetVethSubnetForPeer(peerID int, overlayState *OverlayState) (string, string, string, string) {
	// Try to get Gateway-allocated subnet from overlay state
	if overlayState != nil {
		// Find the entry by peer ID
		for _, entry := range overlayState.GetAllNamespaces() {
			if entry.PeerID == peerID && entry.VethSubnet != "" {
				return parseSubnetToVethIPs(entry.VethSubnet)
			}
		}
	}

	// Fallback: calculate locally (for legacy peers or when state not available)
	return CalculateVethSubnet(peerID)
}

// parseSubnetToVethIPs converts a Gateway-allocated subnet CIDR to veth IP addresses
// Input: "10.156.248.0/28"
// Returns: hostIP (10.156.248.1/28), nsIP (10.156.248.2/28), hostIPNoMask (10.156.248.1), subnetCIDR
func parseSubnetToVethIPs(subnetCIDR string) (string, string, string, string) {
	// Parse the subnet CIDR
	ip, ipNet, err := net.ParseCIDR(subnetCIDR)
	if err != nil {
		// Fallback to default calculation if parsing fails
		return "10.100.0.1/28", "10.100.0.2/28", "10.100.0.1", "10.100.0.0/28"
	}

	// Get the network address as 4 bytes
	networkIP := ip.To4()
	if networkIP == nil {
		return "10.100.0.1/28", "10.100.0.2/28", "10.100.0.1", "10.100.0.0/28"
	}

	// Get prefix length
	prefixLen, _ := ipNet.Mask.Size()

	// Calculate host IP (.1) and namespace IP (.2) within the subnet
	hostIP := net.IPv4(networkIP[0], networkIP[1], networkIP[2], networkIP[3]+1)
	nsIP := net.IPv4(networkIP[0], networkIP[1], networkIP[2], networkIP[3]+2)

	hostIPWithMask := fmt.Sprintf("%s/%d", hostIP.String(), prefixLen)
	nsIPWithMask := fmt.Sprintf("%s/%d", nsIP.String(), prefixLen)
	hostIPNoMask := hostIP.String()

	return hostIPWithMask, nsIPWithMask, hostIPNoMask, subnetCIDR
}
