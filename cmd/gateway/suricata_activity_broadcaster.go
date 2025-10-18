package main

import (
	"fmt"
	"log"
	"strings"
	"time"
)

// broadcastSuricataAlertActivity broadcasts Suricata alert events to frontend WebSocket clients
// Integrates with unified activity feed for real-time security monitoring
func (g *Gateway) broadcastSuricataAlertActivity(alert *SuricataAlertEvent) {
	if alert == nil {
		log.Printf("[ERROR] broadcastSuricataAlertActivity: alert is nil")
		return
	}

	// Determine event type based on auto-ban status
	eventType := "suricata_alert"
	if false {
		eventType = "suricata_alert_banned"
	}

	// Build activity event data
	updateMessage := map[string]interface{}{
		"type": "suricata_activity_update",
		"data": map[string]interface{}{
			"activity_type":   "security_suricata",
			"event_id":        alert.AlertID,
			"event_type":      eventType,
			"event_timestamp": alert.Timestamp.Unix(),
			"agent_id":        alert.AgentID,
			"severity":        alert.Severity,
			"signature":       alert.Signature,
			"signature_id":    alert.SignatureID,
			"category":        alert.Category,
			"src_ip":          alert.SrcIP,
			"src_port":        alert.SrcPort,
			"dest_ip":         alert.DestIP,
			"dest_port":       alert.DestPort,
			"proto":           alert.Proto,
			"auto_ban":        false,
		},
	}

	// Broadcast to all frontend clients
	g.BroadcastToFrontendClients(updateMessage)

	log.Printf("[DEBUG] gateway: Broadcast suricata_alert activity | agent=%s, severity=%s, ip=%s, signature=%s",
		alert.AgentID, alert.Severity, alert.SrcIP, truncateString(alert.Signature, 50))
}

// broadcastSuricataAutoBanActivity broadcasts Suricata auto-ban events to frontend WebSocket clients
// Provides real-time notifications of automated IP banning actions
func (g *Gateway) broadcastSuricataAutoBanActivity(
	agentID string,
	ipAddress string,
	signature string,
	severity string,
	alertID string,
	banTimestamp time.Time,
) {
	updateMessage := map[string]interface{}{
		"type": "suricata_activity_update",
		"data": map[string]interface{}{
			"activity_type":   "security_autoban",
			"event_id":        fmt.Sprintf("ban_%s_%d", ipAddress, banTimestamp.UnixNano()),
			"event_type":      "suricata_auto_ban",
			"event_timestamp": banTimestamp.Unix(),
			"agent_id":        agentID,
			"severity":        severity,
			"signature":       signature,
			"ip_address":      ipAddress,
			"alert_id":        alertID,
			"action":          "banned",
		},
	}

	// Broadcast to all frontend clients
	g.BroadcastToFrontendClients(updateMessage)

	log.Printf("[DEBUG] gateway: Broadcast suricata_auto_ban activity | agent=%s, ip=%s, severity=%s",
		agentID, ipAddress, severity)
}

// broadcastSuricataInstallationActivity broadcasts Suricata installation events
// Notifies administrators of Suricata deployment lifecycle events
func (g *Gateway) broadcastSuricataInstallationActivity(
	agentID string,
	eventType string,
	success bool,
	message string,
) {
	severity := "info"
	if !success {
		severity = "error"
	}

	updateMessage := map[string]interface{}{
		"type": "suricata_activity_update",
		"data": map[string]interface{}{
			"activity_type":   "suricata_deployment",
			"event_id":        fmt.Sprintf("install_%s_%d", agentID, time.Now().UnixNano()),
			"event_type":      eventType,
			"event_timestamp": time.Now().Unix(),
			"agent_id":        agentID,
			"severity":        severity,
			"success":         success,
			"message":         message,
		},
	}

	g.BroadcastToFrontendClients(updateMessage)

	log.Printf("[DEBUG] gateway: Broadcast suricata_%s activity | agent=%s, success=%v",
		eventType, agentID, success)
}

// broadcastSuricataServiceActivity broadcasts Suricata service control events
// Tracks service lifecycle events (start, stop, restart) for monitoring
func (g *Gateway) broadcastSuricataServiceActivity(
	agentID string,
	action string,
	success bool,
	message string,
) {
	severity := "info"
	eventType := fmt.Sprintf("suricata_service_%s", action)
	if !success {
		severity = "error"
		eventType = fmt.Sprintf("suricata_service_%s_failed", action)
	}

	updateMessage := map[string]interface{}{
		"type": "suricata_activity_update",
		"data": map[string]interface{}{
			"activity_type":   "suricata_service",
			"event_id":        fmt.Sprintf("service_%s_%s_%d", action, agentID, time.Now().UnixNano()),
			"event_type":      eventType,
			"event_timestamp": time.Now().Unix(),
			"agent_id":        agentID,
			"severity":        severity,
			"success":         success,
			"action":          action,
			"message":         message,
		},
	}

	g.BroadcastToFrontendClients(updateMessage)

	log.Printf("[DEBUG] gateway: Broadcast suricata_service_%s activity | agent=%s, success=%v",
		action, agentID, success)
}

// broadcastSuricataConfigActivity broadcasts Suricata configuration change events
// Tracks configuration modifications for audit and compliance purposes
func (g *Gateway) broadcastSuricataConfigActivity(
	agentID string,
	configType string,
	changes map[string]interface{},
	success bool,
) {
	severity := "info"
	eventType := "suricata_config_updated"
	if !success {
		severity = "error"
		eventType = "suricata_config_update_failed"
	}

	updateMessage := map[string]interface{}{
		"type": "suricata_activity_update",
		"data": map[string]interface{}{
			"activity_type":   "suricata_config",
			"event_id":        fmt.Sprintf("config_%s_%s_%d", configType, agentID, time.Now().UnixNano()),
			"event_type":      eventType,
			"event_timestamp": time.Now().Unix(),
			"agent_id":        agentID,
			"severity":        severity,
			"success":         success,
			"config_type":     configType,
			"changes":         changes,
		},
	}

	g.BroadcastToFrontendClients(updateMessage)

	log.Printf("[DEBUG] gateway: Broadcast suricata_config_updated activity | agent=%s, type=%s, success=%v",
		agentID, configType, success)
}

// broadcastSuricataRuleActivity broadcasts Suricata rule management events
// Tracks rule updates, reloads, and modifications
func (g *Gateway) broadcastSuricataRuleActivity(
	agentID string,
	action string,
	ruleCount int,
	success bool,
	message string,
) {
	severity := "info"
	eventType := fmt.Sprintf("suricata_rules_%s", action)
	if !success {
		severity = "error"
		eventType = fmt.Sprintf("suricata_rules_%s_failed", action)
	}

	updateMessage := map[string]interface{}{
		"type": "suricata_activity_update",
		"data": map[string]interface{}{
			"activity_type":   "suricata_rules",
			"event_id":        fmt.Sprintf("rules_%s_%s_%d", action, agentID, time.Now().UnixNano()),
			"event_type":      eventType,
			"event_timestamp": time.Now().Unix(),
			"agent_id":        agentID,
			"severity":        severity,
			"success":         success,
			"action":          action,
			"rule_count":      ruleCount,
			"message":         message,
		},
	}

	g.BroadcastToFrontendClients(updateMessage)

	log.Printf("[DEBUG] gateway: Broadcast suricata_rules_%s activity | agent=%s, count=%d, success=%v",
		action, agentID, ruleCount, success)
}

// broadcastSuricataMetricsActivity broadcasts significant Suricata metrics events
// Alerts administrators to performance anomalies or threshold breaches
func (g *Gateway) broadcastSuricataMetricsActivity(
	agentID string,
	metricType string,
	value interface{},
	threshold interface{},
	severity string,
) {
	eventType := fmt.Sprintf("suricata_metric_%s", metricType)

	updateMessage := map[string]interface{}{
		"type": "suricata_activity_update",
		"data": map[string]interface{}{
			"activity_type":   "suricata_metrics",
			"event_id":        fmt.Sprintf("metric_%s_%s_%d", metricType, agentID, time.Now().UnixNano()),
			"event_type":      eventType,
			"event_timestamp": time.Now().Unix(),
			"agent_id":        agentID,
			"severity":        severity,
			"metric_type":     metricType,
			"value":           value,
			"threshold":       threshold,
		},
	}

	g.BroadcastToFrontendClients(updateMessage)

	log.Printf("[DEBUG] gateway: Broadcast suricata_metric_%s activity | agent=%s, value=%v, severity=%s",
		metricType, agentID, value, severity)
}

// Helper functions

// truncateString truncates a string to maximum length with ellipsis
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// formatSeverityForActivity converts Suricata severity to activity severity
func formatSeverityForActivity(suricataSeverity string) string {
	switch suricataSeverity {
	case "critical":
		return "critical"
	case "high":
		return "error"
	case "medium":
		return "warning"
	case "low":
		return "info"
	default:
		return "info"
	}
}

// Integration hooks - called from existing handlers

// broadcastSuricataAlertToActivityFeed broadcasts SuricataAlert (database model) to live activity feed
// Called from handleSuricataAlertEvent after alert is stored in database
func (g *Gateway) broadcastSuricataAlertToActivityFeed(alert *SuricataAlert) {
	if alert == nil {
		log.Printf("[ERROR] broadcastSuricataAlertToActivityFeed: alert is nil")
		return
	}

	// Filter out DROP alerts - don't show in live activity feed
	// These are informational blocklist matches (Spamhaus, Dshield, etc.), not actionable security events
	if strings.Contains(alert.Signature, "ET DROP") {
		log.Printf("[DEBUG] gateway: Skipping DROP alert from activity feed | agent=%s, ip=%s, signature=%s",
			alert.AgentID, alert.SrcIP, truncateString(alert.Signature, 50))
		return
	}

	// Convert SuricataAlert to event format for activity feed
	eventType := "suricata_alert"
	if false {
		eventType = "suricata_alert_banned"
	}

	// Build activity event data
	updateMessage := map[string]interface{}{
		"type": "suricata_activity_update",
		"data": map[string]interface{}{
			"activity_type":   "security_suricata",
			"event_id":        alert.AlertID,
			"event_type":      eventType,
			"event_timestamp": alert.Timestamp.Unix(),
			"agent_id":        alert.AgentID,
			"severity":        alert.Severity,
			"signature":       alert.Signature,
			"signature_id":    alert.SignatureID,
			"category":        alert.Category,
			"src_ip":          alert.SrcIP,
			"src_port":        alert.SrcPort,
			"dest_ip":         alert.DestIP,
			"dest_port":       alert.DestPort,
			"proto":           alert.Proto,
			"auto_ban":        false,
		},
	}

	// Broadcast to all frontend clients
	g.BroadcastToFrontendClients(updateMessage)

	log.Printf("[DEBUG] gateway: Broadcast suricata_alert activity | agent=%s, severity=%s, ip=%s, signature=%s",
		alert.AgentID, alert.Severity, alert.SrcIP, truncateString(alert.Signature, 50))
}

// LogAndBroadcastSuricataAlert is called from handleSuricataAlertEvent (for SuricataAlertEvent type)
func (g *Gateway) LogAndBroadcastSuricataAlert(alert *SuricataAlertEvent) {
	// Broadcast to live activity feed
	g.broadcastSuricataAlertActivity(alert)

	// Also broadcast via specialized suricata_security_alert channel
	alertMessage := map[string]interface{}{
		"type": "suricata_security_alert",
		"data": alert,
	}
	g.BroadcastToFrontendClients(alertMessage)
}

// LogAndBroadcastSuricataAutoBan is called from SuricataAutoBanService.ProcessAlert
func (g *Gateway) LogAndBroadcastSuricataAutoBan(
	agentID string,
	ipAddress string,
	signature string,
	severity string,
	alertID string,
) {
	// Broadcast auto-ban activity
	g.broadcastSuricataAutoBanActivity(agentID, ipAddress, signature, severity, alertID, time.Now())

	// Also broadcast via specialized channel for immediate UI updates
	banMessage := map[string]interface{}{
		"type": "suricata_auto_ban",
		"data": map[string]interface{}{
			"agent_id":   agentID,
			"ip_address": ipAddress,
			"signature":  signature,
			"severity":   severity,
			"alert_id":   alertID,
			"timestamp":  time.Now().Unix(),
		},
	}
	g.BroadcastToFrontendClients(banMessage)
}
