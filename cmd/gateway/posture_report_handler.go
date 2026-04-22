package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/hoep/privycs/pkg/logger"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Posture hysteresis, grace and cooldown constants. These are intentionally
// hard-coded for now; Phase C (admin tunables in posture_policies) can expose
// them later without changing the flow here.
const (
	// postureFlapThreshold is the number of consecutive non-compliant reports
	// required before flipping a formerly-compliant agent to non_compliant.
	// At the agent's default 5-minute collection interval this means it
	// takes 15 minutes of sustained non-compliance to trigger enforcement,
	// which suppresses transient false positives from load spikes.
	postureFlapThreshold = 3
	// postureReconnectGracePeriod suppresses enforcement on reports arriving
	// shortly after an agent reconnects, because the agent may still be
	// emitting stale buffered state.
	postureReconnectGracePeriod = 2 * time.Minute
	// postureEnforcementCooldown is the minimum time between two enforcement
	// actions on the same agent, preventing flap-enforcement loops on
	// borderline-compliant systems.
	postureEnforcementCooldown = 10 * time.Minute
)

// PostureReportHandler evaluates posture reports against enabled policies
type PostureReportHandler struct {
	gateway      *Gateway
	cachedRules  []postureRuleEntry
	cacheExpiry  time.Time
	cacheMutex   sync.RWMutex
	cacheRefresh time.Duration
}

type postureRuleEntry struct {
	PolicyID      int
	PolicyName    string
	PolicyAction  string
	CheckType     string
	Operator      string
	ExpectedValue string
}

// NewPostureReportHandler creates a new posture report handler
func NewPostureReportHandler(gateway *Gateway) *PostureReportHandler {
	return &PostureReportHandler{
		gateway:      gateway,
		cacheRefresh: 30 * time.Second,
	}
}

// HandlePostureReport processes a posture report from an agent. The flow is:
//
//  1. If the agent flags the report _degraded (more than half of its exec
//     probes timed out or errored), accept it as a signal-of-life but do not
//     flip compliance status or trigger enforcement. Write a 'degraded' row
//     into history so operators can correlate collection problems with load.
//  2. Otherwise evaluate the active policy rules against the report, skipping
//     any rule whose actual value is missing (missing data is not a violation
//     -- it is a collection gap).
//  3. Apply hysteresis: a transition from compliant to non_compliant requires
//     postureFlapThreshold consecutive non-compliant reports. Going the
//     other way is instant so good systems recover without delay.
//  4. Apply grace period: reports within postureReconnectGracePeriod of the
//     agent's last reconnect are recorded but not enforced.
//  5. Apply enforcement cooldown: reenforcement within
//     postureEnforcementCooldown of the previous action is suppressed.
func (h *PostureReportHandler) HandlePostureReport(agent *AgentConnection, msg GatewayMessage) {
	if h.gateway.connectionPool == nil {
		return
	}

	reportData := msg.Data
	if reportData == nil {
		logger.Info("[PostureReport] Empty posture report from agent %s", agent.ID)
		return
	}

	ctx := context.Background()
	db := h.gateway.connectionPool.GetDB()
	reportJSON, _ := json.Marshal(reportData)

	// Load previous state for hysteresis, history-delta and cooldown logic.
	var prevStatus sql.NullString
	var prevConsecutiveNonCompliant int
	var prevLastEnforcementAt sql.NullTime
	_ = db.QueryRowContext(ctx, `
		SELECT compliance_status, consecutive_non_compliant, last_enforcement_at
		FROM posture_reports WHERE agent_id = $1
	`, agent.ID).Scan(&prevStatus, &prevConsecutiveNonCompliant, &prevLastEnforcementAt)

	// Degraded-report branch: accept as signal-of-life, do not evaluate or
	// enforce. Reset the non-compliant counter so a subsequent good report
	// starts from zero rather than continuing a stale streak.
	if degraded, _ := reportData["_degraded"].(bool); degraded {
		_, err := db.ExecContext(ctx, `
			INSERT INTO posture_reports
				(agent_id, report_data, compliance_status, violations, last_checked, updated_at,
				 consecutive_non_compliant, consecutive_errors)
			VALUES ($1, $2, 'degraded', '[]', NOW(), NOW(), 0, 1)
			ON CONFLICT (agent_id) DO UPDATE SET
				report_data               = EXCLUDED.report_data,
				last_checked              = NOW(),
				updated_at                = NOW(),
				consecutive_non_compliant = 0,
				consecutive_errors        = posture_reports.consecutive_errors + 1
		`, agent.ID, reportJSON)
		if err != nil {
			logger.Info("[PostureReport] Failed to upsert degraded report for %s: %v", agent.ID, err)
			return
		}
		// Record a history row on entry into degraded so the timeline is
		// legible. We do not write one on every subsequent degraded
		// report to avoid flooding the table during long load events.
		if prevStatus.String != "degraded" {
			_, _ = db.ExecContext(ctx, `
				INSERT INTO posture_report_history (time, agent_id, compliance_status, violations, report_data)
				VALUES (NOW(), $1, 'degraded', '[]', $2)
			`, agent.ID, reportJSON)
			logger.Info("[PostureReport] Agent %s entered degraded collection state", agent.ID)
		}
		return
	}

	// Healthy-report branch: evaluate rules and compute effective status
	// through hysteresis.
	rules := h.getActiveRules()
	violations := h.evaluateRules(reportData, rules)

	evaluatedStatus := "compliant"
	if len(violations) > 0 {
		evaluatedStatus = "non_compliant"
	}

	newConsecutiveNonCompliant := 0
	effectiveStatus := "compliant"
	if evaluatedStatus == "non_compliant" {
		newConsecutiveNonCompliant = prevConsecutiveNonCompliant + 1
		if newConsecutiveNonCompliant >= postureFlapThreshold {
			effectiveStatus = "non_compliant"
		} else {
			// Below threshold: hold the previous effective status. Only a
			// previously-non_compliant agent stays non_compliant; unknown
			// / degraded / empty previous states fall back to compliant.
			if prevStatus.String == "non_compliant" {
				effectiveStatus = "non_compliant"
			} else {
				effectiveStatus = "compliant"
			}
			logger.Info("[PostureReport] Agent %s: %d/%d consecutive non-compliant reports, holding status=%s",
				agent.ID, newConsecutiveNonCompliant, postureFlapThreshold, effectiveStatus)
		}
	}

	violationsJSON, _ := json.Marshal(violations)

	// Upsert with hysteresis counters. last_compliant_at is set via an
	// EXCLUDED trick: pass NOW() when compliant, NULL otherwise, and
	// COALESCE with the existing value to preserve it across non-compliant
	// rows.
	var lastCompliantArg interface{}
	if effectiveStatus == "compliant" {
		lastCompliantArg = time.Now()
	} else {
		lastCompliantArg = nil
	}

	_, err := db.ExecContext(ctx, `
		INSERT INTO posture_reports
			(agent_id, report_data, compliance_status, violations, last_checked, updated_at,
			 consecutive_non_compliant, consecutive_errors, last_compliant_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW(), $5, 0, $6)
		ON CONFLICT (agent_id) DO UPDATE SET
			report_data               = EXCLUDED.report_data,
			compliance_status         = EXCLUDED.compliance_status,
			violations                = EXCLUDED.violations,
			last_checked              = NOW(),
			updated_at                = NOW(),
			consecutive_non_compliant = EXCLUDED.consecutive_non_compliant,
			consecutive_errors        = 0,
			last_compliant_at         = COALESCE(EXCLUDED.last_compliant_at, posture_reports.last_compliant_at)
	`, agent.ID, reportJSON, effectiveStatus, violationsJSON, newConsecutiveNonCompliant, lastCompliantArg)
	if err != nil {
		logger.Info("[PostureReport] Failed to upsert posture report for agent %s: %v", agent.ID, err)
		return
	}

	// History on status change (including transitions into/out of degraded).
	if prevStatus.Valid && prevStatus.String != effectiveStatus {
		_, hErr := db.ExecContext(ctx, `
			INSERT INTO posture_report_history (time, agent_id, compliance_status, violations, report_data)
			VALUES (NOW(), $1, $2, $3, $4)
		`, agent.ID, effectiveStatus, violationsJSON, reportJSON)
		if hErr != nil {
			logger.Info("[PostureReport] Failed to insert posture history for agent %s: %v", agent.ID, hErr)
		}
		logger.Info("[PostureReport] Agent %s compliance changed: %s -> %s (%d violations, consecutive=%d)",
			agent.ID, prevStatus.String, effectiveStatus, len(violations), newConsecutiveNonCompliant)
	}

	// Enforcement gating: grace period after reconnect, cooldown after
	// previous enforcement, and only when the effective status actually
	// says non_compliant (so below-threshold evaluations never enforce).
	if time.Since(agent.ConnectedAt) < postureReconnectGracePeriod {
		logger.Info("[PostureReport] Agent %s within reconnect grace period (%.0fs), skipping enforcement",
			agent.ID, time.Since(agent.ConnectedAt).Seconds())
		return
	}
	if prevLastEnforcementAt.Valid && time.Since(prevLastEnforcementAt.Time) < postureEnforcementCooldown {
		// Still cooling down. Allow lifts (compliant) but suppress new enforcement.
		if effectiveStatus == "compliant" && prevStatus.String == "non_compliant" {
			h.liftEnforcement(agent)
			_, _ = db.ExecContext(ctx,
				`UPDATE posture_reports SET last_enforcement_at = NOW(), last_enforcement_action = 'none' WHERE agent_id = $1`,
				agent.ID)
		} else if effectiveStatus == "non_compliant" {
			logger.Info("[PostureReport] Agent %s in enforcement cooldown (%.0fs remaining), holding",
				agent.ID, (postureEnforcementCooldown - time.Since(prevLastEnforcementAt.Time)).Seconds())
		}
		return
	}

	if effectiveStatus == "non_compliant" && len(violations) > 0 {
		action := h.enforceViolations(agent, violations)
		_, _ = db.ExecContext(ctx,
			`UPDATE posture_reports SET last_enforcement_at = NOW(), last_enforcement_action = $2 WHERE agent_id = $1`,
			agent.ID, action)
	} else if effectiveStatus == "compliant" && prevStatus.String == "non_compliant" {
		h.liftEnforcement(agent)
		_, _ = db.ExecContext(ctx,
			`UPDATE posture_reports SET last_enforcement_at = NOW(), last_enforcement_action = 'none' WHERE agent_id = $1`,
			agent.ID)
	}
}

func (h *PostureReportHandler) getActiveRules() []postureRuleEntry {
	h.cacheMutex.RLock()
	if time.Now().Before(h.cacheExpiry) && h.cachedRules != nil {
		rules := h.cachedRules
		h.cacheMutex.RUnlock()
		return rules
	}
	h.cacheMutex.RUnlock()

	h.cacheMutex.Lock()
	defer h.cacheMutex.Unlock()

	// Double-check after acquiring write lock
	if time.Now().Before(h.cacheExpiry) && h.cachedRules != nil {
		return h.cachedRules
	}

	ctx := context.Background()
	db := h.gateway.connectionPool.GetDB()

	rows, err := db.QueryContext(ctx,
		`SELECT p.id, p.name, p.action, r.check_type, r.operator, r.expected_value
		 FROM posture_policies p
		 JOIN posture_policy_rules r ON r.policy_id = p.id
		 WHERE p.enabled = true
		 ORDER BY p.priority DESC`)
	if err != nil {
		logger.Info("[PostureReport] Failed to load posture rules: %v", err)
		return h.cachedRules
	}
	defer rows.Close()

	var rules []postureRuleEntry
	for rows.Next() {
		var rule postureRuleEntry
		if err := rows.Scan(&rule.PolicyID, &rule.PolicyName, &rule.PolicyAction,
			&rule.CheckType, &rule.Operator, &rule.ExpectedValue); err != nil {
			continue
		}
		rules = append(rules, rule)
	}

	h.cachedRules = rules
	h.cacheExpiry = time.Now().Add(h.cacheRefresh)
	return rules
}

// evaluateRules matches each policy rule against the report. Rules whose
// probe produced an empty actual_value are skipped: an empty value means the
// agent could not determine the fact (probe timed out, permission denied,
// binary missing) and the gateway must not conflate "unknown" with a
// violation. A report that is not flagged _degraded but still has partial
// gaps is treated as "compliant on what we could see".
func (h *PostureReportHandler) evaluateRules(report map[string]interface{}, rules []postureRuleEntry) []map[string]interface{} {
	var violations []map[string]interface{}

	// Fast lookup of per-field collection errors reported by the agent.
	errMap, _ := report["_errors"].(map[string]interface{})

	for _, rule := range rules {
		actualValue := h.extractValue(report, rule.CheckType)
		if actualValue == "" {
			// Missing data -- either the key was not reported or the probe
			// errored on the agent. Do not count as a violation.
			if errMap != nil {
				if _, hadErr := errMap[rule.CheckType]; hadErr {
					logger.Debug("[PostureReport] Rule %s skipped: probe error on agent", rule.CheckType)
				}
			}
			continue
		}
		if !h.matchOperator(actualValue, rule.Operator, rule.ExpectedValue) {
			violations = append(violations, map[string]interface{}{
				"policy_id":      rule.PolicyID,
				"policy_name":    rule.PolicyName,
				"policy_action":  rule.PolicyAction,
				"check_type":     rule.CheckType,
				"operator":       rule.Operator,
				"expected_value": rule.ExpectedValue,
				"actual_value":   actualValue,
			})
		}
	}

	return violations
}

func (h *PostureReportHandler) extractValue(report map[string]interface{}, checkType string) string {
	// Direct key lookup first
	if val, ok := report[checkType]; ok {
		switch v := val.(type) {
		case string:
			return v
		case bool:
			if v {
				return "true"
			}
			return "false"
		case float64:
			return strconv.FormatFloat(v, 'f', -1, 64)
		default:
			return ""
		}
	}
	return ""
}

func (h *PostureReportHandler) matchOperator(actual, operator, expected string) bool {
	switch operator {
	case "equals":
		return strings.EqualFold(actual, expected)
	case "not_equals":
		return !strings.EqualFold(actual, expected)
	case "gte":
		a, errA := strconv.ParseFloat(actual, 64)
		e, errE := strconv.ParseFloat(expected, 64)
		if errA != nil || errE != nil {
			return actual >= expected // String comparison fallback
		}
		return a >= e
	case "lte":
		a, errA := strconv.ParseFloat(actual, 64)
		e, errE := strconv.ParseFloat(expected, 64)
		if errA != nil || errE != nil {
			return actual <= expected
		}
		return a <= e
	case "contains":
		return strings.Contains(strings.ToLower(actual), strings.ToLower(expected))
	case "regex":
		re, err := regexp.Compile(expected)
		if err != nil {
			return false
		}
		return re.MatchString(actual)
	default:
		return false
	}
}

// enforceViolations determines the highest-severity action across all
// violating policies, applies it to the agent and returns the action so the
// caller can persist it for cooldown tracking.
// Priority order: block > quarantine > warn
func (h *PostureReportHandler) enforceViolations(agent *AgentConnection, violations []map[string]interface{}) string {
	highestAction := "warn"
	var triggeringPolicy string
	for _, v := range violations {
		action, _ := v["policy_action"].(string)
		policyName, _ := v["policy_name"].(string)
		if action == "block" {
			highestAction = "block"
			triggeringPolicy = policyName
			break // block is highest, no need to continue
		}
		if action == "quarantine" && highestAction != "block" {
			highestAction = "quarantine"
			triggeringPolicy = policyName
		}
		if triggeringPolicy == "" {
			triggeringPolicy = policyName
		}
	}

	violationSummary := ""
	for i, v := range violations {
		checkType, _ := v["check_type"].(string)
		actual, _ := v["actual_value"].(string)
		expected, _ := v["expected_value"].(string)
		if i > 0 {
			violationSummary += "; "
		}
		violationSummary += checkType + ": got '" + actual + "' (expected: '" + expected + "')"
		if i >= 2 {
			violationSummary += "..."
			break
		}
	}

	switch highestAction {
	case "warn":
		h.sendPostureNotification(agent, "warn", triggeringPolicy, violationSummary, len(violations))
	case "quarantine":
		h.sendPostureNotification(agent, "quarantine", triggeringPolicy, violationSummary, len(violations))
		h.sendEnforcementToAgent(agent, "quarantine")
	case "block":
		h.sendPostureNotification(agent, "block", triggeringPolicy, violationSummary, len(violations))
		h.sendEnforcementToAgent(agent, "block")
	}
	return highestAction
}

// liftEnforcement sends a clear message to the agent when it becomes compliant again
func (h *PostureReportHandler) liftEnforcement(agent *AgentConnection) {
	logger.Info("[PostureReport] Agent %s is now compliant -- lifting enforcement", agent.ID)

	h.sendPostureNotification(agent, "compliant", "", "Device is now compliant with all policies", 0)
	h.sendEnforcementToAgent(agent, "none")
}

// sendEnforcementToAgent sends a posture_enforcement message to the agent
// Actions: "none" (clear), "quarantine" (restrict traffic), "block" (disable VPN)
func (h *PostureReportHandler) sendEnforcementToAgent(agent *AgentConnection, action string) {
	msg := GatewayMessage{
		Type:      "posture_enforcement",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"action": action,
		},
	}

	if err := agent.SendMessage(msg); err != nil {
		logger.Info("[PostureReport] Failed to send posture_enforcement (%s) to agent %s: %v",
			action, agent.ID, err)
	} else {
		logger.Info("[PostureReport] Sent posture_enforcement action=%s to agent %s", action, agent.ID)
	}
}

// sendPostureNotification dispatches a notification via the notification system
func (h *PostureReportHandler) sendPostureNotification(agent *AgentConnection, action, policyName, details string, violationCount int) {
	if h.gateway.notificationDispatcher == nil {
		return
	}

	var severity AlertSeverity
	var title string

	switch action {
	case "warn":
		severity = SeverityWarning
		title = "Device posture warning: " + agent.Hostname
	case "quarantine":
		severity = SeverityCritical
		title = "Device quarantined: " + agent.Hostname
	case "block":
		severity = SeverityCritical
		title = "Device blocked: " + agent.Hostname
	case "compliant":
		severity = SeverityInfo
		title = "Device compliant: " + agent.Hostname
	default:
		return
	}

	message := details
	if policyName != "" {
		message = "Policy '" + policyName + "': " + details
	}

	h.gateway.notificationDispatcher.Dispatch(NotificationEvent{
		Type:      "posture_violation",
		Severity:  severity,
		Category:  CategorySecurityAlerts,
		Title:     title,
		Message:   message,
		Source:    agent.Hostname,
		SourceID:  agent.ID,
		Timestamp: time.Now(),
		NotifyAll: action == "block" || action == "quarantine",
		Metadata: map[string]interface{}{
			"action":          action,
			"policy_name":     policyName,
			"violation_count": violationCount,
			"agent_id":        agent.ID,
		},
	})
}
