// cmd/gateway/suricata_websocket_helpers.go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// HELPER FUNCTIONS FOR SURICATA WEBSOCKET EVENT PROCESSING
// ============================================================================
//
// This file implements helper functions for extracting, validating, and
// processing Suricata-related data from WebSocket messages.
//
// Helper functions:
// - Field extraction from WebSocket data maps
// - IP whitelist checking
// - CrowdSec integration helpers
// - Agent status update helpers
//
// COMPLIANCE REQUIREMENTS (CLAUDE.md):
// - Input validation on all extracted fields
// - Type-safe conversions with fallbacks
// - Comprehensive error handling
// - Integration with existing security systems

// ============================================================================
// STATUS FIELD EXTRACTION HELPERS
// ============================================================================

// extractSuricataStatusFields extracts all status fields from data map
func extractSuricataStatusFields(status *SuricataStatus, data map[string]interface{}) {
	// Boolean fields
	if val, ok := data["installed"].(bool); ok {
		status.Installed = val
	}
	if val, ok := data["service_running"].(bool); ok {
		status.ServiceRunning = val
	}

	// String fields
	if val, ok := data["version"].(string); ok {
		status.Version = val
	}
	if val, ok := data["ruleset_version"].(string); ok {
		status.RulesetVersion = val
	}
	if val, ok := data["interface"].(string); ok {
		status.Interface = val
	}
	if val, ok := data["home_net"].(string); ok {
		status.HomeNet = val
	}
	if val, ok := data["mode"].(string); ok {
		status.Mode = val
	}

	// Integer fields
	extractSuricataStatusIntFields(status, data)

	// Float fields
	if val, ok := data["drop_rate"].(float64); ok {
		status.DropRate = val
	}
	if val, ok := data["cpu_usage"].(float64); ok {
		status.CPUUsage = val
	}
}

// extractSuricataStatusIntFields extracts integer status fields
func extractSuricataStatusIntFields(status *SuricataStatus, data map[string]interface{}) {
	if val, ok := data["packets_per_second"].(float64); ok {
		status.PacketsPerSecond = int64(val)
	}
	if val, ok := data["memory_usage_mb"].(float64); ok {
		status.MemoryUsageMB = int(val)
	}
	if val, ok := data["rules_loaded"].(float64); ok {
		status.RulesLoaded = int(val)
	}
	if val, ok := data["rules_enabled"].(float64); ok {
		status.RulesEnabled = int(val)
	}
	if val, ok := data["alerts_critical"].(float64); ok {
		status.AlertsCritical = int(val)
	}
	if val, ok := data["alerts_high"].(float64); ok {
		status.AlertsHigh = int(val)
	}
	if val, ok := data["alerts_medium"].(float64); ok {
		status.AlertsMedium = int(val)
	}
	if val, ok := data["alerts_low"].(float64); ok {
		status.AlertsLow = int(val)
	}
}

// ============================================================================
// ALERT FIELD EXTRACTION HELPERS
// ============================================================================

// extractSuricataAlertFields extracts all alert fields from data map
func extractSuricataAlertFields(alert *SuricataAlert, data map[string]interface{}) {
	// String fields
	if val, ok := data["alert_id"].(string); ok {
		alert.AlertID = val
	}
	if val, ok := data["in_iface"].(string); ok {
		alert.InIface = val
	}
	if val, ok := data["event_type"].(string); ok {
		alert.EventType = val
	}
	if val, ok := data["src_ip"].(string); ok {
		alert.SrcIP = val
	}
	if val, ok := data["dest_ip"].(string); ok {
		alert.DestIP = val
	}
	if val, ok := data["proto"].(string); ok {
		alert.Proto = val
	}
	if val, ok := data["signature"].(string); ok {
		alert.Signature = val
	}
	if val, ok := data["category"].(string); ok {
		alert.Category = val
	}
	if val, ok := data["severity"].(string); ok {
		alert.Severity = val
	}
	if val, ok := data["action"].(string); ok {
		alert.Action = val
	}

	// Integer fields
	extractSuricataAlertIntFields(alert, data)

	// HTTP fields
	extractSuricataAlertHTTPFields(alert, data)

	// Payload
	if val, ok := data["payload_printable"].(string); ok {
		alert.PayloadPrintable = val
	}

	// Metadata (store as JSON string)
	if val, ok := data["metadata"].(map[string]interface{}); ok {
		if jsonBytes, err := json.Marshal(val); err == nil {
			alert.Metadata = string(jsonBytes)
		}
	}
}

// extractSuricataAlertIntFields extracts integer alert fields
func extractSuricataAlertIntFields(alert *SuricataAlert, data map[string]interface{}) {
	if val, ok := data["flow_id"].(float64); ok {
		alert.FlowID = int64(val)
	}
	if val, ok := data["src_port"].(float64); ok {
		alert.SrcPort = int(val)
	}
	if val, ok := data["dest_port"].(float64); ok {
		alert.DestPort = int(val)
	}
	if val, ok := data["signature_id"].(float64); ok {
		alert.SignatureID = int(val)
	}
	if val, ok := data["gid"].(float64); ok {
		alert.Gid = int(val)
	}
	if val, ok := data["rev"].(float64); ok {
		alert.Rev = int(val)
	}
}

// extractSuricataAlertHTTPFields extracts HTTP-specific alert fields
func extractSuricataAlertHTTPFields(alert *SuricataAlert, data map[string]interface{}) {
	http, ok := data["http"].(map[string]interface{})
	if !ok {
		return
	}

	if val, ok := http["hostname"].(string); ok {
		alert.HTTPHostname = val
	}
	if val, ok := http["url"].(string); ok {
		alert.HTTPURL = val
	}
	if val, ok := http["http_method"].(string); ok {
		alert.HTTPMethod = val
	}
	if val, ok := http["http_user_agent"].(string); ok {
		alert.HTTPUserAgent = val
	}
	if val, ok := http["status"].(float64); ok {
		alert.HTTPStatus = int(val)
	}
}

// ============================================================================
// SECURITY INTEGRATION HELPERS
// ============================================================================

// isIPWhitelisted checks if IP is in CrowdSec whitelist
func (g *Gateway) isIPWhitelisted(ipAddress string) bool {
	// Query CrowdSec whitelist
	var count int
	err := g.dbManager.GetDB().QueryRowContext(context.Background(), `
		SELECT COUNT(*) FROM crowdsec_whitelist
		WHERE ip_address = $1 OR $1::inet <<= ip_range
	`, ipAddress).Scan(&count)

	if err != nil {
		logger.Error("Failed to check CrowdSec whitelist: %v", err)
		return false
	}

	return count > 0
}

// createCrowdSecDecisionFromSuricata creates CrowdSec decision from Suricata auto-ban
func (g *Gateway) createCrowdSecDecisionFromSuricata(agentID string, autoBan *SuricataAutoBan) {
	// Parse ban duration
	duration, err := time.ParseDuration(autoBan.BanDuration)
	if err != nil {
		logger.Error("Invalid ban duration: %s", autoBan.BanDuration)
		return
	}

	// Calculate expiration
	expiresAt := time.Now().Add(duration)

	// Create decision
	decision := &CrowdSecDecision{
		AgentID:      agentID,
		IPAddress:    net.ParseIP(autoBan.IPAddress),
		DecisionType: "ban",
		Origin:       "suricata",
		Duration:     &duration,
		ExpiresAt:    &expiresAt,
		IsActive:     true,
	}

	// Set scenario
	scenario := fmt.Sprintf("Suricata: %s", autoBan.Signature)
	decision.Scenario = &scenario

	// Store decision
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.CreateDecision(context.Background(), decision); err != nil {
		logger.Error("Failed to create CrowdSec decision from Suricata: %v", err)
		return
	}

	// NOTE: Do NOT broadcast security_ban_created here - Suricata already broadcasts
	// its own suricata_auto_ban event via broadcastSuricataAutoBan() to avoid duplicate
	// activity entries. The CrowdSec decision is created silently for enforcement only.

	logger.Info("[SUCCESS] Created CrowdSec decision from Suricata auto-ban: IP=%s, duration=%s",
		autoBan.IPAddress, autoBan.BanDuration)
}

// ============================================================================
// AGENT STATUS HELPERS
// ============================================================================

// updateAgentSuricataInstalled updates agent installation status.
//
// The SQL UPDATE lives in internal/gateway/repository as of the Phase 2.2
// migration (see docs/gateway_refactor_plan.md). This handler is the
// repository's only caller today; future call sites should depend on the
// AgentRepository interface, not on the *AgentSQL implementation.
func (g *Gateway) updateAgentSuricataInstalled(agentID string, installed bool) {
	repo := repository.NewAgentSQL(g.dbManager.GetDB())
	if err := repo.SetSuricataInstalled(context.Background(), agentID, installed); err != nil {
		logger.Error("Failed to update agent Suricata installed status: %v", err)
	}
}
