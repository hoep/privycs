package main

import (
	"context"
	"net"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// selfIPWhitelistReconcileInterval re-asserts each agent's OWN public IPs (v4+v6)
// into its CrowdSec whitelist. Public IPs change only on re-enrollment / provider
// change, so this is a slow safety-net cadence; enrollment can trigger an
// immediate reconcile too.
const selfIPWhitelistReconcileInterval = 30 * time.Minute

// StartSelfIPWhitelistReconciler runs reconcileSelfIPWhitelists immediately and
// then on a ticker.
//
// Why the agent's OWN public IPs must be whitelisted -- two problems, one fix:
//   - CrowdSec: the whitelist is the "never ban" list. A box must always trust
//     its own public IPs, or a scenario that sees its own IP as an attacker could
//     self-ban.
//   - Suricata: HOME_NET is derived from this same whitelist (the agent syncs
//     whitelist -> HOME_NET). If the agent's public IP is NOT in HOME_NET, the
//     many `$EXTERNAL_NET -> $HOME_NET` ET rules (inbound scans/exploits to the
//     public IP) never fire -- which is exactly why low-traffic exit nodes showed
//     zero ET alerts while still being scanned.
//
// The public IPs are gateway-authoritative (stored at enrollment in
// agent_configurations); the agent must NOT self-detect them -- IPv6 privacy
// addresses and cloud NAT make local detection unreliable. Run as
// `go g.StartSelfIPWhitelistReconciler()`.
func (g *Gateway) StartSelfIPWhitelistReconciler() {
	ctx := context.Background()
	// Give agents time to (re)connect after a gateway restart before the first
	// reconcile: a newly-inserted self-IP entry only pushes a sync to a CONNECTED
	// agent (sendWhitelistSyncCommand can't reach an agent that has not reconnected
	// yet, and the idempotent reconcile won't re-send later). Running the first pass
	// once the fleet is up means fresh agents get whitelisted AND synced in one go.
	time.Sleep(selfIPWhitelistInitialDelay)
	g.reconcileSelfIPWhitelists(ctx)

	ticker := time.NewTicker(selfIPWhitelistReconcileInterval)
	defer ticker.Stop()
	for range ticker.C {
		g.reconcileSelfIPWhitelists(ctx)
	}
}

// selfIPWhitelistInitialDelay lets the fleet reconnect after a gateway restart
// before the first reconcile, so newly-inserted entries actually reach the agents.
const selfIPWhitelistInitialDelay = 90 * time.Second

// reconcileSelfIPWhitelists ensures every agent's own public IPv4 and IPv6 are
// present in its CrowdSec whitelist. Idempotent: only missing entries are
// inserted, and only agents whose list changed get a whitelist-sync command
// (which the agent applies to both CrowdSec and Suricata HOME_NET).
func (g *Gateway) reconcileSelfIPWhitelists(ctx context.Context) {
	if g.dbManager == nil {
		return
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}

	rows, err := db.QueryContext(ctx, `
		SELECT agent_id, COALESCE(public_ipv4, ''), COALESCE(public_ipv6, '')
		FROM agent_configurations
		WHERE COALESCE(public_ipv4, '') <> '' OR COALESCE(public_ipv6, '') <> ''`)
	if err != nil {
		logger.Error("[Self Whitelist] reconcile query failed: %v", err)
		return
	}
	defer rows.Close()

	type agentIPs struct {
		agentID string
		ips     []string
	}
	var all []agentIPs
	for rows.Next() {
		var agentID, v4, v6 string
		if err := rows.Scan(&agentID, &v4, &v6); err != nil {
			logger.Error("[Self Whitelist] row scan failed: %v", err)
			return
		}
		var ips []string
		// Only well-formed, non-private addresses -- the whole point is the PUBLIC IP.
		for _, ip := range []string{v4, v6} {
			if p := net.ParseIP(ip); p != nil && !p.IsPrivate() && !p.IsLoopback() && !p.IsLinkLocalUnicast() {
				ips = append(ips, ip)
			}
		}
		if len(ips) > 0 {
			all = append(all, agentIPs{agentID: agentID, ips: ips})
		}
	}
	if err := rows.Err(); err != nil {
		logger.Error("[Self Whitelist] rows error: %v", err)
		return
	}

	changed := make(map[string]bool)
	for _, a := range all {
		for _, ip := range a.ips {
			var exists bool
			if err := db.QueryRowContext(ctx,
				`SELECT EXISTS(SELECT 1 FROM crowdsec_whitelist WHERE agent_id = $1 AND host(ip_address) = $2)`,
				a.agentID, ip).Scan(&exists); err != nil {
				logger.Error("[Self Whitelist] exists-check failed for %s/%s: %v", a.agentID, ip, err)
				continue
			}
			if exists {
				continue
			}
			cidr := ip + "/32"
			if net.ParseIP(ip).To4() == nil {
				cidr = ip + "/128"
			}
			if _, err := db.ExecContext(ctx,
				`INSERT INTO crowdsec_whitelist (agent_id, ip_address, cidr_notation, whitelist_type, reason, created_by)
				 VALUES ($1, $2::inet, $3, 'cidr', 'agent own public IP (self, auto-reconcile)', 'system')`,
				a.agentID, ip, cidr); err != nil {
				logger.Error("[Self Whitelist] insert failed for %s/%s: %v", a.agentID, ip, err)
				continue
			}
			logger.Info("[Self Whitelist] auto-whitelisted own public IP %s on agent %s", ip, a.agentID)
			changed[a.agentID] = true
		}
	}

	for agentID := range changed {
		sendWhitelistSyncCommand(ctx, g, agentID)
	}
}
