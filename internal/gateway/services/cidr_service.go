package services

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
// Extracted verbatim from cmd/gateway/cidr_utils.go (pure net+strings math)
// into the service layer so the IP/subnet arithmetic is unit-tested and
// reusable without pulling in cmd/gateway.
//
// COMPLIANCE: CLAUDE.md - No hardcoded values, all calculations dynamic

// SubtractCIDRShared returns the parts of 'parent' that don't overlap with 'exclude'.
// Uses binary CIDR splitting: recursively halves the parent until the exclusion
// is isolated, keeping the non-overlapping halves.
func SubtractCIDRShared(parent, exclude *net.IPNet) []*net.IPNet {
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

	left, right := SplitCIDRInHalfShared(parent)

	if left.Contains(exclude.IP) {
		// Exclusion falls in the left half: recurse on left, keep right intact
		result := SubtractCIDRShared(left, exclude)
		result = append(result, right)
		return result
	}
	// Exclusion falls in the right half: keep left intact, recurse on right
	result := []*net.IPNet{left}
	result = append(result, SubtractCIDRShared(right, exclude)...)
	return result
}

// SplitCIDRInHalfShared splits a CIDR range into two equal halves by adding one
// bit to the prefix length. Supports both IPv4 and IPv6.
// Example: 10.0.0.0/8 -> (10.0.0.0/9, 10.128.0.0/9)
func SplitCIDRInHalfShared(cidr *net.IPNet) (*net.IPNet, *net.IPNet) {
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
	// ones is a CIDR prefix length from Mask.Size() (0..bits), so ones%8 is
	// 0..7 and 7-(ones%8) is 0..7 -- always non-negative, no overflow.
	bitIdx := uint(7 - (ones % 8)) // #nosec G115 -- 7-(ones%8) is provably 0..7
	rightIP[byteIdx] |= 1 << bitIdx
	right := &net.IPNet{IP: rightIP, Mask: newMask}

	return left, right
}

// SubtractMultipleCIDRs subtracts multiple exclude CIDRs from a base CIDR.
// Returns the remaining CIDR ranges as string slices.
func SubtractMultipleCIDRs(base string, excludes []string) []string {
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
			next = append(next, SubtractCIDRShared(r, exclNet)...)
		}
		remaining = next
	}

	var result []string
	for _, r := range remaining {
		result = append(result, r.String())
	}
	return result
}

// ApplyExcludedNetworksToAllowedIPs subtracts excluded networks from an
// EXISTING AllowedIPs string, preserving split-tunnel configuration.
//
// Unlike CalculateExcludedAllowedIPs (which always starts from 0.0.0.0/0 + ::/0),
// this function:
//   - Parses the current AllowedIPs into per-family lists
//   - For each prefix in the v4 list, subtracts v4-excluded networks
//   - For each prefix in the v6 list, subtracts v6-excluded networks
//   - Recombines into a single comma-separated AllowedIPs string
//
// This is the correct behaviour for ALL tunnel modes: full-tunnel
// (0.0.0.0/0, ::/0), split-tunnel (specific networks), and any mixed
// configuration with the Patch-A default-claim of ::/0 present.
//
// Empty excludedNetworks → returns currentAllowed unchanged.
func ApplyExcludedNetworksToAllowedIPs(currentAllowed string, excludedNetworks []string) string {
	if strings.TrimSpace(currentAllowed) == "" {
		return ""
	}
	if len(excludedNetworks) == 0 {
		return currentAllowed
	}

	// Split current AllowedIPs into per-family lists
	var v4Allowed, v6Allowed []string
	for _, p := range strings.Split(currentAllowed, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if strings.Contains(p, ":") {
			v6Allowed = append(v6Allowed, p)
		} else {
			v4Allowed = append(v4Allowed, p)
		}
	}

	// Split excluded into per-family lists
	var v4Excluded, v6Excluded []string
	for _, e := range excludedNetworks {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		if strings.Contains(e, ":") {
			v6Excluded = append(v6Excluded, e)
		} else {
			v4Excluded = append(v4Excluded, e)
		}
	}

	// Subtract v4-excludes from each v4 prefix
	var resultV4 []string
	for _, allowed := range v4Allowed {
		if len(v4Excluded) > 0 {
			resultV4 = append(resultV4, SubtractMultipleCIDRs(allowed, v4Excluded)...)
		} else {
			resultV4 = append(resultV4, allowed)
		}
	}

	// Subtract v6-excludes from each v6 prefix
	var resultV6 []string
	for _, allowed := range v6Allowed {
		if len(v6Excluded) > 0 {
			resultV6 = append(resultV6, SubtractMultipleCIDRs(allowed, v6Excluded)...)
		} else {
			resultV6 = append(resultV6, allowed)
		}
	}

	combined := append([]string{}, resultV4...)
	combined = append(combined, resultV6...)
	return strings.Join(combined, ", ")
}

// CalculateExcludedAllowedIPs computes AllowedIPs for a full-tunnel peer with
// excluded networks. Starts with 0.0.0.0/0 and ::/0, then subtracts each
// excluded network from the corresponding address family.
// Returns a comma-separated AllowedIPs string suitable for WireGuard config.
//
// Deprecated: prefer ApplyExcludedNetworksToAllowedIPs which respects
// existing split-tunnel AllowedIPs. Kept for callers that explicitly want
// full-tunnel-minus-excluded as base.
func CalculateExcludedAllowedIPs(excludedNetworks []string) string {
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
		resultCIDRs = append(resultCIDRs, SubtractMultipleCIDRs("0.0.0.0/0", ipv4Excludes)...)
	} else {
		resultCIDRs = append(resultCIDRs, "0.0.0.0/0")
	}

	// Subtract IPv6 excluded networks from ::/0
	if len(ipv6Excludes) > 0 {
		resultCIDRs = append(resultCIDRs, SubtractMultipleCIDRs("::/0", ipv6Excludes)...)
	} else {
		resultCIDRs = append(resultCIDRs, "::/0")
	}

	return strings.Join(resultCIDRs, ", ")
}

// ExtractSubnetPrefix returns the IPv4 "first three octets + trailing dot" of a
// CIDR/IP/host:port string, e.g. "10.100.110.254/24" -> "10.100.110.". It splits
// on '/' then '.', and ONLY returns a prefix when there are exactly four
// dot-separated parts -- otherwise "". Extracted verbatim from cmd/gateway.
//
// NOTE: the behavior is always the /24 prefix (first three octets) regardless of
// the actual mask -- "10.100.110.254/16" yields "10.100.110.", NOT "10.100.". The
// re-home transform that uses this only ever deals with /24 overlay subnets, so
// this is correct in context; the original doc comment claiming a /16 case was
// inaccurate and is intentionally not carried over.
func ExtractSubnetPrefix(cidr string) string {
	// Strip CIDR suffix
	ip := strings.Split(cidr, "/")[0]
	parts := strings.Split(ip, ".")
	if len(parts) == 4 {
		// IPv4: return first 3 octets + dot (assumes /24)
		return parts[0] + "." + parts[1] + "." + parts[2] + "."
	}
	return ""
}

// ExtractIPv6Prefix returns the IPv6 network prefix of a CIDR/IP string:
// everything up to and including the "::" if present
// ("fd42:42:42::1/128" -> "fd42:42:42::"), else up to and including the last
// colon ("2001:db8:1:2:3:4:5:6/64" -> "2001:db8:1:2:3:4:5:"), else "".
// Extracted verbatim from cmd/gateway.
func ExtractIPv6Prefix(cidr string) string {
	ip := strings.Split(cidr, "/")[0]
	// Find the "::" and take everything up to and including it
	if idx := strings.Index(ip, "::"); idx >= 0 {
		return ip[:idx+2]
	}
	// No :: — take up to last colon
	if idx := strings.LastIndex(ip, ":"); idx >= 0 {
		return ip[:idx+1]
	}
	return ""
}
