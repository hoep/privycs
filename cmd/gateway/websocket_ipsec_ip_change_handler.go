package main

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// handleIPSecClientIPChanged handles ipsec_client_ip_changed events from agents.
// When an IPSec client's public IP changes via MOBIKE or DPD-triggered reauth
// (e.g., border crossing), this evaluates whether a reroute is needed based on
// geo comparison. Only triggers reroute if:
// 1. Cooldown has elapsed (30s debounce)
// 2. Routing policy is geo or lowest_latency (not manual)
// 3. New IP is in a different country than the previous IP
func (g *Gateway) handleIPSecClientIPChanged(agent *AgentConnection, msg GatewayMessage) {
	connectionName, _ := msg.Data["connection_name"].(string)
	remoteID, _ := msg.Data["remote_id"].(string)
	virtualIP, _ := msg.Data["virtual_ip"].(string)
	virtualIPv6, _ := msg.Data["virtual_ip_ipv6"].(string)
	previousIP, _ := msg.Data["previous_ip"].(string)
	newIP, _ := msg.Data["new_ip"].(string)

	if connectionName == "" || previousIP == "" || newIP == "" {
		logger.Error("Invalid ipsec_client_ip_changed from agent %s: missing required fields", agent.ID)
		return
	}

	// 1. Debounce - prevent reroute storms from rapid IP oscillation
	clientKey := remoteID
	if clientKey == "" {
		clientKey = connectionName
	}
	if !g.ipChangeRerouter.ShouldReroute("ipsec", clientKey) {
		logger.Debug("Skipping IPSec reroute for %s (cooldown active)", clientKey)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// 2. Resolve connection in DB using same multi-strategy lookup as handleIPSecClientConnected
	interfaceLookupName := connectionName
	if idx := strings.Index(connectionName, "-bypass-"); idx > 0 {
		interfaceLookupName = connectionName[:idx]
	}

	var connectionID, interfaceID int
	var interfaceRole string

	// Strategy 1: Match by interface_name + remote_id
	ipChangeRepo := repository.NewIPSecIPChangeSQL(db)
	err := ipChangeRepo.FindIPSecConnectionByRemoteIDRow(ctx, interfaceLookupName, agent.ID, remoteID).
		Scan(&connectionID, &interfaceID, &interfaceRole)

	if err == sql.ErrNoRows && remoteID != "" {
		// Strategy 2: Match by connection_name (username part of remote_id)
		remoteUser := remoteID
		if atIdx := strings.Index(remoteID, "@"); atIdx > 0 {
			remoteUser = remoteID[:atIdx]
		}
		err = ipChangeRepo.FindIPSecConnectionByNameRow(ctx, interfaceLookupName, agent.ID, remoteUser).
			Scan(&connectionID, &interfaceID, &interfaceRole)
	}

	if err == sql.ErrNoRows {
		// Strategy 3: Match any connection on this interface
		err = ipChangeRepo.FindIPSecConnectionByInterfaceRow(ctx, interfaceLookupName, agent.ID).
			Scan(&connectionID, &interfaceID, &interfaceRole)
	}

	if err != nil {
		if err == sql.ErrNoRows {
			logger.Debug("IPSec connection not found for IP change: %s on agent %s", connectionName, agent.ID)
		} else {
			logger.Error("Failed to query IPSec connection for IP change: %v", err)
		}
		return
	}

	// Only overlay_clients interfaces have routing policies
	if interfaceRole != "overlay_clients" {
		logger.Debug("IPSec connection %d interface is %s, not overlay_clients - skipping reroute", connectionID, interfaceRole)
		return
	}

	// 3. Check routing policy - skip for manual policy
	var routingPolicy string
	err = ipChangeRepo.GetIPSecConnectionRoutingPolicyRow(ctx, connectionID).Scan(&routingPolicy)

	if err != nil {
		if err == sql.ErrNoRows {
			// No routing rule - reroute will auto-create one via processIPSecAutoRouting
			logger.Debug("No routing rule for IPSec connection %d, will auto-create during reroute", connectionID)
		} else {
			logger.Error("Failed to query routing policy for IPSec connection %d: %v", connectionID, err)
			return
		}
	} else if routingPolicy == "manual" {
		logger.Debug("IPSec connection %d policy is manual - skipping geo-based reroute", connectionID)
		return
	}

	// 4. GeoIP comparison - skip reroute if same country
	newGeo, newErr := g.lookupIP(newIP)
	oldGeo, oldErr := g.lookupIP(previousIP)

	if newErr == nil && oldErr == nil && newGeo.CountryCode != "" && oldGeo.CountryCode != "" {
		if newGeo.CountryCode == oldGeo.CountryCode {
			logger.Info("IPSec client %s IP changed %s -> %s but same country (%s), skipping reroute",
				clientKey, previousIP, newIP, newGeo.CountryCode)
			return
		}
		logger.Info("IPSec client %s crossed border: %s (%s) -> %s (%s), triggering reroute",
			clientKey, previousIP, oldGeo.CountryCode, newIP, newGeo.CountryCode)
	} else {
		// GeoIP lookup failed - trigger reroute to be safe
		logger.Info("IPSec client %s IP changed %s -> %s (geo lookup incomplete), triggering reroute",
			clientKey, previousIP, newIP)
	}

	// 5. Update remote_address in DB before rerouting
	_ = ipChangeRepo.UpdateIPSecConnectionRemoteAddress(ctx, newIP, connectionID)

	// 6. Trigger reroute using existing processIPSecAutoRouting
	g.processIPSecAutoRouting(ctx, agent.ID, connectionID, virtualIP, virtualIPv6, connectionName)
}
