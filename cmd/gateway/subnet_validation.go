package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"

	"github.com/hoep/privycs/pkg/logger"
)

// validateSubnetAvailable checks that a VPN subnet (IPv4 or IPv6) does not
// OVERLAP with any subnet already in use by another interface on the same
// agent. Checks all three protocol tables (WireGuard address, OpenVPN
// server_network / server_network_ipv6, IPSec virtual_ip_pool /
// virtual_ip_pool_ipv6) to prevent cross-protocol subnet conflicts.
//
// Overlap means any address in common between the two CIDRs — includes
// exact match, containment (10.100.0.0/16 vs 10.100.5.0/24), and arbitrary
// partial overlap. Previous implementation only caught exact string match,
// which failed to detect e.g. 10.100.130.254/24 vs 10.100.130.0/24 (same
// network in two different storage formats).
//
// protocol: "wireguard", "openvpn", or "ipsec" — identifies which table
// to exclude by ID for updates.
// excludeID: interface ID to exclude from the check (for updates, 0 for creates).
// subnet: the CIDR subnet to check (e.g. "10.100.125.0/24", "10.100.125.254/24",
// or "fd0a:647e::/112").
func (g *Gateway) validateSubnetAvailable(ctx context.Context, agentID, protocol string, excludeID int, subnet string) error {
	if subnet == "" {
		return nil
	}

	_, targetNet, err := net.ParseCIDR(subnet)
	if err != nil {
		return fmt.Errorf("invalid CIDR subnet: %s", subnet)
	}
	isIPv6 := targetNet.IP.To4() == nil

	// Each per-protocol check runs in its own helper so that the
	// defer rows.Close() fires as the helper returns, rather than
	// keeping three *sql.Rows handles (and three DB connections)
	// alive concurrently until this function exits. Previous layout
	// stacked three defers in the same scope, compounding pool pressure
	// under load.
	if err := g.checkSubnetAgainstWireguard(ctx, agentID, protocol, excludeID, subnet); err != nil {
		return err
	}
	if err := g.checkSubnetAgainstOpenvpn(ctx, agentID, protocol, excludeID, subnet, isIPv6); err != nil {
		return err
	}
	if err := g.checkSubnetAgainstIpsec(ctx, agentID, protocol, excludeID, subnet, isIPv6); err != nil {
		return err
	}

	return nil
}

// checkSubnetAgainstWireguard looks for CIDR overlap against existing
// wireguard_interfaces rows for the same agent. The address column
// may contain a comma-separated list of CIDRs (dual-stack).
func (g *Gateway) checkSubnetAgainstWireguard(ctx context.Context, agentID, protocol string, excludeID int, subnet string) error {
	excludeIDVal := 0
	if protocol == "wireguard" {
		excludeIDVal = excludeID
	}
	rows, qErr := g.dbManager.GetDB().QueryContext(ctx, `
		SELECT address FROM wireguard_interfaces
		WHERE agent_id = $1 AND id != $2 AND address IS NOT NULL AND address != ''
	`, agentID, excludeIDVal)
	if qErr != nil {
		return nil
	}
	defer rows.Close()

	for rows.Next() {
		var addr string
		if rows.Scan(&addr) != nil {
			continue
		}
		for _, a := range splitAndTrim(addr) {
			if subnetsOverlap(a, subnet) {
				logger.Warning("Subnet %s overlaps with WireGuard interface address %s on agent %s", subnet, a, agentID)
				return fmt.Errorf("subnet %s overlaps with an existing WireGuard interface (%s) on this agent", subnet, a)
			}
		}
	}
	return nil
}

// checkSubnetAgainstOpenvpn looks for CIDR overlap against existing
// openvpn_interfaces rows for the same agent. Selects v4 or v6
// server-network column depending on the incoming subnet family.
func (g *Gateway) checkSubnetAgainstOpenvpn(ctx context.Context, agentID, protocol string, excludeID int, subnet string, isIPv6 bool) error {
	column := "server_network"
	if isIPv6 {
		column = "server_network_ipv6"
	}
	excludeIDVal := 0
	if protocol == "openvpn" {
		excludeIDVal = excludeID
	}
	rows, qErr := g.dbManager.GetDB().QueryContext(ctx, fmt.Sprintf(`
		SELECT id, %s FROM openvpn_interfaces
		WHERE agent_id = $1 AND %s IS NOT NULL AND %s != '' AND id != $2
	`, column, column, column), agentID, excludeIDVal)
	if qErr != nil {
		return nil
	}
	defer rows.Close()

	for rows.Next() {
		var otherID int
		var other string
		if rows.Scan(&otherID, &other) != nil {
			continue
		}
		if subnetsOverlap(other, subnet) {
			logger.Warning("Subnet %s overlaps with OpenVPN interface %d (%s) on agent %s", subnet, otherID, other, agentID)
			return fmt.Errorf("subnet %s overlaps with an existing OpenVPN interface (%s) on this agent", subnet, other)
		}
	}
	return nil
}

// checkSubnetAgainstIpsec looks for CIDR overlap against existing
// ipsec_interfaces rows for the same agent. Selects v4 or v6
// virtual-ip-pool column depending on the incoming subnet family.
func (g *Gateway) checkSubnetAgainstIpsec(ctx context.Context, agentID, protocol string, excludeID int, subnet string, isIPv6 bool) error {
	column := "virtual_ip_pool"
	if isIPv6 {
		column = "virtual_ip_pool_ipv6"
	}
	excludeIDVal := 0
	if protocol == "ipsec" {
		excludeIDVal = excludeID
	}
	rows, qErr := g.dbManager.GetDB().QueryContext(ctx, fmt.Sprintf(`
		SELECT id, %s FROM ipsec_interfaces
		WHERE agent_id = $1 AND %s IS NOT NULL AND %s::text != '' AND id != $2
	`, column, column, column), agentID, excludeIDVal)
	if qErr != nil {
		return nil
	}
	defer rows.Close()

	for rows.Next() {
		var otherID int
		var other string
		if rows.Scan(&otherID, &other) != nil {
			continue
		}
		if subnetsOverlap(other, subnet) {
			logger.Warning("Subnet %s overlaps with IPSec interface %d (%s) on agent %s", subnet, otherID, other, agentID)
			return fmt.Errorf("subnet %s overlaps with an existing IPSec interface (%s) on this agent", subnet, other)
		}
	}
	return nil
}

// subnetsOverlap returns true if two CIDRs share any common address.
// Handles IPv4 and IPv6; handles all storage variants (network form
// 10.0.0.0/24, gateway-IP form 10.0.0.254/24, or any host-in-range form).
// Both inputs are masked down to their network before comparison, so
// 10.100.130.254/24 and 10.100.130.0/24 are correctly identified as the
// same subnet.
func subnetsOverlap(a, b string) bool {
	_, netA, errA := net.ParseCIDR(a)
	_, netB, errB := net.ParseCIDR(b)
	if errA != nil || errB != nil {
		return false
	}
	// Different address families never overlap.
	if (netA.IP.To4() == nil) != (netB.IP.To4() == nil) {
		return false
	}
	// Overlap if either network contains the other's starting address.
	return netA.Contains(netB.IP) || netB.Contains(netA.IP)
}

// validateSubnetNotLocalForAgent extends validateSubnetNotLocal with a
// query against agent_configurations.local_subnets — the non-VPN
// interface CIDRs the agent reports at registration. Catches the case
// where the agent runs on a different network than the gateway and the
// VPN subnet collides with the AGENT's eth0, which would let
// validateSubnetNotLocal pass but fail later at wg-quick / openvpn /
// swanctl bring-up time.
//
// Falls through to the gateway-local check on any error querying the
// agent — best-effort, never blocks a valid create on infrastructure
// flakiness.
func (g *Gateway) validateSubnetNotLocalForAgent(ctx context.Context, agentID, subnet string) error {
	// Gateway-local interfaces first — keeps the cheap check up front.
	if err := validateSubnetNotLocal(subnet); err != nil {
		return err
	}
	if subnet == "" || agentID == "" || g.dbManager == nil {
		return nil
	}
	_, targetNet, parseErr := net.ParseCIDR(subnet)
	if parseErr != nil {
		return nil
	}

	var raw sql.NullString
	if err := g.dbManager.GetDB().QueryRowContext(ctx,
		`SELECT local_subnets::text FROM agent_configurations WHERE agent_id = $1`,
		agentID,
	).Scan(&raw); err != nil {
		// Row missing (agent never authenticated this session, or pre-
		// migration row) — best-effort, don't block creation.
		return nil
	}
	if !raw.Valid || raw.String == "" || raw.String == "null" {
		return nil
	}
	var subnets []string
	if jerr := decodeJSONStringSlice(raw.String, &subnets); jerr != nil {
		return nil
	}
	for _, s := range subnets {
		if s == "" {
			continue
		}
		_, agentNet, err := net.ParseCIDR(s)
		if err != nil {
			continue
		}
		if targetNet.Contains(agentNet.IP) || agentNet.Contains(targetNet.IP) {
			return fmt.Errorf("subnet %s overlaps with agent host network %s — pick a non-overlapping private range", subnet, agentNet.String())
		}
	}
	return nil
}

// decodeJSONStringSlice unwraps a JSONB-text column into a []string.
// Tolerant of malformed values (returns error) since the caller
// downgrades to best-effort.
func decodeJSONStringSlice(s string, out *[]string) error {
	return json.Unmarshal([]byte(s), out)
}

// validateSubnetNotLocal rejects a VPN subnet that overlaps with the
// gateway's own interface addresses. This is a defensive check — OpenVPN
// or WireGuard would fail to start on the agent side when a tunnel subnet
// conflicts with a physical interface, but an early rejection in the API
// produces a cleaner error for the user.
//
// Only checks the gateway process's own interfaces. For the agent-side
// equivalent (which catches different-host overlaps), use
// validateSubnetNotLocalForAgent — it wraps this one and adds a query
// against agent_configurations.local_subnets.
func validateSubnetNotLocal(subnet string) error {
	if subnet == "" {
		return nil
	}
	_, targetNet, err := net.ParseCIDR(subnet)
	if err != nil {
		return nil // format errors surface elsewhere
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil // best-effort check
	}
	for _, a := range addrs {
		ipNet, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		if ipNet.IP.IsLoopback() || ipNet.IP.IsLinkLocalUnicast() || ipNet.IP.IsLinkLocalMulticast() {
			continue
		}
		if targetNet.Contains(ipNet.IP) || ipNet.Contains(targetNet.IP) {
			return fmt.Errorf("subnet %s overlaps with local interface address %s — pick a non-overlapping private range", subnet, ipNet.String())
		}
	}
	return nil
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
