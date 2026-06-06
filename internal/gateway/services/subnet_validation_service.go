package services

import (
	"encoding/json"
	"fmt"
	"net"
)

// Subnet/CIDR validation domain helpers extracted from cmd/gateway's
// subnet_validation.go. These are the pure (non-Gateway-bound) functions;
// the *Gateway DB-query methods (validateSubnetAvailable / checkSubnetAgainst*
// / validateSubnetNotLocalForAgent) remain in cmd/gateway and call into these.

// SubnetsOverlap returns true if two CIDRs share any common address.
// Handles IPv4 and IPv6; handles all storage variants (network form
// 10.0.0.0/24, gateway-IP form 10.0.0.254/24, or any host-in-range form).
// Both inputs are masked down to their network before comparison, so
// 10.100.130.254/24 and 10.100.130.0/24 are correctly identified as the
// same subnet.
func SubnetsOverlap(a, b string) bool {
	_, netA, errA := net.ParseCIDR(a)
	_, netB, errB := net.ParseCIDR(b)
	if errA != nil || errB != nil {
		return false
	}
	// Different address families never overlap.
	if (netA.IP.To4() == nil) != (netB.IP.To4() == nil) {
		return false
	}
	// Overlap if either network contains the other's starting address.
	return netA.Contains(netB.IP) || netB.Contains(netA.IP)
}

// DecodeJSONStringSlice unwraps a JSONB-text column into a []string.
// Tolerant of malformed values (returns error) since the caller
// downgrades to best-effort.
func DecodeJSONStringSlice(s string, out *[]string) error {
	return json.Unmarshal([]byte(s), out)
}

// ValidateSubnetNotLocal rejects a VPN subnet that overlaps with the
// gateway's own interface addresses. This is a defensive check — OpenVPN
// or WireGuard would fail to start on the agent side when a tunnel subnet
// conflicts with a physical interface, but an early rejection in the API
// produces a cleaner error for the user.
//
// Only checks the running process's own interfaces. For the agent-side
// equivalent (which catches different-host overlaps), use the Gateway's
// validateSubnetNotLocalForAgent — it wraps this one and adds a query
// against agent_configurations.local_subnets.
func ValidateSubnetNotLocal(subnet string) error {
	if subnet == "" {
		return nil
	}
	_, targetNet, err := net.ParseCIDR(subnet)
	if err != nil {
		return nil // format errors surface elsewhere
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil // best-effort check
	}
	for _, a := range addrs {
		ipNet, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		if ipNet.IP.IsLoopback() || ipNet.IP.IsLinkLocalUnicast() || ipNet.IP.IsLinkLocalMulticast() {
			continue
		}
		if targetNet.Contains(ipNet.IP) || ipNet.Contains(targetNet.IP) {
			return fmt.Errorf("subnet %s overlaps with local interface address %s — pick a non-overlapping private range", subnet, ipNet.String())
		}
	}
	return nil
}

// SplitAndTrim splits a comma-separated string and trims whitespace.
func SplitAndTrim(s string) []string {
	if s == "" {
		return nil
	}
	parts := make([]string, 0)
	for _, p := range splitComma(s) {
		trimmed := trimSpace(p)
		if trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return parts
}

func splitComma(s string) []string {
	result := make([]string, 0)
	current := ""
	for _, c := range s {
		if c == ',' {
			result = append(result, current)
			current = ""
		} else {
			current += string(c)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}

func trimSpace(s string) string {
	start, end := 0, len(s)-1
	for start <= end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end >= start && (s[end] == ' ' || s[end] == '\t') {
		end--
	}
	return s[start : end+1]
}
