package main

import (
	"log"
	"time"
)

// ============================================================================
// BACKGROUND TASKS AND WEBSOCKET BROADCASTS
// ============================================================================
// This file contains background tasks and WebSocket broadcast functions
// for real-time frontend updates about CrowdSec events

// ExpireDecisionsPeriodically runs periodically to expire old decisions
func (g *Gateway) ExpireDecisionsPeriodically() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// Get decisions that will be expired (before expiring them)
			repo := NewCrowdSecRepository(g.dbManager.GetDB)
			expiredDecisions, err := repo.GetExpiredDecisions()
			if err != nil {
				log.Printf("ERROR: Failed to get expired decisions: %v", err)
			}

			// Expire the decisions
			if err := repo.ExpireDecisions(); err != nil {
				log.Printf("ERROR: Failed to expire CrowdSec decisions: %v", err)
			} else {
				log.Printf("DEBUG: CrowdSec decisions expiration check completed")

				// Broadcast expired bans to frontend clients
				if expiredDecisions != nil && len(expiredDecisions) > 0 {
					for _, decision := range expiredDecisions {
						g.broadcastSecurityBanExpired(&decision)
					}
					log.Printf("[INFO] Broadcast %d expired ban(s) to frontend clients", len(expiredDecisions))

					// Update total active bans count for Security badge
					g.broadcastActiveBansCount()
				}
			}
		}
	}
}

// broadcastSecurityBanCreated broadcasts new ban creation to frontend clients
func (g *Gateway) broadcastSecurityBanCreated(decision *CrowdSecDecision) {
	// Get scenario description (short)
	scenarioDesc := "security violation"
	if decision.Scenario != nil && *decision.Scenario != "" {
		scenarioDesc = *decision.Scenario
	}

	// Log to system_activity_events table for persistence
	activityEvent := &SystemActivityEvent{
		EventType:      "security_ban_created",
		EventCategory:  "security",
		EventTimestamp: time.Now(),
		ActorType:      "agent",
		ActorID:        decision.AgentID,
		TargetType:     "ip_address",
		TargetID:       decision.IPAddress.String(),
		TargetName:     decision.IPAddress.String(),
		Severity:       "warning",
		Success:        true,
		Metadata: map[string]interface{}{
			"ip_address":    decision.IPAddress.String(),
			"scenario":      scenarioDesc,
			"decision_type": decision.DecisionType,
			"origin":        decision.Origin,
		},
	}
	if err := g.LogSystemEvent(activityEvent); err != nil {
		log.Printf("[ERROR] Failed to log security ban created event: %v", err)
	}

	// Create broadcast message for Live Activity (real-time)
	message := map[string]interface{}{
		"type": "security_ban_created",
		"data": map[string]interface{}{
			"ip_address":    decision.IPAddress.String(),
			"agent_id":      decision.AgentID,
			"scenario":      scenarioDesc,
			"decision_type": decision.DecisionType,
			"origin":        decision.Origin,
			"timestamp":     time.Now().Unix(),
		},
	}

	g.BroadcastToFrontendClients(message)
	log.Printf("[DEBUG] Broadcast security_ban_created: IP %s by %s (%s)", decision.IPAddress, decision.AgentID, scenarioDesc)
}

// broadcastSecurityBanExpired broadcasts ban expiration to frontend clients
func (g *Gateway) broadcastSecurityBanExpired(decision *CrowdSecDecision) {
	// Log to system_activity_events table for persistence
	activityEvent := &SystemActivityEvent{
		EventType:      "security_ban_expired",
		EventCategory:  "security",
		EventTimestamp: time.Now(),
		ActorType:      "system",
		ActorID:        decision.AgentID,
		TargetType:     "ip_address",
		TargetID:       decision.IPAddress.String(),
		TargetName:     decision.IPAddress.String(),
		Severity:       "info",
		Success:        true,
		Metadata: map[string]interface{}{
			"ip_address": decision.IPAddress.String(),
		},
	}
	if err := g.LogSystemEvent(activityEvent); err != nil {
		log.Printf("[ERROR] Failed to log security ban expired event: %v", err)
	}

	// Create broadcast message for Live Activity (real-time)
	message := map[string]interface{}{
		"type": "security_ban_expired",
		"data": map[string]interface{}{
			"ip_address": decision.IPAddress.String(),
			"agent_id":   decision.AgentID,
			"timestamp":  time.Now().Unix(),
		},
	}

	g.BroadcastToFrontendClients(message)
	log.Printf("[DEBUG] Broadcast security_ban_expired: IP %s", decision.IPAddress)
}

// broadcastSecurityAlertCount broadcasts updated alert count to frontend clients
func (g *Gateway) broadcastSecurityAlertCount() {
	// Query alerts from last hour across all agents
	repo := NewCrowdSecRepository(g.dbManager.GetDB)

	// Get all agents
	query := `SELECT agent_id FROM agent_configurations WHERE status = 'active'`
	rows, err := g.dbManager.GetDB().Query(query)
	if err != nil {
		log.Printf("[ERROR] Failed to query agents for alert count: %v", err)
		return
	}
	defer rows.Close()

	totalAlerts := 0
	oneHourAgo := time.Now().Add(-1 * time.Hour)

	for rows.Next() {
		var agentID string
		if err := rows.Scan(&agentID); err != nil {
			continue
		}

		// Get recent alerts for this agent
		alerts, err := repo.GetAlerts(agentID, 100)
		if err != nil {
			continue
		}

		// Count alerts from last hour
		for _, alert := range alerts {
			if alert.CreatedAt.After(oneHourAgo) {
				totalAlerts++
			}
		}
	}

	// Broadcast alert count update
	message := map[string]interface{}{
		"type": "security_alert_count_update",
		"data": map[string]interface{}{
			"count":     totalAlerts,
			"timestamp": time.Now().Unix(),
		},
	}

	g.BroadcastToFrontendClients(message)
	log.Printf("[DEBUG] Broadcast security_alert_count_update: %d alerts in last hour", totalAlerts)
}

// broadcastActiveBansCount broadcasts total active bans count to frontend clients
func (g *Gateway) broadcastActiveBansCount() {
	// Query total active bans across all agents (Manual + CrowdSec)
	// Only count non-expired bans: is_active = true AND (expires_at IS NULL OR expires_at > NOW())
	query := `SELECT COUNT(*) FROM crowdsec_decisions WHERE is_active = true AND (expires_at IS NULL OR expires_at > NOW())`
	var totalBans int
	err := g.dbManager.GetDB().QueryRow(query).Scan(&totalBans)
	if err != nil {
		log.Printf("[ERROR] Failed to query active bans count: %v", err)
		return
	}

	// Broadcast active bans count update
	message := map[string]interface{}{
		"type": "security_ban_count_update",
		"data": map[string]interface{}{
			"count":     totalBans,
			"timestamp": time.Now().Unix(),
		},
	}

	g.BroadcastToFrontendClients(message)
	log.Printf("[DEBUG] Broadcast security_ban_count_update: %d active non-expired bans", totalBans)
}
