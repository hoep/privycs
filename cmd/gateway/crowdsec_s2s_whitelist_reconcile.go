package main

import (
	"context"
	"database/sql"
	"net"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// s2sWhitelistReconcileInterval is how often trusted site-to-site peer endpoint IPs are
// re-asserted into the per-agent CrowdSec whitelist. The set only changes on link
// create/delete (create also triggers an immediate reconcile), so this is just a
// safety-net cadence.
const s2sWhitelistReconcileInterval = 15 * time.Minute

// StartS2SWhitelistReconciler runs reconcileS2SWhitelists immediately and then on a
// ticker. Trusted site-to-site peers are the OTHER side's gateway -- their own ICMP/
// traffic must never get the peer auto-banned by CrowdSec (a noisy Suricata "GPL ICMP
// PING" signature on one side will otherwise ban the peer IP and silently kill the
// WireGuard handshake). Run as `go g.StartS2SWhitelistReconciler()`.
func (g *Gateway) StartS2SWhitelistReconciler() {
	ctx := context.Background()
	g.reconcileS2SWhitelists(ctx)

	ticker := time.NewTicker(s2sWhitelistReconcileInterval)
	defer ticker.Stop()
	for range ticker.C {
		g.reconcileS2SWhitelists(ctx)
	}
}

// endpointHostSQL is the host of p.endpoint without port and brackets:
// 192.0.2.1:51820 and [2001:db8::1]:51820.
const endpointHostSQL = `CASE WHEN p.endpoint LIKE '[%' THEN split_part(ltrim(p.endpoint, '['), ']', 1)
	ELSE split_part(p.endpoint, ':', 1) END`

// whitelistEndpointIPs returns the addresses an endpoint host stands for. A
// name (DynDNS) is resolved; the list is empty when that fails.
func whitelistEndpointIPs(ctx context.Context, host string) []net.IP {
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsUnspecified() {
			return nil
		}
		return []net.IP{ip}
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		logger.Debug("[S2S Whitelist] endpoint %s does not resolve: %v", host, err)
		return nil
	}
	ips := make([]net.IP, 0, len(addrs))
	for _, a := range addrs {
		ips = append(ips, a.IP)
	}
	return ips
}

// reconcileS2SWhitelists ensures every site-to-site peer's remote endpoint IP is present
// in the hosting agent's CrowdSec whitelist. Idempotent: only missing entries are
// inserted, and only agents whose list changed get a whitelist-sync command. Safe to
// call from the periodic worker AND right after a link is deployed.
func (g *Gateway) reconcileS2SWhitelists(ctx context.Context) {
	if g.dbManager == nil {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}

	// Only peers on interfaces referenced by a site_to_site_link -- this deliberately
	// excludes VPN-provider connections and client peers (shielded/mobile/router), whose
	// endpoints are not trusted s2s gateways. The peer endpoint IS the remote IP to trust,
	// and the interface's agent is the side that must not ban it.
	rows, err := db.QueryContext(ctx, `
		SELECT DISTINCT i.agent_id, `+endpointHostSQL+` AS peer_host
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE i.id IN (
			SELECT site_a_interface_id FROM site_to_site_links WHERE site_a_interface_id IS NOT NULL
			UNION
			SELECT site_b_interface_id FROM site_to_site_links WHERE site_b_interface_id IS NOT NULL
		)
		AND COALESCE(p.endpoint, '') <> ''`)
	if err != nil {
		logger.Error("[S2S Whitelist] reconcile query failed: %v", err)
		return
	}
	defer rows.Close()

	type pair struct{ agentID, host string }
	var endpoints []pair
	for rows.Next() {
		var p pair
		if err := rows.Scan(&p.agentID, &p.host); err != nil {
			logger.Error("[S2S Whitelist] row scan failed: %v", err)
			return
		}
		endpoints = append(endpoints, p)
	}
	if err := rows.Err(); err != nil {
		logger.Error("[S2S Whitelist] rows error: %v", err)
		return
	}

	// current holds the addresses of the peers per agent; unresolved the agents
	// with a peer whose name did not resolve now, whose entries are kept.
	current := make(map[string]bool)
	unresolved := make(map[string]bool)
	type entry struct {
		agentID string
		ip      net.IP
	}
	var entries []entry
	for _, e := range endpoints {
		ips := whitelistEndpointIPs(ctx, e.host)
		if len(ips) == 0 {
			unresolved[e.agentID] = true
		}
		for _, ip := range ips {
			current[e.agentID+"|"+ip.String()] = true
			entries = append(entries, entry{e.agentID, ip})
		}
	}

	changed := make(map[string]bool)
	for _, e := range entries {
		p := struct{ agentID, ip string }{e.agentID, e.ip.String()}
		var exists bool
		if err := db.QueryRowContext(ctx,
			`SELECT EXISTS(SELECT 1 FROM crowdsec_whitelist WHERE agent_id = $1 AND host(ip_address) = $2)`,
			p.agentID, p.ip).Scan(&exists); err != nil {
			logger.Error("[S2S Whitelist] exists-check failed for %s/%s: %v", p.agentID, p.ip, err)
			continue
		}
		if exists {
			continue
		}
		cidr := security.NormalizeToCIDR(p.ip)
		if _, err := db.ExecContext(ctx,
			`INSERT INTO crowdsec_whitelist (agent_id, ip_address, cidr_notation, whitelist_type, reason, created_by)
			 VALUES ($1, $2::inet, $3, 'cidr', 'site-to-site peer endpoint (auto-reconcile)', 'system')`,
			p.agentID, cidr, cidr); err != nil {
			logger.Error("[S2S Whitelist] insert failed for %s/%s: %v", p.agentID, p.ip, err)
			continue
		}
		logger.Info("[S2S Whitelist] auto-whitelisted s2s peer %s on agent %s", p.ip, p.agentID)
		changed[p.agentID] = true
	}

	// Remove entries this reconciler created whose address is no longer the
	// endpoint of ANY WireGuard peer on that agent (the link was deleted).
	// They stayed forever and exempted the old address from bans. Deliberately
	// narrow: a lost entry for a live link lets CrowdSec ban the peer and
	// kills the tunnel, so anything still used as an endpoint stays.
	for _, stale := range g.staleS2SWhitelistEntries(ctx, db, current, unresolved) {
		if _, err := db.ExecContext(ctx, `DELETE FROM crowdsec_whitelist WHERE id = $1`, stale.id); err != nil {
			logger.Error("[S2S Whitelist] stale-entry cleanup failed: %v", err)
			continue
		}
		logger.Info("[S2S Whitelist] removed stale s2s whitelist entry %s on agent %s", stale.ip, stale.agentID)
		changed[stale.agentID] = true
	}

	for agentID := range changed {
		sendWhitelistSyncCommand(ctx, g, agentID)
	}
}

type staleWhitelistEntry struct {
	id          int64
	agentID, ip string
}

// staleS2SWhitelistEntries lists the entries of this reconciler whose address
// no WireGuard peer of the agent uses any more.
func (g *Gateway) staleS2SWhitelistEntries(ctx context.Context, db *sql.DB, current, unresolved map[string]bool) []staleWhitelistEntry {
	rows, err := db.QueryContext(ctx, `
		SELECT w.id, w.agent_id, host(w.ip_address) FROM crowdsec_whitelist w
		WHERE w.reason = 'site-to-site peer endpoint (auto-reconcile)'
		  AND NOT EXISTS (
			SELECT 1 FROM wireguard_peers p
			JOIN wireguard_interfaces i ON i.id = p.interface_id
			WHERE i.agent_id = w.agent_id
			  AND lower(`+endpointHostSQL+`) = host(w.ip_address))`)
	if err != nil {
		logger.Error("[S2S Whitelist] stale-entry query failed: %v", err)
		return nil
	}
	defer func() { _ = rows.Close() }()
	var stale []staleWhitelistEntry
	for rows.Next() {
		var e staleWhitelistEntry
		if err := rows.Scan(&e.id, &e.agentID, &e.ip); err != nil {
			logger.Error("[S2S Whitelist] stale-entry scan failed: %v", err)
			return nil
		}
		if !unresolved[e.agentID] && !current[e.agentID+"|"+e.ip] {
			stale = append(stale, e)
		}
	}
	if err := rows.Err(); err != nil {
		logger.Error("[S2S Whitelist] stale-entry rows error: %v", err)
		return nil
	}
	return stale
}
