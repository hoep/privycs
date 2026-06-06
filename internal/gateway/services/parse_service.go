package services

import (
	"encoding/json"
	"net"
	"strconv"
	"strings"
)

// String-parsing domain helpers extracted from cmd/gateway. Pure functions
// (stdlib only) for turning request/query strings into typed values.

// ParseIntParam parses a string into an int, returning defaultValue when the
// string is empty or not a valid integer.
func ParseIntParam(value string, defaultValue int) int {
	if value == "" {
		return defaultValue
	}
	if intVal, err := strconv.Atoi(value); err == nil {
		return intVal
	}
	return defaultValue
}

// ParseIPAddress parses an IP string into a net.IP, stripping an optional
// "IP:port" suffix first. Returns nil for an empty or unparseable input.
func ParseIPAddress(ipStr string) net.IP {
	if ipStr == "" {
		return nil
	}
	// Strip port if present (format: "IP:port")
	host, _, err := net.SplitHostPort(ipStr)
	if err == nil {
		ipStr = host
	}
	// Parse IP address using net package
	ip := net.ParseIP(ipStr)
	return ip
}

// ExtractIPFromAddress returns the bare IP/host of an address string by
// stripping a trailing ":port" and any "/CIDR" suffix, as a string (unlike
// ParseIPAddress, which returns a typed net.IP). Extracted verbatim from
// cmd/gateway's openvpn_geo_api.go.
//
// The port strip is heuristic: it only removes the segment after the LAST ':'
// when the preceding part contains no ':' -- so bare IPv6 ("2001:db8::1") and
// IPv6-with-port ("2001:db8::1:443") are BOTH left intact (the port is not
// stripped from bracketless IPv6). This is the original behavior, pinned by
// tests; callers pass OpenVPN "real address" fields (IPv4:port or IPv4/CIDR).
func ExtractIPFromAddress(address string) string {
	if address == "" {
		return ""
	}

	// Remove port (e.g., "1.2.3.4:12345" -> "1.2.3.4")
	if idx := strings.LastIndex(address, ":"); idx != -1 {
		// Check if this looks like IPv6 or IP:port
		if !strings.Contains(address[:idx], ":") {
			address = address[:idx]
		}
	}

	// Remove CIDR notation (e.g., "1.2.3.4/32" -> "1.2.3.4")
	if idx := strings.Index(address, "/"); idx != -1 {
		address = address[:idx]
	}

	return address
}

// ParseAllowedIPsField parses an allowed-IPs DB field that may be stored either
// as a JSON array (["a","b"]) or as a comma-separated string ("a, b"). JSON is
// tried first; on failure it falls back to comma-splitting with per-element
// TrimSpace. An empty string yields a non-nil empty slice. Extracted verbatim
// from cmd/gateway's HandleGetPeers.
//
// Quirks preserved: a whitespace-only input ("  ") is not empty, so it
// comma-splits to a single trimmed "" element; a JSON "null" unmarshals to a nil
// slice (no error) and is returned as-is.
func ParseAllowedIPsField(raw string) []string {
	var list []string
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		// Fallback to comma-separated string.
		if raw != "" {
			list = strings.Split(raw, ",")
			for i, ip := range list {
				list[i] = strings.TrimSpace(ip)
			}
		} else {
			list = []string{}
		}
	}
	return list
}
