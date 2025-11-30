package main

import (
	"context"
	"encoding/json"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// handleSystemActivityEvent processes system activity events from agents
// Events include: openvpn_started, openvpn_stopped, openvpn_restarted, openvpn_autostart_changed
func (g *Gateway) handleSystemActivityEvent(agent *AgentConnection, msg GatewayMessage) {
	// Extract event data
	eventID, _ := msg.Data["event_id"].(string)
	eventType, _ := msg.Data["event_type"].(string)
	eventCategory, _ := msg.Data["event_category"].(string)
	eventTimestampStr, _ := msg.Data["event_timestamp"].(string)
	actorType, _ := msg.Data["actor_type"].(string)
	actorID, _ := msg.Data["actor_id"].(string)
	targetType, _ := msg.Data["target_type"].(string)
	targetID, _ := msg.Data["target_id"].(string)
	targetName, _ := msg.Data["target_name"].(string)
	severity, _ := msg.Data["severity"].(string)
	success, _ := msg.Data["success"].(bool)

	// Parse timestamp
	eventTimestamp, err := time.Parse(time.RFC3339, eventTimestampStr)
	if err != nil {
		logger.Error("Failed to parse event timestamp: %v", err)
		eventTimestamp = time.Now()
	}

	// Extract metadata
	var metadataJSON []byte
	if metadata, ok := msg.Data["metadata"].(map[string]interface{}); ok {
		metadataJSON, _ = json.Marshal(metadata)
	}

	logger.Info("Storing system activity event: %s/%s for %s", eventCategory, eventType, targetName)

	// Store in database
	ctx := context.Background()
	db := g.dbManager.GetDB()

	query := `
		INSERT INTO system_activity_events (
			event_id, event_type, event_category, event_timestamp,
			actor_type, actor_id, target_type, target_id, target_name,
			severity, success, metadata, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NOW()
		)
		ON CONFLICT (event_id) DO NOTHING
	`

	_, err = db.ExecContext(ctx, query,
		eventID, eventType, eventCategory, eventTimestamp,
		actorType, actorID, targetType, targetID, targetName,
		severity, success, metadataJSON,
	)

	if err != nil {
		logger.Error("Failed to store system activity event: %v", err)
		return
	}

	logger.Debug("Successfully stored system activity event: %s", eventID)

	// Create SystemActivityEvent object for broadcasting
	var metadata map[string]interface{}
	if metadataJSON != nil {
		_ = json.Unmarshal(metadataJSON, &metadata)
	}

	event := &SystemActivityEvent{
		EventID:        eventID,
		EventType:      eventType,
		EventCategory:  eventCategory,
		EventTimestamp: eventTimestamp,
		ActorType:      actorType,
		ActorID:        actorID,
		TargetType:     targetType,
		TargetID:       targetID,
		TargetName:     targetName,
		Severity:       severity,
		Success:        success,
		Metadata:       metadata,
	}

	// Broadcast event to connected WebSocket clients using existing function
	g.broadcastSystemActivityEvent(event)
}
