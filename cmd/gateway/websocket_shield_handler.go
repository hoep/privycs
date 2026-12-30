package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// handleOverlayShieldMetrics processes shield metrics from agent
// Agent sends: overlay_shield_metrics with connections array
// Gateway: stores to DB + broadcasts to frontend clients
func (g *Gateway) handleOverlayShieldMetrics(agent *AgentConnection, msg GatewayMessage) {
	logger.Debug("Processing overlay_shield_metrics from agent %s", agent.ID)

	connections, ok := msg.Data["connections"].([]interface{})
	if !ok {
		logger.Error("Invalid shield metrics format from agent %s: connections not found", agent.ID)
		return
	}

	logger.Info("Received %d shield connections from agent %s", len(connections), agent.ID)

	// Process each connection
	successCount := 0
	for _, connData := range connections {
		conn, ok := connData.(map[string]interface{})
		if !ok {
			logger.Warning("Invalid connection data format, skipping")
			continue
		}

		// Upsert shield connection to database
		if err := g.upsertShieldConnection(conn, agent.ID); err != nil {
			logger.Error("Failed to upsert shield connection: %v", err)
			continue
		}
		successCount++
	}

	logger.Info("Successfully processed %d/%d shield connections from agent %s",
		successCount, len(connections), agent.ID)

	// Broadcast update to all frontend clients
	if successCount > 0 {
		g.broadcastShieldUpdate(agent.ID, connections)
	}
}

// upsertShieldConnection inserts or updates a shield connection in database
// Uses ON CONFLICT to update existing connections efficiently
// Creates missing peers in wireguard_peers table automatically
func (g *Gateway) upsertShieldConnection(conn map[string]interface{}, agentID string) error {
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		return fmt.Errorf("database manager not available")
	}

	// Extract fields from connection data (with type safety)
	peerName := getStringField(conn, "peer_name")
	peerPublicKey := getStringField(conn, "peer_public_key")

	if peerPublicKey == "" {
		return fmt.Errorf("peer_public_key is required")
	}

	// Get or create peer_id and interface_id. allowed_ips is the peer's
	// server-side AllowedIPs as the agent read them from `wg show`; it is the
	// only truthful source for wireguard_peers.allowed_ips (NOT NULL) when this
	// handler has to auto-create a peer the gateway has never seen.
	peerAllowedIPs := getStringField(conn, "allowed_ips")
	peerID, interfaceID, err := g.getOrCreateShieldPeer(peerName, peerPublicKey, agentID, getStringField(conn, "interface_name"), peerAllowedIPs)
	if err != nil {
		return fmt.Errorf("failed to get/create peer: %w", err)
	}

	// Client location - perform GeoIP lookup on gateway
	clientIP := getStringField(conn, "client_ip")
	var clientCountryCode, clientCountryName, clientCity string
	var clientLat, clientLng float64

	logger.Debug("[GEOIP-DEBUG] Shield connection: clientIP='%s', geoDBAvailable=%v", clientIP, g.isGeolocationDBAvailable())
	if clientIP != "" && g.isGeolocationDBAvailable() {
		logger.Debug("[GEOIP-DEBUG] Calling lookupIP for client %s", clientIP)
		if geoData, err := g.lookupIP(clientIP); err == nil {
			clientCountryCode = geoData.CountryCode
			clientCountryName = geoData.Country
			clientCity = geoData.City
			clientLat = geoData.Latitude
			clientLng = geoData.Longitude
			logger.Info("[GEOIP-SUCCESS] Client %s: %s, %s (%.4f, %.4f)",
				clientIP, clientCity, clientCountryName, clientLat, clientLng)
		} else {
			logger.Info("[GEOIP-ERROR] Failed to lookup client IP %s: %v", clientIP, err)
		}
	}

	// Exit point information - perform GeoIP lookup on gateway
	exitPeerName := getStringField(conn, "exit_peer_name")
	exitPeerPublicKey := getStringField(conn, "exit_peer_public_key")
	exitAgentID := getStringField(conn, "exit_agent_id")
	var exitCountryCode, exitCountryName, exitCity string
	var exitLat, exitLng float64

	// Lookup exit peer IP from database (endpoint field in wireguard_peers)
	if exitPeerName != "" {
		var exitEndpoint string
		err := repository.NewShieldConnectionSQL(g.dbManager.GetDB()).GetPeerEndpointByNameOrKeyRow(context.Background(), exitPeerName).Scan(&exitEndpoint)
		if err == nil && exitEndpoint != "" {
			// Extract IP from endpoint (format: "IP:port")
			if colonIdx := strings.LastIndex(exitEndpoint, ":"); colonIdx > 0 {
				exitIP := exitEndpoint[:colonIdx]

				if g.isGeolocationDBAvailable() {
					if geoData, err := g.lookupIP(exitIP); err == nil {
						exitCountryCode = geoData.CountryCode
						exitCountryName = geoData.Country
						exitCity = geoData.City
						exitLat = geoData.Latitude
						exitLng = geoData.Longitude
						logger.Debug("GeoIP lookup for exit %s (%s): %s, %s (%.4f, %.4f)",
							exitPeerName, exitIP, exitCity, exitCountryName, exitLat, exitLng)
					} else {
						logger.Debug("GeoIP lookup failed for exit IP %s: %v", exitIP, err)
					}
				}
			}
		} else {
			logger.Debug("Exit peer endpoint not found for %s", exitPeerName)
		}
	}

	// Get or create exit peer (if exit information provided)
	var exitPeerID *int
	var exitInterfaceID *int
	if exitPeerName != "" {
		if exitPeerPublicKey != "" {
			// Create from public key if available.
			//
			// No allowed_ips is passed here, deliberately. The shield report carries
			// the CLIENT peer's AllowedIPs, never the exit peer's, and the gateway has
			// no other source for an exit peer it has never seen. Guessing is not an
			// option: an exit peer's AllowedIPs is the catch-all 0.0.0.0/0,::/0, and
			// writing that onto a wgShield* (overlay_clients) interface would hand one
			// peer a full-tunnel route for every shielded client on that interface.
			// So an unknown exit peer fails the insert loudly, is logged, and the
			// connection is recorded without an exit binding -- which is exactly what
			// happens today. Known exit peers (the normal case: every real exit has a
			// DB row) are found by public key above and never reach this branch.
			exitPID, exitIID, err := g.getOrCreateShieldPeer(exitPeerName, exitPeerPublicKey, exitAgentID, "", "")
			if err != nil {
				logger.Warning("Failed to get/create exit peer %s: %v", exitPeerName, err)
			} else {
				exitPeerID = &exitPID
				exitInterfaceID = &exitIID
			}
		} else {
			// Lookup exit peer by name only
			var exitPID int
			var exitIID int
			err := repository.NewShieldConnectionSQL(g.dbManager.GetDB()).GetPeerIDByNameRow(context.Background(), exitPeerName).Scan(&exitPID, &exitIID)
			if err == nil {
				exitPeerID = &exitPID
				exitInterfaceID = &exitIID
				logger.Debug("Found exit peer by name: %s (ID=%d)", exitPeerName, exitPID)
			} else {
				logger.Debug("Exit peer not found by name: %s: %v", exitPeerName, err)
			}
		}
	}

	// Connection metrics
	connectionStatus := getStringField(conn, "connection_status")
	if connectionStatus == "" {
		connectionStatus = "active"
	}
	latencyMs := getFloatField(conn, "latency_ms")
	bandwidthUpMbps := getFloatField(conn, "bandwidth_up_mbps")
	bandwidthDownMbps := getFloatField(conn, "bandwidth_down_mbps")
	packetLoss := getFloatField(conn, "packet_loss_percent")

	// Routing information - gateway determines policy from peer_routing_rules
	routingVia := getStringField(conn, "routing_via")

	// Get routing policy from database (peer_routing_rules table)
	// Gateway responsibility: lookup policy from configuration, not from agent data
	routingPolicy := g.getRoutingPolicyForPeer(peerID)

	// Prepare nullable routing_policy (NULL if empty string)
	var routingPolicyNullable interface{}
	if routingPolicy != "" {
		routingPolicyNullable = routingPolicy
	} else {
		routingPolicyNullable = nil
	}

	// Timestamps
	connectedAt := getTimeField(conn, "connected_at")
	lastHandshake := getTimeField(conn, "last_handshake")

	// Prepare nullable client_ip (NULL if empty)
	var clientIPNullable interface{}
	if clientIP != "" {
		clientIPNullable = clientIP
	} else {
		clientIPNullable = nil
	}

	// Execute the overlay_shield_connections upsert with all parameters.
	err = repository.NewShieldConnectionSQL(g.dbManager.GetDB()).UpsertShieldConnection(context.Background(),
		peerID, interfaceID, agentID, peerName, peerPublicKey,
		clientIPNullable, clientCountryCode, clientCountryName,
		clientCity, nullIfZero(clientLat), nullIfZero(clientLng),
		exitPeerID, exitInterfaceID, exitAgentID, exitPeerName,
		exitCountryCode, exitCountryName, exitCity,
		nullIfZero(exitLat), nullIfZero(exitLng),
		connectionStatus, nullIfZero(latencyMs), nullIfZero(bandwidthUpMbps), nullIfZero(bandwidthDownMbps),
		nullIfZero(packetLoss), routingPolicyNullable, routingVia,
		connectedAt, lastHandshake,
	)

	if err != nil {
		return fmt.Errorf("database upsert failed: %w", err)
	}

	logger.Debug("Upserted shield connection: peer=%s, exit=%s, latency=%.1fms",
		peerName, exitPeerName, latencyMs)

	return nil
}

// broadcastShieldUpdate broadcasts shield connection updates to frontend clients
// Message type: overlay_shield_update
func (g *Gateway) broadcastShieldUpdate(agentID string, connections []interface{}) {
	message := map[string]interface{}{
		"type": "overlay_shield_update",
		"data": map[string]interface{}{
			"agent_id":    agentID,
			"connections": connections,
			"count":       len(connections),
			"timestamp":   time.Now().Unix(),
		},
	}

	g.BroadcastToFrontendClients(message)

	logger.Debug("Broadcast shield update to frontend clients | agent=%s, count=%d",
		agentID, len(connections))
}

// Helper functions for safe type extraction from map[string]interface{}

func getStringField(m map[string]interface{}, key string) string {
	if val, ok := m[key].(string); ok {
		return val
	}
	return ""
}

func getFloatField(m map[string]interface{}, key string) float64 {
	if val, ok := m[key].(float64); ok {
		return val
	}
	if val, ok := m[key].(int); ok {
		return float64(val)
	}
	return 0.0
}

func getTimeField(m map[string]interface{}, key string) time.Time {
	// Handle various time formats
	if val, ok := m[key].(string); ok {
		// Try parsing RFC3339
		if t, err := time.Parse(time.RFC3339, val); err == nil {
			return t
		}
	}
	if val, ok := m[key].(time.Time); ok {
		return val
	}
	// Default to current time if not provided
	return time.Now()
}

func nullIfZero(val float64) interface{} {
	if val == 0.0 {
		return nil
	}
	return val
}

// getRoutingPolicyForPeer retrieves routing policy from peer_routing_rules table
// Returns the routing_policy value or empty string if not found
// Gateway responsibility: determine policy based on configuration, not agent
func (g *Gateway) getRoutingPolicyForPeer(peerID int) string {
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		logger.Warning("Database not available to query routing policy")
		return ""
	}

	routingPolicy, err := repository.NewShieldConnectionSQL(g.dbManager.GetDB()).GetRoutingPolicyForPeer(context.Background(), peerID)
	if err != nil {
		// No routing rule found - this is acceptable, return empty string
		logger.Debug("No routing policy found for peer_id=%d (may not have routing rule yet)", peerID)
		return ""
	}

	logger.Debug("Routing policy for peer_id=%d: %s", peerID, routingPolicy)
	return routingPolicy
}

// getOrCreateShieldPeer gets existing peer_id or creates new peer in wireguard_peers table
// Returns (peer_id, interface_id, error)
//
// allowedIPs is the peer's server-side AllowedIPs as reported by the agent
// (ShieldConnectionMetric.AllowedIPs, read from `wg show`). It is required only
// on the create branch, where wireguard_peers.allowed_ips (NOT NULL) has no
// other source of truth; an empty value fails the insert loudly instead of
// persisting an address-less peer.
func (g *Gateway) getOrCreateShieldPeer(peerName, publicKey, agentID, interfaceName, allowedIPs string) (int, int, error) {
	// First, try to find existing peer by public_key
	var peerID, interfaceID int
	err := repository.NewShieldConnectionSQL(g.dbManager.GetDB()).GetPeerIDByPublicKeyRow(context.Background(), publicKey, agentID, interfaceName).Scan(&peerID, &interfaceID)
	if err == nil {
		// Peer found
		return peerID, interfaceID, nil
	}

	// Peer not found - we need to create it
	// First, find or create the interface
	interfaceID, err = g.getOrCreateShieldInterface(agentID, peerName)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to get/create interface: %w", err)
	}

	// Create the peer
	err = repository.NewShieldConnectionSQL(g.dbManager.GetDB()).InsertShieldPeerRow(context.Background(), interfaceID, peerName, publicKey, allowedIPs).Scan(&peerID)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to create peer: %w", err)
	}

	logger.Info("Created new shield peer: %s (id=%d, interface_id=%d)", peerName, peerID, interfaceID)
	return peerID, interfaceID, nil
}

// getOrCreateShieldInterface gets or creates WireGuard interface for shield peers
// Returns interface_id
func (g *Gateway) getOrCreateShieldInterface(agentID, peerName string) (int, error) {
	// Try to find existing interface named "wgShield1" (or similar shield interface)
	var interfaceID int
	scRepo := repository.NewShieldConnectionSQL(g.dbManager.GetDB())
	err := scRepo.GetShieldInterfaceIDRow(context.Background(), agentID).Scan(&interfaceID)
	if err == nil {
		// Interface found
		return interfaceID, nil
	}

	// No shield interface found - create a default one.
	// Need to get public_key from actual interface on agent.
	// For now, create without public_key and let it be updated later.
	// obfuscation_enabled defaults to FALSE — a shield interface auto-provisioned
	// from the agent has no AWG config; operators can enable it explicitly via
	// the admin UI afterwards.
	err = scRepo.InsertShieldInterfaceRow(context.Background(), agentID).Scan(&interfaceID)
	if err != nil {
		return 0, fmt.Errorf("failed to create interface: %w", err)
	}

	logger.Info("Created new shield interface: wgShield1 (id=%d, agent=%s)", interfaceID, agentID)
	return interfaceID, nil
}
