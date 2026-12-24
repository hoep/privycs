package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// PosturePolicyAPIHandler handles posture policy and compliance API endpoints
type PosturePolicyAPIHandler struct {
	gateway *Gateway
}

// NewPosturePolicyAPIHandler creates a new posture policy API handler
func NewPosturePolicyAPIHandler(gateway *Gateway) *PosturePolicyAPIHandler {
	return &PosturePolicyAPIHandler{gateway: gateway}
}

// RegisterPosturePolicyRoutes registers all posture policy routes
func (h *PosturePolicyAPIHandler) RegisterPosturePolicyRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Policy CRUD
	router.Handle("/api/v1/posture/policies", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleListPolicies))).Methods("GET")
	router.Handle("/api/v1/posture/policies", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleCreatePolicy))).Methods("POST")
	router.Handle("/api/v1/posture/policies/{id}", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleGetPolicy))).Methods("GET")
	router.Handle("/api/v1/posture/policies/{id}", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleUpdatePolicy))).Methods("PUT")
	router.Handle("/api/v1/posture/policies/{id}", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleDeletePolicy))).Methods("DELETE")

	// Policy Rules
	router.Handle("/api/v1/posture/policies/{id}/rules", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleListPolicyRules))).Methods("GET")
	router.Handle("/api/v1/posture/policies/{id}/rules", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleAddPolicyRule))).Methods("POST")
	router.Handle("/api/v1/posture/policies/{id}/rules", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleReplacePolicyRules))).Methods("PUT")
	router.Handle("/api/v1/posture/policies/{id}/rules/{rule_id}", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleDeletePolicyRule))).Methods("DELETE")

	// Posture Reports
	router.Handle("/api/v1/posture/reports", authMiddleware.RequireAPIAccess(http.HandlerFunc(h.handleListReports))).Methods("GET")
	router.Handle("/api/v1/posture/reports/{agent_id}", authMiddleware.RequireAPIAccess(http.HandlerFunc(h.handleGetAgentReport))).Methods("GET")

	// Compliance Summary
	router.Handle("/api/v1/posture/compliance/summary", authMiddleware.RequireAPIAccess(http.HandlerFunc(h.handleComplianceSummary))).Methods("GET")

	// Manual posture check trigger
	router.Handle("/api/v1/posture/check/{agent_id}", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleTriggerPostureCheck))).Methods("POST")

	// Posture interval configuration
	router.Handle("/api/v1/posture/config/interval", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleSetPostureInterval))).Methods("PUT")
	router.Handle("/api/v1/posture/config/interval", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleGetPostureInterval))).Methods("GET")

	logger.Info("Posture policy API endpoints registered")
}

func (h *PosturePolicyAPIHandler) sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Info("[PostureAPI] Failed to encode JSON: %v", err)
	}
}

func (h *PosturePolicyAPIHandler) sendError(w http.ResponseWriter, status int, message string) {
	h.sendJSON(w, status, map[string]interface{}{
		"success": false,
		"error":   message,
	})
}

func (h *PosturePolicyAPIHandler) getDB() *sql.DB {
	return h.gateway.connectionPool.GetDB()
}

// --- Policy CRUD ---

func (h *PosturePolicyAPIHandler) handleListPolicies(w http.ResponseWriter, r *http.Request) {
	postureRepo := repository.NewPostureSQL(h.getDB())
	rows, err := postureRepo.ListPoliciesRows(r.Context())
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to list policies: "+err.Error())
		return
	}
	defer rows.Close()

	var policies []map[string]interface{}
	for rows.Next() {
		var id, priority int
		var name, description, action string
		var enabled bool
		var createdAt, updatedAt string
		if err := rows.Scan(&id, &name, &description, &action, &enabled, &priority, &createdAt, &updatedAt); err != nil {
			continue
		}

		// Count rules for this policy
		ruleCount, _ := postureRepo.CountPolicyRules(r.Context(), id)

		policies = append(policies, map[string]interface{}{
			"id":          id,
			"name":        name,
			"description": description,
			"action":      action,
			"enabled":     enabled,
			"priority":    priority,
			"rule_count":  ruleCount,
			"created_at":  createdAt,
			"updated_at":  updatedAt,
		})
	}
	if err := rows.Err(); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to list policies: "+err.Error())
		return
	}

	if policies == nil {
		policies = []map[string]interface{}{}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"policies": policies,
	})
}

// normalizePostureAction checks a policy action. Quarantine was removed as a
// separate action (owner decision 2026-12-21: it dropped the same traffic as
// block) and is stored as block; anything else is refused instead of being
// treated as warn by the evaluator.
func normalizePostureAction(action string) (string, bool) {
	switch action {
	case "warn", "block":
		return action, true
	case "quarantine":
		return "block", true
	}
	return "", false
}

func (h *PosturePolicyAPIHandler) handleCreatePolicy(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Action      string `json:"action"`
		Enabled     *bool  `json:"enabled"`
		Priority    int    `json:"priority"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}
	if req.Name == "" {
		h.sendError(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.Action == "" {
		req.Action = "warn"
	}
	action, ok := normalizePostureAction(req.Action)
	if !ok {
		h.sendError(w, http.StatusBadRequest, "action must be warn or block")
		return
	}
	req.Action = action
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	var id int
	err := repository.NewPostureSQL(h.getDB()).InsertPolicyRow(r.Context(),
		req.Name, req.Description, req.Action, enabled, req.Priority).Scan(&id)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to create policy: "+err.Error())
		return
	}

	h.sendJSON(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"id":      id,
	})
}

func (h *PosturePolicyAPIHandler) handleGetPolicy(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])

	var name, description, action, createdAt, updatedAt string
	var enabled bool
	var priority int
	postureRepo := repository.NewPostureSQL(h.getDB())
	err := postureRepo.GetPolicyRow(r.Context(), id).Scan(
		&name, &description, &action, &enabled, &priority, &createdAt, &updatedAt,
	)
	if err == sql.ErrNoRows {
		h.sendError(w, http.StatusNotFound, "Policy not found")
		return
	}
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to get policy: "+err.Error())
		return
	}

	// Get rules
	ruleRows, err := postureRepo.ListPolicyRulesRows(r.Context(), id)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to get rules: "+err.Error())
		return
	}
	defer ruleRows.Close()

	var rules []map[string]interface{}
	for ruleRows.Next() {
		var ruleID int
		var checkType, operator, expectedValue, ruleCreatedAt string
		if err := ruleRows.Scan(&ruleID, &checkType, &operator, &expectedValue, &ruleCreatedAt); err != nil {
			continue
		}
		rules = append(rules, map[string]interface{}{
			"id":             ruleID,
			"check_type":     checkType,
			"operator":       operator,
			"expected_value": expectedValue,
			"created_at":     ruleCreatedAt,
		})
	}
	if err := ruleRows.Err(); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to get rules: "+err.Error())
		return
	}
	if rules == nil {
		rules = []map[string]interface{}{}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"policy": map[string]interface{}{
			"id":          id,
			"name":        name,
			"description": description,
			"action":      action,
			"enabled":     enabled,
			"priority":    priority,
			"rules":       rules,
			"created_at":  createdAt,
			"updated_at":  updatedAt,
		},
	})
}

func (h *PosturePolicyAPIHandler) handleUpdatePolicy(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])

	var req struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
		Action      string  `json:"action"`
		Enabled     *bool   `json:"enabled"`
		Priority    *int    `json:"priority"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	if req.Action != "" {
		action, ok := normalizePostureAction(req.Action)
		if !ok {
			h.sendError(w, http.StatusBadRequest, "action must be warn or block")
			return
		}
		req.Action = action
	}

	description := ""
	if req.Description != nil {
		description = *req.Description
	}
	rows, err := repository.NewPostureSQL(h.getDB()).UpdatePolicy(r.Context(),
		req.Name, description, req.Action, req.Enabled, req.Priority, id)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to update policy: "+err.Error())
		return
	}
	if rows == 0 {
		h.sendError(w, http.StatusNotFound, "Policy not found")
		return
	}
	// UpdatePolicy keeps the old description for an empty value; a sent
	// empty description clears it.
	if req.Description != nil && *req.Description == "" {
		if err := repository.NewPostureSQL(h.getDB()).SetPolicyDescription(r.Context(), id, ""); err != nil {
			h.sendError(w, http.StatusInternalServerError, "Failed to clear the description: "+err.Error())
			return
		}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
	})
}

func (h *PosturePolicyAPIHandler) handleDeletePolicy(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])

	rows, err := repository.NewPostureSQL(h.getDB()).DeletePolicy(r.Context(), id)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to delete policy: "+err.Error())
		return
	}
	if rows == 0 {
		h.sendError(w, http.StatusNotFound, "Policy not found")
		return
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
	})
}

// --- Policy Rules ---

func (h *PosturePolicyAPIHandler) handleListPolicyRules(w http.ResponseWriter, r *http.Request) {
	policyID, _ := strconv.Atoi(mux.Vars(r)["id"])

	rows, err := repository.NewPostureSQL(h.getDB()).ListPolicyRulesRows(r.Context(), policyID)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to list rules: "+err.Error())
		return
	}
	defer rows.Close()

	var rules []map[string]interface{}
	for rows.Next() {
		var id int
		var checkType, operator, expectedValue, createdAt string
		if err := rows.Scan(&id, &checkType, &operator, &expectedValue, &createdAt); err != nil {
			continue
		}
		rules = append(rules, map[string]interface{}{
			"id":             id,
			"check_type":     checkType,
			"operator":       operator,
			"expected_value": expectedValue,
			"created_at":     createdAt,
		})
	}
	if err := rows.Err(); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to list rules: "+err.Error())
		return
	}
	if rules == nil {
		rules = []map[string]interface{}{}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"rules":   rules,
	})
}

func (h *PosturePolicyAPIHandler) handleAddPolicyRule(w http.ResponseWriter, r *http.Request) {
	policyID, _ := strconv.Atoi(mux.Vars(r)["id"])

	var req struct {
		CheckType     string `json:"check_type"`
		Operator      string `json:"operator"`
		ExpectedValue string `json:"expected_value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}
	if msg := validatePostureRule(req.CheckType, req.Operator, req.ExpectedValue); msg != "" {
		h.sendError(w, http.StatusBadRequest, msg)
		return
	}

	var id int
	err := repository.NewPostureSQL(h.getDB()).InsertPolicyRuleRow(r.Context(),
		policyID, req.CheckType, req.Operator, req.ExpectedValue).Scan(&id)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to add rule: "+err.Error())
		return
	}

	h.sendJSON(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"id":      id,
	})
}

// postureRuleOperators are the operators the evaluator knows. Any other one
// counted as a violation on every report.
var postureRuleOperators = map[string]bool{
	"equals": true, "not_equals": true, "gte": true, "lte": true, "contains": true, "regex": true,
}

// validatePostureRule returns the message for a 400, or "".
func validatePostureRule(checkType, operator, expected string) string {
	if checkType == "" || operator == "" || expected == "" {
		return "check_type, operator, and expected_value are required"
	}
	if !postureRuleOperators[operator] {
		return fmt.Sprintf("unknown operator %q", operator)
	}
	if operator == "regex" {
		if _, err := regexp.Compile(expected); err != nil {
			return "expected_value is not a valid regular expression"
		}
	}
	return ""
}

// handleReplacePolicyRules sets all rules of a policy at once, in one
// transaction. The console deleted and re-added them one request at a time,
// so a failure half-way left the policy without rules.
func (h *PosturePolicyAPIHandler) handleReplacePolicyRules(w http.ResponseWriter, r *http.Request) {
	policyID, _ := strconv.Atoi(mux.Vars(r)["id"])

	var req struct {
		Rules []struct {
			CheckType     string `json:"check_type"`
			Operator      string `json:"operator"`
			ExpectedValue string `json:"expected_value"`
		} `json:"rules"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}
	rules := make([]repository.PostureRuleInput, 0, len(req.Rules))
	for i, rule := range req.Rules {
		if msg := validatePostureRule(rule.CheckType, rule.Operator, rule.ExpectedValue); msg != "" {
			h.sendError(w, http.StatusBadRequest, fmt.Sprintf("rule %d: %s", i+1, msg))
			return
		}
		rules = append(rules, repository.PostureRuleInput{
			CheckType: rule.CheckType, Operator: rule.Operator, ExpectedValue: rule.ExpectedValue,
		})
	}

	err := repository.NewPostureSQL(h.getDB()).ReplacePolicyRules(r.Context(), policyID, rules)
	if errors.Is(err, sql.ErrNoRows) {
		h.sendError(w, http.StatusNotFound, "Policy not found")
		return
	}
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to save rules: "+err.Error())
		return
	}
	h.sendJSON(w, http.StatusOK, map[string]interface{}{"success": true, "count": len(rules)})
}

func (h *PosturePolicyAPIHandler) handleDeletePolicyRule(w http.ResponseWriter, r *http.Request) {
	policyID, _ := strconv.Atoi(mux.Vars(r)["id"])
	ruleID, _ := strconv.Atoi(mux.Vars(r)["rule_id"])

	rows, err := repository.NewPostureSQL(h.getDB()).DeletePolicyRuleOfPolicy(r.Context(), policyID, ruleID)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to delete rule: "+err.Error())
		return
	}
	if rows == 0 {
		h.sendError(w, http.StatusNotFound, "Rule not found")
		return
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
	})
}

// --- Posture Reports ---

func (h *PosturePolicyAPIHandler) handleListReports(w http.ResponseWriter, r *http.Request) {
	rows, err := repository.NewPostureSQL(h.getDB()).ListPostureReportsRows(r.Context())
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to list reports: "+err.Error())
		return
	}
	defer rows.Close()

	var reports []map[string]interface{}
	for rows.Next() {
		var agentID, complianceStatus, hostname string
		var reportDataJSON, violationsJSON []byte
		var lastChecked string
		if err := rows.Scan(&agentID, &reportDataJSON, &complianceStatus, &violationsJSON, &lastChecked, &hostname); err != nil {
			continue
		}

		var reportData map[string]interface{}
		var violations []interface{}
		_ = json.Unmarshal(reportDataJSON, &reportData)
		_ = json.Unmarshal(violationsJSON, &violations)

		reports = append(reports, map[string]interface{}{
			"agent_id":          agentID,
			"hostname":          hostname,
			"report_data":       reportData,
			"compliance_status": complianceStatus,
			"violations":        violations,
			"last_checked":      lastChecked,
		})
	}
	if err := rows.Err(); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to list reports: "+err.Error())
		return
	}
	if reports == nil {
		reports = []map[string]interface{}{}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"reports": reports,
	})
}

func (h *PosturePolicyAPIHandler) handleGetAgentReport(w http.ResponseWriter, r *http.Request) {
	agentID := mux.Vars(r)["agent_id"]

	var reportDataJSON, violationsJSON []byte
	var complianceStatus, lastChecked string
	postureRepo := repository.NewPostureSQL(h.getDB())
	err := postureRepo.GetAgentPostureReportRow(r.Context(), agentID).Scan(
		&reportDataJSON, &complianceStatus, &violationsJSON, &lastChecked,
	)
	if err == sql.ErrNoRows {
		h.sendError(w, http.StatusNotFound, "No posture report for this agent")
		return
	}
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to get report: "+err.Error())
		return
	}

	var reportData map[string]interface{}
	var violations []interface{}
	_ = json.Unmarshal(reportDataJSON, &reportData)
	_ = json.Unmarshal(violationsJSON, &violations)

	// Get history
	histRows, histErr := postureRepo.ListPostureHistoryByAgentRows(r.Context(), agentID)
	var history []map[string]interface{}
	if histRows != nil {
		defer histRows.Close()
		for histRows.Next() {
			var t, status string
			var vJSON []byte
			if err := histRows.Scan(&t, &status, &vJSON); err != nil {
				continue
			}
			var v []interface{}
			_ = json.Unmarshal(vJSON, &v)
			history = append(history, map[string]interface{}{
				"time":              t,
				"compliance_status": status,
				"violations":        v,
			})
		}
	}
	logIncompleteRead("the posture history", histRows, histErr)
	if history == nil {
		history = []map[string]interface{}{}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"report": map[string]interface{}{
			"agent_id":          agentID,
			"report_data":       reportData,
			"compliance_status": complianceStatus,
			"violations":        violations,
			"last_checked":      lastChecked,
			"history":           history,
		},
	})
}

// --- Compliance Summary ---

func (h *PosturePolicyAPIHandler) handleComplianceSummary(w http.ResponseWriter, r *http.Request) {
	postureRepo := repository.NewPostureSQL(h.getDB())
	compliant, _ := postureRepo.CountPostureReportsByStatus(r.Context(), "compliant")
	nonCompliant, _ := postureRepo.CountPostureReportsByStatus(r.Context(), "non_compliant")
	unknown, _ := postureRepo.CountPostureReportsByStatus(r.Context(), "unknown")

	// Also count agents without any posture report
	totalAgents, _ := postureRepo.CountAgentConfigurations(r.Context())
	reportedAgents := compliant + nonCompliant + unknown
	if totalAgents > reportedAgents {
		unknown += totalAgents - reportedAgents
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"summary": map[string]interface{}{
			"compliant":     compliant,
			"non_compliant": nonCompliant,
			"unknown":       unknown,
			"total":         totalAgents,
		},
	})
}

// --- Manual Posture Check Trigger ---

func (h *PosturePolicyAPIHandler) handleTriggerPostureCheck(w http.ResponseWriter, r *http.Request) {
	agentID := mux.Vars(r)["agent_id"]

	h.gateway.agentsMutex.RLock()
	agent, exists := h.gateway.agents[agentID]
	h.gateway.agentsMutex.RUnlock()

	if !exists || agent == nil {
		respondSiteOffline(w)
		return
	}

	msg := GatewayMessage{
		Type:      "posture_sync",
		AgentID:   agentID,
		Timestamp: time.Now(),
		Data:      map[string]interface{}{},
	}
	if err := agent.SendMessage(msg); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to send posture_sync to agent: "+err.Error())
		return
	}

	logger.Info("[PostureAPI] Triggered manual posture check for agent %s", agentID)
	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Posture check triggered for agent " + agentID,
	})
}

// --- Posture Interval Configuration ---

func (h *PosturePolicyAPIHandler) handleSetPostureInterval(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IntervalSeconds int `json:"interval_seconds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}
	if req.IntervalSeconds < 30 || req.IntervalSeconds > 86400 {
		h.sendError(w, http.StatusBadRequest, "interval_seconds must be between 30 and 86400")
		return
	}

	// Store it first: agents keep the value in memory only and get it again
	// from here whenever they connect.
	if err := h.gateway.saveCollectorInterval(r.Context(), postureIntervalKey, req.IntervalSeconds); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to store the interval: "+err.Error())
		return
	}

	// Send config update to all connected agents
	h.gateway.agentsMutex.RLock()
	agents := make([]*AgentConnection, 0, len(h.gateway.agents))
	for _, agent := range h.gateway.agents {
		if agent.isVirtualSystemAgent() {
			continue // no WebSocket -> cannot receive the config broadcast
		}
		agents = append(agents, agent)
	}
	h.gateway.agentsMutex.RUnlock()

	msg := GatewayMessage{
		Type:      "posture_config",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"interval_seconds": req.IntervalSeconds,
		},
	}

	sent := 0
	for _, agent := range agents {
		msg.AgentID = agent.ID
		if err := agent.SendMessage(msg); err == nil {
			sent++
		}
	}

	logger.Info("[PostureAPI] Posture interval set to %ds, sent to %d agents", req.IntervalSeconds, sent)
	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":     true,
		"interval":    req.IntervalSeconds,
		"agents_sent": sent,
	})
}
