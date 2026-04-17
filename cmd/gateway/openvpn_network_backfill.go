package main

import (
	"context"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// openvpnInterfaceNetworkSnapshot mirrors the agent-side struct sent in the
// openvpn_status_sync message. The agent reads /etc/openvpn/server/*.conf,
// parses out the server-network directives, and ships them here so the
// gateway can reconcile with the openvpn_interfaces DB table.
type openvpnInterfaceNetworkSnapshot struct {
	InterfaceName     string `json:"interface_name"`
	ServerNetwork     string `json:"server_network,omitempty"`
	ServerNetworkIPv6 string `json:"server_network_ipv6,omitempty"`
}

// backfillOpenVPNInterfaceNetworks fills server_network and
// server_network_ipv6 columns from the agent's current config when the DB
// row has empty values. It never overwrites a non-empty DB value — so a
// deliberate UI-driven change is safe and takes precedence.
//
// Rationale: older Privycs code paths created openvpn_interfaces rows
// without populating the network columns. The agent still received the
// network via the create WebSocket message and wrote a correct config
// file — but the DB entry was left empty. Editing such an interface in
// the web UI then showed empty network fields because the API response
// had nothing to return. This function closes that gap by letting the
// agent be the source of truth for runtime network configuration.
func (g *Gateway) backfillOpenVPNInterfaceNetworks(agentID string, snapshots []openvpnInterfaceNetworkSnapshot) {
	if len(snapshots) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()
	filled := 0
	for _, snap := range snapshots {
		if snap.InterfaceName == "" {
			continue
		}
		// Only update when BOTH conditions hold:
		//   1. the agent actually has a value to report for that column
		//   2. the DB column is currently NULL or empty string
		// This pattern repairs stale rows without clobbering intentional
		// configuration.
		if snap.ServerNetwork != "" {
			res, err := db.ExecContext(ctx, `
				UPDATE openvpn_interfaces
				SET server_network = $1, updated_at = NOW()
				WHERE agent_id = $2 AND interface_name = $3
				  AND (server_network IS NULL OR server_network = '')
			`, snap.ServerNetwork, agentID, snap.InterfaceName)
			if err == nil {
				if n, _ := res.RowsAffected(); n > 0 {
					filled++
					logger.Info("Backfilled OpenVPN server_network for agent=%s iface=%s -> %s",
						agentID, snap.InterfaceName, snap.ServerNetwork)
				}
			} else {
				logger.Warning("Failed to backfill OpenVPN server_network for agent=%s iface=%s: %v",
					agentID, snap.InterfaceName, err)
			}
		}
		if snap.ServerNetworkIPv6 != "" {
			res, err := db.ExecContext(ctx, `
				UPDATE openvpn_interfaces
				SET server_network_ipv6 = $1, updated_at = NOW()
				WHERE agent_id = $2 AND interface_name = $3
				  AND (server_network_ipv6 IS NULL OR server_network_ipv6 = '')
			`, snap.ServerNetworkIPv6, agentID, snap.InterfaceName)
			if err == nil {
				if n, _ := res.RowsAffected(); n > 0 {
					filled++
					logger.Info("Backfilled OpenVPN server_network_ipv6 for agent=%s iface=%s -> %s",
						agentID, snap.InterfaceName, snap.ServerNetworkIPv6)
				}
			} else {
				logger.Warning("Failed to backfill OpenVPN server_network_ipv6 for agent=%s iface=%s: %v",
					agentID, snap.InterfaceName, err)
			}
		}
	}
	if filled > 0 {
		logger.Info("OpenVPN network backfill complete for agent=%s: %d field(s) repaired", agentID, filled)
	}
}
