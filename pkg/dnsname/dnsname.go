// Package dnsname validates DNS names and record values before they are
// written into CoreDNS Corefiles, zone files and zone file paths.
//
// The gateway checks them when an admin saves them; the agent checks them
// again before writing (a name is used as a file name and as zone text, so a
// "/" or a newline would escape the zone directory or inject configuration).
package dnsname

import (
	"fmt"
	"net"
	"regexp"
)

// label is one LDH label: letters, digits and inner hyphens, 1-63 characters.
var nameRe = regexp.MustCompile(`^(?i)[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*$`)

// Valid reports whether s is a DNS name made of LDH labels separated by
// dots (no trailing dot, at most 253 characters).
func Valid(s string) bool {
	return len(s) <= 253 && nameRe.MatchString(s)
}

// Check returns an error naming what when s is not a valid DNS name.
func Check(what, s string) error {
	if !Valid(s) {
		return fmt.Errorf("%s %q is not a valid DNS name (letters, digits, hyphens and dots)", what, s)
	}
	return nil
}

// CheckRecordIP checks that ip is an address of the family recordType asks
// for: "A" needs IPv4, "AAAA" needs IPv6.
func CheckRecordIP(recordType, ip string) error {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return fmt.Errorf("%q is not an IP address", ip)
	}
	isV4 := parsed.To4() != nil
	switch recordType {
	case "A":
		if !isV4 {
			return fmt.Errorf("%q is not an IPv4 address (type A)", ip)
		}
	case "AAAA":
		if isV4 {
			return fmt.Errorf("%q is not an IPv6 address (type AAAA)", ip)
		}
	default:
		return fmt.Errorf("record type %q is not A or AAAA", recordType)
	}
	return nil
}
