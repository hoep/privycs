package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

// ActivityEvent represents a consolidated activity event (peer or interface)
type ActivityEvent struct {
	ID            string    `json:"id"`
	Type          string    `json:"type"`           // "peer" or "interface" or "system"
	EventType     string    `json:"event_type"`     // "connected", "disconnected", "start", "stop", etc.
	InterfaceName string    `json:"interface_name"` // Always present
	AgentID       string    `json:"agent_id"`       // Always present
	Timestamp     time.Time `json:"timestamp"`
	// Peer specific fields
	PeerKey          string `json:"peer_key,omitempty"`
	PeerName         string `json:"peer_name,omitempty"`
	PeerType         string `json:"peer_type,omitempty"`
	PeerEndpoint     string `json:"peer_endpoint,omitempty"`
	DisconnectReason string `json:"disconnect_reason,omitempty"`
	// Interface specific fields
	TriggeredBy string `json:"triggered_by,omitempty"`
	Success     bool   `json:"success,omitempty"`
	// System activity specific fields
	ActorUsername string `json:"actor_username,omitempty"`
	TargetName    string `json:"target_name,omitempty"`
	Severity      string `json:"severity,omitempty"`
}

// HandleGetActivity returns consolidated activity events from peer_activity_events and interface_control_events
func (g *Gateway) HandleGetActivity(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	timeRange := r.URL.Query().Get("range") // "1h", "24h", "7d", "all"
	limitStr := r.URL.Query().Get("limit")

	limit := 50 // default
	if limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err == nil {
			limit = parsed
		}
	}

	// Calculate time filter
	var timeFilter string
	switch timeRange {
	case "1h":
		timeFilter = "NOW() - INTERVAL '1 hour'"
	case "24h":
		timeFilter = "NOW() - INTERVAL '24 hours'"
	case "7d":
		timeFilter = "NOW() - INTERVAL '7 days'"
	default:
		// No time filter for "all"
		timeFilter = "'1970-01-01'" // Unix epoch
	}

	// Query combined events from peer, interface, and system activity tables
	query := `
		SELECT
			'interface' as type,
			event_id,
			event_type,
			interface_name,
			agent_id,
			event_timestamp,
			'' as peer_key,
			'' as peer_name,
			'other' as peer_type,
			'' as peer_endpoint,
			'' as disconnect_reason,
			triggered_by,
			success,
			'' as actor_username,
			'' as target_name,
			'info' as severity
		FROM interface_control_events
		WHERE event_timestamp >= ` + timeFilter + `

		UNION ALL

		SELECT
			'peer' as type,
			pae.event_id,
			pae.event_type,
			pae.interface_name,
			pae.server_id as agent_id,
			pae.event_timestamp,
			pae.peer_public_key as peer_key,
			COALESCE(wp.peer_name, '') as peer_name,
			COALESCE(wp.peer_type, 'other') as peer_type,
			pae.peer_endpoint,
			pae.disconnect_reason,
			'' as triggered_by,
			true as success,
			'' as actor_username,
			'' as target_name,
			'info' as severity
		FROM peer_activity_events pae
		LEFT JOIN wireguard_peers wp ON pae.peer_public_key = wp.public_key
		WHERE pae.event_timestamp >= ` + timeFilter + `

		UNION ALL

		SELECT
			'system' as type,
			event_id,
			event_type,
			COALESCE(target_name, '') as interface_name,
			COALESCE(actor_id, '') as agent_id,
			event_timestamp,
			'' as peer_key,
			'' as peer_name,
			'other' as peer_type,
			'' as peer_endpoint,
			COALESCE(error_message, '') as disconnect_reason,
			COALESCE(actor_type, '') as triggered_by,
			success,
			COALESCE(actor_username, '') as actor_username,
			COALESCE(target_name, '') as target_name,
			COALESCE(severity, 'info') as severity
		FROM system_activity_events
		WHERE event_timestamp >= ` + timeFilter + `

		ORDER BY event_timestamp DESC
		LIMIT $1
	`

	rows, err := g.dbManager.GetDB().Query(query, limit)
	if err != nil {
		http.Error(w, "Failed to query activity events", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	events := []ActivityEvent{}

	for rows.Next() {
		var evt ActivityEvent
		var eventType, triggeredBy, peerKey, peerName, peerType, peerEndpoint, disconnectReason string
		var actorUsername, targetName, severity string
		var success bool

		err := rows.Scan(
			&evt.Type,
			&evt.ID,
			&eventType,
			&evt.InterfaceName,
			&evt.AgentID,
			&evt.Timestamp,
			&peerKey,
			&peerName,
			&peerType,
			&peerEndpoint,
			&disconnectReason,
			&triggeredBy,
			&success,
			&actorUsername,
			&targetName,
			&severity,
		)
		if err != nil {
			continue
		}

		evt.EventType = eventType

		// Set type-specific fields
		if evt.Type == "peer" {
			evt.PeerKey = peerKey
			evt.PeerName = peerName
			evt.PeerType = peerType
			evt.PeerEndpoint = peerEndpoint
			evt.DisconnectReason = disconnectReason
		} else if evt.Type == "interface" {
			evt.TriggeredBy = triggeredBy
			evt.Success = success
		} else if evt.Type == "system" {
			evt.ActorUsername = actorUsername
			evt.TargetName = targetName
			evt.Severity = severity
			evt.Success = success
		}

		events = append(events, evt)
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"count":  len(events),
		"range":  timeRange,
		"events": events,
	})
}
