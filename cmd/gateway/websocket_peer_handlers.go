package main

import (
	"fmt"
	"log"
	"time"
)

// storePeerActivityEvent stores peer connection/disconnection events in database
func (g *Gateway) storePeerActivityEvent(
	eventType string,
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

	// Check if we should broadcast to frontend (with time-based deduplication)
	shouldBroadcast := g.shouldBroadcastPeerEvent(eventType, peerPublicKey, interfaceName)
	if shouldBroadcast {
		g.broadcastPeerActivityEvent(eventType, peerPublicKey, peerEndpoint, interfaceName, agentID)
	} else {
		log.Printf("[DEBUG] gateway: Suppressed duplicate broadcast for PEER_%s | interface=%s, peer=%s",
			eventType, interfaceName, peerPublicKey[:8])
	}

	// Check if we should store to database (duplicate detection for DB only)
	shouldStore := !g.checkPeerEventDuplicate(eventType, peerPublicKey, interfaceName)

	// Skip database write if duplicate
	if !shouldStore {
		log.Printf("[DEBUG] gateway: Skipped DB write for duplicate PEER_%s event | interface=%s, peer=%s (frontend notified)",
			eventType, interfaceName, peerPublicKey[:8])
		return nil
	}

	// Use batch writer for efficient database writes under high load
	if g.peerEventBatcher != nil {
		event := &PeerActivityEventBatch{
			EventType:        eventType,
			PeerPublicKey:    peerPublicKey,
			PeerEndpoint:     peerEndpoint,
			AllowedIPs:       allowedIPs,
			InterfaceName:    interfaceName,
			AgentID:          agentID,
			DisconnectReason: disconnectReason,
			LastHandshake:    lastHandshake,
			Timestamp:        time.Now(),
		}
		g.peerEventBatcher.AddEvent(event)
		log.Printf("[DEBUG] gateway: Enqueued PEER_%s event for batch write | interface=%s, peer=%s",
			eventType, interfaceName, peerPublicKey[:8])
		return nil
	}

	// Fallback to synchronous write if batcher not available
	peerID := g.getPeerIDFromDatabase(peerPublicKey, interfaceName, agentID)
	eventID := fmt.Sprintf("%s_%s_%d", eventType, interfaceName, time.Now().UnixNano())
	err := g.insertPeerActivityEvent(eventID, peerID, peerPublicKey, peerEndpoint, allowedIPs,
		agentID, interfaceName, eventType, lastHandshake, disconnectReason)

	if err != nil {
		return err
	}

	log.Printf("[INFO] gateway: Stored PEER_%s event (sync fallback) | interface=%s, peer=%s", eventType, interfaceName, peerPublicKey[:8])
	return nil
}

// shouldBroadcastPeerEvent checks if we should broadcast this event to frontend (with time-based deduplication)
func (g *Gateway) shouldBroadcastPeerEvent(eventType, peerPublicKey, interfaceName string) bool {
	// Create cache key for this specific peer event
	cacheKey := fmt.Sprintf("%s_%s_%s", eventType, peerPublicKey, interfaceName)

	g.peerStatesMutex.Lock()
	defer g.peerStatesMutex.Unlock()

	// Check if we recently broadcast this same event (within last 2 seconds)
	if lastBroadcast, exists := g.lastBroadcastTimes[cacheKey]; exists {
		timeSinceLastBroadcast := time.Since(lastBroadcast)
		if timeSinceLastBroadcast < 2*time.Second {
			// Suppress duplicate broadcast within 2 seconds
			return false
		}
	}

	// Update last broadcast time for this event
	if g.lastBroadcastTimes == nil {
		g.lastBroadcastTimes = make(map[string]time.Time)
	}
	g.lastBroadcastTimes[cacheKey] = time.Now()

	// Cleanup old entries (older than 10 seconds) to prevent memory leak
	for key, lastTime := range g.lastBroadcastTimes {
		if time.Since(lastTime) > 10*time.Second {
			delete(g.lastBroadcastTimes, key)
		}
	}

	return true
}

// checkPeerEventDuplicate checks if peer event is duplicate and should be suppressed
func (g *Gateway) checkPeerEventDuplicate(eventType, peerPublicKey, interfaceName string) bool {
	// ALWAYS store peer_connected events (including reconnects with endpoint changes)
	// This ensures activity history is complete and events persist across page navigation
	if eventType == "connected" {
		return false // Never suppress connected events
	}

	// For disconnect events: suppress if there was no recent connection
	if eventType == "disconnected" && !g.peerConnectedRecently(peerPublicKey, interfaceName) {
		log.Printf("[DEBUG] gateway: Suppressed PEER_disconnected event for %s (no connection in last 24h)", peerPublicKey[:8])
		return true
	}

	return false
}

// peerConnectedRecently checks if peer had connection event in last 24 hours
func (g *Gateway) peerConnectedRecently(peerPublicKey, interfaceName string) bool {
	var lastConnected time.Time
	err := g.dbManager.GetDB().QueryRow(`
		SELECT MAX(event_timestamp) FROM peer_activity_events
		WHERE peer_public_key = $1 AND interface_name = $2
		  AND event_type = 'connected' AND event_timestamp > NOW() - INTERVAL '24 hours'
	`, peerPublicKey, interfaceName).Scan(&lastConnected)
	return err == nil
}

// getPeerIDFromDatabase retrieves peer ID from database or returns fallback
func (g *Gateway) getPeerIDFromDatabase(peerPublicKey, interfaceName, agentID string) string {
	var peerID string
	err := g.dbManager.GetDB().QueryRow(`
		SELECT p.id FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.public_key = $1 AND i.interface_name = $2 AND i.agent_id = $3 LIMIT 1
	`, peerPublicKey, interfaceName, agentID).Scan(&peerID)

	if err != nil {
		peerID = fmt.Sprintf("unknown_%s", peerPublicKey[:8])
		log.Printf("[WARN] Peer %s not found in database", peerPublicKey[:8])
	}
	return peerID
}

// insertPeerActivityEvent inserts peer activity event into database
func (g *Gateway) insertPeerActivityEvent(
	eventID, peerID, peerPublicKey, peerEndpoint, allowedIPs, agentID, interfaceName, eventType string,
	lastHandshake *time.Time, disconnectReason string,
) error {
	// Insert event into peer_activity_events
	_, err := g.dbManager.GetDB().Exec(`
		INSERT INTO peer_activity_events (
			event_id, peer_id, peer_public_key, peer_endpoint, allowed_ips, server_id,
			interface_name, event_type, event_timestamp, last_handshake, disconnect_reason
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, eventID, peerID, peerPublicKey, peerEndpoint, allowedIPs, agentID, interfaceName,
		eventType, time.Now(), lastHandshake, disconnectReason)

	if err != nil {
		return fmt.Errorf("failed to store peer activity event: %w", err)
	}

	// UPSERT current connection state
	isConnected := (eventType == "connected")
	_, err = g.dbManager.GetDB().Exec(`
		INSERT INTO peer_connection_state (
			peer_public_key, interface_name, is_connected, last_state_change,
			last_endpoint, last_handshake
		) VALUES ($1, $2, $3, NOW(), $4, $5)
		ON CONFLICT (peer_public_key, interface_name)
		DO UPDATE SET
			is_connected = EXCLUDED.is_connected,
			last_state_change = NOW(),
			last_endpoint = EXCLUDED.last_endpoint,
			last_handshake = EXCLUDED.last_handshake
	`, peerPublicKey, interfaceName, isConnected, peerEndpoint, lastHandshake)

	if err != nil {
		log.Printf("[WARN] Failed to upsert peer connection state: %v", err)
		// Don't fail the whole operation if state upsert fails
	}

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
	// Get peer_name and interface_role from database if available
	var peerName string
	var interfaceRole string
	err := g.dbManager.GetDB().QueryRow(`
		SELECT p.peer_name, i.interface_role
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.public_key = $1
		LIMIT 1
	`, peerPublicKey).Scan(&peerName, &interfaceRole)

	if err != nil {
		// Peer not found or no name set, use empty strings
		peerName = ""
		interfaceRole = "standard"
	}

	updateMessage := map[string]interface{}{
		"type": "peer_activity_update",
		"data": map[string]interface{}{
			"event_type":     eventType,
			"peer_key":       peerPublicKey, // Public key is safe to transmit (WSS encrypted)
			"peer_name":      peerName,
			"peer_endpoint":  peerEndpoint,
			"interface_name": interfaceName,
			"interface_role": interfaceRole, // Add interface role for frontend display logic
			"agent_id":       agentID,
			"timestamp":      time.Now().Unix(),
		},
	}

	// Use existing broadcast mechanism to send to frontend clients
	g.BroadcastToFrontendClients(updateMessage)
	log.Printf("[DEBUG] gateway: Broadcast peer_%s event to frontend clients | interface=%s, role=%s", eventType, interfaceName, interfaceRole)
}
