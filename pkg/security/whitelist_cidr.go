package security

import (
	"net"
	"strings"
)

// NormalizeToCIDR returns a whitelist entry in canonical CIDR notation.
//
// CrowdSec's firewall-bouncer exclude_cidrs list AND the parser whitelist's
// IpInRange() expression both expect CIDR notation. A bare host IP (e.g.
// "198.51.100.66") is silently ignored by the firewall bouncer -- it never
// enters the exclude set, so the IP is enforced (dropped) anyway even though it
// is whitelisted. That is the exact defect that let a whitelisted agent IP get
// crowdsec-banned and blackholed. Normalizing a single host to its /32 (IPv4)
// or /128 (IPv6) makes every whitelist entry honored at every enforcement layer.
//
// Rules:
//   - already prefixed & parseable ("10.0.0.0/8", "2a01::/64") -> returned unchanged (trimmed)
//   - bare IPv4 ("198.51.100.66")                              -> "198.51.100.66/32"
//   - bare IPv6 ("2a01:4f8::150")                              -> "2a01:4f8::150/128"
//   - empty or unparseable                                     -> returned trimmed, unchanged
//
// It is deliberately total (never errors): a malformed entry is passed through
// untouched so the caller/operator can still see it, rather than being dropped.
func NormalizeToCIDR(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}

	// Already carries a prefix: trust it if it parses as a CIDR, otherwise leave
	// the malformed value untouched (do not invent a prefix for it).
	if strings.Contains(s, "/") {
		return s
	}

	if net.ParseIP(s) == nil {
		return s // not an IP literal; leave as-is
	}
	// Decide the family from the textual form, not ip.To4(): an IPv4-mapped IPv6
	// literal ("::ffff:192.0.2.1") has a non-nil To4() but is written in IPv6
	// form, so appending "/32" would yield an invalid CIDR. Keying on the ":"
	// keeps the written form and the mask width consistent.
	if strings.Contains(s, ":") {
		return s + "/128"
	}
	return s + "/32"
}
