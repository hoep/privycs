package main

import (
	"context"
	"encoding/json"
	"github.com/hoep/privycs/pkg/logger"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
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

// HandlePostureReport processes a posture report from an agent
func (h *PostureReportHandler) HandlePostureReport(agent *AgentConnection, msg GatewayMessage) {
	if h.gateway.connectionPool == nil {
		return
	}

	reportData := msg.Data
	if reportData == nil {
		logger.Info("[PostureReport] Empty posture report from agent %s", agent.ID)
		return
	}

	// Evaluate against policies
	rules := h.getActiveRules()
	violations := h.evaluateRules(reportData, rules)

	// Determine compliance status
	status := "compliant"
	if len(violations) > 0 {
		status = "non_compliant"
	}

	reportJSON, _ := json.Marshal(reportData)
	violationsJSON, _ := json.Marshal(violations)

	ctx := context.Background()
	db := h.gateway.connectionPool.GetDB()

	// Get previous status for history tracking
	var previousStatus string
	_ = db.QueryRowContext(ctx,
		"SELECT compliance_status FROM posture_reports WHERE agent_id = $1",
		agent.ID).Scan(&previousStatus)

	// Upsert posture_reports
	_, err := db.ExecContext(ctx,
		`INSERT INTO posture_reports (agent_id, report_data, compliance_status, violations, last_checked, updated_at)
		 VALUES ($1, $2, $3, $4, NOW(), NOW())
		 ON CONFLICT (agent_id) DO UPDATE SET
		   report_data = $2, compliance_status = $3, violations = $4, last_checked = NOW(), updated_at = NOW()`,
		agent.ID, reportJSON, status, violationsJSON)
	if err != nil {
		logger.Info("[PostureReport] Failed to upsert posture report for agent %s: %v", agent.ID, err)
		return
	}

	// Append to history on status change
	if previousStatus != "" && previousStatus != status {
		_, err = db.ExecContext(ctx,
			`INSERT INTO posture_report_history (time, agent_id, compliance_status, violations, report_data)
			 VALUES (NOW(), $1, $2, $3, $4)`,
			agent.ID, status, violationsJSON, reportJSON)
		if err != nil {
			logger.Info("[PostureReport] Failed to insert posture history for agent %s: %v", agent.ID, err)
		}
		logger.Info("[PostureReport] Agent %s compliance changed: %s -> %s (%d violations)",
			agent.ID, previousStatus, status, len(violations))
	}

	// Enforce actions based on highest-severity violated policy
	if len(violations) > 0 {
		h.enforceViolations(agent, violations)
	} else if previousStatus == "non_compliant" && status == "compliant" {
		// Agent became compliant again -- lift enforcement
		h.liftEnforcement(agent)
	}

	logger.Info("[PostureReport] Agent %s: status=%s violations=%d", agent.ID, status, len(violations))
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

func (h *PostureReportHandler) evaluateRules(report map[string]interface{}, rules []postureRuleEntry) []map[string]interface{} {
	var violations []map[string]interface{}

	for _, rule := range rules {
		actualValue := h.extractValue(report, rule.CheckType)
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

// enforceViolations determines the highest-severity action and enforces it.
// Priority order: block > quarantine > warn
func (h *PostureReportHandler) enforceViolations(agent *AgentConnection, violations []map[string]interface{}) {
	// Determine highest-severity action across all violations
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

	// Build violation summary for notifications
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
		// Notification only, no enforcement action on the agent
		h.sendPostureNotification(agent, "warn", triggeringPolicy, violationSummary, len(violations))

	case "quarantine":
		// Send quarantine enforcement to agent (restrict to management-only traffic)
		h.sendPostureNotification(agent, "quarantine", triggeringPolicy, violationSummary, len(violations))
		h.sendEnforcementToAgent(agent, "quarantine")

	case "block":
		// Send block enforcement to agent (disable VPN interfaces)
		h.sendPostureNotification(agent, "block", triggeringPolicy, violationSummary, len(violations))
		h.sendEnforcementToAgent(agent, "block")
	}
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
