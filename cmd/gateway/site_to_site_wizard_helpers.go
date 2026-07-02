package main

import (
	"context"
	"fmt"
	"net/netip"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// s2sTransitPool is the reserved /16 from which a dedicated transit /30 is
// carved for each site-to-site link. A routing WireGuard interface must use a
// transit tunnel IP (not the LAN subnet) as its Address; otherwise the
// interface claims the LAN and traffic never enters the tunnel.
const s2sTransitPool = "10.255.0.0/16"

// allocateTransitSubnet returns the first unused /30 inside s2sTransitPool.
// Each site-to-site link gets a dedicated /30 transit tunnel (A = base+1,
// B = base+2). The used set is read from non-deleted links.
func (h *SiteToSiteWizardHandler) allocateTransitSubnet(ctx context.Context) (string, error) {
	s2s := repository.NewSiteToSiteSQL(h.gateway.connectionPool.GetDB())
	rows, err := s2s.ListUsedTransitSubnetsRows(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to read used transit subnets: %w", err)
	}
	defer rows.Close()

	used := make(map[string]bool)
	for rows.Next() {
		var subnet string
		if err := rows.Scan(&subnet); err == nil {
			subnet = strings.TrimSpace(subnet)
			if subnet != "" {
				// Normalize to canonical /30 prefix string for set membership.
				if p, perr := netip.ParsePrefix(subnet); perr == nil {
					used[p.Masked().String()] = true
				} else {
					used[subnet] = true
				}
			}
		}
	}

	pool, err := netip.ParsePrefix(s2sTransitPool)
	if err != nil {
		return "", fmt.Errorf("invalid transit pool %q: %w", s2sTransitPool, err)
	}
	pool = pool.Masked()
	base := pool.Addr() // 10.255.0.0

	// Iterate /30 blocks: last octet steps of 4, rolling into the third octet.
	// 10.255.0.0/30, 10.255.0.4/30, ..., 10.255.0.252/30, 10.255.1.0/30, ...
	addr := base
	for pool.Contains(addr) {
		candidate := netip.PrefixFrom(addr, 30).Masked()
		if !used[candidate.String()] {
			return candidate.String(), nil
		}
		// Advance by 4 addresses (one /30 block).
		next := addr
		for i := 0; i < 4; i++ {
			next = next.Next()
		}
		if !next.IsValid() {
			break
		}
		addr = next
	}

	return "", fmt.Errorf("transit pool %s exhausted", s2sTransitPool)
}

// validateTunnelAddresses checks that the two site tunnel addresses (host CIDRs
// like "10.100.50.254/24") sit in the SAME virtual tunnel network, with the same
// prefix length and distinct host IPs. Returns the shared tunnel network (the
// masked prefix, e.g. "10.100.50.0/24") on success.
func validateTunnelAddresses(aCIDR, bCIDR string) (string, error) {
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

// isExternalEndpoint reports whether an endpoint type is an external (non-agent)
// device — a standard router or a FRITZ!Box.
func isExternalEndpoint(t string) bool {
	return t == extProfileStandard || t == extProfileFritzbox
}

// peerHostFromTransit returns the OTHER usable host (/32) in an agent side's
// transit prefix — the address an external peer occupies when it kept its own
// keypair (manual/ingest mode) and so supplied no device address of its own.
// Handles /31 (both addresses usable, RFC 3021) and wider prefixes (skips the
// network + broadcast addresses).
func peerHostFromTransit(agentCIDR string) (string, error) {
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

// peerLabel returns a stable name fragment for the remote peer of a mixed link.
func peerLabel(peer mixedSide) string {
	if peer.external {
		return "ext-" + peer.letter
	}
	return peer.agentID
}

// buildIdempotentRoutingLines returns extra [Interface] lines that make a routing
// (site-to-site) interface install its peer routes idempotently. wg-quick's default
// Table behaviour uses `ip route add`, which ABORTS the whole interface bring-up
// (and rolls the link back) if a route already exists — e.g. the same remote LAN is
// already reachable via another link. We instead set `Table = off` and add each
// route with `ip route replace`, so an explicit direct link wins without a hard
// failure. Returns "" when there are no routable AllowedIPs (then wg-quick's default
// behaviour is kept). The interface's own Address subnets are skipped (the kernel
// adds those connected routes from `ip addr add`).
func buildIdempotentRoutingLines(peerConfig string, address []string, metric int) string {
	metricSuffix := ""
	if metric > 0 {
		// A per-link metric lets two links that route the SAME remote subnet COEXIST
		// at different metrics instead of one `replace` clobbering the other. The
		// kernel uses the lowest-metric route; deleting that link's interface drops
		// only its own metric route, so the alternate path (e.g. via the hub) takes
		// over automatically — no orphaned hole, no reconcile needed.
		metricSuffix = fmt.Sprintf(" metric %d", metric)
	}
	own := map[string]bool{}
	for _, a := range address {
		if p, e := netip.ParsePrefix(strings.TrimSpace(a)); e == nil {
			own[p.Masked().String()] = true
		}
	}
	seen := map[string]bool{}
	var ups, downs []string
	for _, line := range strings.Split(peerConfig, "\n") {
		t := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "#"))
		if !strings.HasPrefix(t, "AllowedIPs") {
			continue
		}
		eq := strings.Index(t, "=")
		if eq < 0 {
			continue
		}
		for _, aip := range strings.Split(t[eq+1:], ",") {
			aip = strings.TrimSpace(aip)
			if aip == "" || aip == "0.0.0.0/0" || aip == "::/0" {
				continue
			}
			p, e := netip.ParsePrefix(aip)
			if e != nil {
				continue
			}
			if own[p.Masked().String()] {
				continue
			}
			if seen[aip] {
				continue
			}
			seen[aip] = true
			ipc := "ip"
			if strings.Contains(aip, ":") {
				ipc = "ip -6"
			}
			ups = append(ups, fmt.Sprintf("PostUp = %s route replace %s dev %%i%s", ipc, aip, metricSuffix))
			downs = append(downs, fmt.Sprintf("PostDown = %s route del %s dev %%i%s 2>/dev/null || true", ipc, aip, metricSuffix))
		}
	}
	if len(ups) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Table = off\n")
	for _, u := range ups {
		b.WriteString(u + "\n")
	}
	for _, d := range downs {
		b.WriteString(d + "\n")
	}
	return b.String()
}

// s2sPeerName builds a human-readable name for a site-to-site routing peer from
// the link name and the remote agent it connects to, e.g. "DC1-DC2 -> nbg".
// Falls back gracefully when either part is empty.
func s2sPeerName(linkName, remoteAgentID string) string {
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

func sanitizeInterfaceName(name string) string {
	// Linux interface names max 15 chars, only alphanumeric + underscore
	sanitized := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			return r
		}
		return '_'
	}, name)
	if len(sanitized) > 12 {
		sanitized = sanitized[:12]
	}
	return "wg_" + sanitized
}
