package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// ============================================================================
// REQUEST/RESPONSE TYPES
// ============================================================================

// CrowdSecStatusRequest is sent by agent to report CrowdSec status
type CrowdSecStatusRequest struct {
	Installed      bool   `json:"installed"`
	BouncerMode    string `json:"bouncer_mode"` // 'iptables', 'ipset', 'nftables'
	ServiceRunning bool   `json:"service_running"`
	IPSetSizeV4    int    `json:"ipset_size_v4"`
	IPSetSizeV6    int    `json:"ipset_size_v6"`
}

// CrowdSecDecisionRequest is used to manually block/unblock an IP
type CrowdSecDecisionRequest struct {
	IPAddress    string  `json:"ip_address"`
	DecisionType string  `json:"decision_type"` // 'ban', 'captcha', 'throttle'
	Duration     *string `json:"duration,omitempty"`
	Reason       *string `json:"reason,omitempty"`
}

// CrowdSecCommandRequest is sent to agent to execute CrowdSec commands
type CrowdSecCommandRequest struct {
	Command   string                 `json:"command"` // 'block_ip', 'unblock_ip', 'get_decisions', 'get_alerts'
	Arguments map[string]interface{} `json:"arguments,omitempty"`
}

// CrowdSecCommandResponse is sent back from agent
type CrowdSecCommandResponse struct {
	Success bool                   `json:"success"`
	Message string                 `json:"message"`
	Data    map[string]interface{} `json:"data,omitempty"`
	Error   *string                `json:"error,omitempty"`
}

// ============================================================================
// AGENT-FACING ENDPOINTS (Agent → Gateway)
// ============================================================================

// handleReportCrowdSecMetrics handles metrics reporting from agent
func (g *Gateway) handleReportCrowdSecMetrics(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req CrowdSecMetrics
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate agent_id matches
	if req.AgentID != agentID {
		http.Error(w, "Agent ID mismatch", http.StatusBadRequest)
		return
	}

	// Store metrics in database
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.RecordMetrics(&req); err != nil {
		log.Printf("ERROR: Failed to record CrowdSec metrics for agent %s: %v", agentID, err)
		http.Error(w, "Failed to record metrics", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Metrics recorded successfully",
	})
}

// handleReportCrowdSecAlert handles alert reporting from agent
func (g *Gateway) handleReportCrowdSecAlert(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req CrowdSecAlert
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Set agent_id
	req.AgentID = agentID

	// Store alert in database
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.CreateAlert(&req); err != nil {
		log.Printf("ERROR: Failed to create CrowdSec alert for agent %s: %v", agentID, err)
		http.Error(w, "Failed to create alert", http.StatusInternalServerError)
		return
	}

	// TODO: Trigger notification if configured

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"message":  "Alert recorded successfully",
		"alert_id": req.ID,
	})
}

// handleReportCrowdSecDecision handles decision reporting from agent
func (g *Gateway) handleReportCrowdSecDecision(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req CrowdSecDecision
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Set agent_id
	req.AgentID = agentID

	// Store decision in database
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.CreateDecision(&req); err != nil {
		log.Printf("ERROR: Failed to create CrowdSec decision for agent %s: %v", agentID, err)
		http.Error(w, "Failed to create decision", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":     true,
		"message":     "Decision recorded successfully",
		"decision_id": req.ID,
	})
}

// ============================================================================
// ADMIN ENDPOINTS (UI → Gateway)
// ============================================================================

// handleGetCrowdSecStatus returns current CrowdSec status for an agent
func (g *Gateway) handleGetCrowdSecStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	repo := NewCrowdSecRepository(g.dbManager.GetDB)

	// Get latest metrics
	to := time.Now()
	from := to.Add(-5 * time.Minute)
	metrics, err := repo.GetMetricsHistory(agentID, from, to)
	if err != nil {
		log.Printf("ERROR: Failed to get CrowdSec metrics for agent %s: %v", agentID, err)
		http.Error(w, "Failed to get metrics", http.StatusInternalServerError)
		return
	}

	// Get statistics
	stats, err := repo.GetStatistics(agentID)
	if err != nil {
		log.Printf("ERROR: Failed to get CrowdSec statistics for agent %s: %v", agentID, err)
		http.Error(w, "Failed to get statistics", http.StatusInternalServerError)
		return
	}

	// Build response
	response := map[string]interface{}{
		"agent_id":        agentID,
		"statistics":      stats,
		"latest_metrics":  nil,
		"service_running": false,
		"bouncer_mode":    "unknown",
	}

	if len(metrics) > 0 {
		latest := metrics[len(metrics)-1]
		response["latest_metrics"] = latest
		response["service_running"] = latest.ServiceRunning
		if latest.BouncerMode != nil {
			response["bouncer_mode"] = *latest.BouncerMode
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleGetCrowdSecDecisions returns active decisions for an agent
func (g *Gateway) handleGetCrowdSecDecisions(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	decisions, err := repo.GetActiveDecisions(agentID)
	if err != nil {
		log.Printf("ERROR: Failed to get CrowdSec decisions for agent %s: %v", agentID, err)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Failed to get decisions",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":   true,
		"decisions": decisions,
	})
}

// handleGetCrowdSecAlerts returns recent alerts for an agent
func (g *Gateway) handleGetCrowdSecAlerts(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Parse limit from query params (default 100)
	limitStr := r.URL.Query().Get("limit")
	limit := 100
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
			limit = l
		}
	}

	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	alerts, err := repo.GetAlerts(agentID, limit)
	if err != nil {
		log.Printf("ERROR: Failed to get CrowdSec alerts for agent %s: %v", agentID, err)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Failed to get alerts",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"alerts":  alerts,
	})
}

// handleGetCrowdSecMetricsHistory returns metrics history for an agent
func (g *Gateway) handleGetCrowdSecMetricsHistory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Parse time range from query params
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	// Default: last 24 hours
	to := time.Now()
	from := to.Add(-24 * time.Hour)

	if fromStr != "" {
		if t, err := time.Parse(time.RFC3339, fromStr); err == nil {
			from = t
		}
	}
	if toStr != "" {
		if t, err := time.Parse(time.RFC3339, toStr); err == nil {
			to = t
		}
	}

	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	metrics, err := repo.GetMetricsHistory(agentID, from, to)
	if err != nil {
		log.Printf("ERROR: Failed to get CrowdSec metrics history for agent %s: %v", agentID, err)
		http.Error(w, "Failed to get metrics history", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"agent_id": agentID,
		"from":     from,
		"to":       to,
		"metrics":  metrics,
		"count":    len(metrics),
	})
}

// handleBlockIP manually blocks an IP address
func (g *Gateway) handleBlockIP(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req CrowdSecDecisionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate IP address
	ipAddress := net.ParseIP(req.IPAddress)
	if ipAddress == nil {
		http.Error(w, "Invalid IP address", http.StatusBadRequest)
		return
	}

	// Validate decision type
	if req.DecisionType != "ban" && req.DecisionType != "captcha" && req.DecisionType != "throttle" {
		req.DecisionType = "ban" // Default to ban
	}

	// Get user from context (set by auth middleware)
	username := r.Header.Get("X-User-Email")
	if username == "" {
		username = "admin"
	}

	// Calculate expiration
	var expiresAt *time.Time
	var duration *time.Duration
	if req.Duration != nil {
		d, err := time.ParseDuration(*req.Duration)
		if err == nil {
			duration = &d
			exp := time.Now().Add(d)
			expiresAt = &exp
		}
	}

	// Create decision
	decision := &CrowdSecDecision{
		AgentID:      agentID,
		IPAddress:    ipAddress,
		DecisionType: req.DecisionType,
		Origin:       "manual",
		Duration:     duration,
		ExpiresAt:    expiresAt,
		IsActive:     true,
		Reason:       req.Reason,
		CreatedBy:    &username,
	}

	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.CreateDecision(decision); err != nil {
		log.Printf("ERROR: Failed to create manual block for agent %s: %v", agentID, err)
		http.Error(w, "Failed to create block", http.StatusInternalServerError)
		return
	}

	// Send command to agent via WebSocket
	g.SendCommandToAgent(agentID, map[string]interface{}{
		"command":       "crowdsec_block_ip",
		"ip_address":    req.IPAddress,
		"decision_type": req.DecisionType,
		"duration":      req.Duration,
		"reason":        req.Reason,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":     true,
		"message":     fmt.Sprintf("IP %s blocked successfully", req.IPAddress),
		"decision_id": decision.ID,
	})
}

// handleUnblockIP manually unblocks an IP address
func (g *Gateway) handleUnblockIP(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req struct {
		IPAddress string `json:"ip_address"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate IP address
	ipAddress := net.ParseIP(req.IPAddress)
	if ipAddress == nil {
		http.Error(w, "Invalid IP address", http.StatusBadRequest)
		return
	}

	// Delete decision from database
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.DeleteDecision(agentID, ipAddress); err != nil {
		log.Printf("ERROR: Failed to delete decision for agent %s: %v", agentID, err)
		http.Error(w, fmt.Sprintf("Failed to unblock IP: %v", err), http.StatusInternalServerError)
		return
	}

	// Send command to agent via WebSocket
	g.SendCommandToAgent(agentID, map[string]interface{}{
		"command":    "crowdsec_unblock_ip",
		"ip_address": req.IPAddress,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("IP %s unblocked successfully", req.IPAddress),
	})
}

// handleGetCrowdSecStatistics returns aggregated statistics
func (g *Gateway) handleGetCrowdSecStatistics(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	stats, err := repo.GetStatistics(agentID)
	if err != nil {
		log.Printf("ERROR: Failed to get CrowdSec statistics for agent %s: %v", agentID, err)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Failed to get statistics",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"statistics": stats,
	})
}

// ============================================================================
// SERVICE MANAGEMENT HANDLERS
// ============================================================================

// handleCrowdSecServiceStart starts the CrowdSec service
func (g *Gateway) handleCrowdSecServiceStart(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	log.Printf("INFO: Received request to start CrowdSec service for agent %s", agentID)

	// Send command to agent via WebSocket
	success, message := g.sendCrowdSecServiceCommand(agentID, "start")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": success,
		"message": message,
	})
}

// handleCrowdSecServiceStop stops the CrowdSec service
func (g *Gateway) handleCrowdSecServiceStop(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	log.Printf("INFO: Received request to stop CrowdSec service for agent %s", agentID)

	// Send command to agent via WebSocket
	success, message := g.sendCrowdSecServiceCommand(agentID, "stop")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": success,
		"message": message,
	})
}

// handleCrowdSecServiceRestart restarts the CrowdSec service
func (g *Gateway) handleCrowdSecServiceRestart(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	log.Printf("INFO: Received request to restart CrowdSec service for agent %s", agentID)

	// Send command to agent via WebSocket
	success, message := g.sendCrowdSecServiceCommand(agentID, "restart")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": success,
		"message": message,
	})
}

// handleCrowdSecServiceEnable enables the CrowdSec service (start on boot)
func (g *Gateway) handleCrowdSecServiceEnable(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	log.Printf("INFO: Received request to enable CrowdSec service for agent %s", agentID)

	// Send command to agent via WebSocket
	success, message := g.sendCrowdSecServiceCommand(agentID, "enable")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": success,
		"message": message,
	})
}

// handleCrowdSecServiceDisable disables the CrowdSec service (do not start on boot)
func (g *Gateway) handleCrowdSecServiceDisable(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	log.Printf("INFO: Received request to disable CrowdSec service for agent %s", agentID)

	// Send command to agent via WebSocket
	success, message := g.sendCrowdSecServiceCommand(agentID, "disable")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": success,
		"message": message,
	})
}

// sendCrowdSecServiceCommand sends a service management command to the agent via WebSocket
func (g *Gateway) sendCrowdSecServiceCommand(agentID string, action string) (bool, string) {
	// Find agent connection
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		log.Printf("ERROR: Agent %s not connected", agentID)
		return false, "Agent not connected"
	}

	// Send WebSocket command to agent
	message := GatewayMessage{
		Type: "crowdsec_service_control",
		Data: map[string]interface{}{
			"action":  action,
			"sent_at": time.Now().Format(time.RFC3339),
		},
	}

	if err := agent.Conn.WriteJSON(message); err != nil {
		log.Printf("ERROR: Failed to send CrowdSec service command to agent %s: %v", agentID, err)
		return false, fmt.Sprintf("Failed to send command: %v", err)
	}

	log.Printf("INFO: Sent CrowdSec service %s command to agent %s", action, agentID)
	return true, fmt.Sprintf("CrowdSec service %s command sent successfully", action)
}

// ============================================================================
// WEBSOCKET MESSAGE HANDLERS
// ============================================================================

// handleCrowdSecStatusUpdate handles immediate status updates from agent after service control
func (g *Gateway) handleCrowdSecStatusUpdate(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID
	action, _ := msg.Data["action"].(string)
	serviceRunning, _ := msg.Data["service_running"].(bool)
	bouncerMode, _ := msg.Data["bouncer_mode"].(string)

	log.Printf("INFO: Received CrowdSec status update from agent %s: action=%s, service_running=%v", agentID, action, serviceRunning)

	// Update database immediately with new status
	repo := NewCrowdSecRepository(g.dbManager.GetDB)

	// Create a metrics record with the new status
	metrics := &CrowdSecMetrics{
		AgentID:          agentID,
		ServiceRunning:   serviceRunning,
		BouncerInstalled: true,
		BouncerMode:      &bouncerMode,
		Time:             msg.Timestamp,
	}

	if err := repo.RecordMetrics(metrics); err != nil {
		log.Printf("ERROR: Failed to record CrowdSec status update for agent %s: %v", agentID, err)
		return
	}

	log.Printf("SUCCESS: CrowdSec status updated in database for agent %s: service_running=%v", agentID, serviceRunning)
}

// ============================================================================
// BACKGROUND TASKS
// ============================================================================

// ExpireDecisionsPeriodically runs periodically to expire old decisions
func (g *Gateway) ExpireDecisionsPeriodically() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			repo := NewCrowdSecRepository(g.dbManager.GetDB)
			if err := repo.ExpireDecisions(); err != nil {
				log.Printf("ERROR: Failed to expire CrowdSec decisions: %v", err)
			} else {
				log.Printf("DEBUG: CrowdSec decisions expiration check completed")
			}
		}
	}
}
