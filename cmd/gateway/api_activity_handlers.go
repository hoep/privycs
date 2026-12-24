package main

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/hoep/privycs/pkg/logger"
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
	PeerKey      string `json:"peer_key,omitempty"`
	PeerName     string `json:"peer_name,omitempty"`
	PeerType     string `json:"peer_type,omitempty"`
	PeerEndpoint string `json:"peer_endpoint,omitempty"`
	// Interface specific fields
	TriggeredBy string `json:"triggered_by,omitempty"`
	Success     bool   `json:"success,omitempty"`
	// System activity specific fields
	ActorUsername string `json:"actor_username,omitempty"`
	TargetName    string `json:"target_name,omitempty"`
	Severity      string `json:"severity,omitempty"`
	// Signature is the threat signature for security events
	// (extracted from metadata->>'signature' on the SQL side so the
	// activity feed can render a meaningful headline like "ET DROP
	// Spamhaus..." instead of falling back to a generic message).
	Signature string `json:"signature,omitempty"`
	// Exit-point health-change fields (event_type "exit_health_change"),
	// so persisted health changes render with the same status colouring as
	// the live WebSocket events.
	OldStatus string `json:"old_status,omitempty"`
	NewStatus string `json:"new_status,omitempty"`
}

// HandleGetActivity returns consolidated activity events from peer_activity_events and interface_control_events
func (g *Gateway) HandleGetActivity(w http.ResponseWriter, r *http.Request) {
	timeRange := r.URL.Query().Get("range")
	limit := parseActivityLimit(r.URL.Query().Get("limit"))
	timeFilter := calculateActivityTimeFilter(timeRange)

	logger.Debug("Activity API: range=%s, timeFilter=%s, limit=%d", timeRange, timeFilter, limit)

	events, err := g.queryActivityEvents(r.Context(), timeFilter, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query activity events", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"status": "success",
		"count":  len(events),
		"range":  timeRange,
		"events": events,
	})
}

// parseActivityLimit parses limit parameter or returns default
func parseActivityLimit(limitStr string) int {
	if limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err == nil {
			return parsed
		}
	}
	return 50
}

// calculateActivityTimeFilter converts time range to SQL time filter
func calculateActivityTimeFilter(timeRange string) string {
	switch timeRange {
	case "1h":
		return "NOW() - INTERVAL '1 hour'"
	case "24h":
		return "NOW() - INTERVAL '24 hours'"
	case "7d":
		return "NOW() - INTERVAL '7 days'"
	default:
		return "'1970-01-01'"
	}
}

// queryActivityEvents queries and scans activity events from database
func (g *Gateway) queryActivityEvents(ctx context.Context, timeFilter string, limit int) ([]ActivityEvent, error) {
	query := buildActivityQuery(timeFilter)
	rows, err := g.dbManager.GetDB().QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	return scanActivityEvents(rows)
}

// buildActivityQuery builds SQL query for activity events
func buildActivityQuery(timeFilter string) string {
	return `
		SELECT 'interface' as type, event_id, event_type, interface_name, agent_id, event_timestamp,
			'' as peer_key, '' as peer_name, 'other' as peer_type, '' as peer_endpoint,
			triggered_by, success, '' as actor_username, '' as target_name, 'info' as severity,
			'' as signature, '' as old_status, '' as new_status
		FROM interface_control_events WHERE event_timestamp >= ` + timeFilter + `
		UNION ALL
		SELECT 'peer' as type, pae.event_id, pae.event_type, pae.interface_name, pae.server_id as agent_id, pae.event_timestamp,
			pae.peer_public_key as peer_key, COALESCE(wp.peer_name, '') as peer_name, COALESCE(wp.peer_type, 'other') as peer_type,
			pae.peer_endpoint, '' as triggered_by, true as success,
			'' as actor_username, '' as target_name, 'info' as severity,
			'' as signature, '' as old_status, '' as new_status
		FROM peer_activity_events pae
		LEFT JOIN LATERAL (
			-- a key alone may belong to several peers (twins)
			SELECT p.peer_name, p.peer_type FROM wireguard_peers p JOIN wireguard_interfaces i ON i.id = p.interface_id
			WHERE p.public_key = pae.peer_public_key
			ORDER BY (i.agent_id = pae.server_id AND i.interface_name = pae.interface_name) DESC, i.agent_id = pae.server_id DESC LIMIT 1
		) wp ON TRUE
		WHERE pae.event_timestamp >= ` + timeFilter + `
		UNION ALL
		SELECT 'system' as type, event_id, event_type, COALESCE(target_name, '') as interface_name,
			COALESCE(actor_id, '') as agent_id, event_timestamp, '' as peer_key, '' as peer_name, 'other' as peer_type,
			'' as peer_endpoint, COALESCE(actor_type, '') as triggered_by,
			success, COALESCE(actor_username, '') as actor_username, COALESCE(target_name, '') as target_name,
			COALESCE(severity, 'info') as severity,
			COALESCE(metadata->>'signature', '') as signature, '' as old_status, '' as new_status
		FROM system_activity_events WHERE event_timestamp >= ` + timeFilter + `
			AND event_type != 'suricata_threat_blocked'
		UNION ALL
		SELECT 'peer' as type, 'oeh-' || id::text as event_id, 'exit_health_change' as event_type,
			'' as interface_name, COALESCE(agent_id, '') as agent_id, created_at as event_timestamp,
			'' as peer_key, COALESCE(NULLIF(exit_peer_name, ''), peer_name, '') as peer_name, 'vpn_provider' as peer_type,
			COALESCE(exit_endpoint, '') as peer_endpoint, 'health' as triggered_by, true as success,
			'' as actor_username, COALESCE(NULLIF(exit_peer_name, ''), peer_name, '') as target_name,
			CASE WHEN new_status = 'healthy' THEN 'info' ELSE 'warning' END as severity,
			'' as signature, COALESCE(old_status, '') as old_status, COALESCE(new_status, '') as new_status
		FROM overlay_endpoint_history WHERE event_type = 'health_change' AND created_at >= ` + timeFilter + `
		ORDER BY event_timestamp DESC LIMIT $1`
}

// scanActivityEvents scans database rows into ActivityEvent structs
func scanActivityEvents(rows interface {
	Next() bool
	Scan(...interface{}) error
	Err() error
}) ([]ActivityEvent, error) {
	events := []ActivityEvent{}
	for rows.Next() {
		evt, err := scanActivityRow(rows)
		if err != nil {
			continue
		}
		events = append(events, evt)
	}
	return events, rows.Err()
}

// activityRowFields holds scanned database fields for activity event
type activityRowFields struct {
	eventType, triggeredBy, peerKey, peerName, peerType, peerEndpoint string
	actorUsername, targetName, severity, signature                    string
	oldStatus, newStatus                                              string
	success                                                           bool
}

// scanActivityRow scans single database row into ActivityEvent
func scanActivityRow(rows interface{ Scan(...interface{}) error }) (ActivityEvent, error) {
	var evt ActivityEvent
	var fields activityRowFields

	err := rows.Scan(&evt.Type, &evt.ID, &fields.eventType, &evt.InterfaceName, &evt.AgentID, &evt.Timestamp,
		&fields.peerKey, &fields.peerName, &fields.peerType, &fields.peerEndpoint,
		&fields.triggeredBy, &fields.success, &fields.actorUsername, &fields.targetName, &fields.severity,
		&fields.signature, &fields.oldStatus, &fields.newStatus)

	if err != nil {
		return evt, err
	}

	evt.EventType = fields.eventType
	setActivityEventTypeFields(&evt, &fields)
	return evt, nil
}

// setActivityEventTypeFields sets type-specific fields for activity event
func setActivityEventTypeFields(evt *ActivityEvent, fields *activityRowFields) {
	switch evt.Type {
	case "peer":
		evt.PeerKey = fields.peerKey
		evt.PeerName = fields.peerName
		evt.PeerType = fields.peerType
		evt.PeerEndpoint = fields.peerEndpoint
		// Exit-point health changes (event_type "exit_health_change") carry
		// the old/new status so the card renders the same status colouring.
		evt.OldStatus = fields.oldStatus
		evt.NewStatus = fields.newStatus
		evt.Severity = fields.severity
	case "interface":
		evt.TriggeredBy = fields.triggeredBy
		evt.Success = fields.success
	case "system":
		evt.ActorUsername = fields.actorUsername
		evt.TargetName = fields.targetName
		evt.Severity = fields.severity
		evt.Success = fields.success
		evt.Signature = fields.signature
	}
}
