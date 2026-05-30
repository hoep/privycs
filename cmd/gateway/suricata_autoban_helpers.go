package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"net"
	"time"
)

// ============================================================================
// SURICATA AUTO-BAN SERVICE - HELPER FUNCTIONS
// ============================================================================
//
// This file contains helper functions for the Suricata Auto-Ban Service:
//   - Whitelist checking
//   - Existing ban verification
//   - Configuration retrieval
//   - Audit trail recording
//   - Alert status updates
//   - Event broadcasting
//   - Live activity logging
//
// Core orchestration logic is in suricata_autoban_service.go

// ============================================================================
// VALIDATION AND CHECKS
// ============================================================================

// CheckWhitelist verifies if an IP address is whitelisted for the given agent.
// This check ALWAYS takes precedence over auto-ban triggers.
//
// Parameters:
//   - ctx: Request context for timeout
//   - agentID: Agent ID to check whitelist for
//   - ipAddress: IP address to verify (string format)
//
// Returns:
//   - isWhitelisted: true if IP is whitelisted
//   - error: If database query fails
func (s *SuricataAutoBanService) CheckWhitelist(ctx context.Context, agentID, ipAddress string) (bool, error) {
	entries, err := s.whitelistRepo.GetActiveEntries(ctx, agentID)
	if err != nil {
		return false, fmt.Errorf("failed to get whitelist entries: %w", err)
	}

	// Parse target IP address
	targetIP := net.ParseIP(ipAddress)
	if targetIP == nil {
		return false, fmt.Errorf("invalid IP address: %s", ipAddress)
	}

	// Check if IP matches any whitelist entry (single IP or CIDR subnet)
	for _, entry := range entries {
		// Parse whitelist CIDR
		_, cidr, err := net.ParseCIDR(entry.CIDRNotation)
		if err != nil {
			// Try as single IP if CIDR parsing fails
			whitelistIP := net.ParseIP(entry.CIDRNotation)
			if whitelistIP != nil && whitelistIP.Equal(targetIP) {
				logger.Info("[AUTOBAN] IP %s matched whitelist entry (single IP): %s", ipAddress, entry.CIDRNotation)
				return true, nil
			}
			continue
		}

		// Check if target IP is in whitelist CIDR range
		if cidr.Contains(targetIP) {
			logger.Info("[AUTOBAN] IP %s matched whitelist entry (CIDR): %s", ipAddress, entry.CIDRNotation)
			return true, nil
		}
	}

	return false, nil
}

// CheckExistingBan verifies if an IP address already has an active ban for
// the given agent. This prevents duplicate ban entries.
//
// Parameters:
//   - ctx: Request context for timeout
//   - agentID: Agent ID to check bans for
//   - ipAddress: IP address to verify (string format)
//
// Returns:
//   - exists: true if an active ban already exists
//   - error: If database query fails
func (s *SuricataAutoBanService) CheckExistingBan(ctx context.Context, agentID, ipAddress string) (bool, error) {
	// Parse IP address for CrowdSec repository
	ip := net.ParseIP(ipAddress)
	if ip == nil {
		return false, fmt.Errorf("invalid IP address: %s", ipAddress)
	}

	// Query CrowdSec repository for active decision
	decision, err := s.crowdsecRepo.GetDecisionByIP(context.Background(), agentID, ip)
	if err != nil {
		return false, fmt.Errorf("failed to query existing decisions: %w", err)
	}

	// If decision is nil, no active ban exists
	if decision == nil {
		return false, nil
	}

	// Check if decision is still active
	if decision.IsActive {
		logger.Info("[AUTOBAN] IP %s already has active ban: decision_id=%d", ipAddress, decision.ID)
		return true, nil
	}

	return false, nil
}

// ============================================================================
// DATABASE OPERATIONS
// ============================================================================

// GetSuricataConfig retrieves the Suricata configuration for a specific agent.
//
// Parameters:
//   - ctx: Request context for timeout
//   - agentID: Agent ID to retrieve configuration for
//
// Returns:
//   - config: Agent-specific Suricata configuration
//   - error: If configuration not found or query fails
func (s *SuricataAutoBanService) GetSuricataConfig(ctx context.Context, agentID string) (*SuricataConfig, error) {
	query := `
		SELECT id, agent_id, interface, home_net, external_net, mode,
		       threads, ring_size, use_mmap,
		       auto_ban_enabled, auto_ban_critical, auto_ban_high, auto_ban_medium, auto_ban_low,
		       ban_duration_critical, ban_duration_high, ban_duration_medium, ban_duration_low,
		       auto_ban_categories, respect_crowdsec_whitelist,
		       enable_et_open, enable_et_pro, enable_custom_rules,
		       eve_log_path, created_at, updated_at
		FROM suricata_config
		WHERE agent_id = $1`

	config := &SuricataConfig{}
	err := s.getDB().QueryRowContext(ctx, query, agentID).Scan(
		&config.ID, &config.AgentID, &config.Interface, &config.HomeNet, &config.ExternalNet, &config.Mode,
		&config.Threads, &config.RingSize, &config.UseMmap,
		&config.AutoBanEnabled, &config.AutoBanCritical, &config.AutoBanHigh, &config.AutoBanMedium, &config.AutoBanLow,
		&config.BanDurationCritical, &config.BanDurationHigh, &config.BanDurationMedium, &config.BanDurationLow,
		&config.AutoBanCategories, &config.RespectCrowdSecWhitelist,
		&config.EnableETOpen, &config.EnableETPro, &config.EnableCustomRules,
		&config.EveLogPath, &config.CreatedAt, &config.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("suricata config not found for agent %s", agentID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query suricata config: %w", err)
	}

	return config, nil
}

// RecordAutoBan inserts an auto-ban record into the suricata_auto_bans audit
// trail table. This provides comprehensive forensics and compliance reporting.
//
// Parameters:
//   - ctx: Request context for timeout
//   - alert: Suricata alert that triggered the ban
//   - decisionID: CrowdSec decision ID for cross-reference
//   - banDuration: Duration of the ban (e.g., "24h")
//
// Returns:
//   - error: If database insert fails
func (s *SuricataAutoBanService) RecordAutoBan(ctx context.Context, alert *SuricataAlertEvent, decisionID int, banDuration string) error {
	// Step 1: Get taxonomy classification for this alert from suricata_alerts table
	// The alert was already classified when it was inserted via RecordAlert
	var threatDomain, threatCategoryID, threatCategoryName, threatSubcategoryID, threatSubcategoryName sql.NullString
	var threatSeverity sql.NullString
	var threatPriority sql.NullInt64
	var mitreTacticID sql.NullString
	var classificationConfidence sql.NullFloat64
	var classifiedAt sql.NullTime

	taxonomyQuery := `
		SELECT threat_domain, threat_category_id, threat_category_name,
		       threat_subcategory_id, threat_subcategory_name,
		       threat_severity, threat_priority, mitre_tactic_id,
		       classification_confidence, classified_at
		FROM suricata_alerts
		WHERE alert_id = $1`

	err := s.getDB().QueryRowContext(ctx, taxonomyQuery, alert.AlertID).Scan(
		&threatDomain, &threatCategoryID, &threatCategoryName,
		&threatSubcategoryID, &threatSubcategoryName,
		&threatSeverity, &threatPriority, &mitreTacticID,
		&classificationConfidence, &classifiedAt,
	)

	if err != nil && err != sql.ErrNoRows {
		logger.Info("[AUTOBAN] Warning: Failed to fetch taxonomy for alert %s: %v", alert.AlertID, err)
		// Continue with NULL taxonomy values - don't fail the ban
	}

	// Step 2: Insert auto-ban record with taxonomy fields
	query := `
		INSERT INTO suricata_auto_bans (
			alert_id, agent_id, ip_address, ban_duration, severity,
			signature, signature_id, category,
			alert_timestamp, src_port, dest_ip, dest_port, protocol,
			payload, ban_timestamp, crowdsec_decision_id,
			threat_domain, threat_category_id, threat_category_name,
			threat_subcategory_id, threat_subcategory_name,
			threat_severity, threat_priority, mitre_tactic_id,
			classification_confidence, classified_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26)`

	_, err = s.getDB().ExecContext(ctx, query,
		alert.AlertID,
		alert.AgentID,
		alert.SrcIP,
		banDuration,
		alert.Severity,
		alert.Signature,
		alert.SignatureID,
		alert.Category,
		alert.Timestamp,
		alert.SrcPort,
		alert.DestIP,
		alert.DestPort,
		alert.Proto,
		alert.PayloadPrintable,
		time.Now(),
		decisionID,
		threatDomain,
		threatCategoryID,
		threatCategoryName,
		threatSubcategoryID,
		threatSubcategoryName,
		threatSeverity,
		threatPriority,
		mitreTacticID,
		classificationConfidence,
		classifiedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to insert auto-ban record: %w", err)
	}

	logger.Info("[AUTOBAN] Recorded auto-ban in audit trail: alert=%s, ip=%s, decision=%d", alert.AlertID, alert.SrcIP, decisionID)
	return nil
}

// UpdateAlertAutoBanStatus updates the suricata_alerts table to mark that an
// alert triggered an automatic ban and link to the CrowdSec decision.
//
// Parameters:
//   - ctx: Request context for timeout
//   - alertID: Alert ID to update
//   - decisionID: CrowdSec decision ID for cross-reference
//
// Returns:
//   - error: If database update fails
func (s *SuricataAutoBanService) UpdateAlertAutoBanStatus(ctx context.Context, alertID string, decisionID int) error {
	query := `
		UPDATE suricata_alerts
		SET auto_ban_triggered = true,
		    crowdsec_decision_id = $1
		WHERE alert_id = $2`

	result, err := s.getDB().ExecContext(ctx, query, decisionID, alertID)
	if err != nil {
		return fmt.Errorf("failed to update alert auto-ban status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("alert %s not found in database", alertID)
	}

	logger.Info("[AUTOBAN] Updated alert %s with auto-ban status (decision=%d)", alertID, decisionID)
	return nil
}

// ============================================================================
// NOTIFICATION AND BROADCASTING
// ============================================================================

// broadcastAutoBanEvent broadcasts the auto-ban event to all connected admin
// clients via WebSocket for real-time notifications.
//
// Parameters:
//   - alert: Suricata alert that triggered the ban
//   - decisionID: CrowdSec decision ID
//   - banDuration: Duration of the ban
func (s *SuricataAutoBanService) broadcastAutoBanEvent(alert *SuricataAlertEvent, decisionID int, banDuration string) {
	message := map[string]interface{}{
		"type": "suricata_auto_ban",
		"data": map[string]interface{}{
			"alert_id":     alert.AlertID,
			"agent_id":     alert.AgentID,
			"ip_address":   alert.SrcIP,
			"severity":     alert.Severity,
			"signature":    alert.Signature,
			"signature_id": alert.SignatureID,
			"category":     alert.Category,
			"ban_duration": banDuration,
			"decision_id":  decisionID,
			"timestamp":    time.Now().Unix(),
		},
	}

	if s.gateway != nil {
		s.gateway.BroadcastToFrontendClients(message)
		logger.Info("[AUTOBAN] Broadcast auto-ban event to frontend clients: ip=%s, decision=%d", alert.SrcIP, decisionID)
	}
}

// createLiveActivityEvent creates a persistent system activity event for the
// auto-ban action in the system_activity_events table.
//
// Parameters:
//   - alert: Suricata alert that triggered the ban
//   - decisionID: CrowdSec decision ID
//   - banDuration: Duration of the ban
//
// blockedThreatRateLimit is the minimum interval between consecutive
// "threat blocked" activity events for the same src IP. Without it,
// the duplicate-suppression path would write one row per Suricata alert
// per second from each persistent attacker — operators get a tidy
// signal that the ban is doing its job, not a torrent.
const blockedThreatRateLimit = 5 * time.Minute

// shouldEmitBlockedThreat returns true if the per-IP rate limit allows
// another "threat blocked" activity event. Uses LoadOrStore to make the
// check-and-set atomic against concurrent goroutines processing alerts
// for the same src IP — a plain Load+Store race let two emits slip
// through within ~3 ms during initial smoke-testing.
func (s *SuricataAutoBanService) shouldEmitBlockedThreat(ipAddress string) bool {
	now := time.Now()
	v, loaded := blockedThreatLastEmit.LoadOrStore(ipAddress, now)
	if !loaded {
		return true
	}
	last, ok := v.(time.Time)
	if !ok {
		blockedThreatLastEmit.Store(ipAddress, now)
		return true
	}
	if now.Sub(last) < blockedThreatRateLimit {
		return false
	}
	blockedThreatLastEmit.Store(ipAddress, now)
	return true
}

// createBlockedThreatActivityEvent persists a system_activity_events row
// for an alert whose IP was already actively banned. This restores the
// Live Activity feedback signal that broke after the 2026-05-28
// crowdsec_decisions INT32→BIGINT migration: pre-migration, INSERTs
// silently overflowed so almost every alert created a new ban (and
// therefore a new activity event); post-migration, repeat alerts hit
// duplicate suppression and produced no UI feedback at all.
//
// Rate-limited per src IP (see blockedThreatRateLimit) to avoid
// flooding the activity feed with one row per alert.
func (s *SuricataAutoBanService) createBlockedThreatActivityEvent(alert *SuricataAlertEvent) {
	if alert == nil || s.gateway == nil {
		return
	}
	if !s.shouldEmitBlockedThreat(alert.SrcIP) {
		return
	}
	activityEvent := &SystemActivityEvent{
		EventType:      "suricata_threat_blocked",
		EventCategory:  "security",
		EventTimestamp: time.Now(),
		ActorType:      "agent",
		ActorID:        alert.AgentID,
		TargetID:       alert.SrcIP,
		TargetName:     alert.SrcIP,
		Severity:       "info",
		Success:        true,
		Metadata: map[string]interface{}{
			"alert_id":       alert.AlertID,
			"signature":      alert.Signature,
			"signature_id":   alert.SignatureID,
			"category":       alert.Category,
			"severity":       alert.Severity,
			"ip_address":     alert.SrcIP,
			"blocked_reason": "already_banned",
		},
	}
	if err := s.gateway.LogSystemEvent(activityEvent); err != nil {
		logger.Error("Failed to log blocked-threat activity event: %v", err)
	}
}

func (s *SuricataAutoBanService) createLiveActivityEvent(alert *SuricataAlertEvent, decisionID int, banDuration string) {
	activityEvent := &SystemActivityEvent{
		EventType:      "suricata_auto_ban",
		EventCategory:  "security",
		EventTimestamp: time.Now(),
		ActorType:      "agent",
		ActorID:        alert.AgentID,
		TargetID:       alert.SrcIP,
		TargetName:     alert.SrcIP,
		Severity:       "warning",
		Success:        true,
		Metadata: map[string]interface{}{
			"alert_id":     alert.AlertID,
			"signature":    alert.Signature,
			"signature_id": alert.SignatureID,
			"category":     alert.Category,
			"severity":     alert.Severity,
			"ban_duration": banDuration,
			"decision_id":  decisionID,
		},
	}

	if s.gateway != nil {
		if err := s.gateway.LogSystemEvent(activityEvent); err != nil {
			logger.Error("Failed to log suricata auto-ban activity event: %v", err)
		} else {
			logger.Info("[AUTOBAN] Created live activity event: ip=%s, decision=%d", alert.SrcIP, decisionID)
		}
	}
}
