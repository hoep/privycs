package main

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"strings"
	"time"
)

// ============================================================================
// WEBSOCKET MESSAGE HANDLERS
// ============================================================================
// This file contains WebSocket message handlers for real-time CrowdSec updates
// Agents send real-time metrics, alerts, and decisions via WebSocket

// handleCrowdSecStatusUpdate handles immediate status updates from agent after service control
func (g *Gateway) handleCrowdSecStatusUpdate(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID
	action, _ := msg.Data["action"].(string)
	serviceRunning, _ := msg.Data["service_running"].(bool)
	bouncerMode, _ := msg.Data["bouncer_mode"].(string)

	log.Printf("INFO: Received CrowdSec status update from agent %s: action=%s, service_running=%v", agentID, action, serviceRunning)

	// Update database immediately with new status
	repo := NewCrowdSecRepository(g.dbManager.GetDB)

	// Create a metrics record with the new status
	metrics := &CrowdSecMetrics{
		AgentID:          agentID,
		ServiceRunning:   serviceRunning,
		BouncerInstalled: true,
		BouncerMode:      &bouncerMode,
		Time:             msg.Timestamp,
	}

	if err := repo.RecordMetrics(context.Background(), metrics); err != nil {
		log.Printf("ERROR: Failed to record CrowdSec status update for agent %s: %v", agentID, err)
		return
	}

	log.Printf("SUCCESS: CrowdSec status updated in database for agent %s: service_running=%v", agentID, serviceRunning)
}

// handleCrowdSecMetrics handles CrowdSec metrics from agent via WebSocket
func (g *Gateway) handleCrowdSecMetrics(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID
	log.Printf("[DEBUG] Received CrowdSec metrics from agent %s via WebSocket", agentID)

	// Convert msg.Data to CrowdSecMetrics
	metrics := &CrowdSecMetrics{
		AgentID: agentID,
		Time:    msg.Timestamp,
	}

	// Extract all metric fields
	extractMetricsFields(metrics, msg.Data)
	extractMetricsLists(metrics, msg.Data, agentID)

	// Store in database
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.RecordMetrics(context.Background(), metrics); err != nil {
		log.Printf("[ERROR] Failed to store CrowdSec metrics for agent %s: %v", agentID, err)
		return
	}

	log.Printf("[SUCCESS] CrowdSec metrics stored for agent %s (collections: %d, scenarios: %d)",
		agentID, metrics.CollectionsCount, metrics.ScenariosCount)
}

// extractMetricsFields extracts basic metric fields from data map
func extractMetricsFields(metrics *CrowdSecMetrics, data map[string]interface{}) {
	if val, ok := data["service_running"].(bool); ok {
		metrics.ServiceRunning = val
	}
	if val, ok := data["bouncer_installed"].(bool); ok {
		metrics.BouncerInstalled = val
	}
	if val, ok := data["bouncer_mode"].(string); ok {
		metrics.BouncerMode = &val
	}

	extractMetricsIntFields(metrics, data)
}

// extractMetricsIntFields extracts integer metric fields from data map
func extractMetricsIntFields(metrics *CrowdSecMetrics, data map[string]interface{}) {
	extractDecisionCounts(metrics, data)
	extractDecisionOrigins(metrics, data)
	extractAttackTypes(metrics, data)
	extractIPSetSizes(metrics, data)
	extractCounters(metrics, data)
}

// extractDecisionCounts extracts decision count metrics
func extractDecisionCounts(metrics *CrowdSecMetrics, data map[string]interface{}) {
	if val, ok := data["total_decisions"].(float64); ok {
		metrics.TotalDecisions = int(val)
	}
	if val, ok := data["active_bans"].(float64); ok {
		metrics.ActiveBans = int(val)
	}
	if val, ok := data["active_captchas"].(float64); ok {
		metrics.ActiveCaptchas = int(val)
	}
	if val, ok := data["active_throttles"].(float64); ok {
		metrics.ActiveThrottles = int(val)
	}
}

// extractDecisionOrigins extracts decision origin breakdown metrics
func extractDecisionOrigins(metrics *CrowdSecMetrics, data map[string]interface{}) {
	if val, ok := data["crowdsec_decisions"].(float64); ok {
		metrics.CrowdSecDecisions = int(val)
	}
	if val, ok := data["manual_decisions"].(float64); ok {
		metrics.ManualDecisions = int(val)
	}
	if val, ok := data["capi_decisions"].(float64); ok {
		metrics.CapiDecisions = int(val)
	}
	if val, ok := data["list_decisions"].(float64); ok {
		metrics.ListDecisions = int(val)
	}
}

// extractAttackTypes extracts attack type scenario metrics
func extractAttackTypes(metrics *CrowdSecMetrics, data map[string]interface{}) {
	if val, ok := data["ssh_bruteforce"].(float64); ok {
		metrics.SSHBruteforce = int(val)
	}
	if val, ok := data["http_scan"].(float64); ok {
		metrics.HTTPScan = int(val)
	}
	if val, ok := data["http_exploit"].(float64); ok {
		metrics.HTTPExploit = int(val)
	}
	if val, ok := data["other_scenarios"].(float64); ok {
		metrics.OtherScenarios = int(val)
	}
}

// extractIPSetSizes extracts IPSet size metrics
func extractIPSetSizes(metrics *CrowdSecMetrics, data map[string]interface{}) {
	if val, ok := data["ipset_size_v4"].(float64); ok {
		metrics.IPSetSizeV4 = int(val)
	}
	if val, ok := data["ipset_size_v6"].(float64); ok {
		metrics.IPSetSizeV6 = int(val)
	}
}

// extractCounters extracts collection and scenario counters
func extractCounters(metrics *CrowdSecMetrics, data map[string]interface{}) {
	if val, ok := data["collections_count"].(float64); ok {
		metrics.CollectionsCount = int(val)
	}
	if val, ok := data["scenarios_count"].(float64); ok {
		metrics.ScenariosCount = int(val)
	}
}

// extractMetricsLists extracts collections_list and scenarios_list arrays
func extractMetricsLists(metrics *CrowdSecMetrics, data map[string]interface{}, agentID string) {
	if val, ok := data["collections_list"]; ok && val != nil {
		if jsonBytes, err := json.Marshal(val); err == nil {
			metrics.CollectionsList = json.RawMessage(jsonBytes)
			log.Printf("[DEBUG] Extracted collections_list (%d bytes) for agent %s", len(jsonBytes), agentID)
		} else {
			log.Printf("[ERROR] Failed to marshal collections_list: %v", err)
		}
	}

	if val, ok := data["scenarios_list"]; ok && val != nil {
		if jsonBytes, err := json.Marshal(val); err == nil {
			metrics.ScenariosList = json.RawMessage(jsonBytes)
			log.Printf("[DEBUG] Extracted scenarios_list (%d bytes) for agent %s", len(jsonBytes), agentID)
		} else {
			log.Printf("[ERROR] Failed to marshal scenarios_list: %v", err)
		}
	}
}

// handleCrowdSecAlert handles CrowdSec alerts from agent via WebSocket
func (g *Gateway) handleCrowdSecAlert(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID
	log.Printf("[DEBUG] Received CrowdSec alert from agent %s via WebSocket", agentID)

	// Parse alert from msg.Data
	alert := g.convertRawAlertToStruct(agentID, msg.Data)

	// Store in database
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.CreateAlert(context.Background(), alert); err != nil {
		log.Printf("[ERROR] Failed to store CrowdSec alert for agent %s: %v", agentID, err)
		return
	}

	log.Printf("[SUCCESS] CrowdSec alert stored for agent %s", agentID)

	// Broadcast alert count update to frontend clients for badge updates
	g.broadcastSecurityAlertCount()
}

// handleCrowdSecDecision handles CrowdSec decisions from agent via WebSocket
func (g *Gateway) handleCrowdSecDecision(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID
	log.Printf("[DEBUG] Received CrowdSec decision from agent %s via WebSocket", agentID)
	log.Printf("[DEBUG] Decision Data keys: %v", getMapKeys(msg.Data))

	// Parse decision from msg.Data
	decision := &CrowdSecDecision{
		AgentID:  agentID,
		IsActive: true,
	}

	// Extract all decision fields
	extractDecisionFields(decision, msg.Data)

	// Debug: Log extracted decision fields
	log.Printf("[DEBUG] Decision parsed - ID: %v, IP: %v, Type: %s, Origin: %s, Metadata: %v",
		decision.DecisionID, decision.IPAddress, decision.DecisionType, decision.Origin, decision.Metadata)

	// Store in database
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.CreateDecision(context.Background(), decision); err != nil {
		log.Printf("[ERROR] Failed to store CrowdSec decision for agent %s: %v", agentID, err)
		log.Printf("[ERROR] Decision details - IP: %v, Type: %s, Origin: %s", decision.IPAddress, decision.DecisionType, decision.Origin)
		return
	}

	log.Printf("[SUCCESS] CrowdSec decision stored for agent %s (IP: %s, Type: %s)", agentID, decision.IPAddress, decision.DecisionType)

	// Broadcast new ban event to frontend clients for real-time updates
	g.broadcastSecurityBanCreated(decision)

	// Update alert count for frontend badges
	g.broadcastSecurityAlertCount()

	// Update total active bans count for Security badge
	g.broadcastActiveBansCount()
}

// handleCrowdSecDecisionsFullSync processes full sync of all active decisions and performs reconciliation
func (g *Gateway) handleCrowdSecDecisionsFullSync(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID
	log.Printf("[DEBUG] Received CrowdSec full sync from agent %s via WebSocket", agentID)

	// Extract decisions array
	decisionsInterface, ok := msg.Data["decisions"]
	if !ok {
		log.Printf("[ERROR] No decisions array in full sync message from agent %s", agentID)
		return
	}

	decisionsArray, ok := decisionsInterface.([]interface{})
	if !ok {
		log.Printf("[ERROR] Invalid decisions format in full sync message from agent %s", agentID)
		return
	}

	total := len(decisionsArray)
	log.Printf("[DEBUG] Processing full sync: %d decisions from agent %s", total, agentID)

	// Collect all active IP addresses from CrowdSec
	activeIPs := make(map[string]bool)
	upsertedCount := 0

	// Process each decision
	for _, decisionInterface := range decisionsArray {
		decisionData, ok := decisionInterface.(map[string]interface{})
		if !ok {
			continue
		}

		// Parse decision
		decision := &CrowdSecDecision{
			AgentID:  agentID,
			IsActive: true,
		}
		extractDecisionFields(decision, decisionData)

		// Fix origin: Classify automatic bans by their actual source
		// cscli is used as origin for various automated systems, we need to identify the real source
		if decision.Origin == "cscli" {
			if decision.Scenario != nil {
				scenario := *decision.Scenario
				// Suricata IDS/IPS automatic bans (check for "Suricata IDS Alert" prefix)
				if strings.HasPrefix(scenario, "Suricata IDS Alert") {
					decision.Origin = "suricata"
				} else if strings.Contains(scenario, "crowdsec/") || strings.Contains(scenario, "crowdsecurity/") {
					// CrowdSec community scenarios
					decision.Origin = "crowdsec"
				}
				// Else: Keep as 'cscli' only for truly manual CLI bans (rare)
			}
		}

		if decision.IPAddress != nil {
			activeIPs[decision.IPAddress.String()] = true
		}

		// Upsert decision (insert or update if exists)
		repo := NewCrowdSecRepository(g.dbManager.GetDB)
		if err := repo.UpsertDecision(context.Background(), decision); err != nil {
			log.Printf("[ERROR] Failed to upsert decision for IP %v: %v", decision.IPAddress, err)
			continue
		}
		upsertedCount++
	}

	log.Printf("[SUCCESS] Upserted %d decisions for agent %s", upsertedCount, agentID)

	// Perform reconciliation: Mark decisions not in sync as inactive
	repo := NewCrowdSecRepository(g.dbManager.GetDB)

	// 1. Mark expired decisions as inactive
	expiredCount, err := repo.MarkExpiredDecisionsInactive(agentID)
	if err != nil {
		log.Printf("[ERROR] Failed to mark expired decisions inactive for agent %s: %v", agentID, err)
	} else if expiredCount > 0 {
		log.Printf("[INFO] Marked %d expired decisions as inactive for agent %s", expiredCount, agentID)
	}

	// 2. Mark decisions not in active list as inactive (orphaned/deleted from CrowdSec)
	orphanedCount, err := repo.MarkOrphanedDecisionsInactive(agentID, activeIPs)
	if err != nil {
		log.Printf("[ERROR] Failed to mark orphaned decisions inactive for agent %s: %v", agentID, err)
	} else if orphanedCount > 0 {
		log.Printf("[INFO] Marked %d orphaned decisions as inactive for agent %s", orphanedCount, agentID)
	}

	// 3. Get unsynchronized Suricata bans (without decision_id) for logging
	unsyncedBans, err := repo.GetUnsynchronizedSuricataBans(agentID)
	if err != nil {
		log.Printf("[ERROR] Failed to get unsynchronized Suricata bans for agent %s: %v", agentID, err)
	} else if len(unsyncedBans) > 0 {
		log.Printf("[WARNING] Found %d unsynchronized Suricata bans (no decision_id) for agent %s", len(unsyncedBans), agentID)
		// Log first few for debugging
		logCount := len(unsyncedBans)
		if logCount > 5 {
			logCount = 5
		}
		for i := 0; i < logCount; i++ {
			ban := unsyncedBans[i]
			scenario := "unknown"
			if ban.Scenario != nil {
				scenario = *ban.Scenario
			}
			log.Printf("[WARNING] Unsynchronized ban #%d: IP=%s, Scenario=%s, Created=%s",
				i+1, ban.IPAddress.String(), scenario, ban.CreatedAt.Format("2006-01-02 15:04:05"))
		}
	}

	// 4. NOTE: DO NOT mark unsynchronized Suricata bans as inactive!
	// Suricata Auto-Bans are created locally WITHOUT decision_id and are valid bans.
	// They should only be deactivated based on expires_at time, not sync status.
	// Previous logic was incorrectly removing all Suricata auto-bans.
	// unsyncedCount := 0 // Disabled - Suricata bans are local and don't need sync

	log.Printf("[SUCCESS] Full sync reconciliation completed for agent %s: %d active, %d expired, %d orphaned",
		agentID, len(activeIPs), expiredCount, orphanedCount)

	// Broadcast updated counts to frontend
	g.broadcastActiveBansCount()
	g.broadcastSecurityAlertCount()
}

// extractDecisionFields extracts all decision fields from data map
func extractDecisionFields(decision *CrowdSecDecision, data map[string]interface{}) {
	extractDecisionStringFields(decision, data)
	extractDecisionTimeFields(decision, data)
}

// extractDecisionStringFields extracts string decision fields from data map
func extractDecisionStringFields(decision *CrowdSecDecision, data map[string]interface{}) {
	if val, ok := data["decision_id"].(string); ok {
		decision.DecisionID = &val
	}
	if val, ok := data["ip_address"].(string); ok {
		if ip := net.ParseIP(val); ip != nil {
			decision.IPAddress = ip
		}
	}
	if val, ok := data["decision_type"].(string); ok {
		decision.DecisionType = val
	}
	if val, ok := data["origin"].(string); ok {
		decision.Origin = val
	}
	if val, ok := data["scenario"].(string); ok {
		decision.Scenario = &val
	}
	if val, ok := data["scope"].(string); ok {
		decision.Scope = &val
	}
	if val, ok := data["value"].(string); ok {
		decision.Value = &val
	}
}

// extractDecisionTimeFields extracts time-related decision fields from data map
func extractDecisionTimeFields(decision *CrowdSecDecision, data map[string]interface{}) {
	if val, ok := data["duration"].(string); ok {
		if d, err := time.ParseDuration(val); err == nil {
			decision.Duration = &d
		}
	}
	if val, ok := data["expires_at"].(string); ok {
		if t, err := time.Parse(time.RFC3339, val); err == nil {
			decision.ExpiresAt = &t
		}
	}
}
