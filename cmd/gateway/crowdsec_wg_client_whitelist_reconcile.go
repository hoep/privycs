package main

import (
	"context"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// wgClientWhitelistReconcileInterval is how often the set of currently-connected client
// endpoints is re-asserted into the per-agent CrowdSec whitelist. Mobile clients roam and
// reconnect frequently, so this runs more often than the s2s reconciler.
const wgClientWhitelistReconcileInterval = 5 * time.Minute

// wgClientWhitelistReason marks entries this reconciler owns. Only entries with EXACTLY
// this reason are auto-removed when a client goes inactive -- s2s and admin/manual entries
// (different reasons) are never touched.
const wgClientWhitelistReason = "wg client endpoint (auto-reconcile)"

// wgClientActiveEndpointsQuery selects (agent_id, endpoint_ip) for every WireGuard client
// peer that handshaked within the active window. The 60-minute window is deliberately
// generous: a client that handshaked shortly before a (false) ban is still whitelisted, so
// it can reconnect instead of being stuck. Site-to-site peers are excluded -- they are the
// remote gateway and are owned by StartS2SWhitelistReconciler. IPv6 endpoints count too:
// the bouncer has an IPv6 set as well.
const wgClientActiveEndpointsQuery = `
	SELECT DISTINCT i.agent_id, lower(` + endpointHostSQL + `) AS peer_ip
	FROM wireguard_peers p
	JOIN wireguard_interfaces i ON i.id = p.interface_id
	WHERE i.id NOT IN (
		SELECT site_a_interface_id FROM site_to_site_links WHERE site_a_interface_id IS NOT NULL
		UNION
		SELECT site_b_interface_id FROM site_to_site_links WHERE site_b_interface_id IS NOT NULL
	)
	AND p.last_handshake IS NOT NULL
	AND p.last_handshake > now() - interval '60 minutes'
	AND p.endpoint <> ''
	AND split_part(p.endpoint, ':', 1) NOT IN ('', '0.0.0.0')
	AND (p.endpoint ~ '^[0-9]{1,3}(\.[0-9]{1,3}){3}(:|$)' OR p.endpoint ~* '^\[[0-9a-f:]+\]')`

// StartWGClientWhitelistReconciler proactively whitelists the public endpoint IPs of
// currently-connected WireGuard client peers (shielded / mobile / router) in each hosting
// agent's CrowdSec whitelist, and removes them again once the client goes inactive.
//
// Why: mobile / carrier-NAT clients share one public IP with unrelated traffic that
// routinely trips a Suricata signature (e.g. an "ET SCAN" alert from another device behind
// the same NAT). Without a whitelist a single false-positive bans that shared IP and the
// CrowdSec firewall-bouncer then silently DROPs every WireGuard handshake from it -- so a
// legitimate client "cannot connect" with no server-side trace. Whitelisting the live
// client endpoints pre-empts that ban. s2s peers are handled by StartS2SWhitelistReconciler
// and are excluded here. Run as `go g.StartWGClientWhitelistReconciler()`.
func (g *Gateway) StartWGClientWhitelistReconciler() {
	ctx := context.Background()
	g.reconcileWGClientWhitelists(ctx)

	ticker := time.NewTicker(wgClientWhitelistReconcileInterval)
	defer ticker.Stop()
	for range ticker.C {
		g.reconcileWGClientWhitelists(ctx)
	}
}

// reconcileWGClientWhitelists adds whitelist entries for active client endpoints that are
// missing one, and removes its own stale entries (clients no longer active). Idempotent:
// only agents whose list actually changed get a whitelist-sync command. Safe to run on the
// periodic worker.
func (g *Gateway) reconcileWGClientWhitelists(ctx context.Context) {
	if g.dbManager == nil {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}

	rows, err := db.QueryContext(ctx, wgClientActiveEndpointsQuery)
	if err != nil {
		logger.Error("[WG Client Whitelist] reconcile query failed: %v", err)
		return
	}
	defer rows.Close()

	type pair struct{ agentID, ip string }
	var pairs []pair
	for rows.Next() {
		var p pair
		if err := rows.Scan(&p.agentID, &p.ip); err != nil {
			logger.Error("[WG Client Whitelist] row scan failed: %v", err)
			return
		}
		pairs = append(pairs, p)
	}
	if err := rows.Err(); err != nil {
		logger.Error("[WG Client Whitelist] rows error: %v", err)
		return
	}

	changed := make(map[string]bool)

	// ADD: ensure every active client endpoint is whitelisted on its hosting agent.
	for _, p := range pairs {
		var exists bool
		if err := db.QueryRowContext(ctx,
			`SELECT EXISTS(SELECT 1 FROM crowdsec_whitelist WHERE agent_id = $1 AND host(ip_address) = $2)`,
			p.agentID, p.ip).Scan(&exists); err != nil {
			logger.Error("[WG Client Whitelist] exists-check failed for %s/%s: %v", p.agentID, p.ip, err)
			continue
		}
		if exists {
			continue
		}
		cidr := security.NormalizeToCIDR(p.ip)
		if _, err := db.ExecContext(ctx,
			`INSERT INTO crowdsec_whitelist (agent_id, ip_address, cidr_notation, whitelist_type, reason, created_by)
			 VALUES ($1, $2::inet, $3, 'cidr', $4, 'system')`,
			p.agentID, cidr, cidr, wgClientWhitelistReason); err != nil {
			logger.Error("[WG Client Whitelist] insert failed for %s/%s: %v", p.agentID, p.ip, err)
			continue
		}
		logger.Info("[WG Client Whitelist] auto-whitelisted active client %s on agent %s", p.ip, p.agentID)
		changed[p.agentID] = true
	}

	// REMOVE: drop OUR OWN entries (reason marker) whose client is no longer active. The
	// NOT EXISTS correlates each candidate row against the live active set; entries with a
	// different reason (s2s / manual) are never considered.
	delRows, err := db.QueryContext(ctx, `
		DELETE FROM crowdsec_whitelist w
		WHERE w.reason = $1
		AND NOT EXISTS (
			SELECT 1 FROM (`+wgClientActiveEndpointsQuery+`) act
			WHERE act.agent_id = w.agent_id AND act.peer_ip = host(w.ip_address)
		)
		RETURNING w.agent_id`, wgClientWhitelistReason)
	if err != nil {
		logger.Error("[WG Client Whitelist] stale-entry cleanup failed: %v", err)
	} else {
		defer delRows.Close()
		for delRows.Next() {
			var agentID string
			if err := delRows.Scan(&agentID); err != nil {
				logger.Error("[WG Client Whitelist] cleanup scan failed: %v", err)
				break
			}
			changed[agentID] = true
		}
		logIncompleteRead("removed whitelist entries", delRows, nil)
	}

	for agentID := range changed {
		sendWhitelistSyncCommand(ctx, g, agentID)
	}
}
