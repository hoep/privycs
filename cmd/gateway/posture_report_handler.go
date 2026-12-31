package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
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
	postureRepo := repository.NewPostureSQL(db)
	reportJSON, _ := json.Marshal(reportData)

	// Load previous state for hysteresis, history-delta and cooldown logic.
	var prevStatus sql.NullString
	var prevConsecutiveNonCompliant int
	var prevLastEnforcementAt sql.NullTime
	prevEnforcementAction := "none"
	if err := postureRepo.GetPostureReportStateRow(ctx, agent.ID).Scan(
		&prevStatus, &prevConsecutiveNonCompliant, &prevLastEnforcementAt, &prevEnforcementAction,
	); err != nil && !errors.Is(err, sql.ErrNoRows) {
		// Without the previous state a block in place would go unnoticed and
		// never be lifted. The next report is a few minutes away.
		logger.Error("[PostureReport] Previous state of agent %s not readable, report not evaluated: %v", agent.ID, err)
		return
	}
	// A block on the site is lifted whenever the site is compliant again.
	// This used to depend on the previous STATUS: a compliant report inside
	// the reconnect grace period was stored but skipped, so the next report
	// saw "compliant -> compliant" and the DROP rules stayed for good.
	blockInPlace := prevEnforcementAction == "block" || prevEnforcementAction == "quarantine"

	// Degraded-report branch: accept as signal-of-life, do not evaluate or
	// enforce. Reset the non-compliant counter so a subsequent good report
	// starts from zero rather than continuing a stale streak.
	if degraded, _ := reportData["_degraded"].(bool); degraded {
		err := postureRepo.UpsertDegradedPostureReport(ctx, agent.ID, reportJSON)
		if err != nil {
			logger.Info("[PostureReport] Failed to upsert degraded report for %s: %v", agent.ID, err)
			return
		}
		// Record a history row on entry into degraded so the timeline is
		// legible. We do not write one on every subsequent degraded
		// report to avoid flooding the table during long load events.
		if prevStatus.String != "degraded" {
			_ = postureRepo.InsertPostureHistory(ctx, agent.ID, "degraded", []byte("[]"), reportJSON)
			logger.Info("[PostureReport] Agent %s entered degraded collection state", agent.ID)
		}
		return
	}

	// Healthy-report branch: evaluate rules and compute effective status
	// through hysteresis.
	rules, err := h.getActiveRules()
	if err != nil {
		// No rules read is not "no rules": the site would count as compliant
		// and a block in place would be lifted.
		logger.Error("[PostureReport] Policies not readable, report of agent %s not evaluated: %v", agent.ID, err)
		return
	}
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

	err = postureRepo.UpsertPostureReport(ctx, agent.ID, reportJSON, effectiveStatus, violationsJSON, newConsecutiveNonCompliant, lastCompliantArg)
	if err != nil {
		logger.Info("[PostureReport] Failed to upsert posture report for agent %s: %v", agent.ID, err)
		return
	}

	// History on status change (including transitions into/out of degraded).
	if prevStatus.Valid && prevStatus.String != effectiveStatus {
		hErr := postureRepo.InsertPostureHistory(ctx, agent.ID, effectiveStatus, violationsJSON, reportJSON)
		if hErr != nil {
			logger.Info("[PostureReport] Failed to insert posture history for agent %s: %v", agent.ID, hErr)
		}
		logger.Info("[PostureReport] Agent %s compliance changed: %s -> %s (%d violations, consecutive=%d)",
			agent.ID, prevStatus.String, effectiveStatus, len(violations), newConsecutiveNonCompliant)
	}

	// Enforcement gating: grace period after reconnect, cooldown after
	// previous enforcement, and only when the effective status actually
	// says non_compliant (so below-threshold evaluations never enforce).
	// Lifting is never held back: not by the grace period, not by the
	// cooldown.
	if effectiveStatus == "compliant" {
		if blockInPlace || prevStatus.String == "non_compliant" {
			if h.liftEnforcement(agent) {
				h.storeEnforcement(ctx, postureRepo, agent.ID, "none")
			}
		} else if sentPostureAction(agent) != "none" {
			// First report on this connection: a lift that was lost with the
			// previous one would leave the site blocked for good.
			h.sendEnforcementToAgent(agent, "none")
		}
		return
	}
	if blockInPlace && effectiveStatus == "non_compliant" && sentPostureAction(agent) != "block" {
		if action, _ := strictestPostureAction(violations); action == "block" {
			// The block is recorded, but the site may never have received it or
			// lost it with a restart. This is no new enforcement, so neither the
			// grace period nor the cooldown applies.
			h.sendEnforcementToAgent(agent, "block")
		}
	}
	if time.Since(agent.ConnectedAt) < postureReconnectGracePeriod {
		logger.Info("[PostureReport] Agent %s within reconnect grace period (%.0fs), skipping enforcement",
			agent.ID, time.Since(agent.ConnectedAt).Seconds())
		return
	}
	if prevLastEnforcementAt.Valid && time.Since(prevLastEnforcementAt.Time) < postureEnforcementCooldown {
		if effectiveStatus == "non_compliant" {
			logger.Info("[PostureReport] Agent %s in enforcement cooldown (%.0fs remaining), holding",
				agent.ID, (postureEnforcementCooldown - time.Since(prevLastEnforcementAt.Time)).Seconds())
		}
		return
	}

	if effectiveStatus == "non_compliant" && len(violations) > 0 {
		if action, sent := h.enforceViolations(agent, violations, blockInPlace); sent {
			h.storeEnforcement(ctx, postureRepo, agent.ID, action)
		}
	}
}

// storeEnforcement records what the site was told.
func (h *PostureReportHandler) storeEnforcement(ctx context.Context, repo repository.PostureRepository, agentID, action string) {
	if err := repo.SetPostureEnforcement(ctx, agentID, action); err != nil {
		logger.Error("[PostureReport] Enforcement %s of agent %s not recorded: %v", action, agentID, err)
	}
}

// sentPostureAction is the enforcement last sent on this connection, "" if none.
func sentPostureAction(agent *AgentConnection) string {
	action, _ := agent.postureSent.Load().(string)
	return action
}

// getActiveRules returns the rules of all enabled policies. If they cannot be
// read completely, the last complete set is used; without one it is an error.
func (h *PostureReportHandler) getActiveRules() ([]postureRuleEntry, error) {
	h.cacheMutex.RLock()
	if time.Now().Before(h.cacheExpiry) && h.cachedRules != nil {
		rules := h.cachedRules
		h.cacheMutex.RUnlock()
		return rules, nil
	}
	h.cacheMutex.RUnlock()

	h.cacheMutex.Lock()
	defer h.cacheMutex.Unlock()

	// Double-check after acquiring write lock
	if time.Now().Before(h.cacheExpiry) && h.cachedRules != nil {
		return h.cachedRules, nil
	}

	ctx := context.Background()
	db := h.gateway.connectionPool.GetDB()

	rules := []postureRuleEntry{}
	rows, err := repository.NewPostureSQL(db).ListActivePostureRulesRows(ctx)
	if err = readRows(rows, err, func() error {
		var rule postureRuleEntry
		if err := rows.Scan(&rule.PolicyID, &rule.PolicyName, &rule.PolicyAction,
			&rule.CheckType, &rule.Operator, &rule.ExpectedValue); err != nil {
			return err
		}
		rules = append(rules, rule)
		return nil
	}); err != nil {
		if h.cachedRules != nil {
			logger.Warning("[PostureReport] Posture rules not readable, using the last known ones: %v", err)
			return h.cachedRules, nil
		}
		return nil, err
	}

	h.cachedRules = rules
	h.cacheExpiry = time.Now().Add(h.cacheRefresh)
	return rules, nil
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
//
// Quarantine was removed as a separate action (owner decision 2026-12-21: it
// dropped the same traffic as block); a stored quarantine policy counts as
// block. blockInPlace skips re-sending a block the site already has, which
// used to stack one more DROP rule on every cooldown expiry.
//
// The second result is false if the site could not be told. The caller then
// records nothing, so the next report tries again.
func (h *PostureReportHandler) enforceViolations(agent *AgentConnection, violations []map[string]interface{}, blockInPlace bool) (string, bool) {
	highestAction, triggeringPolicy := strictestPostureAction(violations)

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
		// The policy was relaxed from block to warn.
		if blockInPlace && !h.sendEnforcementToAgent(agent, "none") {
			return highestAction, false
		}
		h.sendPostureNotification(agent, "warn", triggeringPolicy, violationSummary, len(violations))
	case "block":
		if blockInPlace {
			break
		}
		if !h.sendEnforcementToAgent(agent, "block") {
			return highestAction, false
		}
		h.sendPostureNotification(agent, "block", triggeringPolicy, violationSummary, len(violations))
	}
	return highestAction, true
}

// strictestPostureAction returns the strictest action of the violated policies
// and the policy that asks for it. A stored quarantine policy counts as block.
func strictestPostureAction(violations []map[string]interface{}) (highestAction, triggeringPolicy string) {
	highestAction = "warn"
	for _, v := range violations {
		action, _ := v["policy_action"].(string)
		policyName, _ := v["policy_name"].(string)
		if action == "block" || action == "quarantine" {
			highestAction = "block"
			triggeringPolicy = policyName
			break // block is highest, no need to continue
		}
		if triggeringPolicy == "" {
			triggeringPolicy = policyName
		}
	}
	return highestAction, triggeringPolicy
}

// liftEnforcement sends a clear message to the agent when it becomes compliant
// again and reports whether it was sent.
func (h *PostureReportHandler) liftEnforcement(agent *AgentConnection) bool {
	if !h.sendEnforcementToAgent(agent, "none") {
		return false
	}
	logger.Info("[PostureReport] Agent %s is now compliant -- lifting enforcement", agent.ID)

	h.sendPostureNotification(agent, "compliant", "", "Device is now compliant with all policies", 0)
	return true
}

// sendEnforcementToAgent sends a posture_enforcement message to the agent and
// reports whether it was sent.
// Actions: "none" (clear), "quarantine" (restrict traffic), "block" (disable VPN)
func (h *PostureReportHandler) sendEnforcementToAgent(agent *AgentConnection, action string) bool {
	msg := GatewayMessage{
		Type:      "posture_enforcement",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"action": action,
		},
	}

	if err := agent.SendMessage(msg); err != nil {
		logger.Warning("[PostureReport] Failed to send posture_enforcement (%s) to agent %s: %v",
			action, agent.ID, err)
		return false
	}
	agent.postureSent.Store(action)
	logger.Info("[PostureReport] Sent posture_enforcement action=%s to agent %s", action, agent.ID)
	return true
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
		severity = SeveritySuccess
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
