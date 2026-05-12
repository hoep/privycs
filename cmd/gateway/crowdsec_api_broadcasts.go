package main

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// alertCountBroadcastDirty is set when any subsystem requests an alert-count
// broadcast. A single worker goroutine (StartAlertCountBroadcastWorker) drains
// it at most once per second, so a burst of Suricata events (~17/s in load
// tests) collapses into a single coalesced broadcast + count query.
var alertCountBroadcastDirty atomic.Bool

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
			expiredDecisions, err := repo.GetExpiredDecisions(context.Background())
			if err != nil {
				logger.Error("Failed to get expired decisions: %v", err)
			}

			// Expire the decisions
			if err := repo.ExpireDecisions(context.Background()); err != nil {
				logger.Error("Failed to expire CrowdSec decisions: %v", err)
			} else {
				logger.Debug("CrowdSec decisions expiration check completed")

				// Broadcast expired bans to frontend clients
				if expiredDecisions != nil && len(expiredDecisions) > 0 {
					for _, decision := range expiredDecisions {
						g.broadcastSecurityBanExpired(&decision)
					}
					logger.Info("Broadcast %d expired ban(s) to frontend clients", len(expiredDecisions))

					// Update total active bans count for Security badge
					g.broadcastActiveBansCount()
				}
			}
		}
	}
}

// broadcastSecurityBanCreated broadcasts new ban creation to frontend clients
func (g *Gateway) broadcastSecurityBanCreated(decision *CrowdSecDecision) {
	ipAddress := decision.IPAddress.String()

	// State-Change-Detection: Check if IP is already banned
	if g.isIPAlreadyBanned(ipAddress) {
		logger.Debug("Suppressed duplicate security_ban_created for IP %s (already banned)", ipAddress)
		return
	}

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
		TargetID:       ipAddress,
		TargetName:     ipAddress,
		Severity:       "warning",
		Success:        true,
		Metadata: map[string]interface{}{
			"ip_address":    ipAddress,
			"scenario":      scenarioDesc,
			"decision_type": decision.DecisionType,
			"origin":        decision.Origin,
		},
	}
	if err := g.LogSystemEvent(activityEvent); err != nil {
		logger.Error("Failed to log security ban created event: %v", err)
		return
	}

	// Create broadcast message for Live Activity (real-time)
	message := map[string]interface{}{
		"type": "security_ban_created",
		"data": map[string]interface{}{
			"ip_address":    ipAddress,
			"agent_id":      decision.AgentID,
			"scenario":      scenarioDesc,
			"decision_type": decision.DecisionType,
			"origin":        decision.Origin,
			"timestamp":     time.Now().Unix(),
		},
	}

	g.BroadcastToFrontendClients(message)
	logger.Debug("Broadcast security_ban_created: IP %s by %s (%s)", ipAddress, decision.AgentID, scenarioDesc)
}

// isIPAlreadyBanned checks if IP has active ban event (last event was ban_created)
func (g *Gateway) isIPAlreadyBanned(ipAddress string) bool {
	var lastEventType string
	err := g.dbManager.GetDB().QueryRowContext(context.Background(), `
		SELECT event_type FROM system_activity_events
		WHERE target_id = $1 AND event_type IN ('security_ban_created', 'security_ban_expired')
		ORDER BY event_timestamp DESC LIMIT 1
	`, ipAddress).Scan(&lastEventType)

	if err != nil {
		return false
	}

	return lastEventType == "security_ban_created"
}

// broadcastSecurityBanExpired broadcasts ban expiration to frontend clients
func (g *Gateway) broadcastSecurityBanExpired(decision *CrowdSecDecision) {
	ipAddress := decision.IPAddress.String()

	// State-Change-Detection: Check if IP was actually banned before expiring
	if !g.wasIPBannedBefore(ipAddress) {
		logger.Debug("Suppressed security_ban_expired for IP %s (was not banned or already expired)", ipAddress)
		return
	}

	// Log to system_activity_events table for persistence
	activityEvent := &SystemActivityEvent{
		EventType:      "security_ban_expired",
		EventCategory:  "security",
		EventTimestamp: time.Now(),
		ActorType:      "system",
		ActorID:        decision.AgentID,
		TargetID:       ipAddress,
		TargetName:     ipAddress,
		Severity:       "info",
		Success:        true,
		Metadata: map[string]interface{}{
			"ip_address": ipAddress,
		},
	}
	if err := g.LogSystemEvent(activityEvent); err != nil {
		logger.Error("Failed to log security ban expired event: %v", err)
		return
	}

	// Create broadcast message for Live Activity (real-time)
	message := map[string]interface{}{
		"type": "security_ban_expired",
		"data": map[string]interface{}{
			"ip_address": ipAddress,
			"agent_id":   decision.AgentID,
			"timestamp":  time.Now().Unix(),
		},
	}

	g.BroadcastToFrontendClients(message)
	logger.Debug("Broadcast security_ban_expired: IP %s", ipAddress)
}

// wasIPBannedBefore checks if IP had previous ban event (last event was ban_created)
func (g *Gateway) wasIPBannedBefore(ipAddress string) bool {
	var lastEventType string
	err := g.dbManager.GetDB().QueryRowContext(context.Background(), `
		SELECT event_type FROM system_activity_events
		WHERE target_id = $1 AND event_type IN ('security_ban_created', 'security_ban_expired')
		ORDER BY event_timestamp DESC LIMIT 1
	`, ipAddress).Scan(&lastEventType)

	if err != nil {
		return false
	}

	return lastEventType == "security_ban_created"
}

// broadcastSecurityAlertCount marks that a count broadcast is needed.
// The actual DB query + WebSocket push happens at most once per second
// in StartAlertCountBroadcastWorker. This is a no-op fast path
// (single atomic store) so caller hot-paths (Suricata events, ban
// create/expire) do not block on DB work.
func (g *Gateway) broadcastSecurityAlertCount() {
	alertCountBroadcastDirty.Store(true)
}

// StartAlertCountBroadcastWorker drains the dirty flag at 1 Hz.
// Launched once as a goroutine from gateway_core.go.
func (g *Gateway) StartAlertCountBroadcastWorker() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if alertCountBroadcastDirty.CompareAndSwap(true, false) {
			g.broadcastSecurityAlertCountNow()
		}
	}
}

// broadcastSecurityAlertCountNow does the actual work: queries alert counts
// across all active agents (CrowdSec + Suricata, last hour) and pushes
// a security_alert_count_update message to all frontend WebSocket clients.
// Only invoked from StartAlertCountBroadcastWorker (rate-limited to 1 Hz).
func (g *Gateway) broadcastSecurityAlertCountNow() {
	// Query alerts from last hour across all agents (CrowdSec + Suricata)
	crowdsecRepo := NewCrowdSecRepository(g.dbManager.GetDB)
	suricataRepo := NewSuricataRepository(g.dbManager.GetDB)

	// Get all agents
	query := `SELECT agent_id FROM agent_configurations WHERE status = 'active'`
	rows, err := g.dbManager.GetDB().QueryContext(context.Background(), query)
	if err != nil {
		logger.Error("Failed to query agents for alert count: %v", err)
		return
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	totalAlerts := 0
	oneHourAgo := time.Now().Add(-1 * time.Hour)

	for rows.Next() {
		var agentID string
		if err := rows.Scan(&agentID); err != nil {
			continue
		}

		// Count CrowdSec alerts from last hour
		crowdsecAlerts, err := crowdsecRepo.GetAlerts(context.Background(), agentID, 0)
		if err != nil {
			logger.Debug("Failed to load CrowdSec alerts for %s: %v", agentID, err)
		} else {
			for _, alert := range crowdsecAlerts {
				if alert.CreatedAt.After(oneHourAgo) {
					totalAlerts++
				}
			}
		}

		// Count Suricata alerts from last hour
		filters := &AlertFilters{
			AgentID:   agentID,
			TimeRange: "1h",
			Limit:     0, // No limit - get all alerts from last hour
			Offset:    0,
		}
		suricataAlerts, err := suricataRepo.GetAlerts(context.Background(), agentID, filters)
		if err != nil {
			logger.Debug("Failed to load Suricata alerts for %s: %v", agentID, err)
		} else {
			totalAlerts += len(suricataAlerts)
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
	logger.Trace("Broadcast security_alert_count_update: %d alerts in last hour", totalAlerts)
}

// broadcastActiveBansCount broadcasts total active bans count to frontend clients
func (g *Gateway) broadcastActiveBansCount() {
	// Query total active bans across all agents (Manual + CrowdSec)
	// Only count non-expired bans: is_active = true AND (expires_at IS NULL OR expires_at > NOW())
	query := `SELECT COUNT(*) FROM crowdsec_decisions WHERE is_active = true AND (expires_at IS NULL OR expires_at > NOW())`
	var totalBans int
	err := g.dbManager.GetDB().QueryRowContext(context.Background(), query).Scan(&totalBans)
	if err != nil {
		logger.Error("Failed to query active bans count: %v", err)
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
	logger.Debug("Broadcast security_ban_count_update: %d active non-expired bans", totalBans)
}
