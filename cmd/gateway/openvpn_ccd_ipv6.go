package main

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
)

// buildOpenVPNCCDIPv6Fields derives the two IPv6 values the agent needs to
// write `ifconfig-ipv6-push` into a client's CCD file:
//
//   - assigned_ipv6 — the unique IPv6 address this client should bind, in
//     the form "<addr>/<prefix>". Derived deterministically from the
//     client's IPv4 VIP (last octet) so every client gets a distinct
//     address within the interface's IPv6 pool. Without this, OpenVPN's
//     ifconfig-ipv6-pool gives every dual-stack client the same
//     pool-start address (e.g. ::1) and only one client's return route
//     works at a time.
//
//   - server_ipv6 — the server's own IPv6 on the tunnel (the ifconfig-ipv6
//     local address). Read from openvpn_interfaces.server_network_ipv6
//     and passed as the peer argument to ifconfig-ipv6-push.
//
// Returns an empty map if the interface has no IPv6 configured, if the
// client's IPv4 is absent, or if the inputs cannot be parsed. The caller
// treats an empty map as "skip IPv6 CCD" and the agent side silently
// leaves off ifconfig-ipv6-push.
func (g *Gateway) buildOpenVPNCCDIPv6Fields(ctx context.Context, interfaceID int, assignedIPv4 string) map[string]string {
	out := map[string]string{}
	if assignedIPv4 == "" {
		return out
	}

	// Fetch the interface's server_network_ipv6 from the DB.
	var srvV6 string
	db := g.dbManager.GetDB()
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(server_network_ipv6, '')
		FROM openvpn_interfaces WHERE id = $1
	`, interfaceID).Scan(&srvV6)
	if err != nil || srvV6 == "" {
		return out
	}

	// Parse the interface's IPv6 CIDR. Accepts any format Privycs stores
	// (gateway-IP form, network form, max-host form). We keep the server
	// address verbatim as the ifconfig-ipv6 peer so the CCD's
	// ifconfig-ipv6-push matches what the server itself bound.
	srvIP, ipNet, parseErr := net.ParseCIDR(srvV6)
	if parseErr != nil || srvIP.To4() != nil {
		return out
	}
	ones, bits := ipNet.Mask.Size()
	if bits != 128 {
		return out
	}

	// Derive the client's unique suffix from the last octet of the IPv4
	// address (e.g. 10.100.121.2 -> 2, 10.100.121.3 -> 3). The resulting
	// IPv6 is <network-base> with the last byte set to that value — a
	// simple 1:1 v4/v6 mapping that guarantees uniqueness as long as the
	// IPv4 pool stays within a /24.
	parts := strings.Split(assignedIPv4, ".")
	if len(parts) != 4 {
		return out
	}
	lastOctet, atoiErr := strconv.Atoi(parts[3])
	if atoiErr != nil || lastOctet < 1 || lastOctet > 254 {
		return out
	}

	clientAddr := make(net.IP, len(ipNet.IP))
	copy(clientAddr, ipNet.IP)
	clientAddr[len(clientAddr)-1] = byte(lastOctet)

	// Reject collisions with the server's own address. If the last byte
	// already matches, bump the second-to-last byte instead. Very rare in
	// practice but prevents a silent broken CCD.
	if srvIP.Equal(clientAddr) {
		if len(clientAddr) >= 2 {
			clientAddr[len(clientAddr)-2] = byte(lastOctet)
		}
	}

	out["assigned_ipv6"] = fmt.Sprintf("%s/%d", clientAddr.String(), ones)
	out["server_ipv6"] = srvIP.String()
	return out
}
