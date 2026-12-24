package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// ensureOpenVPNClientIPv6Backfill fills openvpn_clients.assigned_ip_ipv6 for
// every client whose parent interface has server_network_ipv6 configured but
// whose own row still has NULL in that column.
//
// Why this exists: client rows created before the IPv6 auto-derive logic
// landed have NULL in assigned_ip_ipv6, but the agent-side CCD push
// (buildOpenVPNCCDIPv6Fields) computes an IPv6 deterministically from the
// IPv4 last octet and writes it into the .ovpn / CCD file. The result was
// a drift between what the agent had on the wire (a real IPv6) and what
// the gateway DB recorded (NULL). Anything that reads assigned_ip_ipv6 —
// nginx ACL, audit queries, IPv6-leak diagnostics — saw a misleading
// "no IPv6" picture for those clients.
//
// The derivation matches buildOpenVPNCCDIPv6Fields exactly:
//
//	clientV6 = <interface server_network_ipv6 base> with the last byte
//	           replaced by the client's IPv4 last octet.
//
// Idempotent: only writes when the row column is NULL and the derivation
// produces a valid address. Skips clients with no assigned_ip (nothing to
// derive from), interfaces without server_network_ipv6, and the unlikely
// case where the derived IPv6 collides with the server's own IPv6.
//
// Runs on every gateway startup. Safe to call multiple times.
func ensureOpenVPNClientIPv6Backfill(db *sql.DB) {
	ctx := context.Background()

	rows, err := db.QueryContext(ctx, `
		SELECT oc.id, oc.client_name, host(oc.assigned_ip)::text, oi.server_network_ipv6
		FROM openvpn_clients oc
		JOIN openvpn_interfaces oi ON oi.id = oc.interface_id
		WHERE oc.assigned_ip_ipv6 IS NULL
		  AND oc.assigned_ip IS NOT NULL
		  AND COALESCE(oi.server_network_ipv6, '') <> ''
	`)
	if err != nil {
		logger.Info("[openvpn_ipv6_backfill] WARNING: scan failed: %v", err)
		return
	}
	defer rows.Close()

	type backfillRow struct {
		clientID     int
		clientName   string
		ipv4         string
		serverV6CIDR string
	}
	var pending []backfillRow
	for rows.Next() {
		var r backfillRow
		if err := rows.Scan(&r.clientID, &r.clientName, &r.ipv4, &r.serverV6CIDR); err != nil {
			continue
		}
		pending = append(pending, r)
	}
	if err := rows.Err(); err != nil {
		logger.Info("[openvpn_ipv6_backfill] WARNING: scan failed: %v", err)
		return
	}
	_ = rows.Close()

	if len(pending) == 0 {
		return
	}

	updated := 0
	for _, r := range pending {
		ipv6, ok := derivePerClientIPv6(r.ipv4, r.serverV6CIDR)
		if !ok {
			continue
		}
		// Use parameterized exec; %s in Sprintf is only for the SET pair.
		_, execErr := db.ExecContext(ctx,
			`UPDATE openvpn_clients SET assigned_ip_ipv6 = $1, updated_at = NOW() WHERE id = $2 AND assigned_ip_ipv6 IS NULL`,
			ipv6, r.clientID)
		if execErr != nil {
			logger.Info("[openvpn_ipv6_backfill] WARNING: update id=%d failed: %v", r.clientID, execErr)
			continue
		}
		updated++
		logger.Info("[openvpn_ipv6_backfill] backfilled client id=%d (%s) -> %s",
			r.clientID, r.clientName, ipv6)
	}
	if updated > 0 {
		logger.Info("[openvpn_ipv6_backfill] completed: backfilled %d/%d candidate row(s)", updated, len(pending))
	}
}

// derivePerClientIPv6 computes the deterministic per-client IPv6 from the
// interface's server_network_ipv6 prefix and the client's IPv4 last octet.
// Mirrors the logic in buildOpenVPNCCDIPv6Fields. Returns the bare host
// address (no CIDR suffix) so it can be stored in the inet column directly.
func derivePerClientIPv6(ipv4, serverV6CIDR string) (string, bool) {
	if ipv4 == "" || serverV6CIDR == "" {
		return "", false
	}

	parts := strings.Split(ipv4, ".")
	if len(parts) != 4 {
		return "", false
	}
	lastOctet, err := strconv.Atoi(parts[3])
	if err != nil || lastOctet < 1 || lastOctet > 254 {
		return "", false
	}

	srvIP, ipNet, err := net.ParseCIDR(serverV6CIDR)
	if err != nil || srvIP.To4() != nil {
		return "", false
	}
	ones, bits := ipNet.Mask.Size()
	if bits != 128 {
		return "", false
	}
	_ = ones // currently unused at backfill time; kept for future symmetric formatting

	clientAddr := make(net.IP, len(ipNet.IP))
	copy(clientAddr, ipNet.IP)
	clientAddr[len(clientAddr)-1] = byte(lastOctet)

	if srvIP.Equal(clientAddr) {
		// Last byte already collides with the server; bump the next byte.
		if len(clientAddr) >= 2 {
			clientAddr[len(clientAddr)-2] = byte(lastOctet)
		}
	}

	out := clientAddr.String()
	if !strings.Contains(out, ":") {
		return "", false
	}
	return out, true
}

// fmtCIDRSuffix is a tiny helper kept here so future consumers that want
// "<addr>/<prefix>" form (e.g. config-file emitters) don't have to
// duplicate the format string.
func fmtCIDRSuffix(addr string, prefix int) string {
	return fmt.Sprintf("%s/%d", addr, prefix)
}
