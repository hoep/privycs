package main

import (
	"fmt"
	"net"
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
	// #nosec G115 -- peerID is a positive database primary key; the conversion is a deliberate bit reinterpretation feeding a deterministic hash
	hash := uint64(peerID) * primeMult
	hash ^= (hash >> 16) // Mix high bits into low bits

	// Calculate unique index from hash (use modulo with the total subnet count)
	// With /28 prefix (16 IPs per subnet): 156 third octets * 16 fourth positions = 2496 unique subnets
	// #nosec G115 -- hash%2496 is in [0,2495], always fits in int on any supported platform
	uniqueIndex := int(hash % 2496)

	// Map to third and fourth octets
	// Third octet: 100-255 (156 values)
	// Fourth octet: 0, 16, 32, ..., 240 (16 values, multiples of 16 for /28 alignment)
	thirdOctet := 100 + (uniqueIndex / 16)
	fourthOctet := (uniqueIndex % 16) * 16

	encodedIndex := thirdOctet*256 + fourthOctet
	return CalculateVethSubnetFromIndex(encodedIndex)
}

// CalculateVethSubnetFromIndex calculates veth subnet IPs from an encoded subnet index
// The index is encoded by gateway as: thirdOctet * 256 + fourthOctet
// where fourthOctet is the network address (already aligned to subnet size)
// Returns: hostIP (with mask), nsIP (with mask), hostIPNoMask, subnetCIDR
func CalculateVethSubnetFromIndex(encodedIndex int) (string, string, string, string) {
	overlayNetConfig.mutex.RLock()
	baseSubnet := overlayNetConfig.VethBaseSubnet
	prefixLength := overlayNetConfig.VethPrefixLength
	overlayNetConfig.mutex.RUnlock()

	// Parse the base subnet to get second octet (e.g., 200 from "10.200.0.0/16")
	var firstOctet, secondOctet int
	_, err := fmt.Sscanf(baseSubnet, "%d.%d.", &firstOctet, &secondOctet)
	if err != nil {
		firstOctet = 10
		secondOctet = 200 // Default fallback
	}

	// Decode the subnet index
	// Gateway encodes as: thirdOctet * 256 + fourthOctet (network address)
	thirdOctet := encodedIndex / 256
	fourthOctet := encodedIndex % 256 // This is already the network address!

	// Ensure valid range for third octet
	if thirdOctet < 0 {
		thirdOctet = 0
	}
	if thirdOctet > 255 {
		thirdOctet = 255
	}

	// Calculate subnet size and align fourthOctet to subnet boundary
	subnetSize := 1 << (32 - prefixLength) // Number of IPs per subnet
	networkAddr := (fourthOctet / subnetSize) * subnetSize

	// Build the veth IPs
	// Network address: firstOctet.secondOctet.thirdOctet.networkAddr
	// Host IP: networkAddr + 1
	// Namespace IP: networkAddr + 2
	hostIP := fmt.Sprintf("%d.%d.%d.%d/%d", firstOctet, secondOctet, thirdOctet, networkAddr+1, prefixLength)
	nsIP := fmt.Sprintf("%d.%d.%d.%d/%d", firstOctet, secondOctet, thirdOctet, networkAddr+2, prefixLength)
	hostIPNoMask := fmt.Sprintf("%d.%d.%d.%d", firstOctet, secondOctet, thirdOctet, networkAddr+1)
	subnetCIDR := fmt.Sprintf("%d.%d.%d.%d/%d", firstOctet, secondOctet, thirdOctet, networkAddr, prefixLength)

	return hostIP, nsIP, hostIPNoMask, subnetCIDR
}

// GetVethBasePrefix returns the base prefix for overlay veth subnets (e.g., "10.")
//
// Deprecated: This returns only the first octet which is too broad for route filtering.
// Use IsOverlayVethSubnet() for route filtering or GetVethAddressRange() for range info.
// Kept for backwards compatibility with namespace gateway IP detection.
func GetVethBasePrefix() string {
	overlayNetConfig.mutex.RLock()
	baseSubnet := overlayNetConfig.VethBaseSubnet
	overlayNetConfig.mutex.RUnlock()

	// Parse base subnet to get first octet
	baseIP, _, err := net.ParseCIDR(baseSubnet)
	if err != nil {
		return "10."
	}

	baseOctets := baseIP.To4()
	if baseOctets == nil {
		return "10."
	}

	// Return first octet prefix for namespace route matching
	// Inside namespaces, the veth route is typically the only 10.x.x.x route
	return fmt.Sprintf("%d.", baseOctets[0])
}

// GetVethAddressRange returns the calculated veth address range based on configuration
// Returns: firstOctet, minSecondOctet, maxSecondOctet
// The range is derived from the VethBaseSubnet config and the allocation algorithm
func GetVethAddressRange() (int, int, int) {
	overlayNetConfig.mutex.RLock()
	baseSubnet := overlayNetConfig.VethBaseSubnet
	overlayNetConfig.mutex.RUnlock()

	// Parse base subnet to get first octet
	baseIP, _, err := net.ParseCIDR(baseSubnet)
	if err != nil {
		// Default fallback: 10.200.0.0/16
		return 10, 200, 255
	}

	baseOctets := baseIP.To4()
	if baseOctets == nil {
		return 10, 200, 255
	}

	firstOctet := int(baseOctets[0])
	baseSecondOctet := int(baseOctets[1])

	// The CalculateVethSubnet algorithm uses:
	// thirdOctet = 100 + (uniqueIndex / 64) where uniqueIndex is 0-9983
	// This means third octet ranges from 100 to 255 (100 + 155 = 255)
	//
	// However, looking at CalculateVethSubnetFromIndex, the format is:
	// 10.thirdOctet.fourthOctet.{1,2}/30
	//
	// The "third octet" in the algorithm is actually the SECOND octet of the IP!
	// IP format: 10.{thirdOctet from algo}.{fourthOctet from algo}.{1,2}
	//
	// So veth IPs are: 10.{100-255}.{0-252}.{0-3}
	// The second octet of the IP ranges from 100 to 255

	// Calculate the range based on the allocation algorithm
	// CalculateVethSubnet uses: thirdOctet = 100 + (uniqueIndex / 64)
	// With 9984 unique subnets: max thirdOctet = 100 + (9983/64) = 100 + 155 = 255
	minSecondOctet := 100 // Starting point in the algorithm
	maxSecondOctet := 255 // Maximum possible value

	// If base subnet specifies a different range, use it
	// E.g., if VethBaseSubnet is "10.200.0.0/16", we could restrict to 200-255
	// But currently the algorithm always starts at 100 regardless of config
	// So we use the actual algorithm's range

	_ = baseSecondOctet // Currently unused - algorithm starts at 100 regardless

	return firstOctet, minSecondOctet, maxSecondOctet
}

// IsOverlayVethSubnet checks if a CIDR is part of the overlay veth infrastructure
// Uses the configured VethBaseSubnet and allocation algorithm to determine the veth address range
// This function preserves legitimate routes and only filters actual veth infrastructure routes
func IsOverlayVethSubnet(cidr string) bool {
	// Parse the CIDR to get the network address
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		// Try parsing as plain IP (for routes without /prefix)
		ip = net.ParseIP(cidr)
		if ip == nil {
			return false
		}
		ipNet = nil
	}

	// Convert to IPv4
	ipv4 := ip.To4()
	if ipv4 == nil {
		return false
	}

	// Get the configured veth address range
	expectedFirstOctet, minSecondOctet, maxSecondOctet := GetVethAddressRange()

	firstOctet := int(ipv4[0])
	secondOctet := int(ipv4[1])

	// Check if in the veth first octet range (typically 10.x.x.x)
	if firstOctet != expectedFirstOctet {
		return false
	}

	// Check if second octet is in the veth allocation range
	if secondOctet < minSecondOctet || secondOctet > maxSecondOctet {
		return false
	}

	// At this point, the IP is in the veth address space (10.100-255.x.x)
	// But we need to distinguish veth infrastructure from legitimate subnets
	//
	// Veth subnets have specific characteristics:
	// 1. They are small subnets (/28 or /30)
	// 2. Third octet is typically aligned to /30 boundaries (multiples of 4)
	// 3. They are dynamically allocated by CalculateVethSubnet
	//
	// Legitimate routes in this range might be:
	// - WireGuard peer networks (10.100.10.0/24, etc.)
	// - Management networks with /24 or larger prefixes

	// Get prefix length if available
	prefixLen := 32
	if ipNet != nil {
		prefixLen, _ = ipNet.Mask.Size()
	}

	// Small subnets (/28 or smaller) in the veth range are likely veth infrastructure.
	// CalculateVethSubnet puts an arbitrary value (100-255) in the THIRD octet and aligns
	// the FOURTH octet to the subnet boundary, so the alignment check MUST inspect ipv4[3]
	// (the network-address octet) -- not the third octet, which missed ~3/4 of real veth
	// subnets. This heuristic is only the fallback; the exact OverlayState match in
	// (*WebSocketAgent).isOverlayVethSubnet takes precedence.
	if prefixLen >= 28 {
		if int(ipv4[3])%4 == 0 {
			return true
		}
	}

	// Larger subnets (/24, /16, etc.) are likely legitimate network routes
	// even if they're in the 10.100-255.x.x range
	return false
}

// isOverlayVethSubnet reports whether cidr is overlay veth infrastructure that must be
// excluded from route discovery/sync. It exact-matches the route's network address against
// the agent's authoritative OverlayState allocations first (precise: zero false
// positives/negatives for state-tracked veths, and protocol-agnostic so it also covers the
// OpenVPN/IPSec overlay veths), then falls back to the IsOverlayVethSubnet heuristic for
// entries not yet in state (legacy / pre-sync).
func (w *WebSocketAgent) isOverlayVethSubnet(cidr string) bool {
	if w != nil && w.overlayState != nil {
		if _, ipNet, err := net.ParseCIDR(cidr); err == nil && ipNet != nil {
			want := ipNet.String() // normalized network address, e.g. "10.200.246.0/30"
			for _, entry := range w.overlayState.GetAllNamespaces() {
				if entry == nil || entry.VethSubnet == "" {
					continue
				}
				if _, allocNet, aerr := net.ParseCIDR(entry.VethSubnet); aerr == nil && allocNet != nil && allocNet.String() == want {
					return true
				}
			}
		}
	}
	return IsOverlayVethSubnet(cidr)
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
		// Do not fabricate a fallback subnet: a hardcoded 10.100.x would silently
		// collide with a real overlay. Return empty so the caller's veth setup is a
		// visible no-op instead of applying a bogus address.
		return "", "", "", ""
	}

	// Get the network address as 4 bytes
	networkIP := ip.To4()
	if networkIP == nil {
		// Non-IPv4 subnet: same rationale as above -- no fabricated fallback.
		return "", "", "", ""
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
