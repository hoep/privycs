package main

import (
	"fmt"
	"log"
	"time"
)

// storePeerActivityEvent stores peer connection/disconnection events in database
func (g *Gateway) storePeerActivityEvent(
	eventType string, // "connected" or "disconnected"
	peerPublicKey string,
	peerEndpoint string,
	allowedIPs string,
	interfaceName string,
	agentID string,
	disconnectReason string,
	lastHandshake *time.Time,
) error {
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		return fmt.Errorf("database manager not available")
	}

	// For disconnect events, check if peer was connected in last 24h
	// If peer was never seen connected in last 24h, suppress disconnect event
	if eventType == "disconnected" {
		var lastConnected time.Time
		err := g.dbManager.GetDB().QueryRow(`
			SELECT MAX(event_timestamp)
			FROM peer_activity_events
			WHERE peer_public_key = $1
			  AND interface_name = $2
			  AND event_type = 'connected'
			  AND event_timestamp > NOW() - INTERVAL '24 hours'
		`, peerPublicKey, interfaceName).Scan(&lastConnected)

		if err != nil {
			// No connection event in last 24h - suppress disconnect event
			log.Printf("[DEBUG] gateway: Suppressed PEER_disconnected event for %s (no connection in last 24h)", peerPublicKey[:8])
			return nil
		}
	}

	// Generate event ID
	eventID := fmt.Sprintf("%s_%s_%d", eventType, interfaceName, time.Now().UnixNano())

	// Get peer_id from wireguard_peers table
	var peerID string
	err := g.dbManager.GetDB().QueryRow(`
		SELECT p.id
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.public_key = $1 AND i.interface_name = $2 AND i.agent_id = $3
		LIMIT 1
	`, peerPublicKey, interfaceName, agentID).Scan(&peerID)

	if err != nil {
		// Peer not found in database - use public key as fallback ID
		peerID = fmt.Sprintf("unknown_%s", peerPublicKey[:8])
		log.Printf("[WARN] Peer %s not found in database for activity event", peerPublicKey[:8])
	}

	// Insert peer activity event
	_, err = g.dbManager.GetDB().Exec(`
		INSERT INTO peer_activity_events (
			event_id,
			peer_id,
			peer_public_key,
			peer_endpoint,
			allowed_ips,
			server_id,
			interface_name,
			event_type,
			event_timestamp,
			last_handshake,
			disconnect_reason
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, eventID, peerID, peerPublicKey, peerEndpoint, allowedIPs, agentID, interfaceName,
		eventType, time.Now(), lastHandshake, disconnectReason)

	if err != nil {
		return fmt.Errorf("failed to store peer activity event: %w", err)
	}

	log.Printf("[INFO] gateway: Stored PEER_%s event | interface=%s, peer=%s, endpoint=%s",
		eventType, interfaceName, peerPublicKey[:8], peerEndpoint)

	// Broadcast peer activity event to frontend clients via WebSocket
	g.broadcastPeerActivityEvent(eventType, peerPublicKey, peerEndpoint, interfaceName, agentID)

	return nil
}

// broadcastPeerActivityEvent broadcasts peer activity events to frontend WebSocket clients
func (g *Gateway) broadcastPeerActivityEvent(
	eventType string,
	peerPublicKey string,
	peerEndpoint string,
	interfaceName string,
	agentID string,
) {
	// Get peer_name from database if available
	var peerName string
	err := g.dbManager.GetDB().QueryRow(`
		SELECT peer_name
		FROM wireguard_peers
		WHERE public_key = $1
		LIMIT 1
	`, peerPublicKey).Scan(&peerName)

	if err != nil {
		// Peer not found or no name set, use empty string
		peerName = ""
	}

	updateMessage := map[string]interface{}{
		"type": "peer_activity_update",
		"data": map[string]interface{}{
			"event_type":     eventType,
			"peer_key":       peerPublicKey[:8] + "...", // Masked for security
			"peer_name":      peerName,
			"peer_endpoint":  peerEndpoint,
			"interface_name": interfaceName,
			"agent_id":       agentID,
			"timestamp":      time.Now().Unix(),
		},
	}

	// Use existing broadcast mechanism to send to frontend clients
	g.BroadcastToFrontendClients(updateMessage)
	log.Printf("[DEBUG] gateway: Broadcast peer_%s event to frontend clients", eventType)
}
