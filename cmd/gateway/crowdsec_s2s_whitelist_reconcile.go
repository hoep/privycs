package main

import (
	"context"
	"time"

	"github.com/hoep/privycs/pkg/logger"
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
		SELECT DISTINCT i.agent_id, split_part(p.endpoint, ':', 1) AS peer_ip
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE i.id IN (
			SELECT site_a_interface_id FROM site_to_site_links WHERE site_a_interface_id IS NOT NULL
			UNION
			SELECT site_b_interface_id FROM site_to_site_links WHERE site_b_interface_id IS NOT NULL
		)
		AND p.endpoint <> ''
		AND split_part(p.endpoint, ':', 1) NOT IN ('', '0.0.0.0')
		AND p.endpoint NOT LIKE '[%'`) // skip IPv6 bracket form (CrowdSec ipset is v4 here)
	if err != nil {
		logger.Error("[S2S Whitelist] reconcile query failed: %v", err)
		return
	}
	defer rows.Close()

	type pair struct{ agentID, ip string }
	var pairs []pair
	for rows.Next() {
		var p pair
		if err := rows.Scan(&p.agentID, &p.ip); err != nil {
			logger.Error("[S2S Whitelist] row scan failed: %v", err)
			return
		}
		pairs = append(pairs, p)
	}
	if err := rows.Err(); err != nil {
		logger.Error("[S2S Whitelist] rows error: %v", err)
		return
	}

	changed := make(map[string]bool)
	for _, p := range pairs {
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
		cidr := p.ip + "/32"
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
	staleRows, err := db.QueryContext(ctx, `
		DELETE FROM crowdsec_whitelist w
		WHERE w.reason = 'site-to-site peer endpoint (auto-reconcile)'
		  AND NOT EXISTS (
			SELECT 1 FROM wireguard_peers p
			JOIN wireguard_interfaces i ON i.id = p.interface_id
			WHERE i.agent_id = w.agent_id
			  AND split_part(p.endpoint, ':', 1) = host(w.ip_address))
		RETURNING w.agent_id, host(w.ip_address)`)
	if err != nil {
		logger.Error("[S2S Whitelist] stale-entry cleanup failed: %v", err)
	} else {
		for staleRows.Next() {
			var agentID, ip string
			if staleRows.Scan(&agentID, &ip) == nil {
				logger.Info("[S2S Whitelist] removed stale s2s whitelist entry %s on agent %s", ip, agentID)
				changed[agentID] = true
			}
		}
		_ = staleRows.Close()
	}

	for agentID := range changed {
		sendWhitelistSyncCommand(ctx, g, agentID)
	}
}
