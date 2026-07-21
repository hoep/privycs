package services

import (
	"strconv"
	"strings"
)

// Suricata API format validators, extracted from cmd/gateway's
// suricata_api_validators.go. Pure string/strconv predicates (no DB, http,
// state). The request-struct validators that call these stay in cmd/gateway.

// IsValidUUID validates UUID format (basic length/segment check).
func IsValidUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	// Basic UUID v4 format check: xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx
	parts := strings.Split(s, "-")
	if len(parts) != 5 {
		return false
	}
	if len(parts[0]) != 8 || len(parts[1]) != 4 || len(parts[2]) != 4 ||
		len(parts[3]) != 4 || len(parts[4]) != 12 {
		return false
	}
	return true
}

// IsValidInterface validates a network interface name (alphanumeric/underscore,
// 1..16 chars).
func IsValidInterface(s string) bool {
	if s == "" || len(s) > 16 {
		return false
	}
	for _, c := range s {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	return true
}

// IsValidCIDR validates one or more CIDRs separated by comma, semicolon, or
// newline. Empty entries between delimiters are skipped.
func IsValidCIDR(s string) bool {
	if s == "" {
		return false
	}

	// Support multiple CIDRs separated by comma, semicolon, or newline
	// Split by multiple delimiters
	cidrs := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n'
	})

	if len(cidrs) == 0 {
		return false
	}

	// Validate each CIDR
	for _, cidr := range cidrs {
		cidr = strings.TrimSpace(cidr)
		if cidr == "" {
			continue
		}

		if !IsValidSingleCIDR(cidr) {
			return false
		}
	}

	return true
}

// IsValidSingleCIDR validates a single CIDR notation (IPv4 or IPv6). The IPv6
// check is intentionally loose (presence of a colon + valid /prefix).
func IsValidSingleCIDR(s string) bool {
	parts := strings.Split(s, "/")
	if len(parts) != 2 {
		return false
	}

	ip := parts[0]
	prefix, err := strconv.Atoi(parts[1])
	if err != nil {
		return false
	}

	// Check if IPv4
	ipv4Parts := strings.Split(ip, ".")
	if len(ipv4Parts) == 4 {
		// Validate IPv4 prefix (0-32)
		if prefix < 0 || prefix > 32 {
			return false
		}
		// Validate each octet
		for _, octet := range ipv4Parts {
			val, err := strconv.Atoi(octet)
			if err != nil || val < 0 || val > 255 {
				return false
			}
		}
		return true
	}

	// Check if IPv6 (simplified - contains colon)
	if strings.Contains(ip, ":") {
		// Validate IPv6 prefix (0-128)
		if prefix < 0 || prefix > 128 {
			return false
		}
		// Basic IPv6 validation (at least one colon)
		return true
	}

	return false
}

// IsValidServiceAction validates a Suricata service control action.
func IsValidServiceAction(action string) bool {
	return action == "start" || action == "stop" || action == "restart"
}

// IsValidTimeRange validates a Suricata time-range parameter.
//
// "all" means no time bound. It is accepted because the handlers' own error
// message has always advertised it -- previously the message named a value this
// function rejected, so a caller following the error verbatim got another 400.
func IsValidTimeRange(tr string) bool {
	return tr == "1h" || tr == "24h" || tr == "7d" || tr == "30d" || tr == "1y" || tr == "all"
}

// IsValidSeverity validates a Suricata severity parameter.
func IsValidSeverity(s string) bool {
	return s == "critical" || s == "high" || s == "medium" || s == "low"
}
