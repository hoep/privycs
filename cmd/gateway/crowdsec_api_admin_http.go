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
// ADMIN HTTP ENDPOINTS (UI → Gateway)
// ============================================================================
// This file contains HTTP handlers for admin/UI-to-gateway communication
// Admins can query status, decisions, alerts, and manage blocks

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
	timeRange := parseTimeRangeFromQuery(r)

	repo := NewCrowdSecRepository(g.dbManager.GetDB)

	// Use aggregated query for better performance on longer time ranges
	var metrics []CrowdSecMetrics
	var err error

	if timeRange.interval != "" && timeRange.interval != "1h" {
		// Use aggregated query for ranges > 1h
		metrics, err = repo.GetAggregatedMetricsHistory(agentID, timeRange.from, timeRange.to, timeRange.interval)
	} else {
		// Use raw query for 1h range or custom ranges
		metrics, err = repo.GetMetricsHistory(agentID, timeRange.from, timeRange.to)
	}

	if err != nil {
		log.Printf("ERROR: Failed to get CrowdSec metrics history for agent %s: %v", agentID, err)
		http.Error(w, "Failed to get metrics history", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"agent_id": agentID,
		"from":     timeRange.from,
		"to":       timeRange.to,
		"range":    r.URL.Query().Get("range"),
		"interval": timeRange.interval,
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
	var banConfig *banDurationConfig
	if req.Duration != nil && *req.Duration != "" {
		var err error
		banConfig, err = calculateBanDuration(*req.Duration)
		if err != nil {
			log.Printf("ERROR: Failed to calculate ban duration for IP %s: %v", req.IPAddress, err)
			http.Error(w, fmt.Sprintf("Invalid duration: %v", err), http.StatusBadRequest)
			return
		}
		log.Printf("INFO: Creating ban for IP %s", req.IPAddress)
	}

	// Create decision with proper JSON metadata
	emptyMetadata := json.RawMessage([]byte("{}"))

	decision := &CrowdSecDecision{
		AgentID:      agentID,
		IPAddress:    ipAddress,
		DecisionType: req.DecisionType,
		Origin:       "manual",
		Duration:     nil,
		ExpiresAt:    nil,
		IsActive:     true,
		Reason:       req.Reason,
		CreatedBy:    &username,
		Metadata:     emptyMetadata,
	}

	// Apply ban configuration if calculated
	if banConfig != nil {
		decision.Duration = banConfig.duration
		decision.ExpiresAt = banConfig.expiresAt
	}

	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.CreateDecision(decision); err != nil {
		log.Printf("ERROR: Failed to create manual block for agent %s: %v", agentID, err)
		http.Error(w, "Failed to create block", http.StatusInternalServerError)
		return
	}

	log.Printf("[SUCCESS] Manual block created for agent %s (IP: %s, Type: %s)", agentID, decision.IPAddress, decision.DecisionType)

	// Broadcast updates to frontend
	g.broadcastSecurityBanCreated(decision)
	g.broadcastActiveBansCount()
	g.broadcastSecurityAlertCount()

	// Send command to agent via WebSocket
	durationStr := ""
	if req.Duration != nil {
		durationStr = *req.Duration
	}

	g.SendCommandToAgent(agentID, map[string]interface{}{
		"command":       "crowdsec_block_ip",
		"ip_address":    req.IPAddress,
		"decision_type": req.DecisionType,
		"duration":      durationStr,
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

	log.Printf("[SUCCESS] Manual unblock completed for agent %s (IP: %s)", agentID, req.IPAddress)

	// Broadcast updates to frontend
	g.broadcastActiveBansCount()
	g.broadcastSecurityAlertCount()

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

	// Recalculate active_bans with expired filter (exclude expired bans)
	query := `SELECT COUNT(*) FROM crowdsec_decisions
	          WHERE agent_id = $1
	          AND is_active = true
	          AND (expires_at IS NULL OR expires_at > NOW())`
	var activeBansCount int
	if err := g.dbManager.GetDB().QueryRow(query, agentID).Scan(&activeBansCount); err != nil {
		log.Printf("[ERROR] Failed to count non-expired active bans for agent %s: %v", agentID, err)
		// Continue with original stats.ActiveBans if query fails
	} else {
		// Override active_bans with real-time filtered count
		stats.ActiveBans = activeBansCount
		log.Printf("[DEBUG] Recalculated active_bans for agent %s: %d (non-expired only)", agentID, activeBansCount)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"statistics": stats,
	})
}
