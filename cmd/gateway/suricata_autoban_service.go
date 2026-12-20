package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/lib/pq"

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
// 7. If all checks pass → persist the decision as PENDING and dispatch the ban
//    to the agent asynchronously
// 8. Record auto_ban in database (suricata_auto_bans table)
// 9. Update alert record (auto_ban_triggered = true)
// 10. Broadcast to admins via WebSocket
// 11. Create live activity event
// 12. Asynchronously: read the agent's reply and promote the decision to ACTIVE,
//     or mark it FAILED (visible, retryable) if the ban never landed
//
// ENFORCEMENT STATE (why a decision starts out inactive):
// This service runs on the Suricata alert HOT PATH -- one call per alert, and a
// busy sensor produces alerts in bursts. It therefore must NOT block on a
// round-trip to the agent: a slow, restarting or unreachable agent would stall
// the whole alert pipeline. The previous code dispatched crowdsec_block_ip
// fire-and-forget while persisting the decision with is_active = true, so a ban
// command that failed (CrowdSec not installed, cscli error, agent gone) left a
// row claiming the IP was banned when no rule existed in any kernel.
//
// crowdsec_decisions has no dedicated status column, so the enforcement state is
// carried by the columns that already exist:
//   - is_active = FALSE + metadata.enforcement_state = "pending" → dispatched,
//     not yet confirmed by the agent
//   - is_active = TRUE  + metadata.enforcement_state = "active"  → the agent
//     confirmed the ban is in place (this is also what the agent's periodic
//     crowdsec_decisions_full_sync reports back, so the two agree)
//   - is_active = FALSE + metadata.enforcement_state = "failed"  → the ban did
//     NOT land; metadata.enforcement_error names the reason. The row stays
//     visible and a later alert from the same IP retries the ban.
//
// is_active thus means what every consumer already assumes it means: this IP is
// actually blocked right now.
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

// banEnforcementInFlight tracks bans that have been persisted as pending and
// dispatched to an agent, but whose reply has not arrived yet.
//
// Without it, an alert burst from a single scanner (Suricata happily emits
// dozens of alerts per second for one source) would, in the window before the
// first reply lands, see is_active = false on the pending row, conclude "not
// banned yet" and dispatch the same crowdsec_block_ip again for every alert.
// The claim is released by the enforcement goroutine once the outcome is known,
// so a subsequent alert for a ban that FAILED does retry it.
//
// Key: agentID + "|" + src IP. Value: time.Time the enforcement was claimed.
// Package-level for the same reason as blockedThreatLastEmit: the service is
// constructed fresh per alert.
var banEnforcementInFlight sync.Map

// banEnforcementFailureNotified rate-limits the "ban was not applied"
// notification per agent. Every failure is written to the decision row and to
// system_activity_events (the record of what is true); only the push
// notification is throttled, because a systemic failure (CrowdSec not installed
// on the agent) would otherwise fire one alert per alert-triggered ban and train
// the operator to ignore exactly the alarm that matters.
// Key: agentID. Value: time.Time of the last dispatched notification.
var banEnforcementFailureNotified sync.Map

const (
	// banEnforcementTimeout bounds the wait for the agent's crowdsec_block_ip
	// reply. This wait happens in a background goroutine, never on the alert
	// path. The agent answers after running `cscli decisions add`, which is a
	// local call; anything past this window means the agent is not going to
	// answer, and the decision is marked failed rather than left claiming an
	// enforcement that may never have happened.
	banEnforcementTimeout = 30 * time.Second

	// banEnforcementFailureNotifyInterval is the minimum gap between two
	// "ban not applied" notifications for the same agent.
	banEnforcementFailureNotifyInterval = 15 * time.Minute
)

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

	// Step 4b: Alert threshold (threshold_count alerts within threshold_window)
	reached, count, err := s.thresholdReached(ctx, alert, config)
	if err != nil {
		return err
	}
	if !reached {
		logger.Info("[AUTOBAN] IP %s has %d of %d alerts within %s - no ban yet (alert: %s)",
			alert.SrcIP, count, config.ThresholdCount, config.ThresholdWindow, alert.AlertID)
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

	// Step 6b: Suppress alerts for an IP whose ban is dispatched but unconfirmed.
	// The pending decision row is deliberately not active yet (see the file
	// header), so CheckExistingBan cannot see it -- without this claim an alert
	// burst would re-dispatch the same ban once per alert.
	if !claimBanEnforcement(alert.AgentID, alert.SrcIP) {
		logger.Info("[AUTOBAN] Ban for IP %s is already dispatched and awaiting agent confirmation - alert %s suppressed",
			alert.SrcIP, alert.AlertID)
		return nil
	}

	// Step 7: Persist the ban decision as PENDING and dispatch it to the agent.
	// The dispatch is asynchronous: this is the alert hot path and must never
	// block on an agent round-trip.
	decisionID, err := s.TriggerCrowdSecBan(ctx, alert, banDuration)
	if err != nil {
		// Nothing was dispatched, so nothing will release the claim.
		releaseBanEnforcement(alert.AgentID, alert.SrcIP)
		return fmt.Errorf("failed to trigger crowdsec ban for IP %s: %w", alert.SrcIP, err)
	}

	logger.Info("[AUTOBAN] CrowdSec ban decision recorded as PENDING: decision_id=%d, ip=%s, duration=%s (awaiting agent confirmation)",
		decisionID, alert.SrcIP, banDuration)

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

	// Step 12 happens in the background: enforceBanOnAgent reads the agent's
	// reply and promotes the decision to active, or marks it failed.
	logger.Info("[AUTOBAN] Auto-ban decision persisted: alert=%s, ip=%s, duration=%s, decision=%d - enforcement pending",
		alert.AlertID, alert.SrcIP, banDuration, decisionID)

	return nil
}

// ============================================================================
// ENFORCEMENT CLAIM (duplicate dispatch guard)
// ============================================================================

// banEnforcementKey builds the in-flight map key for an agent/IP pair.
func banEnforcementKey(agentID, ipAddress string) string {
	return agentID + "|" + ipAddress
}

// claimBanEnforcement reserves the right to dispatch a ban for this agent/IP.
// It returns false when an enforcement for the same pair is still awaiting the
// agent's answer. The claim is atomic (LoadOrStore) so concurrent alert
// goroutines for the same source IP cannot both dispatch.
func claimBanEnforcement(agentID, ipAddress string) bool {
	_, alreadyInFlight := banEnforcementInFlight.LoadOrStore(banEnforcementKey(agentID, ipAddress), time.Now())
	return !alreadyInFlight
}

// releaseBanEnforcement drops the claim. Always called once the outcome of the
// dispatch is known (confirmed, failed or timed out), so a failed ban can be
// retried by the next alert from the same source.
func releaseBanEnforcement(agentID, ipAddress string) {
	banEnforcementInFlight.Delete(banEnforcementKey(agentID, ipAddress))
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

	// Check 1.6: Categories the operator excluded from auto-ban. Checked before
	// severity: the category says what KIND of traffic it is ("Misc activity" is
	// a ping, "Not Suspicious Traffic" is Suricata saying so), which severity
	// cannot express. The alert is still recorded and broadcast.
	if excluded, ok := autoBanCategoryExcluded(alert.Category, config.AutoBanExcludedCategories); ok {
		return false, fmt.Sprintf("category %q is excluded from auto-ban", excluded)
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

// defaultAutoBanExcludedCategories is the deny list a config row gets when none
// is set. It must equal the column default in migration 20261008120000.
const defaultAutoBanExcludedCategories = `["Not Suspicious Traffic", "Misc activity"]`

// autoBanCategoryExcluded reports whether category is on the deny list, and the
// list entry that matched. An empty list value means "not set" and resolves to
// the default; a list that does not parse excludes nothing, so a corrupt row
// cannot silently disable banning.
func autoBanCategoryExcluded(category, excludedJSON string) (string, bool) {
	if category == "" {
		return "", false
	}
	if excludedJSON == "" {
		excludedJSON = defaultAutoBanExcludedCategories
	}
	var excluded []string
	if err := json.Unmarshal([]byte(excludedJSON), &excluded); err != nil {
		logger.Info("[AUTOBAN] Failed to parse auto_ban_excluded_categories: %v", err)
		return "", false
	}
	for _, c := range excluded {
		if strings.EqualFold(strings.TrimSpace(c), category) {
			return c, true
		}
	}
	return "", false
}

// encodeExcludedCategories stores a validated deny list as JSON: entries trimmed,
// blanks dropped, case-insensitive duplicates removed. An empty result is "[]",
// which means "exclude nothing" -- distinct from unset.
func encodeExcludedCategories(list []string) string {
	out := make([]string, 0, len(list))
	seen := make(map[string]bool, len(list))
	for _, c := range list {
		c = strings.TrimSpace(c)
		key := strings.ToLower(c)
		if c == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, c)
	}
	b, _ := json.Marshal(out)
	return string(b)
}

// decodeExcludedCategories returns the deny list for API responses, resolving
// unset to the default so the settings page shows what is actually in effect.
func decodeExcludedCategories(excludedJSON string) []string {
	if excludedJSON == "" {
		excludedJSON = defaultAutoBanExcludedCategories
	}
	out := []string{}
	if err := json.Unmarshal([]byte(excludedJSON), &out); err != nil {
		return []string{}
	}
	return out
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

// TriggerCrowdSecBan persists a CrowdSec decision as PENDING and dispatches the
// ban command to the agent asynchronously. This integrates Suricata IDS alerts
// with CrowdSec firewall enforcement.
//
// Architecture Flow:
//  1. Parse and validate IP address
//  2. Persist the decision with origin="suricata" and is_active=FALSE
//     (metadata.enforcement_state = "pending") -- the ban is NOT in the kernel yet
//  3. Dispatch crowdsec_block_ip to the agent in a background goroutine
//  4. That goroutine reads the agent's reply and either promotes the decision to
//     ACTIVE (the agent confirmed `cscli decisions add` succeeded) or marks it
//     FAILED with the reason
//
// The dispatch is asynchronous ON PURPOSE: the caller is the Suricata alert hot
// path. Blocking it on an agent round-trip would stall alert processing behind a
// WebSocket write whenever an agent is slow, restarting or unreachable. Truth is
// preserved not by waiting, but by never claiming the ban is active until the
// agent says it is.
//
// Parameters:
//   - ctx: Request context for timeout and cancellation
//   - alert: Suricata alert containing source IP and threat details
//   - banDuration: Duration string (e.g., "24h", "168h")
//
// Returns:
//   - decisionID: Database ID of the created CrowdSec decision (pending)
//   - error: If the decision could not be persisted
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

	// Step 6: Build metadata with full alert details for forensics.
	// enforcement_state records what is TRUE right now: the ban has been decided
	// and is about to be dispatched, but no kernel anywhere is enforcing it yet.
	metadata := map[string]interface{}{
		"alert_id":                  alert.AlertID,
		"signature":                 alert.Signature,
		"signature_id":              alert.SignatureID,
		"category":                  alert.Category,
		"severity":                  alert.Severity,
		"dest_ip":                   alert.DestIP,
		"dest_port":                 alert.DestPort,
		"proto":                     alert.Proto,
		"flow_id":                   alert.FlowID,
		"triggered_by":              "suricata_autoban_service",
		"triggered_at":              now.Unix(),
		"enforcement_state":         banEnforcementStatePending,
		"enforcement_agent":         alert.AgentID,
		"enforcement_dispatched_at": now.UTC().Format(time.RFC3339),
	}
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal metadata: %w", err)
	}

	// Step 7: Create CrowdSec decision object.
	// IsActive stays FALSE until the agent confirms the ban: a row that says
	// "active" while the command is still in flight (or failed) is precisely the
	// lie this service used to tell.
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
		IsActive:     false,
		Reason:       &reason,
		Metadata:     metadataJSON,
		CreatedBy:    &createdBy,
	}

	// Step 8: Persist the decision as PENDING (is_active = FALSE).
	if err := s.persistPendingDecision(ctx, decision); err != nil {
		return 0, fmt.Errorf("failed to create crowdsec decision: %w", err)
	}

	logger.Info("[AUTOBAN] CrowdSec decision persisted as pending: id=%d, ip=%s, origin=suricata, duration=%s",
		decision.ID, alert.SrcIP, banDuration)

	// Step 9: Dispatch the ban to the agent in the background and reconcile the
	// decision with the answer. Never on the caller's goroutine: this is the
	// alert hot path.
	// IMPORTANT: scenario and reason are sent separately to avoid duplicate display
	// - scenario: Short title (e.g., "Suricata IDS Alert (severity:high)")
	// - reason: Detailed signature text (e.g., "ET CINS Active Threat... (Severity: high, SID: 2403320)")
	args := map[string]interface{}{
		"ip_address":    alert.SrcIP,
		"decision_type": decisionType,
		"duration":      banDuration,
		"reason":        reason,
		"scenario":      scenario,
		"origin":        origin,
	}
	go s.enforceBanOnAgent(alert.AgentID, alert.SrcIP, decision.ID, args)

	// Step 10: Return decision ID for audit trail
	return int(decision.ID), nil
}

// ============================================================================
// ENFORCEMENT RECONCILIATION (pending -> active | failed)
// ============================================================================

const (
	banEnforcementStatePending = "pending"
	banEnforcementStateActive  = "active"
	banEnforcementStateFailed  = "failed"
	// banEnforcementStateUnknown is for an outcome nobody observed. A timeout
	// means the agent never answered -- not that it refused. Claiming "failed"
	// there puts a wrong fact in the database and raises a critical alert about
	// an IP that is, more often than not, blocked.
	banEnforcementStateUnknown = "unknown"
)

// persistPendingDecision writes the pending decision row.
//
// crowdsec_decisions carries a UNIQUE (agent_id, ip_address) constraint
// (unique_agent_ip_decision), so a plain INSERT collides whenever ANY row for
// this agent/IP already exists -- an expired ban, an unbanned IP, or a previous
// ban of ours whose enforcement failed. Re-arming that existing row is exactly
// what a retry must do, so a unique violation is not an error here: the row is
// rewritten with the new scenario, duration and pending state.
func (s *SuricataAutoBanService) persistPendingDecision(ctx context.Context, decision *CrowdSecDecision) error {
	err := s.crowdsecRepo.CreateDecision(ctx, decision)
	if err == nil {
		return nil
	}

	var pqErr *pq.Error
	if !errors.As(err, &pqErr) || pqErr.Code != "23505" {
		return err
	}

	logger.Info("[AUTOBAN] Decision row for %s/%s already exists - re-arming it as pending",
		decision.AgentID, decision.IPAddress.String())
	return s.reopenDecisionAsPending(ctx, decision)
}

// reopenDecisionAsPending rewrites the existing (agent_id, ip_address) row with
// the current ban parameters and the pending enforcement state.
func (s *SuricataAutoBanService) reopenDecisionAsPending(ctx context.Context, decision *CrowdSecDecision) error {
	const query = `
		UPDATE crowdsec_decisions
		SET decision_type = $3,
		    origin        = $4,
		    scenario      = $5,
		    scope         = $6,
		    value         = $7,
		    duration      = $8::interval,
		    expires_at    = $9,
		    reason        = $10,
		    metadata      = $11::jsonb,
		    created_by    = $12,
		    is_active     = FALSE,
		    deleted_at    = NULL,
		    updated_at    = NOW()
		WHERE agent_id = $1 AND ip_address = $2::inet
		RETURNING id`

	var durationInterval *string
	if decision.Duration != nil {
		interval := decision.Duration.String()
		durationInterval = &interval
	}

	return s.getDB().QueryRowContext(ctx, query,
		decision.AgentID,
		decision.IPAddress.String(),
		decision.DecisionType,
		decision.Origin,
		decision.Scenario,
		decision.Scope,
		decision.Value,
		durationInterval,
		decision.ExpiresAt,
		decision.Reason,
		string(decision.Metadata),
		decision.CreatedBy,
	).Scan(&decision.ID)
}

// enforceBanOnAgent dispatches crowdsec_block_ip, waits for the agent's answer
// (in this background goroutine, never on the alert path) and reconciles the
// decision row with the outcome.
//
// SendCommandAndWait registers a pendingCommands channel keyed by the request
// ID, so the agent's reply -- which it already sends as a "response" message
// echoing that ID -- is finally READ instead of being dropped. It returns an
// error both when the transport fails (agent not connected, write error,
// timeout) and when the agent reports success=false (CrowdSec not installed,
// cscli failure): in every one of those cases the IP is NOT blocked, and the row
// must say so.
func (s *SuricataAutoBanService) enforceBanOnAgent(agentID, ipAddress string, decisionID int64, args map[string]interface{}) {
	defer releaseBanEnforcement(agentID, ipAddress)

	if s.getDB == nil {
		logger.Error("[AUTOBAN] No database handle - enforcement of decision %d for %s cannot be reconciled", decisionID, ipAddress)
		return
	}

	if s.gateway == nil {
		s.markBanEnforcementFailed(agentID, ipAddress, decisionID, "gateway websocket hub unavailable")
		return
	}

	var lastErr error
	for attempt := 0; attempt <= len(banEnforcementRetryDelays); attempt++ {
		if attempt > 0 {
			delay := banEnforcementRetryDelays[attempt-1]
			logger.Warning("[AUTOBAN] Ban of %s on agent %s hit a transient error (%v); retrying in %s (attempt %d/%d)",
				ipAddress, agentID, lastErr, delay, attempt, len(banEnforcementRetryDelays))
			time.Sleep(delay)
		}

		_, err := s.gateway.SendCommandAndWait(agentID, "crowdsec_block_ip", args, banEnforcementTimeout)
		if err == nil {
			if attempt > 0 {
				logger.Info("[AUTOBAN] Ban of %s on agent %s succeeded on retry %d", ipAddress, agentID, attempt)
			}
			s.markBanEnforcementActive(agentID, ipAddress, decisionID)
			return
		}

		lastErr = err
		if !isTransientBanError(err.Error()) {
			break
		}
	}

	// A run of timeouts is not a rejection. The agent never answered, so the
	// outcome is unobserved -- and unobserved is not the same as failed. Saying
	// "failed" here writes a wrong fact into the row AND raises a critical alert
	// about an IP that is usually blocked. Record it honestly and let the
	// agent's next crowdsec_decisions_full_sync settle it.
	if isUnobservedBanOutcome(lastErr.Error()) {
		s.markBanEnforcementUnknown(agentID, ipAddress, decisionID, lastErr.Error())
		return
	}

	s.markBanEnforcementFailed(agentID, ipAddress, decisionID, lastErr.Error())
}

// unobservedBanOutcomeMarkers are errors that mean "the agent did not answer",
// as opposed to "the agent answered no". After the retries are spent these do
// not justify claiming the IP is unblocked.
var unobservedBanOutcomeMarkers = []string{
	"command timeout",
	"timeout after",
	"deadline exceeded",
	"context deadline",
	"i/o timeout",
}

// isUnobservedBanOutcome reports whether the ban's fate is simply unknown.
func isUnobservedBanOutcome(msg string) bool {
	lower := strings.ToLower(msg)
	for _, marker := range unobservedBanOutcomeMarkers {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

// markBanEnforcementUnknown records that nobody saw how the ban ended.
//
// The row is left ACTIVE on purpose. Two ways to be wrong here, and they are not
// equally bad: calling an applied ban failed removes protection from the view
// and cries wolf, while calling an unapplied ban active overstates protection
// until the next full sync corrects it -- which happens within minutes. The
// metadata says plainly that this was never confirmed, so nothing downstream has
// to guess.
func (s *SuricataAutoBanService) markBanEnforcementUnknown(agentID, ipAddress string, decisionID int64, reason string) {
	logger.Warning("[AUTOBAN] Ban outcome UNKNOWN on agent %s: ip=%s, decision=%d, reason=%s - the agent did not answer; the next full sync will settle it",
		agentID, ipAddress, decisionID, reason)

	const query = `
		UPDATE crowdsec_decisions
		SET metadata   = COALESCE(metadata, '{}'::jsonb) || $2::jsonb,
		    updated_at = NOW()
		WHERE id = $1`

	patch, err := json.Marshal(map[string]interface{}{
		"enforcement_state":      banEnforcementStateUnknown,
		"enforcement_error":      reason,
		"enforcement_unknown_at": time.Now().UTC().Format(time.RFC3339),
		"enforcement_note":       "the agent did not answer within the timeout; the ban may or may not have been applied. The next crowdsec_decisions_full_sync reconciles this row against what CrowdSec actually holds.",
	})
	if err != nil {
		logger.Error("[AUTOBAN] Failed to build enforcement patch for decision %d: %v", decisionID, err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := s.getDB().ExecContext(ctx, query, decisionID, string(patch)); err != nil {
		logger.Error("[AUTOBAN] Failed to mark decision %d as unknown: %v", decisionID, err)
	}
}

// banEnforcementRetryDelays spaces the retries of a ban that failed for a
// reason that fixes itself. CrowdSec closes its database while it reloads, and
// the agent reloads it whenever whitelist or settings are pushed, so a ban
// issued in that window fails with "database is closed" even though nothing is
// wrong. Without a retry the decision only gets another chance when the same
// source triggers a fresh alert, which for a scanner that hit once may be
// weeks -- the IP stays unblocked in the meantime.
var banEnforcementRetryDelays = []time.Duration{5 * time.Second, 15 * time.Second, 45 * time.Second}

// transientBanErrorMarkers are substrings of errors that mean "not now" rather
// than "no". They are matched case-insensitively against the whole error chain
// reported by the agent, which wraps the cscli output.
var transientBanErrorMarkers = []string{
	"database is closed",     // CrowdSec mid-reload: its ent pool is shut
	"database is locked",     // SQLite contention while CrowdSec writes
	"connection refused",     // LAPI socket briefly down during reload
	"connection reset",       //
	"context deadline",       // LAPI slow while it reloads collections
	"i/o timeout",            //
	"eof",                    // LAPI closed the connection mid-request
	"starting a transaction", // ent could not open a transaction yet
	"no such host",           // transient resolver hiccup for a remote LAPI
	"temporary failure",      //
	// A timeout is the most transient answer of all: it says "no reply yet",
	// never "rejected". The command may well have landed -- on 2026-09-05 the
	// agent timed out at 30s while cscli, starved by a CPUQuota=15% drop-in,
	// needed 30-45s for any query, and the ban WAS applied every time.
	"command timeout",
	"timeout after",
	"deadline exceeded",
}

// isTransientBanError reports whether a failed ban is worth retrying shortly.
// Anything not listed is treated as a real rejection (CrowdSec not installed,
// invalid arguments, agent gone) and fails immediately, so a genuine
// misconfiguration is still surfaced at once instead of after a minute of
// pointless retries.
func isTransientBanError(msg string) bool {
	lower := strings.ToLower(msg)
	for _, marker := range transientBanErrorMarkers {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

// markBanEnforcementActive promotes a pending decision to active: the agent
// confirmed the ban is in place.
func (s *SuricataAutoBanService) markBanEnforcementActive(agentID, ipAddress string, decisionID int64) {
	const query = `
		UPDATE crowdsec_decisions
		SET is_active = TRUE,
		    metadata  = COALESCE(metadata, '{}'::jsonb) || $2::jsonb,
		    updated_at = NOW()
		WHERE id = $1`

	patch, err := json.Marshal(map[string]interface{}{
		"enforcement_state":        banEnforcementStateActive,
		"enforcement_confirmed_at": time.Now().UTC().Format(time.RFC3339),
		"enforcement_error":        nil,
	})
	if err != nil {
		logger.Error("[AUTOBAN] Failed to build enforcement patch for decision %d: %v", decisionID, err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := s.getDB().ExecContext(ctx, query, decisionID, string(patch)); err != nil {
		// The ban IS in place but the row still says pending. That understates
		// protection rather than overstating it, and the agent's next
		// crowdsec_decisions_full_sync re-activates the row.
		logger.Error("[AUTOBAN] Agent %s confirmed the ban of %s but decision %d could not be promoted to active: %v",
			agentID, ipAddress, decisionID, err)
		return
	}

	logger.Info("[AUTOBAN] Ban CONFIRMED by agent %s: ip=%s, decision=%d", agentID, ipAddress, decisionID)
}

// markBanEnforcementFailed records that the ban never landed. The row stays
// inactive (it is not protecting anything) and carries the reason, so the
// failure is visible in the bans view and a later alert from the same IP retries
// it.
func (s *SuricataAutoBanService) markBanEnforcementFailed(agentID, ipAddress string, decisionID int64, reason string) {
	logger.Error("[AUTOBAN] Ban NOT applied on agent %s: ip=%s, decision=%d, reason=%s - the IP is NOT blocked",
		agentID, ipAddress, decisionID, reason)

	const query = `
		UPDATE crowdsec_decisions
		SET is_active = FALSE,
		    metadata  = COALESCE(metadata, '{}'::jsonb) || $2::jsonb,
		    updated_at = NOW()
		WHERE id = $1`

	patch, err := json.Marshal(map[string]interface{}{
		"enforcement_state":     banEnforcementStateFailed,
		"enforcement_error":     reason,
		"enforcement_failed_at": time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		logger.Error("[AUTOBAN] Failed to build enforcement patch for decision %d: %v", decisionID, err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := s.getDB().ExecContext(ctx, query, decisionID, string(patch)); err != nil {
		logger.Error("[AUTOBAN] Failed to mark decision %d as failed: %v", decisionID, err)
	}

	s.recordBanFailureActivity(agentID, ipAddress, decisionID, reason)
	s.notifyBanEnforcementFailed(agentID, ipAddress, reason)
}

// recordBanFailureActivity writes the failed enforcement to the activity feed.
// Unlike the notification it is NOT rate-limited: it is the durable record of
// which IPs the system decided to ban and did not.
func (s *SuricataAutoBanService) recordBanFailureActivity(agentID, ipAddress string, decisionID int64, reason string) {
	if s.gateway == nil {
		return
	}
	event := &SystemActivityEvent{
		EventType:      "suricata_auto_ban_failed",
		EventCategory:  "security",
		EventTimestamp: time.Now(),
		ActorType:      "agent",
		ActorID:        agentID,
		TargetID:       ipAddress,
		TargetName:     ipAddress,
		Severity:       "error",
		Success:        false,
		Metadata: map[string]interface{}{
			"ip_address":  ipAddress,
			"decision_id": decisionID,
			"error":       reason,
		},
	}
	if err := s.gateway.LogSystemEvent(event); err != nil {
		logger.Error("[AUTOBAN] Failed to log ban-failure activity event: %v", err)
	}
}

// notifyBanEnforcementFailed escalates a failed ban to the admins, rate-limited
// per agent (see banEnforcementFailureNotifyInterval). A systemic failure -- for
// example CrowdSec not installed on the agent -- fails every ban, and an alarm
// that fires hundreds of times is an alarm nobody reads.
func (s *SuricataAutoBanService) notifyBanEnforcementFailed(agentID, ipAddress, reason string) {
	if s.gateway == nil || s.gateway.notificationDispatcher == nil {
		return
	}
	if !shouldNotifyBanFailure(agentID) {
		return
	}

	s.gateway.notificationDispatcher.Dispatch(NotificationEvent{
		Type:     "suricata_auto_ban_failed",
		Severity: SeverityCritical,
		Category: CategorySecurityAlerts,
		Title:    "Auto-ban not applied on agent " + agentID,
		Message: "Suricata decided to ban " + ipAddress + " on agent " + agentID +
			", but the agent did not apply it: " + reason +
			". The IP is NOT blocked. The ban is recorded as failed and will be retried on the next alert from this source. " +
			"Further ban failures on this agent are suppressed for " + banEnforcementFailureNotifyInterval.String() + ".",
		Source:    agentID,
		SourceID:  agentID,
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"agent_id":   agentID,
			"ip_address": ipAddress,
			"error":      reason,
		},
		NotifyAll: true,
	})
}

// shouldNotifyBanFailure applies the per-agent rate limit for ban-failure
// notifications. LoadOrStore makes the check-and-set atomic against concurrent
// enforcement goroutines.
func shouldNotifyBanFailure(agentID string) bool {
	now := time.Now()
	v, loaded := banEnforcementFailureNotified.LoadOrStore(agentID, now)
	if !loaded {
		return true
	}
	last, ok := v.(time.Time)
	if !ok || now.Sub(last) >= banEnforcementFailureNotifyInterval {
		banEnforcementFailureNotified.Store(agentID, now)
		return true
	}
	return false
}
