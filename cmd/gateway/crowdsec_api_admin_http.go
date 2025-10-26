package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/security"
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
	g.respondJSON(w, response)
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
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Failed to get decisions",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":   true,
		"decisions": decisions,
	})
}

// handleGetCrowdSecAlerts returns recent alerts for an agent
func (g *Gateway) handleGetCrowdSecAlerts(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Parse limit from query params (default 1000, max 5000)
	limitStr := r.URL.Query().Get("limit")
	limit := 1000
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 5000 {
			limit = l
		}
	}

	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	alerts, err := repo.GetAlerts(agentID, limit)
	if err != nil {
		log.Printf("ERROR: Failed to get CrowdSec alerts for agent %s: %v", agentID, err)
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Failed to get alerts",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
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
	g.respondJSON(w, map[string]interface{}{
		"agent_id": agentID,
		"from":     timeRange.from,
		"to":       timeRange.to,
		"range":    r.URL.Query().Get("range"),
		"interval": timeRange.interval,
		"metrics":  metrics,
		"count":    len(metrics),
	})
}

// handleGetDecisionsHistory returns time-series COUNT of decisions from crowdsec_decisions table
// Aggregates across ALL agents with optional origin filter
// Query params: range (1h, 1d, 1W, etc.), origin (crowdsec, suricata, or empty for all)
func (g *Gateway) handleGetDecisionsHistory(w http.ResponseWriter, r *http.Request) {
	// Parse time range from query params
	timeRange := parseTimeRangeFromQuery(r)

	// Parse origin filter (crowdsec, suricata, or empty for all)
	origin := r.URL.Query().Get("origin")

	repo := NewCrowdSecRepository(g.dbManager.GetDB)

	// Get time-series counts from crowdsec_decisions table
	history, err := repo.GetDecisionsHistoryByOrigin(timeRange.from, timeRange.to, timeRange.interval, origin)
	if err != nil {
		log.Printf("ERROR: Failed to get decisions history: %v", err)
		http.Error(w, "Failed to get decisions history", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"from":     timeRange.from,
		"to":       timeRange.to,
		"range":    r.URL.Query().Get("range"),
		"interval": timeRange.interval,
		"origin":   origin,
		"history":  history,
		"count":    len(history),
	})
}

// handleBlockIP manually blocks an IP address or CIDR subnet
func (g *Gateway) handleBlockIP(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req CrowdSecDecisionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate IP/CIDR using security package
	isIP, isCIDR, err := validateIPOrCIDRInput(req.IPAddress)
	if err != nil {
		http.Error(w, fmt.Sprintf("Invalid IP/CIDR: %v", err), http.StatusBadRequest)
		return
	}

	// Parse IP for database storage (use first IP from CIDR or single IP)
	ipAddress := parseIPForStorage(req.IPAddress, isIP, isCIDR)
	if ipAddress == nil {
		http.Error(w, "Failed to parse IP address", http.StatusBadRequest)
		return
	}

	// Validate decision type and get username
	req.DecisionType = normalizeDecisionType(req.DecisionType)
	username := extractUsername(r)

	// Calculate ban duration
	banConfig, err := calculateBanConfig(req.Duration, req.IPAddress)
	if err != nil {
		http.Error(w, fmt.Sprintf("Invalid duration: %v", err), http.StatusBadRequest)
		return
	}

	// Check if IP is already banned
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	existingDecision, err := repo.GetDecisionByIP(agentID, ipAddress)
	if err != nil {
		log.Printf("ERROR: Failed to check existing decision for agent %s, IP %s: %v", agentID, ipAddress, err)
		http.Error(w, "Failed to check existing bans", http.StatusInternalServerError)
		return
	}
	if existingDecision != nil {
		log.Printf("INFO: IP %s is already banned for agent %s (decision_id: %d)", ipAddress, agentID, existingDecision.ID)
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success":        false,
			"message":        fmt.Sprintf("IP %s is already banned", req.IPAddress),
			"decision_id":    existingDecision.ID,
			"already_banned": true,
		})
		return
	}

	// Create and store decision
	decision := createDecision(agentID, ipAddress, req, username, banConfig)
	if err := storeDecision(g, agentID, decision); err != nil {
		log.Printf("ERROR: Failed to store decision for agent %s, IP %s: %v", agentID, ipAddress, err)
		http.Error(w, fmt.Sprintf("Failed to create block: %v", err), http.StatusInternalServerError)
		return
	}

	// Broadcast and notify
	broadcastDecisionUpdates(g, decision)
	sendBlockCommandToAgent(g, agentID, req)

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":     true,
		"message":     fmt.Sprintf("%s blocked successfully", req.IPAddress),
		"decision_id": decision.ID,
		"is_cidr":     isCIDR,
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
	if err := g.SendCommandToAgent(agentID, map[string]interface{}{
		"command":    "crowdsec_unblock_ip",
		"ip_address": req.IPAddress,
	}); err != nil {
		log.Printf("Warning: Failed to send unblock command to agent: %v", err)
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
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
		g.respondJSON(w, map[string]interface{}{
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
	g.respondJSON(w, map[string]interface{}{
		"success":    true,
		"statistics": stats,
	})
}

// Helper functions for handleBlockIP refactoring (CLAUDE.md compliance)

// validateIPOrCIDRInput validates IP or CIDR notation input
func validateIPOrCIDRInput(input string) (isIP bool, isCIDR bool, err error) {
	// Import security package functions
	isIP, isCIDR, err = security.ValidateIPOrCIDR(input)
	if err != nil {
		log.Printf("[ERROR] Invalid IP/CIDR input: %s - %v", input, err)
	}
	return
}

// parseIPForStorage parses IP address for database storage
func parseIPForStorage(input string, isIP, isCIDR bool) net.IP {
	if isIP {
		return net.ParseIP(input)
	}
	if isCIDR {
		// For CIDR, parse the network address
		parts := strings.Split(input, "/")
		if len(parts) == 2 {
			return net.ParseIP(parts[0])
		}
	}
	return nil
}

// normalizeDecisionType validates and normalizes decision type
func normalizeDecisionType(decisionType string) string {
	if decisionType != "ban" && decisionType != "captcha" && decisionType != "throttle" {
		return "ban" // Default to ban
	}
	return decisionType
}

// extractUsername extracts username from request headers
func extractUsername(r *http.Request) string {
	username := r.Header.Get("X-User-Email")
	if username == "" {
		username = "admin"
	}
	return username
}

// calculateBanConfig calculates ban duration configuration
func calculateBanConfig(duration *string, ipAddress string) (*banDurationConfig, error) {
	if duration != nil && *duration != "" {
		banConfig, err := calculateBanDuration(*duration)
		if err != nil {
			log.Printf("ERROR: Failed to calculate ban duration for %s: %v", ipAddress, err)
			return nil, err
		}
		log.Printf("INFO: Creating ban for %s", ipAddress)
		return banConfig, nil
	}
	return nil, nil
}

// createDecision creates a new CrowdSec decision object
func createDecision(agentID string, ipAddress net.IP, req CrowdSecDecisionRequest, username string, banConfig *banDurationConfig) *CrowdSecDecision {
	emptyMetadata := json.RawMessage([]byte("{}"))

	// Generate unique decision ID for manual bans
	decisionID := generateDecisionID(ipAddress, req.DecisionType)

	// Store original CIDR notation if provided
	var cidrRange *string
	if strings.Contains(req.IPAddress, "/") {
		cidrRange = &req.IPAddress
	}

	decision := &CrowdSecDecision{
		AgentID:      agentID,
		DecisionID:   &decisionID,
		IPAddress:    ipAddress,
		CIDRRange:    cidrRange,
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

	return decision
}

// generateDecisionID generates a unique decision ID for manual bans
func generateDecisionID(ipAddress net.IP, decisionType string) string {
	return fmt.Sprintf("manual_%s_%s_%d",
		strings.ReplaceAll(ipAddress.String(), ":", "_"),
		decisionType,
		time.Now().Unix())
}

// storeDecision stores decision in database
func storeDecision(g *Gateway, agentID string, decision *CrowdSecDecision) error {
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.CreateDecision(decision); err != nil {
		log.Printf("ERROR: Failed to create manual block for agent %s: %v", agentID, err)
		return err
	}

	log.Printf("[SUCCESS] Manual block created for agent %s (IP: %s, Type: %s)", agentID, decision.IPAddress, decision.DecisionType)
	return nil
}

// broadcastDecisionUpdates broadcasts decision updates to frontend
func broadcastDecisionUpdates(g *Gateway, decision *CrowdSecDecision) {
	g.broadcastSecurityBanCreated(decision)
	g.broadcastActiveBansCount()
	g.broadcastSecurityAlertCount()
}

// sendBlockCommandToAgent sends block command to agent via WebSocket
func sendBlockCommandToAgent(g *Gateway, agentID string, req CrowdSecDecisionRequest) {
	durationStr := ""
	if req.Duration != nil {
		durationStr = *req.Duration
	}

	if err := g.SendCommandToAgent(agentID, map[string]interface{}{
		"command":       "crowdsec_block_ip",
		"ip_address":    req.IPAddress,
		"decision_type": req.DecisionType,
		"duration":      durationStr,
		"reason":        req.Reason,
	}); err != nil {
		log.Printf("Warning: Failed to send block command to agent: %v", err)
	}
}
