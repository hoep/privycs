// Package netutil holds small, self-contained network/CIDR/parsing and
// site-to-site naming helpers used by the gateway. Every function here depends
// only on its parameters and the Go standard library so it can be unit-tested
// in isolation and reused without pulling in the gateway package.
package netutil

import (
	"fmt"
	"net"
	"net/netip"
	"strings"
)

// CIDRToSubnet converts a host CIDR like "10.100.130.254/24" to the network CIDR "10.100.130.0/24"
func CIDRToSubnet(addr string) string {
	ip, ipNet, err := net.ParseCIDR(addr)
	if err != nil {
		return ""
	}
	_ = ip
	return ipNet.String()
}

// ValidateTunnelAddresses checks that the two site tunnel addresses (host CIDRs
// like "10.100.50.254/24") sit in the SAME virtual tunnel network, with the same
// prefix length and distinct host IPs. Returns the shared tunnel network (the
// masked prefix, e.g. "10.100.50.0/24") on success.
func ValidateTunnelAddresses(aCIDR, bCIDR string) (string, error) {
	aPfx, err := netip.ParsePrefix(strings.TrimSpace(aCIDR))
	if err != nil {
		return "", fmt.Errorf("invalid site A tunnel address %q: %v", aCIDR, err)
	}
	bPfx, err := netip.ParsePrefix(strings.TrimSpace(bCIDR))
	if err != nil {
		return "", fmt.Errorf("invalid site B tunnel address %q: %v", bCIDR, err)
	}
	if aPfx.Addr().Is4() != bPfx.Addr().Is4() {
		return "", fmt.Errorf("tunnel addresses must be the same IP family")
	}
	if aPfx.Bits() != bPfx.Bits() {
		return "", fmt.Errorf("tunnel prefix lengths differ (/%d vs /%d); both sides must share one network", aPfx.Bits(), bPfx.Bits())
	}
	if aPfx.Masked() != bPfx.Masked() {
		return "", fmt.Errorf("tunnel addresses %s and %s are not in the same network", aCIDR, bCIDR)
	}
	if aPfx.Addr() == bPfx.Addr() {
		return "", fmt.Errorf("both sides have the same tunnel IP %s; they must differ", aPfx.Addr())
	}
	return aPfx.Masked().String(), nil
}

// PeerHostFromTransit returns the OTHER usable host (/32) in an agent side's
// transit prefix — the address an external peer occupies when it kept its own
// keypair (manual/ingest mode) and so supplied no device address of its own.
// Handles /31 (both addresses usable, RFC 3021) and wider prefixes (skips the
// network + broadcast addresses).
func PeerHostFromTransit(agentCIDR string) (string, error) {
	p, err := netip.ParsePrefix(strings.TrimSpace(agentCIDR))
	if err != nil {
		return "", fmt.Errorf("invalid transit CIDR %q: %w", agentCIDR, err)
	}
	agent := p.Addr()
	masked := p.Masked()
	var last netip.Addr
	for a := masked.Addr(); p.Contains(a); a = a.Next() {
		last = a
	}
	for a := masked.Addr(); p.Contains(a); a = a.Next() {
		if p.Bits() <= 30 && (a == masked.Addr() || a == last) {
			continue // skip network + broadcast on /30 and wider
		}
		if a != agent {
			return a.String() + "/32", nil
		}
	}
	return "", fmt.Errorf("no peer host available in transit %s", agentCIDR)
}

// S2SPeerName builds a human-readable name for a site-to-site routing peer from
// the link name and the remote agent it connects to, e.g. "DC1-DC2 -> nbg".
// Falls back gracefully when either part is empty.
func S2SPeerName(linkName, remoteAgentID string) string {
	remote := strings.TrimPrefix(remoteAgentID, "agent-privycs-")
	remote = strings.TrimPrefix(remote, "agent-")
	switch {
	case linkName != "" && remote != "":
		return fmt.Sprintf("%s → %s", linkName, remote)
	case linkName != "":
		return linkName
	case remote != "":
		return "S2S → " + remote
	default:
		return "Site-to-Site Peer"
	}
}

// SplitCommaSpace splits a freeform list separator-tolerant: comma, whitespace,
// or any mix. Used to normalise the WireGuard `dns` text column (which can be
// "1.1.1.1, 8.8.8.8" or "1.1.1.1 8.8.8.8") into a clean []string for the
// pushed-DNS pin arg. Empty input returns nil.
func SplitCommaSpace(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\n'
	})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
