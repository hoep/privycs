package main

import (
	"net"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// Public endpoint reporting.
//
// The agent tells the gateway which addresses VPN clients can reach it on. It
// reports only what it can see locally, over its authenticated WebSocket:
//
//   - IPv6 normally has no NAT, so the global address on the uplink is the
//     public one.
//   - IPv4 is reported only when the uplink itself carries a public address.
//     Behind NAT the gateway fills it in from the address this connection
//     arrives from.
//
// No third-party "what is my IP" service is asked. Those lookups leaked the
// server to an outside service and tripped the server's own Suricata
// ("ET INFO External IP Lookup") on every agent start.

const publicEndpointsReportType = "public_endpoints_report"

// reportPublicEndpoints sends the uplink's public addresses to the gateway.
func (w *WebSocketAgent) reportPublicEndpoints() error {
	ipv4, ipv6 := localPublicAddresses()
	logger.Info("Reporting public endpoints to gateway: IPv4=%q IPv6=%q", ipv4, ipv6)
	return w.sendMessage(GatewayMessage{
		Type: publicEndpointsReportType,
		Data: map[string]interface{}{
			"public_ipv4": ipv4,
			"public_ipv6": ipv6,
		},
	})
}

// localPublicAddresses returns the first public IPv4 and IPv6 address on the
// devices of the default routes. Temporary (privacy), deprecated and
// tentative IPv6 addresses are skipped: clients need a stable endpoint.
func localPublicAddresses() (ipv4, ipv6 string) {
	for _, dev := range uplinkDevices() {
		out, err := execCommand("ip", "-o", "addr", "show", "dev", dev, "scope", "global").Output() // #nosec G204 -- dev validated by uplinkDevices
		if err != nil {
			continue
		}
		v4, v6 := parsePublicAddresses(string(out))
		if ipv4 == "" {
			ipv4 = v4
		}
		if ipv6 == "" {
			ipv6 = v6
		}
	}
	return ipv4, ipv6
}

// parsePublicAddresses reads `ip -o addr show` output and returns the first
// public IPv4 and the first stable public IPv6 address in it.
func parsePublicAddresses(out string) (ipv4, ipv6 string) {
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		for i := 0; i+1 < len(fields); i++ {
			family := fields[i]
			if family != "inet" && family != "inet6" {
				continue
			}
			if family == "inet6" && (strings.Contains(line, " temporary") ||
				strings.Contains(line, " deprecated") || strings.Contains(line, " tentative")) {
				break
			}
			ip := net.ParseIP(strings.SplitN(fields[i+1], "/", 2)[0])
			if !isPublicAddress(ip) {
				break
			}
			if family == "inet" && ipv4 == "" {
				ipv4 = ip.String()
			} else if family == "inet6" && ipv6 == "" {
				ipv6 = ip.String()
			}
			break
		}
	}
	return ipv4, ipv6
}

// cgnatRange is the shared address space of carrier-grade NAT (RFC 6598): not
// reachable from the internet, though net.IP.IsPrivate does not cover it.
var cgnatRange = &net.IPNet{IP: net.IPv4(100, 64, 0, 0), Mask: net.CIDRMask(10, 32)}

// isPublicAddress reports whether ip is a globally routable unicast address:
// not private (RFC 1918, ULA), loopback, link-local or CGNAT.
func isPublicAddress(ip net.IP) bool {
	if ip == nil || !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	if v4 := ip.To4(); v4 != nil && cgnatRange.Contains(v4) {
		return false
	}
	return true
}
