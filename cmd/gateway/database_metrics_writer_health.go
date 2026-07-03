package main

import (
	"context"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// updateOverlayPeerStatus updates the connection status of an overlay peer based on namespace interface metrics
// Interface names from namespaces are tagged as "interfaceName@ns-{peer_name}" by the agent
// Also writes to peer_traffic_metrics for historical analytics (Peer Comparison Statistics)
func (dmw *DatabaseMetricsWriter) updateOverlayPeerStatus(interfaceName string, peerData map[string]interface{}, timestamp time.Time) {
	// Check if this is a namespace-tagged interface (format: AT-VIE-001@ns-AT-VIE-001)
	if !strings.Contains(interfaceName, "@ns-") {
		return // Not a namespace interface
	}

	// Extract peer name from namespace tag
	// Format: "AT-VIE-001@ns-AT-VIE-001" -> peer_name = "AT-VIE-001"
	parts := strings.SplitN(interfaceName, "@ns-", 2)
	if len(parts) != 2 || parts[1] == "" {
		return
	}
	peerName := parts[0] // Extract the interface name before "@ns-"

	// Get peer public key
	peerPublicKey := services.GetDBStringValue(peerData, "peer_public_key", "")

	// Extract traffic data for peer_traffic_metrics
	rxBytes := services.GetDBInt64Value(peerData, "bytes_received", 0)
	txBytes := services.GetDBInt64Value(peerData, "bytes_sent", 0)
	connectedIP := services.GetDBStringValue(peerData, "peer_endpoint", "")

	// Calculate connection status from handshake
	// NOTE: health_status is managed by DirectHealthChecker (REAL namespace ping tests)
	var isConnected bool
	var lastHandshake *time.Time
	var latencyMs *float64

	// Try to get last_handshake as time.Time first (from cache-based metrics)
	if lh, ok := peerData["last_handshake"].(time.Time); ok && !lh.IsZero() {
		lastHandshake = &lh
		// Connected if handshake within 3 minutes (180 seconds)
		secondsAgo := int(time.Since(lh).Seconds())
		isConnected = secondsAgo < 180
	} else if handshakeAgo := services.GetDBStringValue(peerData, "handshake_ago", ""); handshakeAgo != "" && handshakeAgo != "never" {
		// Fallback: parse handshake_ago string
		handshakeSecondsAgo := services.ParseHandshakeSecondsAgo(handshakeAgo)
		if handshakeSecondsAgo > 0 {
			lastHandshake = calculateLastHandshakeTimestamp(timestamp, handshakeSecondsAgo)
			isConnected = handshakeSecondsAgo < 180
		}
	}

	// Prefer the agent's reported connection state (RX-counter-first with
	// hysteresis; see the agent's peer_connection_tracker.go) over the bare
	// handshake-age recompute above, which flaps.
	if isActive, ok := peerData["is_active"].(bool); ok {
		isConnected = isActive
	}

	// Get latency if available (for analytics only, not health determination)
	if latencyRaw, ok := peerData["latency_ms"]; ok {
		if lat, ok := latencyRaw.(float64); ok && lat > 0 {
			latencyMs = &lat
		}
	}

	// Update the overlay peer in wireguard_peers table by peer_name
	// peer_name matches the namespace suffix (ns-{peer_name})
	// NOTE: is_connected and health_status are NOT updated here - DirectHealthChecker is the
	// sole source of truth for overlay peer connection/health status (performs REAL namespace
	// handshake checks and ping tests). We only update traffic data and latency here.
	query := `
		UPDATE wireguard_peers
		SET last_handshake = COALESCE($1, last_handshake),
		    last_health_check = $2,
		    latency_ms = COALESCE($3, latency_ms)
		WHERE peer_name = $4
		  AND network_namespace IS NOT NULL
	`

	result, err := dmw.connectionPool.GetDB().ExecContext(context.Background(), query, lastHandshake, timestamp, latencyMs, peerName)
	if err != nil {
		logger.Warning("Failed to update overlay peer status for %s: %v", peerName, err)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		// NOTE: is_connected and health_status are managed by DirectHealthChecker, not here
		// We only update traffic data and latency metrics
		logger.Info("[OVERLAY] Updated peer %s traffic metrics (connection status managed by DirectHealthChecker)", peerName)
	}

	// Write to peer_traffic_metrics for historical analytics (Peer Comparison Statistics)
	// This is essential for the Peer Analytics tab to show overlay/namespace peer data
	if peerPublicKey != "" {
		// Use parent interface name (wgVPNProviders1) for consistency with peer analytics queries
		// The peer analytics looks up peers by their interface_id which is linked to wgVPNProviders1
		parentInterface := dmw.getOverlayParentInterface(peerName)
		if parentInterface == "" {
			parentInterface = interfaceName // Fallback to namespace interface name
		}

		trafficQuery := `
			INSERT INTO peer_traffic_metrics (
				agent_id, interface_name, peer_public_key, timestamp,
				rx_bytes, tx_bytes, connected_ip, last_handshake, is_connected
			) VALUES (
				(SELECT agent_id FROM wireguard_interfaces WHERE interface_name = $1 LIMIT 1),
				$1, $2, $3, $4, $5, $6, $7, $8
			)
		`

		var connectedIPParam interface{}
		if connectedIP != "" && connectedIP != "(none)" {
			// Extract IP only (remove port) - inet type doesn't accept IP:Port format
			if idx := strings.LastIndex(connectedIP, ":"); idx > 0 {
				connectedIPParam = connectedIP[:idx]
			} else {
				connectedIPParam = connectedIP
			}
		}

		_, trafficErr := dmw.connectionPool.GetDB().ExecContext(context.Background(),
			trafficQuery,
			parentInterface,
			peerPublicKey,
			timestamp,
			rxBytes,
			txBytes,
			connectedIPParam,
			lastHandshake,
			isConnected,
		)
		if trafficErr != nil {
			logger.Warning("Failed to store overlay peer traffic metrics for %s: %v", peerName, trafficErr)
		}
	}
}

// getOverlayParentInterface returns the parent interface name for an overlay peer
// Looks up the interface_name from wireguard_interfaces where the peer belongs
func (dmw *DatabaseMetricsWriter) getOverlayParentInterface(peerName string) string {
	var parentInterface string
	err := dmw.connectionPool.GetDB().QueryRowContext(context.Background(), `
		SELECT wi.interface_name
		FROM wireguard_peers wp
		JOIN wireguard_interfaces wi ON wp.interface_id = wi.id
		WHERE wp.peer_name = $1
		  AND wp.network_namespace IS NOT NULL
		LIMIT 1
	`, peerName).Scan(&parentInterface)
	if err != nil {
		return ""
	}
	return parentInterface
}

// handleHealthChangeWithDebounce implements debounce logic for health status changes
// A health change is only broadcast after the new status remains stable for 30 seconds
// This prevents "flapping" notifications when a peer rapidly switches between healthy/unhealthy
func (dmw *DatabaseMetricsWriter) handleHealthChangeWithDebounce(
	peerName string,
	peerID int,
	oldStatus string,
	newStatus string,
	latencyMs float64,
	timestamp time.Time,
) {
	dmw.healthChangeMutex.Lock()
	defer dmw.healthChangeMutex.Unlock()

	// Check if there's already a pending change for this peer
	if pending, exists := dmw.pendingHealthChanges[peerName]; exists {
		// Cancel the existing timer
		if pending.StabilizeTimer != nil {
			pending.StabilizeTimer.Stop()
		}

		// Check if the status reverted back to the original
		if newStatus == pending.OldStatus {
			// Status reverted - this was a flap, cancel the pending notification
			delete(dmw.pendingHealthChanges, peerName)
			logger.Info("[OVERLAY] Health flap detected for %s: %s -> %s -> %s (suppressed)",
				peerName, pending.OldStatus, pending.NewStatus, newStatus)
			return
		}

		// Status changed to something different - update the pending change
		logger.Info("[OVERLAY] Health change updated for %s: %s -> %s (was pending %s -> %s)",
			peerName, pending.OldStatus, newStatus, pending.OldStatus, pending.NewStatus)
		pending.NewStatus = newStatus
		pending.LatencyMs = latencyMs
		pending.DetectedAt = timestamp
	} else {
		// New pending change
		dmw.pendingHealthChanges[peerName] = &PendingHealthChange{
			OldStatus:  oldStatus,
			NewStatus:  newStatus,
			LatencyMs:  latencyMs,
			DetectedAt: timestamp,
			PeerID:     peerID,
		}
		logger.Info("[OVERLAY] Health change pending for %s: %s -> %s (will broadcast in %v if stable)",
			peerName, oldStatus, newStatus, HealthChangeStabilizationDuration)
	}

	// Start/restart the stabilization timer
	pending := dmw.pendingHealthChanges[peerName]
	pending.StabilizeTimer = time.AfterFunc(HealthChangeStabilizationDuration, func() {
		dmw.broadcastStabilizedHealthChange(peerName)
	})
}

// broadcastStabilizedHealthChange broadcasts a health change after stabilization period
func (dmw *DatabaseMetricsWriter) broadcastStabilizedHealthChange(peerName string) {
	dmw.healthChangeMutex.Lock()
	pending, exists := dmw.pendingHealthChanges[peerName]
	if !exists {
		dmw.healthChangeMutex.Unlock()
		return
	}

	// Copy values before deleting from map
	event := ExitHealthChangeEvent{
		PeerName:  peerName,
		PeerID:    pending.PeerID,
		OldStatus: pending.OldStatus,
		NewStatus: pending.NewStatus,
		LatencyMs: pending.LatencyMs,
		Timestamp: time.Now(), // Use current time for the broadcast
	}

	// Remove from pending
	delete(dmw.pendingHealthChanges, peerName)
	dmw.healthChangeMutex.Unlock()

	// Broadcast the stabilized health change
	logger.Info("[OVERLAY] Health status STABILIZED for %s: %s -> %s (broadcasting after %v)",
		peerName, event.OldStatus, event.NewStatus, HealthChangeStabilizationDuration)

	// Log health change to overlay_endpoint_history table
	if dmw.connectionPool != nil {
		db := dmw.connectionPool.GetDB()
		if db != nil {
			// Extract country code from peer name (first 2 characters, e.g., "JP-OSA-MV-001" -> "JP")
			var exitCountry *string
			if len(event.PeerName) >= 2 {
				countryCode := event.PeerName[:2]
				// Validate it looks like a country code (2 uppercase letters)
				if countryCode[0] >= 'A' && countryCode[0] <= 'Z' && countryCode[1] >= 'A' && countryCode[1] <= 'Z' {
					exitCountry = &countryCode
				}
			}
			_, insertErr := db.ExecContext(context.Background(), `
				INSERT INTO overlay_endpoint_history
				(event_type, peer_id, peer_name, old_status, new_status, latency_ms, trigger_reason, exit_country)
				VALUES ('health_change', $1, $2, $3, $4, $5, 'health_check_stabilized', $6)
			`, event.PeerID, event.PeerName, event.OldStatus, event.NewStatus, event.LatencyMs, exitCountry)
			if insertErr != nil {
				logger.Info("[OVERLAY] Failed to log health change to history: %v", insertErr)
			} else {
				logger.Info("[OVERLAY] Logged health change to history: %s %s -> %s", event.PeerName, event.OldStatus, event.NewStatus)
			}
		}
	}

	if dmw.onExitHealthChange != nil {
		dmw.onExitHealthChange(event)
	}
}
