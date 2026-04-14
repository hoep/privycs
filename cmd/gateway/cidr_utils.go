package main

import (
	"net"
	"strings"
)

// ============================================================================
// CIDR UTILITY FUNCTIONS
// ============================================================================
//
// Shared CIDR subtraction utilities used by both IPSec mobile profiles and
// WireGuard client config generation. Provides functions to compute the
// complement of excluded networks within a given address space.
//
// COMPLIANCE: CLAUDE.md - No hardcoded values, all calculations dynamic

// subtractCIDRShared returns the parts of 'parent' that don't overlap with 'exclude'.
// Uses binary CIDR splitting: recursively halves the parent until the exclusion
// is isolated, keeping the non-overlapping halves.
func subtractCIDRShared(parent, exclude *net.IPNet) []*net.IPNet {
	pOnes, pBits := parent.Mask.Size()
	eOnes, _ := exclude.Mask.Size()

	// If exclude is broader than or equal to parent and contains parent's base IP,
	// the exclusion covers the entire parent range -- discard parent.
	if eOnes <= pOnes && exclude.Contains(parent.IP) {
		return nil
	}

	// If parent doesn't contain exclude's base IP, no overlap -- keep parent.
	if !parent.Contains(exclude.IP) {
		return []*net.IPNet{parent}
	}

	// Exclude is within parent (more specific). Split parent in half and recurse.
	if pOnes >= pBits {
		// Can't split further (/32 for IPv4, /128 for IPv6)
		return nil
	}

	left, right := splitCIDRInHalfShared(parent)

	if left.Contains(exclude.IP) {
		// Exclusion falls in the left half: recurse on left, keep right intact
		result := subtractCIDRShared(left, exclude)
		result = append(result, right)
		return result
	}
	// Exclusion falls in the right half: keep left intact, recurse on right
	result := []*net.IPNet{left}
	result = append(result, subtractCIDRShared(right, exclude)...)
	return result
}

// splitCIDRInHalfShared splits a CIDR range into two equal halves by adding one
// bit to the prefix length. Supports both IPv4 and IPv6.
// Example: 10.0.0.0/8 -> (10.0.0.0/9, 10.128.0.0/9)
func splitCIDRInHalfShared(cidr *net.IPNet) (*net.IPNet, *net.IPNet) {
	ones, bits := cidr.Mask.Size()
	newOnes := ones + 1
	newMask := net.CIDRMask(newOnes, bits)

	// Determine canonical IP length (4 for IPv4, 16 for IPv6)
	ipLen := len(cidr.IP)

	// Left half: same base IP with tighter mask
	leftIP := make(net.IP, ipLen)
	copy(leftIP, cidr.IP)
	left := &net.IPNet{IP: leftIP, Mask: newMask}

	// Right half: set the bit at position 'ones' (the new discriminating bit)
	rightIP := make(net.IP, ipLen)
	copy(rightIP, cidr.IP)
	byteIdx := ones / 8
	bitIdx := uint(7 - (ones % 8))
	rightIP[byteIdx] |= 1 << bitIdx
	right := &net.IPNet{IP: rightIP, Mask: newMask}

	return left, right
}

// subtractMultipleCIDRs subtracts multiple exclude CIDRs from a base CIDR.
// Returns the remaining CIDR ranges as string slices.
func subtractMultipleCIDRs(base string, excludes []string) []string {
	_, baseNet, err := net.ParseCIDR(strings.TrimSpace(base))
	if err != nil {
		return []string{base}
	}

	// Normalize IP representation
	if baseNet.IP.To4() != nil {
		baseNet.IP = baseNet.IP.To4()
	}

	remaining := []*net.IPNet{baseNet}

	for _, excl := range excludes {
		_, exclNet, err := net.ParseCIDR(strings.TrimSpace(excl))
		if err != nil {
			continue
		}
		if exclNet.IP.To4() != nil {
			exclNet.IP = exclNet.IP.To4()
		}

		var next []*net.IPNet
		for _, r := range remaining {
			next = append(next, subtractCIDRShared(r, exclNet)...)
		}
		remaining = next
	}

	var result []string
	for _, r := range remaining {
		result = append(result, r.String())
	}
	return result
}

// calculateExcludedAllowedIPs computes AllowedIPs for a full-tunnel peer with
// excluded networks. Starts with 0.0.0.0/0 and ::/0, then subtracts each
// excluded network from the corresponding address family.
// Returns a comma-separated AllowedIPs string suitable for WireGuard config.
func calculateExcludedAllowedIPs(excludedNetworks []string) string {
	if len(excludedNetworks) == 0 {
		return "0.0.0.0/0, ::/0"
	}

	// Separate IPv4 and IPv6 excluded networks
	var ipv4Excludes []string
	var ipv6Excludes []string
	for _, network := range excludedNetworks {
		trimmed := strings.TrimSpace(network)
		if trimmed == "" {
			continue
		}
		if strings.Contains(trimmed, ":") {
			ipv6Excludes = append(ipv6Excludes, trimmed)
		} else {
			ipv4Excludes = append(ipv4Excludes, trimmed)
		}
	}

	// Subtract IPv4 excluded networks from 0.0.0.0/0
	var resultCIDRs []string
	if len(ipv4Excludes) > 0 {
		resultCIDRs = append(resultCIDRs, subtractMultipleCIDRs("0.0.0.0/0", ipv4Excludes)...)
	} else {
		resultCIDRs = append(resultCIDRs, "0.0.0.0/0")
	}

	// Subtract IPv6 excluded networks from ::/0
	if len(ipv6Excludes) > 0 {
		resultCIDRs = append(resultCIDRs, subtractMultipleCIDRs("::/0", ipv6Excludes)...)
	} else {
		resultCIDRs = append(resultCIDRs, "::/0")
	}

	return strings.Join(resultCIDRs, ", ")
}
