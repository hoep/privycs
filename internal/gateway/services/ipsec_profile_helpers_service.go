package services

import (
	"net"
	"strings"
)

// IPSec mobile-profile pure helpers, extracted from cmd/gateway's
// ipsec_mobile_profiles.go. Pure base64 line-wrapping + bypass-network CIDR
// complement math (no DB/state).

// WrapBase64 inserts a newline every lineWidth characters into a base64 string
// (used to wrap embedded PKCS12/CA blobs in the generated profiles). A
// non-positive lineWidth or a short input is returned unchanged.
func WrapBase64(b64 string, lineWidth int) string {
	if lineWidth <= 0 || len(b64) <= lineWidth {
		return b64
	}
	var sb strings.Builder
	for i := 0; i < len(b64); i += lineWidth {
		end := i + lineWidth
		if end > len(b64) {
			end = len(b64)
		}
		sb.WriteString(b64[i:end])
		if end < len(b64) {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

// ComputeIPv4ComplementCIDRs returns the IPv4 address space minus the given
// bypass networks (the split-include set). Empty/unparseable input yields the
// full 0.0.0.0/0. IPv6 bypass entries are ignored (bypass is IPv4-only here).
func ComputeIPv4ComplementCIDRs(bypassNetworks []string) []string {
	if len(bypassNetworks) == 0 {
		return []string{"0.0.0.0/0"}
	}

	// Parse IPv4 bypass networks
	var excludes []*net.IPNet
	for _, bypass := range bypassNetworks {
		_, network, err := net.ParseCIDR(strings.TrimSpace(bypass))
		if err != nil {
			continue
		}
		if network.IP.To4() != nil {
			// Normalize to 4-byte representation for consistent bit operations
			network.IP = network.IP.To4()
			excludes = append(excludes, network)
		}
	}

	if len(excludes) == 0 {
		return []string{"0.0.0.0/0"}
	}

	// Start with the full IPv4 address space
	_, universe, _ := net.ParseCIDR("0.0.0.0/0")
	universe.IP = universe.IP.To4()
	remaining := []*net.IPNet{universe}

	// Subtract each bypass network
	for _, exclude := range excludes {
		var next []*net.IPNet
		for _, r := range remaining {
			next = append(next, SubtractCIDRShared(r, exclude)...)
		}
		remaining = next
	}

	var result []string
	for _, r := range remaining {
		result = append(result, r.String())
	}
	return result
}
