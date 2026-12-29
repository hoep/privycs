package main

import (
	"net"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// EnumerateLocalSubnets returns the agent host's non-VPN, non-loopback
// network subnets in CIDR form. The gateway uses this list to reject
// VPN-interface creation requests whose tunnel subnet would overlap a
// physical interface on the agent — caught up front in the API instead of
// after `wg-quick up` / `openvpn` / `swanctl` fail to bind on the agent.
//
// Filters out:
//   - loopback (lo) and link-local addresses
//   - interfaces named after the VPN protocols we manage (wg*, awg*, tun*,
//     tap*, xfrm*, ipsec*, veth*, ns-*) — those are themselves VPN-managed
//     and including them would block legitimate overlaps with our own
//     existing tunnels (which validateSubnetAvailable already handles
//     correctly via the DB)
//   - container/orchestrator interfaces (docker*, br-*, cni*, flannel*)
//     because their addresses are operator-allocated overlays that the
//     operator should be free to reuse for a VPN range if they know what
//     they're doing
//
// Each subnet is returned in its NETWORK form (host bits zeroed) — i.e.
// `10.100.10.150/24` becomes `10.100.10.0/24`. The gateway's overlap
// helper masks both sides anyway, but returning the canonical form keeps
// the JSONB column readable in psql.
func EnumerateLocalSubnets() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		logger.Warning("EnumerateLocalSubnets: net.Interfaces failed: %v", err)
		return nil
	}

	out := make([]string, 0, len(ifaces))
	seen := make(map[string]bool)
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		if isVPNOrContainerInterface(iface.Name) {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			// A single address on loopback is no network (IPSec server addresses).
			if ones, bits := ipNet.Mask.Size(); ones == bits && iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			if ipNet.IP.IsLoopback() || ipNet.IP.IsLinkLocalUnicast() || ipNet.IP.IsLinkLocalMulticast() {
				continue
			}
			// Use the canonical network form so duplicates from multiple
			// addresses on the same subnet collapse.
			_, netForm, parseErr := net.ParseCIDR(ipNet.String())
			if parseErr != nil {
				continue
			}
			cidr := netForm.String()
			if seen[cidr] {
				continue
			}
			seen[cidr] = true
			out = append(out, cidr)
		}
	}
	return out
}

// isVPNOrContainerInterface returns true when the interface name matches a
// VPN-managed or container-bridge naming convention that should NOT be
// reported as a "local subnet to reserve".
func isVPNOrContainerInterface(name string) bool {
	// VPN tunnels we manage
	vpnPrefixes := []string{"wg", "awg", "tun", "tap", "xfrm", "ipsec", "veth", "ns-", "v0-"}
	for _, p := range vpnPrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	// Container / orchestrator interfaces
	containerPrefixes := []string{"docker", "br-", "cni", "flannel", "weave", "cilium", "calico"}
	for _, p := range containerPrefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}
