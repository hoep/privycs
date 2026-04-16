package main

import (
	"context"
	"fmt"
	"net"

	"github.com/hoep/privycs/pkg/logger"
)

// validateSubnetAvailable checks that a VPN subnet (IPv4 or IPv6) is not already
// in use by another interface on the same agent. Checks across all three protocol
// tables (WireGuard address, OpenVPN server_network/server_network_ipv6, IPSec
// virtual_ip_pool/virtual_ip_pool_ipv6) to prevent cross-protocol subnet conflicts.
//
// protocol: "wireguard", "openvpn", or "ipsec" (used to identify which table to exclude)
// excludeID: interface ID to exclude from the check (for updates, 0 for creates)
// subnet: the CIDR subnet to check (e.g. "10.100.125.0/24" or "fd0a:647e::/112")
func (g *Gateway) validateSubnetAvailable(ctx context.Context, agentID, protocol string, excludeID int, subnet string) error {
	if subnet == "" {
		return nil
	}

	// Normalize subnet to network address
	_, targetNet, err := net.ParseCIDR(subnet)
	if err != nil {
		return fmt.Errorf("invalid CIDR subnet: %s", subnet)
	}
	normalizedSubnet := targetNet.String()

	db := g.dbManager.GetDB()

	// Determine if we're checking IPv4 or IPv6
	isIPv6 := targetNet.IP.To4() == nil

	// Check WireGuard interfaces (address column contains comma-separated IPs with CIDR)
	if protocol != "wireguard" || excludeID == 0 {
		var wgAddresses []string
		rows, qErr := db.QueryContext(ctx, `
			SELECT address FROM wireguard_interfaces
			WHERE agent_id = $1 AND id != $2 AND address IS NOT NULL AND address != ''
		`, agentID, excludeID)
		if qErr == nil {
			defer rows.Close()
			for rows.Next() {
				var addr string
				if rows.Scan(&addr) == nil {
					wgAddresses = append(wgAddresses, addr)
				}
			}
		}
		for _, addrList := range wgAddresses {
			// WireGuard address is comma-separated, each with CIDR
			for _, a := range splitAndTrim(addrList) {
				if overlapsSubnet(a, normalizedSubnet) {
					logger.Warning("Subnet %s overlaps with WireGuard interface address %s on agent %s", normalizedSubnet, a, agentID)
					return fmt.Errorf("subnet %s overlaps with an existing WireGuard interface on this agent", normalizedSubnet)
				}
			}
		}
	}

	// Check OpenVPN interfaces
	{
		var column string
		if isIPv6 {
			column = "server_network_ipv6"
		} else {
			column = "server_network"
		}
		excludeIDVal := excludeID
		if protocol != "openvpn" {
			excludeIDVal = 0
		}
		var ovpnConflict int
		qErr := db.QueryRowContext(ctx, fmt.Sprintf(`
			SELECT COUNT(*) FROM openvpn_interfaces
			WHERE agent_id = $1 AND %s IS NOT NULL AND %s::text = $2 AND id != $3
		`, column, column), agentID, normalizedSubnet, excludeIDVal).Scan(&ovpnConflict)
		if qErr == nil && ovpnConflict > 0 {
			logger.Warning("Subnet %s already used by OpenVPN interface on agent %s", normalizedSubnet, agentID)
			return fmt.Errorf("subnet %s is already in use by an OpenVPN interface on this agent", normalizedSubnet)
		}
	}

	// Check IPSec interfaces
	{
		var column string
		if isIPv6 {
			column = "virtual_ip_pool_ipv6"
		} else {
			column = "virtual_ip_pool"
		}
		excludeIDVal := excludeID
		if protocol != "ipsec" {
			excludeIDVal = 0
		}
		var ipsecConflict int
		qErr := db.QueryRowContext(ctx, fmt.Sprintf(`
			SELECT COUNT(*) FROM ipsec_interfaces
			WHERE agent_id = $1 AND %s IS NOT NULL AND %s::text = $2 AND id != $3
		`, column, column), agentID, normalizedSubnet, excludeIDVal).Scan(&ipsecConflict)
		if qErr == nil && ipsecConflict > 0 {
			logger.Warning("Subnet %s already used by IPSec interface on agent %s", normalizedSubnet, agentID)
			return fmt.Errorf("subnet %s is already in use by an IPSec interface on this agent", normalizedSubnet)
		}
	}

	return nil
}

// overlapsSubnet checks if two CIDR subnets overlap (exact match for simplicity).
// For full overlap detection, we'd need to check if one contains the other,
// but exact match is the most common conflict scenario.
func overlapsSubnet(a, b string) bool {
	_, netA, errA := net.ParseCIDR(a)
	_, netB, errB := net.ParseCIDR(b)
	if errA != nil || errB != nil {
		return false
	}
	return netA.String() == netB.String()
}

// splitAndTrim splits a comma-separated string and trims whitespace.
func splitAndTrim(s string) []string {
	if s == "" {
		return nil
	}
	parts := make([]string, 0)
	for _, p := range splitComma(s) {
		trimmed := trimSpace(p)
		if trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return parts
}

func splitComma(s string) []string {
	result := make([]string, 0)
	current := ""
	for _, c := range s {
		if c == ',' {
			result = append(result, current)
			current = ""
		} else {
			current += string(c)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}

func trimSpace(s string) string {
	start, end := 0, len(s)-1
	for start <= end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end >= start && (s[end] == ' ' || s[end] == '\t') {
		end--
	}
	return s[start : end+1]
}
