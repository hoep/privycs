package main

import (
	"context"
	"fmt"
	"strings"
	"time"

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

	// Get or create peer_id and interface_id
	peerID, interfaceID, err := g.getOrCreateShieldPeer(peerName, peerPublicKey, agentID)
	if err != nil {
		return fmt.Errorf("failed to get/create peer: %w", err)
	}

	// Client location - perform GeoIP lookup on gateway
	clientIP := getStringField(conn, "client_ip")
	var clientCountryCode, clientCountryName, clientCity string
	var clientLat, clientLng float64

	logger.Info("[GEOIP-DEBUG] Shield connection: clientIP='%s', geoDBAvailable=%v", clientIP, g.isGeolocationDBAvailable())
	if clientIP != "" && g.isGeolocationDBAvailable() {
		logger.Info("[GEOIP-DEBUG] Calling lookupIP for client %s", clientIP)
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
		query := `SELECT endpoint FROM wireguard_peers WHERE peer_name = $1 OR public_key = $1 LIMIT 1`
		err := g.dbManager.GetDB().QueryRowContext(context.Background(), query, exitPeerName).Scan(&exitEndpoint)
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
			// Create from public key if available
			exitPID, exitIID, err := g.getOrCreateShieldPeer(exitPeerName, exitPeerPublicKey, exitAgentID)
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
			query := `
				SELECT p.id, p.interface_id
				FROM wireguard_peers p
				WHERE p.peer_name = $1
				LIMIT 1
			`
			err := g.dbManager.GetDB().QueryRowContext(context.Background(), query, exitPeerName).Scan(&exitPID, &exitIID)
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

	// Upsert query (ON CONFLICT UPDATE)
	query := `
		INSERT INTO overlay_shield_connections (
			peer_id, interface_id, agent_id, peer_name, peer_public_key,
			client_ip, client_country_code, client_country_name,
			client_city, client_latitude, client_longitude,
			exit_peer_id, exit_interface_id, exit_agent_id, exit_peer_name,
			exit_country_code, exit_country_name, exit_city,
			exit_latitude, exit_longitude,
			connection_status, latency_ms, bandwidth_up_mbps, bandwidth_down_mbps,
			packet_loss_percent, routing_policy, routing_via,
			connected_at, last_handshake, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10, $11,
			$12, $13, $14, $15, $16, $17, $18, $19, $20,
			$21, $22, $23, $24, $25, $26, $27,
			$28, $29, NOW()
		)
		ON CONFLICT ON CONSTRAINT unique_active_connection
		DO UPDATE SET
			connection_status = EXCLUDED.connection_status,
			latency_ms = EXCLUDED.latency_ms,
			bandwidth_up_mbps = EXCLUDED.bandwidth_up_mbps,
			bandwidth_down_mbps = EXCLUDED.bandwidth_down_mbps,
			packet_loss_percent = EXCLUDED.packet_loss_percent,
			client_country_code = EXCLUDED.client_country_code,
			client_country_name = EXCLUDED.client_country_name,
			client_city = EXCLUDED.client_city,
			client_latitude = EXCLUDED.client_latitude,
			client_longitude = EXCLUDED.client_longitude,
			exit_country_code = EXCLUDED.exit_country_code,
			exit_country_name = EXCLUDED.exit_country_name,
			exit_city = EXCLUDED.exit_city,
			exit_latitude = EXCLUDED.exit_latitude,
			exit_longitude = EXCLUDED.exit_longitude,
			routing_policy = COALESCE(EXCLUDED.routing_policy, overlay_shield_connections.routing_policy),
			routing_via = COALESCE(EXCLUDED.routing_via, overlay_shield_connections.routing_via),
			last_handshake = EXCLUDED.last_handshake,
			updated_at = NOW()
	`

	// Execute with all parameters
	_, err = g.dbManager.GetDB().ExecContext(context.Background(), query,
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

func getIntField(m map[string]interface{}, key string) int {
	// Handle both float64 (JSON default) and int
	if val, ok := m[key].(float64); ok {
		return int(val)
	}
	if val, ok := m[key].(int); ok {
		return val
	}
	return 0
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

	var routingPolicy string
	query := `
		SELECT COALESCE(routing_policy, '') as routing_policy
		FROM peer_routing_rules
		WHERE peer_id = $1
		LIMIT 1
	`

	err := g.dbManager.GetDB().QueryRowContext(context.Background(), query, peerID).Scan(&routingPolicy)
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
func (g *Gateway) getOrCreateShieldPeer(peerName, publicKey, agentID string) (int, int, error) {
	// First, try to find existing peer by public_key
	var peerID, interfaceID int
	query := `
		SELECT p.id, p.interface_id
		FROM wireguard_peers p
		WHERE p.public_key = $1
		LIMIT 1
	`
	err := g.dbManager.GetDB().QueryRowContext(context.Background(), query, publicKey).Scan(&peerID, &interfaceID)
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
	insertQuery := `
		INSERT INTO wireguard_peers (
			interface_id, peer_name, public_key, peer_type, is_connected, created_at, updated_at
		) VALUES ($1, $2, $3, 'overlay_client', true, NOW(), NOW())
		RETURNING id
	`
	err = g.dbManager.GetDB().QueryRowContext(context.Background(), insertQuery, interfaceID, peerName, publicKey).Scan(&peerID)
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
	query := `
		SELECT id FROM wireguard_interfaces
		WHERE interface_name LIKE 'wgShield%'
		AND agent_id = $1
		ORDER BY id ASC
		LIMIT 1
	`
	err := g.dbManager.GetDB().QueryRowContext(context.Background(), query, agentID).Scan(&interfaceID)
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
	insertQuery := `
		INSERT INTO wireguard_interfaces (
			agent_id, interface_name, interface_type, listen_port, address, public_key,
			status, obfuscation_enabled, obfuscation_config, created_at, updated_at
		) VALUES ($1, 'wgShield1', 'overlay_clients', 51823, '10.100.113.1/24', '',
			'active', FALSE, NULL, NOW(), NOW())
		RETURNING id
	`
	err = g.dbManager.GetDB().QueryRowContext(context.Background(), insertQuery, agentID).Scan(&interfaceID)
	if err != nil {
		return 0, fmt.Errorf("failed to create interface: %w", err)
	}

	logger.Info("Created new shield interface: wgShield1 (id=%d, agent=%s)", interfaceID, agentID)
	return interfaceID, nil
}
