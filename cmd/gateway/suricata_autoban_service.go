package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// SURICATA AUTO-BAN SERVICE - CORE ORCHESTRATION
// ============================================================================
//
// This file implements the core orchestration logic for Suricata Auto-Ban
// Service. Helper functions and database operations are in:
//   - suricata_autoban_helpers.go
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
	whitelistRepo *repository.WhitelistRepository

	// gateway reference for broadcasting events
	gateway *Gateway
}

// blockedThreatLastEmit rate-limits per-IP "threat blocked" activity
// events emitted on the duplicate-suppression path. Without this,
// repeated alerts from already-banned IPs would flood
// system_activity_events with thousands of identical rows per hour.
// Key: src IP string, Value: time.Time of last emit.
//
// Package-level on purpose: NewSuricataAutoBanService is constructed
// fresh per alert in suricata_websocket_events.go, so a per-instance
// map would reset every call and provide zero rate limiting.
var blockedThreatLastEmit sync.Map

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
	whitelistRepo *repository.WhitelistRepository,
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
		logger.Info("[AUTOBAN] Alert %s NOT triggering ban: %s", alert.AlertID, reason)
		return nil
	}

	logger.Info("[AUTOBAN] Alert %s WILL trigger ban: %s", alert.AlertID, reason)

	// Step 3: Check whitelist (ALWAYS respect whitelist)
	if config.RespectCrowdSecWhitelist {
		isWhitelisted, err := s.CheckWhitelist(ctx, alert.AgentID, alert.SrcIP)
		if err != nil {
			return fmt.Errorf("failed to check whitelist for IP %s: %w", alert.SrcIP, err)
		}
		if isWhitelisted {
			logger.Info("[AUTOBAN] IP %s is WHITELISTED - ban suppressed (alert: %s)", alert.SrcIP, alert.AlertID)
			return nil
		}
	}

	// Step 4: Check for existing active ban (avoid duplicates)
	existingBan, err := s.CheckExistingBan(ctx, alert.AgentID, alert.SrcIP)
	if err != nil {
		return fmt.Errorf("failed to check existing ban for IP %s: %w", alert.SrcIP, err)
	}
	if existingBan {
		logger.Info("[AUTOBAN] IP %s already BANNED - duplicate suppressed (alert: %s)", alert.SrcIP, alert.AlertID)
		s.createBlockedThreatActivityEvent(alert)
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
		logger.Info("[AUTOBAN] Ban duration is 0 or negative for severity %s - ban disabled", alert.Severity)
		return nil
	}

	// Step 7: Trigger CrowdSec ban via integration service
	decisionID, err := s.TriggerCrowdSecBan(ctx, alert, banDuration)
	if err != nil {
		return fmt.Errorf("failed to trigger crowdsec ban for IP %s: %w", alert.SrcIP, err)
	}

	logger.Info("[AUTOBAN] CrowdSec ban created: decision_id=%d, ip=%s, duration=%s", decisionID, alert.SrcIP, banDuration)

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

	logger.Info("[AUTOBAN] Auto-ban completed successfully: alert=%s, ip=%s, duration=%s, decision=%d",
		alert.AlertID, alert.SrcIP, banDuration, decisionID)

	return nil
}

// ============================================================================
// BAN DECISION LOGIC
// ============================================================================

const (
	// Suricata reserves SID range 2200000-2299999 for its built-in ENGINE events:
	// decoder-events, stream-events and app-layer-events. These are protocol/stream
	// anomalies (e.g. SID 2210008 SYN-resend-different-seq, 2210044 invalid TCP
	// timestamp, 2221028 HTTP host header invalid), NOT attack signatures. They
	// false-positive heavily on legitimate mobile / IPv6 / asymmetric traffic, so
	// auto-banning on them locks out real users (a single anomalous packet -> 48h
	// ban of a whole source). They must stay alert-only. Real threat signatures
	// (ET / CINS / Dshield, SIDs outside this range) still auto-ban normally.
	suricataEngineEventSIDMin = 2200000
	suricataEngineEventSIDMax = 2299999
)

// isSuricataEngineEvent reports whether an alert is a Suricata built-in engine
// event (decoder/stream/app-layer protocol anomaly) rather than a real threat
// signature. Such events must never trigger an auto-ban; they remain visible as
// alerts. Identified by the reserved SID range, with the "SURICATA " signature
// prefix as a belt-and-suspenders fallback (ET rules are prefixed "ET ").
func isSuricataEngineEvent(alert *SuricataAlertEvent) bool {
	if alert.SignatureID >= suricataEngineEventSIDMin && alert.SignatureID <= suricataEngineEventSIDMax {
		return true
	}
	return strings.HasPrefix(strings.ToUpper(strings.TrimSpace(alert.Signature)), "SURICATA ")
}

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

	// Check 1.5: Never auto-ban on Suricata engine events (decoder/stream/app-layer
	// protocol anomalies). They are noise, not attacks, and false-positive on
	// legitimate mobile/IPv6 traffic -- a single anomalous packet must not lock a
	// user out. The alert is still recorded and broadcast; only the ban is suppressed.
	if isSuricataEngineEvent(alert) {
		return false, fmt.Sprintf("Suricata engine event (SID %d, %q) is alert-only -- ban suppressed", alert.SignatureID, alert.Signature)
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
		logger.Info("[AUTOBAN] Failed to parse auto_ban_categories: %v", err)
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

	// Step 4: Create scenario string (short title for alerts table display)
	// This will be displayed as the alert title in the UI
	scenario := fmt.Sprintf("Suricata IDS Alert (severity:%s)", alert.Severity)

	// Step 5: Create reason string with full alert context (displayed as detail/message)
	// This contains the full signature text for detailed information
	reason := fmt.Sprintf("%s (Severity: %s, SID: %d)",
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

	ipValue := ip.String()
	decision := &CrowdSecDecision{
		AgentID:      alert.AgentID,
		IPAddress:    ip,
		DecisionType: decisionType,
		Origin:       origin,
		Scenario:     &scenario,
		Scope:        &scope,
		Value:        &ipValue,
		Duration:     &duration,
		ExpiresAt:    &expiresAt,
		IsActive:     true,
		Reason:       &reason,
		Metadata:     metadataJSON,
		CreatedBy:    &createdBy,
	}

	// Step 8: Insert decision into database
	if err := s.crowdsecRepo.CreateDecision(ctx, decision); err != nil {
		return 0, fmt.Errorf("failed to create crowdsec decision: %w", err)
	}

	logger.Info("[AUTOBAN] CrowdSec decision created in database: id=%d, ip=%s, origin=suricata, duration=%s",
		decision.ID, alert.SrcIP, banDuration)

	// Step 9: Send ban command to agent via WebSocket (fire-and-forget pattern)
	// This matches the exact pattern used in manual bans (crowdsec_api_admin_http.go:440)
	// IMPORTANT: scenario and reason are sent separately to avoid duplicate display
	// - scenario: Short title (e.g., "Suricata IDS Alert (severity:high)")
	// - reason: Detailed signature text (e.g., "ET CINS Active Threat... (Severity: high, SID: 2403320)")
	if s.gateway != nil {
		err := s.gateway.SendCommandToAgent(alert.AgentID, map[string]interface{}{
			"command":       "crowdsec_block_ip",
			"ip_address":    alert.SrcIP,
			"decision_type": decisionType,
			"duration":      banDuration,
			"reason":        reason,
			"scenario":      scenario,
			"origin":        origin,
		})

		if err != nil {
			// Log error but don't fail the operation - decision is already in DB
			logger.Info("[AUTOBAN] Failed to send ban command to agent %s: %v (decision %d created in DB)",
				alert.AgentID, err, decision.ID)
		} else {
			logger.Info("[AUTOBAN] Ban command sent to agent %s: ip=%s, duration=%s, decision=%d",
				alert.AgentID, alert.SrcIP, banDuration, decision.ID)
		}
	}

	// Step 10: Return decision ID for audit trail
	return int(decision.ID), nil
}
