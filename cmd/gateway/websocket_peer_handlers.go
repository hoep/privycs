package main

import (
	"context"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"time"
)

// storePeerActivityEvent stores peer connection/disconnection events in database
// Both DB storage and WebSocket broadcasting are now debounced to prevent flapping
// Events are only stored/broadcast after the state has been stable for 30 seconds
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

	// Determine new connection state
	newState := (eventType == "connected")

	// Handle BOTH DB storage and broadcast with debouncing (startup grace + stabilization)
	// Events are only persisted and broadcast after the state has been stable for 30 seconds
	g.handlePeerStateChangeWithDebounce(peerPublicKey, peerEndpoint, allowedIPs, interfaceName, agentID, disconnectReason, lastHandshake, newState)

	return nil
}

// writeStabilizedPeerEventToDB writes a peer event to the database after it has been stabilized
// This is called from broadcastStabilizedPeerStateChange after the 30-second stabilization period
func (g *Gateway) writeStabilizedPeerEventToDB(
	eventType string,
	peerPublicKey string,
	peerEndpoint string,
	allowedIPs string,
	interfaceName string,
	agentID string,
	disconnectReason string,
	lastHandshake *time.Time,
) {
	// Check if we should store to database (duplicate detection for DB only)
	shouldStore := !g.checkPeerEventDuplicate(eventType, peerPublicKey, interfaceName)

	// Skip database write if duplicate
	if !shouldStore {
		logger.Info("[PEER-DEBOUNCE] Skipped DB write for duplicate PEER_%s event | interface=%s, peer=%s",
			eventType, interfaceName, peerPublicKey[:8])
		return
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
		logger.Info("[PEER-DEBOUNCE] Enqueued stabilized PEER_%s event for batch write | interface=%s, peer=%s",
			eventType, interfaceName, peerPublicKey[:8])

		// Also write to wireguard_peer_events audit table
		go g.storeWireGuardPeerEvent(eventType, peerPublicKey, peerEndpoint, allowedIPs, interfaceName, agentID, disconnectReason)
		return
	}

	// Fallback to synchronous write if batcher not available
	peerID := g.getPeerIDFromDatabase(peerPublicKey, interfaceName, agentID)
	eventID := fmt.Sprintf("%s_%s_%d", eventType, interfaceName, time.Now().UnixNano())
	err := g.insertPeerActivityEvent(eventID, peerID, peerPublicKey, peerEndpoint, allowedIPs,
		agentID, interfaceName, eventType, lastHandshake, disconnectReason)

	if err != nil {
		logger.Info("[PEER-DEBOUNCE] Failed to write stabilized PEER_%s event: %v", eventType, err)
		return
	}

	// Also write to wireguard_peer_events audit table
	go g.storeWireGuardPeerEvent(eventType, peerPublicKey, peerEndpoint, allowedIPs, interfaceName, agentID, disconnectReason)

	logger.Info("[PEER-DEBOUNCE] Stored stabilized PEER_%s event | interface=%s, peer=%s", eventType, interfaceName, peerPublicKey[:8])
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
		logger.Debug("gateway: Suppressed PEER_disconnected event for %s (no connection in last 24h)", peerPublicKey[:8])
		return true
	}

	return false
}

// peerConnectedRecently checks if peer had connection event in last 24 hours
func (g *Gateway) peerConnectedRecently(peerPublicKey, interfaceName string) bool {
	var lastConnected time.Time
	err := g.dbManager.GetDB().QueryRowContext(context.Background(), `
		SELECT MAX(event_timestamp) FROM peer_activity_events
		WHERE peer_public_key = $1 AND interface_name = $2
		  AND event_type = 'connected' AND event_timestamp > NOW() - INTERVAL '24 hours'
	`, peerPublicKey, interfaceName).Scan(&lastConnected)
	return err == nil
}

// getPeerIDFromDatabase retrieves peer ID from database or returns fallback
func (g *Gateway) getPeerIDFromDatabase(peerPublicKey, interfaceName, agentID string) string {
	var peerID string
	err := g.dbManager.GetDB().QueryRowContext(context.Background(), `
		SELECT p.id FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.public_key = $1 AND i.interface_name = $2 AND i.agent_id = $3 LIMIT 1
	`, peerPublicKey, interfaceName, agentID).Scan(&peerID)

	if err != nil {
		peerID = fmt.Sprintf("unknown_%s", peerPublicKey[:8])
		logger.Warning("Peer %s not found in database", peerPublicKey[:8])
	}
	return peerID
}

// insertPeerActivityEvent inserts peer activity event into database
func (g *Gateway) insertPeerActivityEvent(
	eventID, peerID, peerPublicKey, peerEndpoint, allowedIPs, agentID, interfaceName, eventType string,
	lastHandshake *time.Time, disconnectReason string,
) error {
	// Insert event into peer_activity_events
	_, err := g.dbManager.GetDB().ExecContext(context.Background(), `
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
	_, err = g.dbManager.GetDB().ExecContext(context.Background(), `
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
		logger.Warning("Failed to upsert peer connection state: %v", err)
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
	// Get peer_name, peer_type, and interface_role from database if available
	var peerName string
	var peerType string
	var interfaceRole string
	err := g.dbManager.GetDB().QueryRowContext(context.Background(), `
		SELECT p.peer_name, COALESCE(p.peer_type, 'other'), i.interface_role
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.public_key = $1
		LIMIT 1
	`, peerPublicKey).Scan(&peerName, &peerType, &interfaceRole)

	if err != nil {
		// Peer not found or no name set, use defaults
		peerName = ""
		peerType = "other"
		interfaceRole = "standard"
	}

	updateMessage := map[string]interface{}{
		"type": "peer_activity_update",
		"data": map[string]interface{}{
			"event_type":     eventType,
			"peer_key":       peerPublicKey, // Public key is safe to transmit (WSS encrypted)
			"peer_name":      peerName,
			"peer_type":      peerType, // Device type for frontend icon selection
			"peer_endpoint":  peerEndpoint,
			"interface_name": interfaceName,
			"interface_role": interfaceRole, // Add interface role for frontend display logic
			"agent_id":       agentID,
			"timestamp":      time.Now().Unix(),
		},
	}

	// Use existing broadcast mechanism to send to frontend clients
	g.BroadcastToFrontendClients(updateMessage)
	logger.Debug("gateway: Broadcast peer_%s event to frontend clients | interface=%s, role=%s, type=%s", eventType, interfaceName, interfaceRole, peerType)
}

// isInStartupGracePeriod checks if the gateway is still in the startup grace period
// During this period, peer connect/disconnect events are not broadcast to prevent
// flooding the frontend with events for peers that were already connected before restart
func (g *Gateway) isInStartupGracePeriod() bool {
	return time.Since(g.startupTime) < g.startupGracePeriod
}

// handlePeerStateChangeWithDebounce implements debounce logic for peer connect/disconnect events
// Events are only stored to DB and broadcast after:
// 1. The startup grace period (60s) has passed
// 2. The new state has remained stable for 30 seconds
// 3. The state is actually different from the DB-stored state
func (g *Gateway) handlePeerStateChangeWithDebounce(
	peerPublicKey string,
	peerEndpoint string,
	allowedIPs string,
	interfaceName string,
	agentID string,
	disconnectReason string,
	lastHandshake *time.Time,
	newState bool,
) {
	// During startup grace period, suppress all peer state events (both DB and broadcast)
	if g.isInStartupGracePeriod() {
		logger.Info("[PEER-DEBOUNCE] Startup grace period active, suppressing peer event for %s", peerPublicKey[:8])
		return
	}

	// Get the current DB state to check if this is actually a state change
	var dbIsConnected bool
	err := g.dbManager.GetDB().QueryRowContext(context.Background(), `
		SELECT is_connected FROM peer_connection_state
		WHERE peer_public_key = $1 AND interface_name = $2
	`, peerPublicKey, interfaceName).Scan(&dbIsConnected)

	if err != nil {
		// No existing state in DB - this is the first time we're seeing this peer
		// Still apply debounce to prevent rapid fire on new peers
		dbIsConnected = !newState // Assume opposite state to trigger change
	}

	// If state hasn't changed from DB, no need to do anything
	if dbIsConnected == newState {
		return
	}

	// Create unique key for this peer
	peerKey := fmt.Sprintf("%s_%s", peerPublicKey, interfaceName)

	g.peerStateChangeMutex.Lock()
	defer g.peerStateChangeMutex.Unlock()

	// Check if there's already a pending change for this peer
	if pending, exists := g.pendingPeerStateChanges[peerKey]; exists {
		// Cancel the existing timer
		if pending.StabilizeTimer != nil {
			pending.StabilizeTimer.Stop()
		}

		// Check if the state reverted back to the original
		if newState == pending.OldState {
			// State reverted - this was a flap, cancel the pending notification
			delete(g.pendingPeerStateChanges, peerKey)
			logger.Info("[PEER-DEBOUNCE] Flap detected for %s: %v -> %v -> %v (suppressed)",
				peerPublicKey[:8], pending.OldState, pending.NewState, newState)
			return
		}

		// State changed again - update the pending change
		logger.Info("[PEER-DEBOUNCE] State change updated for %s: %v -> %v",
			peerPublicKey[:8], pending.OldState, newState)
		pending.NewState = newState
		pending.PeerEndpoint = peerEndpoint
		pending.AllowedIPs = allowedIPs
		pending.DisconnectReason = disconnectReason
		pending.LastHandshake = lastHandshake
		pending.DetectedAt = time.Now()
	} else {
		// Get peer metadata from database
		var peerName, peerType, interfaceRole string
		metaErr := g.dbManager.GetDB().QueryRowContext(context.Background(), `
			SELECT COALESCE(p.peer_name, ''), COALESCE(p.peer_type, 'other'), COALESCE(i.interface_role, 'standard')
			FROM wireguard_peers p
			JOIN wireguard_interfaces i ON p.interface_id = i.id
			WHERE p.public_key = $1
			LIMIT 1
		`, peerPublicKey).Scan(&peerName, &peerType, &interfaceRole)

		if metaErr != nil {
			peerName = ""
			peerType = "other"
			interfaceRole = "standard"
		}

		// New pending change - store all data needed for DB write after stabilization
		g.pendingPeerStateChanges[peerKey] = &PendingPeerStateChange{
			PeerPublicKey:    peerPublicKey,
			PeerName:         peerName,
			PeerType:         peerType,
			InterfaceName:    interfaceName,
			InterfaceRole:    interfaceRole,
			AgentID:          agentID,
			PeerEndpoint:     peerEndpoint,
			OldState:         dbIsConnected,
			NewState:         newState,
			DetectedAt:       time.Now(),
			AllowedIPs:       allowedIPs,
			DisconnectReason: disconnectReason,
			LastHandshake:    lastHandshake,
		}

		stateStr := "disconnected"
		if newState {
			stateStr = "connected"
		}
		logger.Info("[PEER-DEBOUNCE] State change pending for %s: %s (will store+broadcast in %v if stable)",
			peerPublicKey[:8], stateStr, PeerStateStabilizationDuration)
	}

	// Start/restart the stabilization timer
	pending := g.pendingPeerStateChanges[peerKey]
	pending.StabilizeTimer = time.AfterFunc(PeerStateStabilizationDuration, func() {
		g.broadcastStabilizedPeerStateChange(peerKey)
	})
}

// broadcastStabilizedPeerStateChange stores to DB and broadcasts a peer state change after stabilization period
func (g *Gateway) broadcastStabilizedPeerStateChange(peerKey string) {
	g.peerStateChangeMutex.Lock()
	pending, exists := g.pendingPeerStateChanges[peerKey]
	if !exists {
		g.peerStateChangeMutex.Unlock()
		return
	}

	// Copy ALL values before deleting from map (including DB write fields)
	peerPublicKey := pending.PeerPublicKey
	peerName := pending.PeerName
	peerType := pending.PeerType
	peerEndpoint := pending.PeerEndpoint
	interfaceName := pending.InterfaceName
	interfaceRole := pending.InterfaceRole
	agentID := pending.AgentID
	newState := pending.NewState
	allowedIPs := pending.AllowedIPs
	disconnectReason := pending.DisconnectReason
	lastHandshake := pending.LastHandshake

	// Remove from pending
	delete(g.pendingPeerStateChanges, peerKey)
	g.peerStateChangeMutex.Unlock()

	// Determine event type
	eventType := "disconnected"
	if newState {
		eventType = "connected"
	}

	// Log stabilization
	logger.Info("[PEER-DEBOUNCE] State STABILIZED for %s: %s (storing+broadcasting after %v)",
		peerPublicKey[:8], eventType, PeerStateStabilizationDuration)

	// FIRST: Write the stabilized event to database
	g.writeStabilizedPeerEventToDB(eventType, peerPublicKey, peerEndpoint, allowedIPs,
		interfaceName, agentID, disconnectReason, lastHandshake)

	// THEN: Broadcast to frontend via WebSocket
	updateMessage := map[string]interface{}{
		"type": "peer_activity_update",
		"data": map[string]interface{}{
			"event_type":     eventType,
			"peer_key":       peerPublicKey,
			"peer_name":      peerName,
			"peer_type":      peerType,
			"peer_endpoint":  peerEndpoint,
			"interface_name": interfaceName,
			"interface_role": interfaceRole,
			"agent_id":       agentID,
			"timestamp":      time.Now().Unix(),
		},
	}

	g.BroadcastToFrontendClients(updateMessage)
	logger.Info("[BROADCAST] Peer %s event: %s | interface=%s, role=%s",
		eventType, peerPublicKey[:8], interfaceName, interfaceRole)
}

// storeWireGuardPeerEvent stores an event in the wireguard_peer_events audit table
func (g *Gateway) storeWireGuardPeerEvent(eventType, peerPublicKey, peerEndpoint, allowedIPs, interfaceName, agentID, disconnectReason string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// Look up peer_id, interface_id, and peer_name from DB
	var peerID, interfaceID *int
	var peerName *string
	err := db.QueryRowContext(ctx, `
		SELECT p.id, p.interface_id, p.peer_name
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.public_key = $1 AND i.interface_name = $2 AND i.agent_id = $3
		LIMIT 1
	`, peerPublicKey, interfaceName, agentID).Scan(&peerID, &interfaceID, &peerName)
	if err != nil {
		// Peer may not exist in DB yet; store event without FK references
		logger.Debug("WireGuard peer lookup for event audit: %v (storing without FK)", err)
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO wireguard_peer_events (
			peer_id, interface_id, interface_name, agent_id,
			peer_name, public_key, event_type,
			endpoint_ip, allowed_ips,
			disconnect_reason, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW())
	`, peerID, interfaceID, interfaceName, agentID,
		peerName, peerPublicKey, eventType,
		peerEndpoint, allowedIPs,
		disconnectReason)

	if err != nil {
		logger.Warning("Failed to store wireguard_peer_events: %v", err)
	}
}
