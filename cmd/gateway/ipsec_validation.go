package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// ipsecSanityInput is the effective (post-merge) config that will be written to
// the database. Used by validateIPSecSanity to reject combinations known to
// silently break the gateway or the agent host networking stack.
type ipsecSanityInput struct {
	InterfaceType string   // roadwarrior / site-to-site / overlay_clients / overlay_providers
	RemoteAddrs   []string // what the agent accepts as peer — may contain %any, hostnames, IPs
	LocalID       string
	RemoteID      string
	LocalTS       []string
	RemoteTS      []string
	StartAction   string // typically "trap" for server-side; empty falls back to trap in agent
}

// validateIPSecSanity rejects configuration combinations that have been
// observed to kill the agent host's IPv4 stack or produce unroutable tunnels.
// Called from both CREATE and UPDATE API handlers before writing to the DB.
//
// Checks:
//  1. Self-loop in remote_addrs — prevents configurations where the IPSec
//     tunnel tries to reach the gateway itself. The kernel installs an xfrm
//     policy with a template pointing to a local address; any SA acquire fails
//     and, combined with start_action=trap, can black-hole all matching
//     traffic.
//  2. Identity collision — local_id == remote_id usually means the user
//     copy-pasted the wrong value; pubkey auth needs distinguishable peer IDs.
//  3. Catastrophic catch-all trap — `local_ts=0.0.0.0/0` + `remote_ts=0.0.0.0/0`
//     + `start_action=trap` on a roadwarrior/overlay interface installs a
//     kernel-wide xfrm policy that matches ALL IPv4 traffic. With no matching
//     SA (no client connected yet, or SA torn down), every outbound IPv4
//     packet gets dropped at the xfrm layer. This is the bug that killed the
//     gateway's IPv4 stack on 2026-04-17. Roadwarrior servers MUST use
//     `remote_ts=dynamic` so the policy only installs per-client leases.
func (g *Gateway) validateIPSecSanity(ctx context.Context, agentID string, in ipsecSanityInput) error {
	// Check 1: self-loop in remote_addrs.
	selfHosts := gatewaySelfHosts()
	for _, r := range in.RemoteAddrs {
		r = strings.TrimSpace(r)
		if r == "" || r == "%any" {
			continue // wildcard is the road-warrior pattern — always acceptable
		}
		lower := strings.ToLower(r)
		if lower == "localhost" || lower == "127.0.0.1" || lower == "::1" {
			return fmt.Errorf("remote_addrs '%s' is a loopback address (self-loop)", r)
		}
		for _, self := range selfHosts {
			if lower == self {
				return fmt.Errorf("remote_addrs '%s' resolves to this gateway (self-loop). Use '%%any' for road-warrior servers or the peer's external address for site-to-site", r)
			}
		}
	}

	// Check 2: identical identities.
	if in.LocalID != "" && in.RemoteID != "" && in.LocalID == in.RemoteID {
		return fmt.Errorf("local_id and remote_id must differ; both are set to '%s'", in.LocalID)
	}

	// Check 3: catastrophic trap policy for roadwarrior/overlay servers.
	isRoadwarriorLike := in.InterfaceType == "roadwarrior" ||
		in.InterfaceType == "overlay_clients" ||
		in.InterfaceType == "overlay_providers"

	startAction := in.StartAction
	if startAction == "" {
		startAction = "trap" // agent default in buildSwanctlConfigFromRequest
	}

	if isRoadwarriorLike && startAction == "trap" {
		hasDynamicRemote := false
		hasWildcardRemote := false
		for _, s := range in.RemoteTS {
			s = strings.TrimSpace(s)
			if s == "dynamic" {
				hasDynamicRemote = true
			}
			if s == "0.0.0.0/0" || s == "::/0" {
				hasWildcardRemote = true
			}
		}
		if hasWildcardRemote && !hasDynamicRemote {
			return fmt.Errorf("remote_ts with '0.0.0.0/0' or '::/0' on a %s interface + start_action='trap' installs a catch-all kernel xfrm policy that drops all matching traffic when no SA is active. Use remote_ts=['dynamic'] so the policy is only installed per-client lease", in.InterfaceType)
		}
	}

	_ = ctx // reserved for future DB-based checks (e.g. resolve hostname against agent's public IP)
	return nil
}

// gatewaySelfHosts returns a lower-cased list of identifiers that refer to
// THIS gateway. Used to detect self-loops in IPSec remote_addrs.
//
// Sources:
//   - os.Hostname() and its FQDN form
//   - GATEWAY_HOSTNAME environment variable (FQDN advertised to clients)
//   - GATEWAY_PUBLIC_IP environment variable (optional)
//   - All global-scope IPs currently bound to local interfaces
//
// The function is intentionally permissive — it returns a best-effort list.
// False negatives (missing a self-identifier) just let a bad config through;
// false positives (blocking a legitimate peer) would break site-to-site setups
// so we only include very high-confidence self-identifiers.
func gatewaySelfHosts() []string {
	seen := make(map[string]struct{})
	var out []string
	add := func(s string) {
		s = strings.ToLower(strings.TrimSpace(s))
		if s == "" {
			return
		}
		if _, ok := seen[s]; ok {
			return
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}

	if h, err := os.Hostname(); err == nil {
		add(h)
	}
	if env := os.Getenv("GATEWAY_HOSTNAME"); env != "" {
		add(env)
	}
	if env := os.Getenv("GATEWAY_PUBLIC_IP"); env != "" {
		add(env)
	}

	// All IPs bound to local interfaces. Global scope only — skip link-local.
	ifaces, err := net.InterfaceAddrs()
	if err == nil {
		for _, a := range ifaces {
			ipNet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipNet.IP
			if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
				continue
			}
			add(ip.String())
		}
	}

	return out
}

// validateIPSecPortAvailable checks that BOTH UDP ports required by an IPSec
// server (500 for IKE + 4500 for NAT-T/ESP-in-UDP) are free on the agent.
// The existing validatePortAvailable only checks a single port, missing the
// fact that IPSec servers bind both.
//
// Called from CREATE and UPDATE handlers for IPSec interfaces.
func (g *Gateway) validateIPSecPortAvailable(ctx context.Context, agentID string, excludeID, listenPort int) error {
	// Primary IKE port (typically 500).
	if err := g.validatePortAvailable(ctx, agentID, "ipsec", excludeID, listenPort); err != nil {
		return err
	}
	// NAT-T / ESP-in-UDP port (always 4500 for strongSwan; configurable but
	// rarely changed). Check both IKE and NAT-T aren't already taken by a
	// non-IPSec interface on this agent.
	natTPort := 4500
	if listenPort == 4500 {
		// Unusual config, but valid — skip the explicit 4500 check since the
		// primary port check above already covered it.
		return nil
	}
	if err := g.validatePortAvailable(ctx, agentID, "ipsec", excludeID, natTPort); err != nil {
		return fmt.Errorf("IPSec NAT-T port 4500 is required but unavailable: %w", err)
	}
	return nil
}

// logIPSecValidationFailure records a structured log when validation rejects a
// request — helps debugging why a UI action was refused.
func logIPSecValidationFailure(stage, agentID, interfaceName string, err error) {
	logger.Warning("IPSec %s rejected for agent=%s iface=%s: %v", stage, agentID, interfaceName, err)
}
