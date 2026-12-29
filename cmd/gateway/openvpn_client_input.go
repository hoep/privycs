package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// normalizeOpenVPNClientRoutes checks the networks an operator enters for one
// client (push routes or networks behind the client) and returns them trimmed,
// without the optional leading "route" keyword. Accepted are CIDR networks and
// "network netmask". Anything else used to be stored, reported as saved and
// then skipped by the site with a log line.
func normalizeOpenVPNClientRoutes(field string, routes []string) ([]string, error) {
	out := make([]string, 0, len(routes))
	for _, r := range routes {
		v := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(r), "route "))
		if v == "" {
			continue
		}
		if _, _, err := net.ParseCIDR(v); err == nil {
			out = append(out, v)
			continue
		}
		f := strings.Fields(v)
		if len(f) == 2 && net.ParseIP(f[0]).To4() != nil && isIPv4Netmask(f[1]) {
			out = append(out, f[0]+" "+f[1])
			continue
		}
		return nil, fmt.Errorf("%s: %q is neither a CIDR network nor \"network netmask\"", field, r)
	}
	return out, nil
}

// validateOpenVPNClientAddress checks a client's fixed tunnel address against
// the interface's server network ("<server address>/<prefix>").
func validateOpenVPNClientAddress(addr, serverCIDR string) error {
	ip := net.ParseIP(addr)
	if ip == nil {
		return fmt.Errorf("%q is not an IP address", addr)
	}
	if serverCIDR == "" {
		return nil
	}
	server, network, err := net.ParseCIDR(serverCIDR)
	if err != nil {
		return nil // nothing to compare with
	}
	if !network.Contains(ip) {
		return fmt.Errorf("%s is not in the interface's network %s", addr, network)
	}
	if ip.Equal(server) {
		return fmt.Errorf("%s is the server's own address", addr)
	}
	if ip.Equal(network.IP) || (ip.To4() != nil && ip.Equal(ipv4Broadcast(network))) {
		return fmt.Errorf("%s is the network or broadcast address of %s", addr, network)
	}
	return nil
}

func ipv4Broadcast(n *net.IPNet) net.IP {
	base := n.IP.To4()
	if base == nil || len(n.Mask) != net.IPv4len {
		return nil
	}
	out := make(net.IP, net.IPv4len)
	for i := range out {
		out[i] = base[i] | ^n.Mask[i]
	}
	return out
}

// stripHostPrefix removes the prefix length an inet column may carry.
func stripHostPrefix(addr string) string {
	host, _, _ := strings.Cut(addr, "/")
	return host
}

// openvpnServerCIDRs are the interface's own addresses, empty when unset.
func openvpnServerCIDRs(iface *OpenVPNInterface) (v4, v6 string) {
	if iface.ServerNetwork != nil {
		v4 = *iface.ServerNetwork
	}
	if iface.ServerNetworkIPv6 != nil {
		v6 = *iface.ServerNetworkIPv6
	}
	return v4, v6
}

// openvpnClientStoredIPv6 is the address to push to a client: the stored one
// when it lies in the interface's network, else the derived one.
func openvpnClientStoredIPv6(stored, derived, serverIPv6 string) string {
	addr, prefix, ok := strings.Cut(derived, "/")
	if !ok || stored == "" {
		return derived
	}
	ip := net.ParseIP(stripHostPrefix(stored))
	_, network, err := net.ParseCIDR(addr + "/" + prefix)
	if ip == nil || err != nil || !network.Contains(ip) || ip.Equal(net.ParseIP(serverIPv6)) {
		return derived
	}
	return ip.String() + "/" + prefix
}

// applyOpenVPNCCDIPv6Policy keeps a client's IPv6 traffic from leaving outside
// the tunnel, whatever OpenVPN client is used. With IPv6 on the interface it
// all goes through the tunnel; without, the client is told to block it (apps
// then fall back to IPv4). Every CCD writer needs this: the site rewrites the
// whole file, so a payload without it takes the protection away.
// MUST be called after the buildOpenVPNCCDIPv6Fields merge.
func applyOpenVPNCCDIPv6Policy(ccd map[string]interface{}) {
	if srvV6, ok := ccd["server_ipv6"].(string); ok && srvV6 != "" {
		ccd["push_route_ipv6_default"] = "::/0"
		ccd["push_redirect_gateway_ipv6"] = true
		return
	}
	ccd["block_ipv6"] = true
}

// revokeReplacedOpenVPNCert puts the certificate a client had before (renewed
// or reissued under a new name) on the CA's revocation list and ends the
// session that still runs on it. The returned text is empty when the old
// certificate no longer works, else it says why it still does.
func (g *Gateway) revokeReplacedOpenVPNCert(ctx context.Context, iface *OpenVPNInterface, before *OpenVPNClient) string {
	serials, err := g.openvpnClientSerials(ctx, before)
	if err == nil && (len(serials) == 0 || iface.CAID == nil) {
		return ""
	}
	if err == nil {
		err = g.publishOpenVPNCRL(ctx, *iface.CAID, serials...)
	}
	if err != nil {
		logger.Error("OpenVPN client %d: replaced certificate not revoked everywhere: %v", before.ID, err)
		if errors.Is(err, errOpenVPNCANoCRLSign) {
			return "The previous certificate stays valid: this CA cannot sign revocation lists."
		}
		return "The previous certificate is not blocked yet: " + openvpnCRLUserMessage(err) + "."
	}
	if err := g.disconnectOpenVPNClient(iface.AgentID, iface.InterfaceName, openvpnClientCommonName(before)); err != nil {
		return "The previous certificate is blocked, but the running session could not be ended: " + err.Error() + "."
	}
	return ""
}

// removeRenamedOpenVPNClientFiles removes what the site keeps under a client's
// previous name (its CCD file above all).
func (g *Gateway) removeRenamedOpenVPNClientFiles(iface *OpenVPNInterface, oldName string) {
	if err := g.sendUnifiedVPNCommand(iface.AgentID, "openvpn_delete_client", map[string]interface{}{
		"interface_name": iface.InterfaceName,
		"client_name":    oldName,
	}); err != nil {
		logger.Warning("OpenVPN client files of the previous name %s stay on %s: %v", oldName, iface.InterfaceName, err)
	}
}
