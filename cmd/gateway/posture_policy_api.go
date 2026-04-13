package main

import (
	"database/sql"
	"encoding/json"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
	"strconv"
	"time"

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
	router.Handle("/api/v1/posture/policies/{id}/rules/{rule_id}", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleDeletePolicyRule))).Methods("DELETE")

	// Posture Reports
	router.Handle("/api/v1/posture/reports", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleListReports))).Methods("GET")
	router.Handle("/api/v1/posture/reports/{agent_id}", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleGetAgentReport))).Methods("GET")

	// Compliance Summary
	router.Handle("/api/v1/posture/compliance/summary", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleComplianceSummary))).Methods("GET")

	// Manual posture check trigger
	router.Handle("/api/v1/posture/check/{agent_id}", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleTriggerPostureCheck))).Methods("POST")

	// Posture interval configuration
	router.Handle("/api/v1/posture/config/interval", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleSetPostureInterval))).Methods("PUT")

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
	rows, err := h.getDB().QueryContext(r.Context(),
		`SELECT id, name, description, action, enabled, priority, created_at, updated_at
		 FROM posture_policies ORDER BY priority DESC, name ASC`)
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
		var ruleCount int
		_ = h.getDB().QueryRowContext(r.Context(),
			"SELECT COUNT(*) FROM posture_policy_rules WHERE policy_id = $1", id).Scan(&ruleCount)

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

	if policies == nil {
		policies = []map[string]interface{}{}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"policies": policies,
	})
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
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	var id int
	err := h.getDB().QueryRowContext(r.Context(),
		`INSERT INTO posture_policies (name, description, action, enabled, priority)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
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
	err := h.getDB().QueryRowContext(r.Context(),
		`SELECT name, description, action, enabled, priority, created_at, updated_at
		 FROM posture_policies WHERE id = $1`, id).Scan(&name, &description, &action, &enabled, &priority, &createdAt, &updatedAt)
	if err == sql.ErrNoRows {
		h.sendError(w, http.StatusNotFound, "Policy not found")
		return
	}
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to get policy: "+err.Error())
		return
	}

	// Get rules
	ruleRows, err := h.getDB().QueryContext(r.Context(),
		`SELECT id, check_type, operator, expected_value, created_at
		 FROM posture_policy_rules WHERE policy_id = $1 ORDER BY id`, id)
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
		Name        string `json:"name"`
		Description string `json:"description"`
		Action      string `json:"action"`
		Enabled     *bool  `json:"enabled"`
		Priority    *int   `json:"priority"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	result, err := h.getDB().ExecContext(r.Context(),
		`UPDATE posture_policies
		 SET name = COALESCE(NULLIF($1, ''), name),
		     description = COALESCE(NULLIF($2, ''), description),
		     action = COALESCE(NULLIF($3, ''), action),
		     enabled = COALESCE($4, enabled),
		     priority = COALESCE($5, priority),
		     updated_at = NOW()
		 WHERE id = $6`,
		req.Name, req.Description, req.Action, req.Enabled, req.Priority, id)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to update policy: "+err.Error())
		return
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		h.sendError(w, http.StatusNotFound, "Policy not found")
		return
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
	})
}

func (h *PosturePolicyAPIHandler) handleDeletePolicy(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])

	result, err := h.getDB().ExecContext(r.Context(), "DELETE FROM posture_policies WHERE id = $1", id)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to delete policy: "+err.Error())
		return
	}
	rows, _ := result.RowsAffected()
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

	rows, err := h.getDB().QueryContext(r.Context(),
		`SELECT id, check_type, operator, expected_value, created_at
		 FROM posture_policy_rules WHERE policy_id = $1 ORDER BY id`, policyID)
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
	if req.CheckType == "" || req.Operator == "" || req.ExpectedValue == "" {
		h.sendError(w, http.StatusBadRequest, "check_type, operator, and expected_value are required")
		return
	}

	var id int
	err := h.getDB().QueryRowContext(r.Context(),
		`INSERT INTO posture_policy_rules (policy_id, check_type, operator, expected_value)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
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

func (h *PosturePolicyAPIHandler) handleDeletePolicyRule(w http.ResponseWriter, r *http.Request) {
	ruleID, _ := strconv.Atoi(mux.Vars(r)["rule_id"])

	result, err := h.getDB().ExecContext(r.Context(), "DELETE FROM posture_policy_rules WHERE id = $1", ruleID)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to delete rule: "+err.Error())
		return
	}
	rows, _ := result.RowsAffected()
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
	rows, err := h.getDB().QueryContext(r.Context(),
		`SELECT pr.agent_id, pr.report_data, pr.compliance_status, pr.violations, pr.last_checked,
		        COALESCE(ac.agent_hostname, pr.agent_id) as hostname
		 FROM posture_reports pr
		 LEFT JOIN agent_configurations ac ON ac.agent_id = pr.agent_id
		 ORDER BY pr.compliance_status ASC, pr.last_checked DESC`)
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
	err := h.getDB().QueryRowContext(r.Context(),
		`SELECT report_data, compliance_status, violations, last_checked
		 FROM posture_reports WHERE agent_id = $1`, agentID).Scan(&reportDataJSON, &complianceStatus, &violationsJSON, &lastChecked)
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
	histRows, _ := h.getDB().QueryContext(r.Context(),
		`SELECT time, compliance_status, violations FROM posture_report_history
		 WHERE agent_id = $1 ORDER BY time DESC LIMIT 50`, agentID)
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
	var compliant, nonCompliant, unknown int
	_ = h.getDB().QueryRowContext(r.Context(),
		"SELECT COUNT(*) FROM posture_reports WHERE compliance_status = 'compliant'").Scan(&compliant)
	_ = h.getDB().QueryRowContext(r.Context(),
		"SELECT COUNT(*) FROM posture_reports WHERE compliance_status = 'non_compliant'").Scan(&nonCompliant)
	_ = h.getDB().QueryRowContext(r.Context(),
		"SELECT COUNT(*) FROM posture_reports WHERE compliance_status = 'unknown'").Scan(&unknown)

	// Also count agents without any posture report
	var totalAgents int
	_ = h.getDB().QueryRowContext(r.Context(),
		"SELECT COUNT(*) FROM agent_configurations").Scan(&totalAgents)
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
		h.sendError(w, http.StatusNotFound, "Agent not connected: "+agentID)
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

	// Send config update to all connected agents
	h.gateway.agentsMutex.RLock()
	agents := make([]*AgentConnection, 0, len(h.gateway.agents))
	for _, agent := range h.gateway.agents {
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
