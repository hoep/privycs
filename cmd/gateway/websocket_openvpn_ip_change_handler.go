package main

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// handleOpenVPNClientIPChanged handles openvpn_client_ip_changed events from agents.
// When an OpenVPN client's public IP changes (e.g., border crossing), this evaluates
// whether a reroute is needed based on geo comparison. Only triggers reroute if:
// 1. Cooldown has elapsed (30s debounce)
// 2. Routing policy is geo or lowest_latency (not manual/round_robin)
// 3. New IP is in a different country than the previous IP
func (g *Gateway) handleOpenVPNClientIPChanged(agent *AgentConnection, msg GatewayMessage) {
	clientName, _ := msg.Data["client_name"].(string)
	interfaceName, _ := msg.Data["interface_name"].(string)
	realAddress, _ := msg.Data["real_address"].(string)
	virtualAddress, _ := msg.Data["virtual_address"].(string)
	previousIP, _ := msg.Data["previous_ip"].(string)

	if clientName == "" || previousIP == "" {
		logger.Error("Invalid openvpn_client_ip_changed from agent %s: missing client_name or previous_ip", agent.ID)
		return
	}

	// Extract new IP from real_address (host:port format)
	newIP := extractOpenVPNCleanIP(realAddress)
	if newIP == "" {
		logger.Error("Failed to extract IP from real_address '%s' for OVPN client %s", realAddress, clientName)
		return
	}

	// 1. Debounce - prevent reroute storms from rapid IP oscillation
	if !g.ipChangeRerouter.ShouldReroute("openvpn", clientName) {
		logger.Debug("Skipping OVPN reroute for %s (cooldown active)", clientName)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// 2. Look up interface routing policy from DB - skip if manual or round_robin
	var overlayRoutingPolicy string
	var interfaceRole string
	err := db.QueryRowContext(ctx, `
		SELECT i.interface_role, COALESCE(i.overlay_routing_policy, 'lowest_latency')
		FROM openvpn_interfaces i
		WHERE i.interface_name = $1 AND i.agent_id = $2
	`, interfaceName, agent.ID).Scan(&interfaceRole, &overlayRoutingPolicy)

	if err != nil {
		if err == sql.ErrNoRows {
			logger.Debug("OpenVPN interface not found for IP change: %s on agent %s", interfaceName, agent.ID)
		} else {
			logger.Error("Failed to query OpenVPN interface for IP change: %v", err)
		}
		return
	}

	// Only overlay_clients interfaces have routing policies
	if interfaceRole != "overlay_clients" {
		logger.Debug("OVPN client %s interface %s is %s, not overlay_clients - skipping reroute", clientName, interfaceName, interfaceRole)
		return
	}

	// Skip reroute for policies where geo doesn't matter
	if overlayRoutingPolicy == "manual" || overlayRoutingPolicy == "round_robin" {
		logger.Debug("OVPN client %s policy is %s - skipping geo-based reroute", clientName, overlayRoutingPolicy)
		return
	}

	// 3. GeoIP comparison - skip reroute if same country
	newGeo, newErr := g.lookupIP(newIP)
	oldGeo, oldErr := g.lookupIP(previousIP)

	if newErr == nil && oldErr == nil && newGeo.CountryCode != "" && oldGeo.CountryCode != "" {
		if newGeo.CountryCode == oldGeo.CountryCode {
			logger.Info("OVPN client %s IP changed %s -> %s but same country (%s), skipping reroute",
				clientName, previousIP, newIP, newGeo.CountryCode)
			return
		}
		logger.Info("OVPN client %s crossed border: %s (%s) -> %s (%s), triggering reroute",
			clientName, previousIP, oldGeo.CountryCode, newIP, newGeo.CountryCode)
	} else {
		// GeoIP lookup failed for one or both IPs - trigger reroute to be safe
		logger.Info("OVPN client %s IP changed %s -> %s (geo lookup incomplete), triggering reroute",
			clientName, previousIP, newIP)
	}

	// 4. Update real_address in DB before rerouting
	_, _ = db.ExecContext(ctx, `
		UPDATE openvpn_clients
		SET real_address = $1, updated_at = NOW()
		WHERE certificate_cn = $2 AND interface_id IN (
			SELECT id FROM openvpn_interfaces WHERE interface_name = $3 AND agent_id = $4
		)
	`, newIP, clientName, interfaceName, agent.ID)

	// 5. Trigger reroute using existing processOpenVPNAutoRouting
	g.processOpenVPNAutoRouting(agent.ID, interfaceName, clientName, realAddress, virtualAddress)
}

// extractOpenVPNCleanIP extracts the clean IP from OpenVPN real_address formats.
// Handles: "1.2.3.4:port", "udp:1.2.3.4:port", "tcp6:[2a03::1]:port", etc.
func extractOpenVPNCleanIP(realAddress string) string {
	if realAddress == "" {
		return ""
	}

	cleaned := realAddress

	// Remove protocol prefix (udp4:, tcp4:, udp6:, tcp6:, udp:, tcp:)
	if idx := strings.Index(cleaned, ":"); idx != -1 {
		prefix := cleaned[:idx]
		if prefix == "udp" || prefix == "udp4" || prefix == "udp6" || prefix == "tcp" || prefix == "tcp4" || prefix == "tcp6" {
			cleaned = cleaned[idx+1:]
		}
	}

	// Handle IPv6 in brackets: [IPv6]:port -> IPv6
	if strings.HasPrefix(cleaned, "[") {
		if endBracket := strings.Index(cleaned, "]"); endBracket != -1 {
			return cleaned[1:endBracket]
		}
	}

	// Handle IPv4:port -> IPv4
	if idx := strings.LastIndex(cleaned, ":"); idx != -1 {
		candidate := cleaned[:idx]
		if !strings.Contains(candidate, ":") {
			return candidate
		}
	}

	return cleaned
}
