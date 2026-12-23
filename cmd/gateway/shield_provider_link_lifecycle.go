package main

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// ASYNC ACTIVATION/DEACTIVATION
// ============================================================================

func (g *Gateway) activateShieldProviderLinkAsync(linkID int) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	manager := NewShieldProviderLinkManager(g.dbManager.GetDB, g)

	link, err := manager.getLinkByID(ctx, linkID)
	if err != nil {
		logger.Error("Failed to get link for activation: %v", err)
		_ = manager.updateLinkStatus(ctx, linkID, "error", err.Error())
		return
	}

	// Get bypass networks (push_routes from OpenVPN clients on this interface)
	// These are "networks behind server" that should be routed locally, not via VPN exit
	bypassNetworks, err := manager.getBypassNetworks(ctx, link.ShieldInterfaceID, link.ShieldInterfaceType)
	if err != nil {
		logger.Error("Shield-provider link %d not activated: %v", linkID, err)
		_ = manager.updateLinkStatus(ctx, linkID, "error", err.Error())
		return
	}
	if len(bypassNetworks) > 0 {
		logger.Info("Found %d bypass networks for shield interface %s", len(bypassNetworks), link.ShieldInterfaceName)
	}

	// Send activation command to agent
	requestID := uuid.New().String()
	result, err := g.SendCommandAndWait(link.ShieldAgentID, "shield_provider_link_activate", map[string]interface{}{
		"link_id":                link.ID,
		"request_id":             requestID,
		"shield_interface_id":    link.ShieldInterfaceID,
		"shield_interface_type":  link.ShieldInterfaceType,
		"shield_interface_name":  link.ShieldInterfaceName,
		"shield_client_subnet":   link.ShieldClientSubnet,
		"provider_type":          link.ProviderType,
		"provider_namespace":     link.ProviderNamespace,
		"provider_veth_host":     link.ProviderVethHost,
		"provider_veth_ns":       link.ProviderVethNs,
		"provider_veth_host_ip":  link.ProviderVethHostIP,
		"provider_veth_ns_ip":    link.ProviderVethNsIP,
		"provider_tunnel_device": link.ProviderTunnelDevice,
		"routing_table_base":     link.RoutingTableBase,
		"routing_priority":       link.RoutingPriority,
		"bypass_networks":        bypassNetworks,
	}, 60*time.Second)

	if err != nil {
		logger.Error("Shield-provider link activation failed: %v", err)
		_ = manager.updateLinkStatus(ctx, linkID, "error", err.Error())
		return
	}

	// Update status based on result
	if success, ok := result["success"].(bool); ok && success {
		routingRules := 0
		natRules := 0
		if rr, ok := result["routing_rules_created"].(float64); ok {
			routingRules = int(rr)
		}
		if nr, ok := result["nat_rules_created"].(float64); ok {
			natRules = int(nr)
		}

		db := g.dbManager.GetDB()
		err = repository.NewShieldProviderLinkSQL(db).MarkLinkActive(ctx, linkID, routingRules, natRules)
		if err != nil {
			logger.Error("Failed to update link status: %v", err)
		}

		logger.Info("Shield-provider link %d activated successfully", linkID)

		// Broadcast to frontend
		g.BroadcastToFrontendClients(map[string]interface{}{
			"type": "shield_provider_link_update",
			"data": map[string]interface{}{
				"link_id":       linkID,
				"status":        "active",
				"routing_rules": routingRules,
				"nat_rules":     natRules,
			},
		})
	} else {
		errMsg := "Unknown error"
		if e, ok := result["error"].(string); ok {
			errMsg = e
		}
		_ = manager.updateLinkStatus(ctx, linkID, "error", errMsg)
	}
}

func (g *Gateway) deactivateShieldProviderLinkAsync(linkID int) {
	g.deactivateShieldProviderLinkSync(linkID)
}

func (g *Gateway) deactivateShieldProviderLinkSync(linkID int) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	manager := NewShieldProviderLinkManager(g.dbManager.GetDB, g)

	link, err := manager.getLinkByID(ctx, linkID)
	if err != nil {
		logger.Error("Failed to get link for deactivation: %v", err)
		return
	}

	// Send deactivation command to agent
	requestID := uuid.New().String()
	_, err = g.SendCommandAndWait(link.ShieldAgentID, "shield_provider_link_deactivate", map[string]interface{}{
		"link_id":                link.ID,
		"request_id":             requestID,
		"shield_client_subnet":   link.ShieldClientSubnet,
		"provider_type":          link.ProviderType,
		"provider_namespace":     link.ProviderNamespace,
		"provider_tunnel_device": link.ProviderTunnelDevice,
		"routing_table_base":     link.RoutingTableBase,
	}, 60*time.Second)

	if err != nil {
		logger.Warning("Shield-provider link deactivation warning: %v", err)
	}

	// Update status
	db := g.dbManager.GetDB()
	_ = repository.NewShieldProviderLinkSQL(db).MarkLinkInactive(ctx, linkID)

	logger.Info("Shield-provider link %d deactivated", linkID)

	// Broadcast to frontend
	g.BroadcastToFrontendClients(map[string]interface{}{
		"type": "shield_provider_link_update",
		"data": map[string]interface{}{
			"link_id": linkID,
			"status":  "inactive",
		},
	})
}

// ============================================================================
// BYPASS NETWORK AUTO-UPDATE
// ============================================================================
// These functions trigger bypass rule updates when push_routes (OpenVPN) or
// server_networks (WireGuard) are modified. This ensures routing rules stay
// in sync with database configuration without requiring link reactivation.

// TriggerShieldBypassNetworkUpdate updates bypass rules for all active shield links
// on an interface when bypass networks (push_routes/server_networks) change.
// This is called from OpenVPN and WireGuard client/peer update handlers.
//
// Parameters:
// - interfaceID: The shield interface ID (openvpn or wireguard)
// - interfaceType: "openvpn" or "wireguard"
func (g *Gateway) TriggerShieldBypassNetworkUpdate(ctx context.Context, interfaceID int, interfaceType string) {
	db := g.dbManager.GetDB()

	// Find all active shield-provider links for this interface
	type activeLink struct {
		ID           int
		AgentID      string
		ClientSubnet string
	}
	var links []activeLink

	rows, err := repository.NewShieldProviderLinkSQL(db).ListActiveLinksByInterfaceRows(ctx, interfaceID, interfaceType)
	if err = readRows(rows, err, func() error {
		var link activeLink
		if err := rows.Scan(&link.ID, &link.AgentID, &link.ClientSubnet); err != nil {
			return err
		}
		links = append(links, link)
		return nil
	}); err != nil {
		logger.Error("Failed to read active shield links for bypass update: %v", err)
		return
	}

	if len(links) == 0 {
		logger.Debug("No active shield links found for interface %d (%s)", interfaceID, interfaceType)
		return
	}

	// Get updated bypass networks for this interface
	manager := NewShieldProviderLinkManager(g.dbManager.GetDB, g)
	bypassNetworks, err := manager.getBypassNetworks(ctx, interfaceID, interfaceType)
	if err != nil {
		logger.Error("Bypass update skipped, the sites keep their current networks: %v", err)
		return
	}

	logger.Info("Triggering bypass network update for %d active shield link(s) on %s interface %d: %d networks",
		len(links), interfaceType, interfaceID, len(bypassNetworks))

	// Send update command to each agent.
	//
	// The agent answers with the EXACT networks it could not install
	// (shieldUpdateBypassNetworksCommand returns success:false naming them, which
	// SendCommandAndWait turns into a Go error). Every caller of this function is
	// void and runs on a goroutine AFTER its HTTP handler already answered 200 --
	// so a logger.Warning here was the end of the line: the operator was told the
	// peer/client was updated while the shield link kept routing the old set of
	// bypass networks. An honest error that nobody reads is still a silent failure,
	// so the failure is escalated through the same operator notification the other
	// routing commands use (reportOverlayRoutingFailure -> system_alert_history +
	// admin fan-out), which repeats the agent's own list of missing networks.
	for _, link := range links {
		go func(l activeLink) {
			requestID := uuid.New().String()
			cmdArgs := map[string]interface{}{
				"link_id":              l.ID,
				"request_id":           requestID,
				"shield_client_subnet": l.ClientSubnet,
				"bypass_networks":      bypassNetworks,
			}
			_, err := g.SendCommandAndWait(l.AgentID, "shield_update_bypass_networks", cmdArgs, 30*time.Second)

			if err != nil {
				g.reportOverlayRoutingFailure(l.AgentID, map[string]interface{}{
					"command": "shield_update_bypass_networks",
					"args":    cmdArgs,
				}, err)
			} else {
				logger.Info("Bypass networks updated for shield link %d (subnet: %s)", l.ID, l.ClientSubnet)
			}
		}(link)
	}
}

// TriggerShieldBypassNetworkUpdateForClient triggers bypass update for a specific client
// This is used when a single OpenVPN client's push_routes or WireGuard peer's server_networks change.
func (g *Gateway) TriggerShieldBypassNetworkUpdateForClient(ctx context.Context, clientID int, clientType string) {
	db := g.dbManager.GetDB()

	// Get the interface ID for this client
	var interfaceID int
	var err error

	if clientType == "openvpn" {
		interfaceID, err = repository.NewOpenVPNSQL(db).GetClientInterfaceID(ctx, clientID)
	} else {
		interfaceID, err = repository.NewWireGuardSQL(db).GetPeerInterfaceID(ctx, clientID)
	}

	if err != nil {
		logger.Debug("Client %d (%s) not found for bypass update: %v", clientID, clientType, err)
		return
	}

	// Trigger update for the interface
	g.TriggerShieldBypassNetworkUpdate(ctx, interfaceID, clientType)
}
