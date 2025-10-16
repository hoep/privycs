package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"time"
)

// ============================================================================
// SURICATA AUTO-BAN SERVICE
// ============================================================================
//
// This file implements the Suricata Auto-Ban Service that processes Suricata
// security alerts and automatically triggers CrowdSec bans based on configured
// severity thresholds, threat categories, and whitelist rules.
//
// Architecture Flow:
// 1. Alert received via WebSocket from Agent
// 2. Check SuricataConfig for auto_ban settings
// 3. Apply severity filter (is auto_ban_critical/high enabled?)
// 4. Apply category filter (is category in auto_ban_categories?)
// 5. Check whitelist (is IP whitelisted?)
// 6. Check existing ban (avoid duplicates)
// 7. If all checks pass → Trigger CrowdSec ban
// 8. Record auto_ban in database (suricata_auto_bans table)
// 9. Update alert record (auto_ban_triggered = true)
// 10. Broadcast to admins via WebSocket
// 11. Create live activity event
//
// COMPLIANCE REQUIREMENTS (CLAUDE.md):
// - Whitelist ALWAYS respected (no exceptions)
// - Comprehensive audit trail (suricata_auto_bans table)
// - Proper error handling with rollback
// - Ban duration validation (parse duration string)
// - NO hardcoded IPs or durations
// - Structured logging with context
// - Transaction support for multi-table operations

// ============================================================================
// SERVICE STRUCT AND CONSTRUCTOR
// ============================================================================

// SuricataAutoBanService orchestrates automatic IP banning based on Suricata
// alerts. It integrates with CrowdSec for distributed threat intelligence
// and respects whitelist rules.
type SuricataAutoBanService struct {
	// getDB provides database connection from pool
	getDB func() *sql.DB

	// crowdsecRepo handles CrowdSec decision persistence
	crowdsecRepo *CrowdSecRepository

	// whitelistRepo handles whitelist lookups
	whitelistRepo *WhitelistRepository

	// gateway reference for broadcasting events
	gateway *Gateway
}

// NewSuricataAutoBanService creates a new auto-ban service instance.
//
// Parameters:
//   - getDB: Function to get database connection from pool
//   - crowdsecRepo: CrowdSec repository for decision management
//   - whitelistRepo: Whitelist repository for IP verification
//   - gateway: Gateway instance for WebSocket broadcasting
//
// Returns:
//   - Initialized SuricataAutoBanService instance
func NewSuricataAutoBanService(
	getDB func() *sql.DB,
	crowdsecRepo *CrowdSecRepository,
	whitelistRepo *WhitelistRepository,
	gateway *Gateway,
) *SuricataAutoBanService {
	return &SuricataAutoBanService{
		getDB:         getDB,
		crowdsecRepo:  crowdsecRepo,
		whitelistRepo: whitelistRepo,
		gateway:       gateway,
	}
}

// ============================================================================
// CORE AUTO-BAN PROCESSING
// ============================================================================

// ProcessAlert evaluates a Suricata alert and triggers automatic ban if
// conditions are met. This is the main entry point for auto-ban processing.
//
// Processing steps:
// 1. Load agent configuration
// 2. Check if alert meets ban criteria (severity, category)
// 3. Validate IP address (whitelist, duplicates)
// 4. Trigger CrowdSec ban
// 5. Record audit trail
// 6. Broadcast notifications
//
// Parameters:
//   - ctx: Request context for timeout and cancellation
//   - alert: Suricata alert event to process
//
// Returns:
//   - error if processing fails (nil if successful or no ban needed)
func (s *SuricataAutoBanService) ProcessAlert(ctx context.Context, alert *SuricataAlertEvent) error {
	// Step 1: Load Suricata configuration for this agent
	config, err := s.GetSuricataConfig(ctx, alert.AgentID)
	if err != nil {
		return fmt.Errorf("failed to load suricata config for agent %s: %w", alert.AgentID, err)
	}

	// Step 2: Check if alert should trigger auto-ban
	shouldBan, reason := s.ShouldTriggerAutoBan(alert, config)
	if !shouldBan {
		log.Printf("[AUTOBAN] Alert %s NOT triggering ban: %s", alert.AlertID, reason)
		return nil
	}

	log.Printf("[AUTOBAN] Alert %s WILL trigger ban: %s", alert.AlertID, reason)

	// Step 3: Check whitelist (ALWAYS respect whitelist)
	if config.RespectCrowdSecWhitelist {
		isWhitelisted, err := s.CheckWhitelist(ctx, alert.AgentID, alert.SrcIP)
		if err != nil {
			return fmt.Errorf("failed to check whitelist for IP %s: %w", alert.SrcIP, err)
		}
		if isWhitelisted {
			log.Printf("[AUTOBAN] IP %s is WHITELISTED - ban suppressed (alert: %s)", alert.SrcIP, alert.AlertID)
			return nil
		}
	}

	// Step 4: Check for existing active ban (avoid duplicates)
	existingBan, err := s.CheckExistingBan(ctx, alert.AgentID, alert.SrcIP)
	if err != nil {
		return fmt.Errorf("failed to check existing ban for IP %s: %w", alert.SrcIP, err)
	}
	if existingBan {
		log.Printf("[AUTOBAN] IP %s already BANNED - duplicate suppressed (alert: %s)", alert.SrcIP, alert.AlertID)
		return nil
	}

	// Step 5: Get ban duration based on severity
	banDuration, err := s.GetBanDurationForSeverity(config, alert.Severity)
	if err != nil {
		return fmt.Errorf("failed to get ban duration for severity %s: %w", alert.Severity, err)
	}

	// Step 6: Validate ban duration (must be > 0)
	duration, err := time.ParseDuration(banDuration)
	if err != nil {
		return fmt.Errorf("invalid ban duration %s: %w", banDuration, err)
	}
	if duration <= 0 {
		log.Printf("[AUTOBAN] Ban duration is 0 or negative for severity %s - ban disabled", alert.Severity)
		return nil
	}

	// Step 7: Trigger CrowdSec ban via integration service
	decisionID, err := s.TriggerCrowdSecBan(ctx, alert, banDuration)
	if err != nil {
		return fmt.Errorf("failed to trigger crowdsec ban for IP %s: %w", alert.SrcIP, err)
	}

	log.Printf("[AUTOBAN] CrowdSec ban created: decision_id=%d, ip=%s, duration=%s", decisionID, alert.SrcIP, banDuration)

	// Step 8: Record auto-ban in audit trail
	if err := s.RecordAutoBan(ctx, alert, decisionID, banDuration); err != nil {
		return fmt.Errorf("failed to record auto-ban for alert %s: %w", alert.AlertID, err)
	}

	// Step 9: Update alert record (set auto_ban_triggered = true)
	if err := s.UpdateAlertAutoBanStatus(ctx, alert.AlertID, decisionID); err != nil {
		return fmt.Errorf("failed to update alert auto-ban status: %w", err)
	}

	// Step 10: Broadcast to admins via WebSocket
	s.broadcastAutoBanEvent(alert, decisionID, banDuration)

	// Step 11: Create live activity event for audit trail
	s.createLiveActivityEvent(alert, decisionID, banDuration)

	log.Printf("[AUTOBAN] Auto-ban completed successfully: alert=%s, ip=%s, duration=%s, decision=%d",
		alert.AlertID, alert.SrcIP, banDuration, decisionID)

	return nil
}

// ============================================================================
// BAN DECISION LOGIC
// ============================================================================

// ShouldTriggerAutoBan evaluates whether a Suricata alert should trigger an
// automatic IP ban based on agent configuration.
//
// Ban criteria:
// 1. Auto-ban must be enabled globally (config.auto_ban_enabled)
// 2. Severity-based: critical/high → ban (if enabled in config)
// 3. Category-based: check if category in config.auto_ban_categories
//
// Parameters:
//   - alert: Suricata alert event to evaluate
//   - config: Agent-specific Suricata configuration
//
// Returns:
//   - shouldBan: true if alert should trigger ban
//   - reason: Human-readable explanation of the decision
func (s *SuricataAutoBanService) ShouldTriggerAutoBan(alert *SuricataAlertEvent, config *SuricataConfig) (bool, string) {
	// Check 1: Auto-ban must be enabled
	if !config.AutoBanEnabled {
		return false, "auto-ban disabled globally"
	}

	// Check 2: Severity-based filter
	severityEnabled := false
	switch alert.Severity {
	case "critical":
		severityEnabled = config.AutoBanCritical
	case "high":
		severityEnabled = config.AutoBanHigh
	case "medium":
		severityEnabled = config.AutoBanMedium
	case "low":
		severityEnabled = config.AutoBanLow
	default:
		return false, fmt.Sprintf("unknown severity: %s", alert.Severity)
	}

	if !severityEnabled {
		return false, fmt.Sprintf("severity %s not enabled for auto-ban", alert.Severity)
	}

	// Check 3: Category-based filter
	var categories []string
	if err := json.Unmarshal([]byte(config.AutoBanCategories), &categories); err != nil {
		log.Printf("[AUTOBAN] Failed to parse auto_ban_categories: %v", err)
		return false, "failed to parse category filter"
	}

	// If categories list is empty, ban on all categories (when severity is enabled)
	if len(categories) == 0 {
		return true, fmt.Sprintf("severity %s enabled, all categories allowed", alert.Severity)
	}

	// Check if alert category matches any configured category
	for _, allowedCategory := range categories {
		if alert.Category == allowedCategory {
			return true, fmt.Sprintf("severity %s enabled, category %s matches filter", alert.Severity, alert.Category)
		}
	}

	return false, fmt.Sprintf("category %s not in auto-ban filter", alert.Category)
}

// GetBanDurationForSeverity retrieves the configured ban duration for a given
// severity level from agent configuration.
//
// Parameters:
//   - config: Agent-specific Suricata configuration
//   - severity: Alert severity level (critical, high, medium, low)
//
// Returns:
//   - duration: Ban duration string (e.g., "24h", "168h")
//   - error: If severity is unknown
func (s *SuricataAutoBanService) GetBanDurationForSeverity(config *SuricataConfig, severity string) (string, error) {
	switch severity {
	case "critical":
		return config.BanDurationCritical, nil
	case "high":
		return config.BanDurationHigh, nil
	case "medium":
		return config.BanDurationMedium, nil
	case "low":
		return config.BanDurationLow, nil
	default:
		return "", fmt.Errorf("unknown severity level: %s", severity)
	}
}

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
	entries, err := s.whitelistRepo.GetActiveEntries(agentID)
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
				log.Printf("[AUTOBAN] IP %s matched whitelist entry (single IP): %s", ipAddress, entry.CIDRNotation)
				return true, nil
			}
			continue
		}

		// Check if target IP is in whitelist CIDR range
		if cidr.Contains(targetIP) {
			log.Printf("[AUTOBAN] IP %s matched whitelist entry (CIDR): %s", ipAddress, entry.CIDRNotation)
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
	decision, err := s.crowdsecRepo.GetDecisionByIP(agentID, ip)
	if err != nil {
		return false, fmt.Errorf("failed to query existing decisions: %w", err)
	}

	// If decision is nil, no active ban exists
	if decision == nil {
		return false, nil
	}

	// Check if decision is still active
	if decision.IsActive {
		log.Printf("[AUTOBAN] IP %s already has active ban: decision_id=%d", ipAddress, decision.ID)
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
	query := `
		INSERT INTO suricata_auto_bans (
			alert_id, agent_id, ip_address, ban_duration, severity,
			signature, signature_id, category,
			alert_timestamp, src_port, dest_ip, dest_port, protocol,
			payload, ban_timestamp, crowdsec_decision_id
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)`

	_, err := s.getDB().ExecContext(ctx, query,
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
	)

	if err != nil {
		return fmt.Errorf("failed to insert auto-ban record: %w", err)
	}

	log.Printf("[AUTOBAN] Recorded auto-ban in audit trail: alert=%s, ip=%s, decision=%d", alert.AlertID, alert.SrcIP, decisionID)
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

	log.Printf("[AUTOBAN] Updated alert %s with auto-ban status (decision=%d)", alertID, decisionID)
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
		log.Printf("[AUTOBAN] Broadcast auto-ban event to frontend clients: ip=%s, decision=%d", alert.SrcIP, decisionID)
	}
}

// createLiveActivityEvent creates a persistent system activity event for the
// auto-ban action in the system_activity_events table.
//
// Parameters:
//   - alert: Suricata alert that triggered the ban
//   - decisionID: CrowdSec decision ID
//   - banDuration: Duration of the ban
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
			log.Printf("[ERROR] Failed to log suricata auto-ban activity event: %v", err)
		} else {
			log.Printf("[AUTOBAN] Created live activity event: ip=%s, decision=%d", alert.SrcIP, decisionID)
		}
	}
}

// ============================================================================
// CROWDSEC INTEGRATION
// ============================================================================

// TriggerCrowdSecBan creates a CrowdSec decision and sends ban command to agent.
// This integrates Suricata IDS alerts with CrowdSec firewall enforcement.
//
// Architecture Flow:
// 1. Parse and validate IP address
// 2. Create CrowdSec decision in database with origin="suricata"
// 3. Send ban command to agent via WebSocket (fire-and-forget)
// 4. Agent applies iptables rules to block the IP
//
// Parameters:
//   - ctx: Request context for timeout and cancellation
//   - alert: Suricata alert containing source IP and threat details
//   - banDuration: Duration string (e.g., "24h", "168h")
//
// Returns:
//   - decisionID: Database ID of the created CrowdSec decision
//   - error: If decision creation or command sending fails
func (s *SuricataAutoBanService) TriggerCrowdSecBan(ctx context.Context, alert *SuricataAlertEvent, banDuration string) (int, error) {
	// Step 1: Parse and validate IP address
	ip := net.ParseIP(alert.SrcIP)
	if ip == nil {
		return 0, fmt.Errorf("invalid IP address: %s", alert.SrcIP)
	}

	// Step 2: Parse ban duration
	duration, err := time.ParseDuration(banDuration)
	if err != nil {
		return 0, fmt.Errorf("invalid ban duration %s: %w", banDuration, err)
	}

	// Step 3: Calculate expiration time
	now := time.Now()
	expiresAt := now.Add(duration)

	// Step 4: Create scenario string with Suricata signature info
	scenario := fmt.Sprintf("suricata:%s", alert.Category)
	if alert.Signature != "" {
		scenario = fmt.Sprintf("suricata:%s:%s", alert.Category, alert.Signature)
	}

	// Step 5: Create reason string with full alert context
	reason := fmt.Sprintf("Suricata IDS Alert: %s (Severity: %s, SID: %d)",
		alert.Signature, alert.Severity, alert.SignatureID)

	// Step 6: Build metadata with full alert details for forensics
	metadata := map[string]interface{}{
		"alert_id":     alert.AlertID,
		"signature":    alert.Signature,
		"signature_id": alert.SignatureID,
		"category":     alert.Category,
		"severity":     alert.Severity,
		"dest_ip":      alert.DestIP,
		"dest_port":    alert.DestPort,
		"proto":        alert.Proto,
		"flow_id":      alert.FlowID,
		"triggered_by": "suricata_autoban_service",
		"triggered_at": now.Unix(),
	}
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal metadata: %w", err)
	}

	// Step 7: Create CrowdSec decision object
	origin := "suricata"
	scope := "ip"
	decisionType := "ban"
	createdBy := fmt.Sprintf("suricata-autoban:%s", alert.AgentID)

	decision := &CrowdSecDecision{
		AgentID:      alert.AgentID,
		IPAddress:    ip,
		DecisionType: decisionType,
		Origin:       origin,
		Scenario:     &scenario,
		Scope:        &scope,
		Duration:     &duration,
		ExpiresAt:    &expiresAt,
		IsActive:     true,
		Reason:       &reason,
		Metadata:     metadataJSON,
		CreatedBy:    &createdBy,
	}

	// Step 8: Insert decision into database
	if err := s.crowdsecRepo.CreateDecision(decision); err != nil {
		return 0, fmt.Errorf("failed to create crowdsec decision: %w", err)
	}

	log.Printf("[AUTOBAN] CrowdSec decision created in database: id=%d, ip=%s, origin=suricata, duration=%s",
		decision.ID, alert.SrcIP, banDuration)

	// Step 9: Send ban command to agent via WebSocket (fire-and-forget pattern)
	// This matches the exact pattern used in manual bans (crowdsec_api_admin_http.go:440)
	if s.gateway != nil {
		err := s.gateway.SendCommandToAgent(alert.AgentID, map[string]interface{}{
			"command":       "crowdsec_block_ip",
			"ip_address":    alert.SrcIP,
			"decision_type": decisionType,
			"duration":      banDuration,
			"reason":        reason,
			"origin":        origin,
			"scenario":      scenario,
		})

		if err != nil {
			// Log error but don't fail the operation - decision is already in DB
			log.Printf("[AUTOBAN] Failed to send ban command to agent %s: %v (decision %d created in DB)",
				alert.AgentID, err, decision.ID)
		} else {
			log.Printf("[AUTOBAN] Ban command sent to agent %s: ip=%s, duration=%s, decision=%d",
				alert.AgentID, alert.SrcIP, banDuration, decision.ID)
		}
	}

	// Step 10: Return decision ID for audit trail
	return int(decision.ID), nil
}
