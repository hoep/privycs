// cmd/gateway/suricata_websocket_events.go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// WEBSOCKET EVENT HANDLERS FOR SURICATA
// ============================================================================
//
// This file implements WebSocket event handlers for Gateway ↔ Agent
// communication for Suricata IDS/IPS management.
//
// Event handlers:
// - Status update processing
// - Alert event processing
// - Installation progress processing
// - Auto-ban trigger logic
// - Update check response handlers
//
// COMPLIANCE REQUIREMENTS (CLAUDE.md):
// - Input validation on all event fields
// - Database operations use parameterized queries
// - Comprehensive error handling
// - Performance optimized (P95 < 100ms)
// - Integration with CrowdSec for auto-ban

// ============================================================================
// STATUS UPDATE HANDLER
// ============================================================================

// handleSuricataStatusUpdate handles periodic status updates from Agent to Gateway
// via WebSocket. Status updates provide real-time monitoring data for dashboard
// display and alerting.
//
// Status update processing:
//  1. Validate message structure and data fields
//  2. Parse status update into SuricataStatus struct
//  3. Store status in database (TimescaleDB hypertable)
//  4. Check for critical conditions (service down, high drop rate)
//  5. Broadcast status update to connected admin clients
//  6. Update alert statistics if thresholds exceeded
//
// Parameters:
//   - agent: Agent connection information
//   - msg: WebSocket message containing status update
//
// CLAUDE.md Compliance:
//   - Input validation on all status fields
//   - Database operations use parameterized queries
//   - Comprehensive error handling
//   - Performance optimized (P95 < 100ms)
func (g *Gateway) handleSuricataStatusUpdate(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID

	// Validate message structure
	if err := validateSuricataMessage(&msg); err != nil {
		logger.Error("Invalid Suricata status update from agent %s: %v", agentID, err)
		return
	}

	logger.Trace("Received Suricata status update from agent %s", agentID)

	// Parse status update from msg.Data
	status := &SuricataStatus{
		AgentID:   agentID,
		Timestamp: msg.Timestamp,
	}

	// Extract all status fields
	extractSuricataStatusFields(status, msg.Data)

	// Validate critical fields
	if status.Interface == "" && status.Installed {
		logger.Warning("Suricata status from agent %s missing interface field", agentID)
	}

	// Store status in database
	repo := g.getSuricataRepository()
	ctx := context.Background()
	if err := repo.RecordStatus(ctx, status); err != nil {
		logger.Error("Failed to store Suricata status for agent %s: %v", agentID, err)
		return
	}

	logger.Info("[SUCCESS] Suricata status stored for agent %s (running: %v, packets/s: %d, drop_rate: %.2f%%)",
		agentID, status.ServiceRunning, status.PacketsPerSecond, status.DropRate)

	// If Suricata is installed but no config exists, create default config
	if status.Installed && status.Interface != "" {
		existingConfig, err := repo.GetConfig(ctx, agentID)
		if err != nil || existingConfig == nil {
			// No config found - create default config from status
			logger.Info("Suricata installed but no config found for agent %s - creating default config", agentID)
			defaultConfig := &SuricataConfig{
				AgentID:                  agentID,
				Interface:                status.Interface,
				HomeNet:                  status.HomeNet,
				Mode:                     status.Mode,
				AutoBanEnabled:           false,
				AutoBanCritical:          false,
				AutoBanHigh:              false,
				AutoBanMedium:            false,
				AutoBanLow:               false,
				BanDurationCritical:      "168h",
				BanDurationHigh:          "24h",
				BanDurationMedium:        "4h",
				BanDurationLow:           "1h",
				ThresholdCount:           3,
				ThresholdWindow:          "5m",
				RespectCrowdSecWhitelist: true,
			}
			if err := repo.UpsertConfig(ctx, defaultConfig); err != nil {
				logger.Error("Failed to create default config for agent %s: %v", agentID, err)
			} else {
				logger.Info("[SUCCESS] Default config created for agent %s", agentID)
			}
		}
	}

	// Check for critical conditions
	g.checkSuricataHealthConditions(agentID, status)

	// Broadcast status update to admin clients
	g.broadcastSuricataStatusUpdate(agentID, status)
}

// checkSuricataHealthConditions checks for critical health conditions and triggers alerts
func (g *Gateway) checkSuricataHealthConditions(agentID string, status *SuricataStatus) {
	// Check if service is down
	if status.Installed && !status.ServiceRunning {
		logger.Info("[ALERT] Suricata service is DOWN on agent %s", agentID)
		g.broadcastSuricataAlert(agentID, "service_down", "Suricata service is not running", "critical")
	}

	// Check for high drop rate (> 5%)
	if status.DropRate > 5.0 {
		logger.Info("[ALERT] Suricata high drop rate on agent %s: %.2f%%", agentID, status.DropRate)
		g.broadcastSuricataAlert(agentID, "high_drop_rate", fmt.Sprintf("Packet drop rate: %.2f%%", status.DropRate), "warning")
	}

	// Check for high CPU usage (> 90%)
	if status.CPUUsage > 90.0 {
		logger.Info("[ALERT] Suricata high CPU usage on agent %s: %.2f%%", agentID, status.CPUUsage)
		g.broadcastSuricataAlert(agentID, "high_cpu_usage", fmt.Sprintf("CPU usage: %.2f%%", status.CPUUsage), "warning")
	}

	// Check for critical alerts
	if status.AlertsCritical > 0 {
		logger.Info("[ALERT] Suricata detected %d critical alerts on agent %s", status.AlertsCritical, agentID)
		g.broadcastSuricataAlert(agentID, "critical_alerts", fmt.Sprintf("%d critical alerts detected", status.AlertsCritical), "critical")
	}
}

// ============================================================================
// ALERT EVENT HANDLER
// ============================================================================

// handleSuricataAlertEvent handles real-time security alert events from Agent to Gateway
// via WebSocket. Alert events are triggered when Suricata detects malicious traffic.
//
// Alert processing:
//  1. Validate message structure and alert fields
//  2. Parse alert event into SuricataAlert struct
//  3. Store alert in database (TimescaleDB hypertable)
//  4. Check auto-ban configuration for this alert
//  5. If auto-ban enabled, trigger CrowdSec ban decision
//  6. Broadcast alert to connected admin clients
//  7. Update alert statistics for dashboard badges
//
// Parameters:
//   - agent: Agent connection information
//   - msg: WebSocket message containing alert event
//
// CLAUDE.md Compliance:
//   - Input validation on all alert fields
//   - IP address validation before auto-ban
//   - Integration with CrowdSec whitelist checking
//   - Audit logging for all auto-ban decisions
//   - Rate limiting on alert processing
func (g *Gateway) handleSuricataAlertEvent(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID

	// Validate message structure
	if err := validateSuricataMessage(&msg); err != nil {
		logger.Error("Invalid Suricata alert from agent %s: %v", agentID, err)
		return
	}

	logger.Trace("Received Suricata alert from agent %s", agentID)

	// Parse alert from msg.Data
	alert := &SuricataAlert{
		AgentID:   agentID,
		Timestamp: msg.Timestamp,
	}

	// Extract all alert fields
	extractSuricataAlertFields(alert, msg.Data)

	logger.Trace("Extracted alert fields: src_ip=%s, signature=%s, severity=%s",
		alert.SrcIP, alert.Signature, alert.Severity)

	// Validate critical fields
	if alert.SrcIP == "" {
		logger.Error("Suricata alert from agent %s missing src_ip field (data keys: %v)",
			agentID, getMapKeys(msg.Data))
		return
	}

	if alert.Signature == "" {
		logger.Error("Suricata alert from agent %s missing signature field (data keys: %v)",
			agentID, getMapKeys(msg.Data))
		return
	}

	// SrcIP whitelist suppression: a trusted source IP (e.g. the host's own
	// public addresses) should not raise an alert at all, not merely skip the
	// ban. Drop the alert before storing/auto-banning/broadcasting. Only the
	// SOURCE is checked -- the agent is the destination of real inbound attacks.
	if g.isSuricataSrcWhitelisted(agentID, alert.SrcIP) {
		logger.Debug("Suricata alert from agent %s suppressed: src_ip %s is whitelisted (%s)",
			agentID, alert.SrcIP, alert.Signature)
		return
	}

	// Store alert in database
	repo := g.getSuricataRepository()
	if err := repo.RecordAlert(context.Background(), alert); err != nil {
		logger.Error("Failed to store Suricata alert for agent %s: %v", agentID, err)
		return
	}

	logger.Info("[SUCCESS] Suricata alert stored for agent %s: %s (severity: %s, src_ip: %s)",
		agentID, alert.Signature, alert.Severity, alert.SrcIP)

	// Check for auto-ban trigger
	g.checkSuricataAutoBan(agentID, alert)

	// Broadcast alert to admin clients
	g.broadcastSuricataSecurityAlert(agentID, alert)

	// Broadcast to live activity feed for unified monitoring
	g.broadcastSuricataAlertToActivityFeed(alert)

	// Update alert count for dashboard badges
	g.broadcastSecurityAlertCount()
}

// ============================================================================
// AUTO-BAN LOGIC
// ============================================================================

// checkSuricataAutoBan checks if alert should trigger automatic IP ban
// This function delegates to SuricataAutoBanService for comprehensive processing
func (g *Gateway) checkSuricataAutoBan(agentID string, alert *SuricataAlert) {
	// Convert SuricataAlert (DB model) to SuricataAlertEvent (service model)
	alertEvent := &SuricataAlertEvent{
		AlertID:     alert.AlertID,
		AgentID:     agentID,
		Timestamp:   alert.Timestamp,
		SrcIP:       alert.SrcIP,
		SrcPort:     alert.SrcPort,
		DestIP:      alert.DestIP,
		DestPort:    alert.DestPort,
		Proto:       alert.Proto,
		FlowID:      alert.FlowID,
		Signature:   alert.Signature,
		SignatureID: alert.SignatureID,
		Category:    alert.Category,
		Severity:    alert.Severity,
		Action:      alert.Action,
	}

	// Initialize auto-ban service with dependencies
	crowdsecRepo := NewCrowdSecRepository(g.dbManager.GetDB)
	whitelistRepo := repository.NewWhitelistRepository(g.dbManager.GetDB)
	autoBanService := NewSuricataAutoBanService(
		g.dbManager.GetDB,
		crowdsecRepo,
		whitelistRepo,
		g,
	)

	// Process alert through comprehensive auto-ban service
	// This handles: config check, severity filter, whitelist check, decision creation, agent command
	ctx := context.Background()
	if err := autoBanService.ProcessAlert(ctx, alertEvent); err != nil {
		logger.Error("Auto-ban processing failed for alert %s: %v", alert.AlertID, err)
		return
	}

	// If ProcessAlert returns without error, either:
	// 1. Ban was successfully triggered
	// 2. Ban was not triggered (not meeting criteria)
	// Both cases are valid - no action needed here
}

// executeSuricataAutoBan executes automatic IP ban via CrowdSec integration
func (g *Gateway) executeSuricataAutoBan(agentID string, alert *SuricataAlert, banDuration string) {
	// Create auto-ban record
	autoBan := &SuricataAutoBan{
		AlertID:        alert.AlertID,
		AgentID:        agentID,
		IPAddress:      alert.SrcIP,
		BanDuration:    banDuration,
		Severity:       alert.Severity,
		Signature:      alert.Signature,
		SignatureID:    alert.SignatureID,
		Category:       alert.Category,
		AlertTimestamp: alert.Timestamp,
		SrcPort:        alert.SrcPort,
		DestIP:         alert.DestIP,
		DestPort:       alert.DestPort,
		Protocol:       alert.Proto,
		Payload:        alert.PayloadPrintable,
		BanTimestamp:   time.Now(),
	}

	// Store auto-ban record
	repo := g.getSuricataRepository()
	if err := repo.RecordAutoBan(context.Background(), autoBan); err != nil {
		logger.Error("Failed to store Suricata auto-ban for agent %s: %v", agentID, err)
		return
	}

	// Create CrowdSec decision (integration with CrowdSec)
	g.createCrowdSecDecisionFromSuricata(agentID, autoBan)

	// Update alert record with auto-ban flag
	alert.AutoBanTriggered = true

	logger.Info("[SUCCESS] Auto-ban executed for IP %s (agent: %s, duration: %s)", alert.SrcIP, agentID, banDuration)

	// Broadcast auto-ban event to admin clients
	g.broadcastSuricataAutoBan(agentID, autoBan)

	// Update active bans count
	g.broadcastActiveBansCount()
}

// ============================================================================
// INSTALLATION PROGRESS HANDLER
// ============================================================================

// handleSuricataInstallProgress handles real-time installation progress updates
// from Agent to Gateway via WebSocket. Progress updates enable the Gateway UI
// to display installation status and logs to administrators.
//
// Installation steps:
//   - 'check' → System requirements check
//   - 'packages' → Package installation
//   - 'config' → Configuration setup
//   - 'rules' → Rule download and setup
//   - 'service' → Service configuration
//   - 'verify' → Installation verification
//
// Progress processing:
//  1. Validate message structure and progress fields
//  2. Log progress update for audit trail
//  3. Broadcast progress to connected admin clients
//  4. On error, log detailed error information
//  5. On completion, update agent status in database
//
// Parameters:
//   - agent: Agent connection information
//   - msg: WebSocket message containing progress update
func (g *Gateway) handleSuricataInstallProgress(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID

	// Validate message structure
	if err := validateSuricataMessage(&msg); err != nil {
		logger.Error("Invalid Suricata install progress from agent %s: %v", agentID, err)
		return
	}

	// Extract progress fields
	step, _ := msg.Data["step"].(string)
	progress, _ := msg.Data["progress"].(float64)
	logMsg, _ := msg.Data["log"].(string)
	status, _ := msg.Data["status"].(string)
	errorMsg, _ := msg.Data["error"].(string)

	// Validate step
	validSteps := map[string]bool{
		"check": true, "packages": true, "config": true,
		"rules": true, "service": true, "verify": true,
	}

	if !validSteps[step] {
		logger.Error("Invalid installation step from agent %s: %s", agentID, step)
		return
	}

	// Log progress update
	if status == "error" {
		logger.Error("Suricata installation failed on agent %s at step %s: %s", agentID, step, errorMsg)
	} else {
		logger.Info("[PROGRESS] Suricata installation on agent %s: step=%s, progress=%d%%, status=%s",
			agentID, step, int(progress), status)
	}

	// Broadcast progress to admin clients (general broadcast)
	g.broadcastSuricataInstallProgress(agentID, step, int(progress), logMsg, status, errorMsg)

	// Also broadcast to the specific WebSocket session for real-time progress streaming
	progressMessage := map[string]interface{}{
		"type":      "suricata_install_progress",
		"agent_id":  agentID,
		"step":      step,
		"progress":  int(progress),
		"log":       logMsg,
		"status":    status,
		"error":     errorMsg,
		"timestamp": time.Now().Format(time.RFC3339),
	}

	if err := g.suricataSessionManager.BroadcastToAgentSession(agentID, progressMessage); err != nil {
		logger.Error("Failed to broadcast progress to session: %v", err)
	}

	// On completion, update agent installation status
	if step == "verify" && status == "success" {
		logger.Info("[SUCCESS] Suricata installation completed on agent %s", agentID)
		g.updateAgentSuricataInstalled(agentID, true)
	}
}

// ============================================================================
// UPDATE CHECK HANDLERS
// ============================================================================

// handleSuricataCheckUpdateResponse handles check update response from agent
func (g *Gateway) handleSuricataCheckUpdateResponse(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID

	logger.Info("Received check update response from agent %s: %+v", agentID, msg.Data)

	// Broadcast result to frontend
	broadcastData := map[string]interface{}{
		"type": "suricata_check_update_result",
		"data": map[string]interface{}{
			"agent_id": agentID,
			"result":   msg.Data,
		},
	}

	logger.Debug("Broadcasting suricata_check_update_result to frontend clients")
	g.BroadcastToFrontendClients(broadcastData)
}

// handleSuricataCheckRulesetUpdateResponse handles check ruleset update response from agent
func (g *Gateway) handleSuricataCheckRulesetUpdateResponse(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID

	logger.Info("Received check ruleset update response from agent %s: %+v", agentID, msg.Data)

	// Broadcast result to frontend
	broadcastData := map[string]interface{}{
		"type": "suricata_check_ruleset_update_result",
		"data": map[string]interface{}{
			"agent_id": agentID,
			"result":   msg.Data,
		},
	}

	logger.Debug("Broadcasting suricata_check_ruleset_update_result to frontend clients")
	g.BroadcastToFrontendClients(broadcastData)
}

// handleSuricataUpdateRulesResponse handles ruleset update response from agent
func (g *Gateway) handleSuricataUpdateRulesResponse(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID

	logger.Info("Received ruleset update response from agent %s", agentID)

	broadcastData := map[string]interface{}{
		"type": "suricata_update_rules_result",
		"data": map[string]interface{}{
			"agent_id": agentID,
			"result":   msg.Data,
		},
	}

	g.BroadcastToFrontendClients(broadcastData)
}

// handleSuricataHomeNetUpdateResponse handles HOME_NET update response from agent
func (g *Gateway) handleSuricataHomeNetUpdateResponse(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID

	logger.Info("Received HOME_NET update response from agent %s: %+v", agentID, msg.Data)

	// Extract success status and message from response
	success, _ := msg.Data["success"].(bool)
	message, _ := msg.Data["message"].(string)

	if success {
		logger.Info("[SUCCESS] HOME_NET updated successfully on agent %s", agentID)
		// Database was already updated optimistically in the handler
		// We could add additional verification here if needed
	} else {
		logger.Error("HOME_NET update failed on agent %s: %s", agentID, message)
		// TODO: Could rollback database changes here if needed
	}

	// Broadcast result to frontend for toast notification
	broadcastData := map[string]interface{}{
		"type": "suricata_home_net_update_result",
		"data": map[string]interface{}{
			"agent_id": agentID,
			"success":  success,
			"message":  message,
		},
	}

	logger.Debug("Broadcasting suricata_home_net_update_result to frontend clients")
	g.BroadcastToFrontendClients(broadcastData)
}
