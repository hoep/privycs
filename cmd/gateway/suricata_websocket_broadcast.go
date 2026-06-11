// cmd/gateway/suricata_websocket_broadcast.go
package main

import (
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// WEBSOCKET BROADCAST FUNCTIONS FOR SURICATA
// ============================================================================
//
// This file implements WebSocket broadcast functions for Gateway to Frontend
// communication for Suricata IDS/IPS management.
//
// Broadcast types:
// - Status updates (service state, metrics, performance)
// - System alerts (service down, high drop rate, high CPU)
// - Security alerts (IDS/IPS detections)
// - Auto-ban notifications (automatic IP bans)
// - Installation progress updates
//
// COMPLIANCE REQUIREMENTS (CLAUDE.md):
// - Real-time broadcast to all connected frontend clients
// - Structured message format for consistent parsing
// - Comprehensive logging of all broadcasts
// - No hardcoded values (all data dynamically generated)

// ============================================================================
// STATUS BROADCASTS
// ============================================================================

// broadcastSuricataStatusUpdate broadcasts status update to admin clients
func (g *Gateway) broadcastSuricataStatusUpdate(agentID string, status *SuricataStatus) {
	message := map[string]interface{}{
		"type": "suricata_status_update",
		"data": map[string]interface{}{
			"agent_id":           agentID,
			"installed":          status.Installed,
			"service_running":    status.ServiceRunning,
			"version":            status.Version,
			"ruleset_version":    status.RulesetVersion,
			"interface":          status.Interface,
			"home_net":           status.HomeNet,
			"mode":               status.Mode,
			"packets_per_second": status.PacketsPerSecond,
			"drop_rate":          status.DropRate,
			"cpu_usage":          status.CPUUsage,
			"memory_usage_mb":    status.MemoryUsageMB,
			"rules_loaded":       status.RulesLoaded,
			"rules_enabled":      status.RulesEnabled,
			"alerts_critical":    status.AlertsCritical,
			"alerts_high":        status.AlertsHigh,
			"alerts_medium":      status.AlertsMedium,
			"alerts_low":         status.AlertsLow,
			"timestamp":          status.Timestamp.Unix(),
		},
	}

	logger.Debug("Broadcasting Suricata status update for agent %s: running=%v, version=%s, rules=%d/%d",
		agentID, status.ServiceRunning, status.Version, status.RulesLoaded, status.RulesEnabled)

	g.BroadcastToFrontendClients(message)
}

// ============================================================================
// ALERT BROADCASTS
// ============================================================================

// broadcastSuricataAlert broadcasts system alert to admin clients
func (g *Gateway) broadcastSuricataAlert(agentID, alertType, message, severity string) {
	msg := map[string]interface{}{
		"type": "suricata_alert",
		"data": map[string]interface{}{
			"agent_id":   agentID,
			"alert_type": alertType,
			"message":    message,
			"severity":   severity,
			"timestamp":  time.Now().Unix(),
		},
	}

	g.BroadcastToFrontendClients(msg)
}

// broadcastSuricataSecurityAlert broadcasts security alert to admin clients
func (g *Gateway) broadcastSuricataSecurityAlert(agentID string, alert *SuricataAlert) {
	message := map[string]interface{}{
		"type": "suricata_security_alert",
		"data": map[string]interface{}{
			"agent_id":     agentID,
			"alert_id":     alert.AlertID,
			"src_ip":       alert.SrcIP,
			"dest_ip":      alert.DestIP,
			"signature":    alert.Signature,
			"signature_id": alert.SignatureID,
			"category":     alert.Category,
			"severity":     alert.Severity,
			"action":       alert.Action,
			"timestamp":    alert.Timestamp.Unix(),
		},
	}

	g.BroadcastToFrontendClients(message)
}

// ============================================================================
// AUTO-BAN BROADCASTS
// ============================================================================

// broadcastSuricataAutoBan broadcasts auto-ban event to admin clients
func (g *Gateway) broadcastSuricataAutoBan(agentID string, autoBan *SuricataAutoBan) {
	message := map[string]interface{}{
		"type": "suricata_auto_ban",
		"data": map[string]interface{}{
			"agent_id":      agentID,
			"alert_id":      autoBan.AlertID,
			"ip_address":    autoBan.IPAddress,
			"severity":      autoBan.Severity,
			"signature":     autoBan.Signature,
			"signature_id":  autoBan.SignatureID,
			"category":      autoBan.Category,
			"ban_duration":  autoBan.BanDuration,
			"ban_timestamp": autoBan.BanTimestamp.Unix(),
		},
	}

	g.BroadcastToFrontendClients(message)
}

// ============================================================================
// INSTALLATION PROGRESS BROADCASTS
// ============================================================================

// broadcastSuricataInstallProgress broadcasts installation progress to admin clients
func (g *Gateway) broadcastSuricataInstallProgress(agentID, step string, progress int, logMsg, status, errorMsg string) {
	message := map[string]interface{}{
		"type": "suricata_install_progress",
		"data": map[string]interface{}{
			"agent_id":  agentID,
			"step":      step,
			"progress":  progress,
			"log":       logMsg,
			"status":    status,
			"error":     errorMsg,
			"timestamp": time.Now().Unix(),
		},
	}

	g.BroadcastToFrontendClients(message)
}
