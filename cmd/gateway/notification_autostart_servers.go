package main

import (
	"context"
	"database/sql"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// watchAutostartServers reports the VPN interfaces of all protocols that are down
// although they are set to start by themselves. Exits are not reported: their
// site restarts them, and devices move to another one.
//
// An interface must be down in two checks in a row. The report is critical and
// reaches every admin, so the restart of a site must not cause it.
func (g *Gateway) watchAutostartServers(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	down := map[string]bool{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			next, err := g.checkAutostartServers(ctx, g.dbManager.GetDB(), down)
			if err != nil {
				logger.Warning("VPN interfaces not checked: %v", err)
				continue
			}
			down = next
		}
	}
}

// checkAutostartServers runs one check. It gets the servers that were down in
// the previous one and returns those that are down now.
func (g *Gateway) checkAutostartServers(ctx context.Context, db *sql.DB, before map[string]bool) (map[string]bool, error) {
	if db == nil {
		return before, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	// The provider interfaces only group exits and have no service of their own.
	rows, err := db.QueryContext(ctx, `
		SELECT agent_id, interface_name, COALESCE(status, ''),
			CASE WHEN obfuscation_enabled THEN 'awg-quick@' ELSE 'wg-quick@' END || interface_name
		FROM wireguard_interfaces
		WHERE autostart AND COALESCE(interface_role, '') NOT IN ('overlay_providers', 'overlay')
		UNION ALL
		SELECT agent_id, interface_name, COALESCE(status, ''), 'openvpn-server@' || interface_name
		FROM openvpn_interfaces
		WHERE autostart AND COALESCE(interface_role, '') <> 'overlay_providers'
		UNION ALL
		SELECT agent_id, interface_name, COALESCE(status, ''), 'strongswan'
		FROM ipsec_interfaces
		WHERE autostart AND COALESCE(interface_role, '') <> 'overlay_providers'`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	down := map[string]bool{}
	for rows.Next() {
		var agentID, name, status, unit string
		if err := rows.Scan(&agentID, &name, &status, &unit); err != nil {
			return nil, err
		}
		// Without its agent the stored status is old, and the agent itself has
		// already been reported as disconnected.
		if !g.agentConnected(agentID) {
			continue
		}
		key := agentID + "/" + name
		switch status {
		case "active":
			g.clearAutostartInterfaceDown(agentID, name)
		case "inactive", "error":
			down[key] = true
			if before[key] {
				g.notifyAutostartInterfaceDown(agentID, name, status, unit)
			}
		}
	}
	return down, rows.Err()
}

func (g *Gateway) agentConnected(agentID string) bool {
	g.agentsMutex.RLock()
	defer g.agentsMutex.RUnlock()
	_, ok := g.agents[agentID]
	return ok
}
