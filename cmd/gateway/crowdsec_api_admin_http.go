package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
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
	metrics, err := repo.GetMetricsHistory(r.Context(), agentID, from, to)
	if err != nil {
		logger.Error("Failed to get CrowdSec metrics for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get metrics", nil)
		return
	}

	// Get statistics
	stats, err := repo.GetStatistics(r.Context(), agentID)
	if err != nil {
		logger.Error("Failed to get CrowdSec statistics for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get statistics", nil)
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

// handleGetCrowdSecDecisionsPaginated returns active decisions with pagination and time filter
func (g *Gateway) handleGetCrowdSecDecisionsPaginated(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Parse query parameters
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")
	timeRangeStr := r.URL.Query().Get("timeRange")

	limit := 100 // Default limit
	offset := 0
	timeRangeHours := 0 // 0 = no time filter

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 500 {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	// Convert time range string to hours
	if timeRangeStr != "" {
		switch timeRangeStr {
		case "1h":
			timeRangeHours = 1
		case "1d":
			timeRangeHours = 24
		case "1w":
			timeRangeHours = 7 * 24
		case "1m":
			timeRangeHours = 30 * 24
		case "1y":
			timeRangeHours = 365 * 24
		}
	}

	repo := NewCrowdSecRepository(g.dbManager.GetDB)

	dbStart := time.Now()
	decisions, totalCount, err := repo.GetActiveDecisionsPaginated(r.Context(), agentID, limit, offset, timeRangeHours)
	dbDuration := time.Since(dbStart)

	if err != nil {
		logger.Error("Failed to get CrowdSec decisions for agent %s: %v", agentID, err)
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Failed to get decisions",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")

	serializationStart := time.Now()
	g.respondJSON(w, map[string]interface{}{
		"success":     true,
		"decisions":   decisions,
		"total_count": totalCount,
		"limit":       limit,
		"offset":      offset,
		"time_range":  timeRangeStr,
	})
	serializationDuration := time.Since(serializationStart)
	totalDuration := time.Since(startTime)

	logger.Info("[PERF] Decisions Paginated for %s: Rows=%d, Total=%d, DB=%v, Serialize=%v, Total=%v",
		agentID, len(decisions), totalCount, dbDuration, serializationDuration, totalDuration)
}

// handleGetCrowdSecDecisions returns active decisions for an agent.
// Supports optional pagination via ?limit=N&offset=N&timeRange=1h|1d|1w|1m query params.
// Without limit param, returns all decisions (legacy behavior).
func (g *Gateway) handleGetCrowdSecDecisions(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	repo := NewCrowdSecRepository(g.dbManager.GetDB)

	// Check for pagination params
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")
	timeRangeStr := r.URL.Query().Get("timeRange")

	dbStart := time.Now()

	if limitStr != "" {
		// Paginated mode
		limit := 100
		offset := 0
		timeRangeHours := 0

		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
			limit = l
		}
		if offsetStr != "" {
			if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
				offset = o
			}
		}
		if timeRangeStr != "" {
			switch timeRangeStr {
			case "1h":
				timeRangeHours = 1
			case "1d":
				timeRangeHours = 24
			case "1w":
				timeRangeHours = 7 * 24
			case "1m":
				timeRangeHours = 30 * 24
			case "1y":
				timeRangeHours = 365 * 24
			}
		}

		decisions, totalCount, err := repo.GetActiveDecisionsPaginated(r.Context(), agentID, limit, offset, timeRangeHours)
		dbDuration := time.Since(dbStart)
		if err != nil {
			logger.Error("Failed to get CrowdSec decisions for agent %s: %v", agentID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to get decisions", nil)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success":     true,
			"decisions":   decisions,
			"total_count": totalCount,
			"limit":       limit,
			"offset":      offset,
		})
		logger.Info("[PERF] Decisions Paginated for %s: Rows=%d, Total=%d, DB=%v",
			agentID, len(decisions), totalCount, dbDuration)
		return
	}

	// Legacy: return all decisions (no pagination)
	decisions, err := repo.GetActiveDecisions(r.Context(), agentID)
	dbDuration := time.Since(dbStart)

	if err != nil {
		logger.Error("Failed to get CrowdSec decisions for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get decisions", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":   true,
		"decisions": decisions,
	})
	logger.Info("[PERF] Decisions for %s: Rows=%d, DB=%v, Total=%v",
		agentID, len(decisions), dbDuration, time.Since(startTime))
}

// handleGetCrowdSecAlerts returns recent alerts for an agent
func (g *Gateway) handleGetCrowdSecAlerts(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Parse limit from query params (0 = no limit)
	limitStr := r.URL.Query().Get("limit")
	limit := 0 // Default: no limit
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l >= 0 {
			limit = l
		}
	}

	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	alerts, err := repo.GetAlerts(r.Context(), agentID, limit)
	if err != nil {
		logger.Error("Failed to get CrowdSec alerts for agent %s: %v", agentID, err)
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
		metrics, err = repo.GetAggregatedMetricsHistory(r.Context(), agentID, timeRange.from, timeRange.to, timeRange.interval)
	} else {
		// Use raw query for 1h range or custom ranges
		metrics, err = repo.GetMetricsHistory(r.Context(), agentID, timeRange.from, timeRange.to)
	}

	if err != nil {
		logger.Error("Failed to get CrowdSec metrics history for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get metrics history", nil)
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
	agentID := r.URL.Query().Get("agent_id")

	repo := NewCrowdSecRepository(g.dbManager.GetDB)

	// Get time-series counts from crowdsec_decisions table
	history, err := repo.GetDecisionsHistoryByOrigin(r.Context(), timeRange.from, timeRange.to, timeRange.interval, origin, agentID)
	if err != nil {
		logger.Error("Failed to get decisions history: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get decisions history", nil)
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
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate IP/CIDR using security package
	isIP, isCIDR, err := validateIPOrCIDRInput(req.IPAddress)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid IP/CIDR", err)
		return
	}

	// Parse IP for database storage (use first IP from CIDR or single IP)
	ipAddress := services.ParseIPForStorage(req.IPAddress, isIP, isCIDR)
	if ipAddress == nil {
		respondWithError(w, http.StatusBadRequest, "Failed to parse IP address", nil)
		return
	}

	// Validate decision type and get username
	req.DecisionType = services.NormalizeDecisionType(req.DecisionType)
	username := extractUsername(r)

	// Calculate ban duration
	banConfig, err := calculateBanConfig(req.Duration, req.IPAddress)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid duration", err)
		return
	}

	// Check if IP is already banned
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	existingDecision, err := repo.GetDecisionByIP(r.Context(), agentID, ipAddress)
	if err != nil {
		logger.Error("Failed to check existing decision for agent %s, IP %s: %v", agentID, ipAddress, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to check existing bans", nil)
		return
	}
	if existingDecision != nil {
		logger.Info("IP %s is already banned for agent %s (decision_id: %d)", ipAddress, agentID, existingDecision.ID)
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success":        false,
			"message":        fmt.Sprintf("IP %s is already banned", req.IPAddress),
			"decision_id":    existingDecision.ID,
			"already_banned": true,
		})
		return
	}

	// Apply the ban on the agent FIRST and wait for its answer. This is an
	// admin-initiated action with a human waiting for the response, so a
	// synchronous round-trip is both safe and required: the operator must learn
	// at the moment they click that the ban did not land. Nothing is persisted
	// before the agent has confirmed the rule -- crowdsec_decisions has no
	// pending state, so a row written ahead of the agent would simply be a lie.
	if err := sendBlockCommandToAgent(g, agentID, req); err != nil {
		logger.Error("Manual block for %s NOT applied on agent %s: %v", req.IPAddress, agentID, err)
		respondWithError(w, http.StatusBadGateway,
			fmt.Sprintf("%s was NOT blocked: the agent did not apply the rule", req.IPAddress), err)
		return
	}

	// Create and store decision - the agent has confirmed the rule exists
	decision := createDecision(agentID, ipAddress, req, username, banConfig)
	if err := storeDecision(r.Context(), g, agentID, decision); err != nil {
		logger.Error("Failed to store decision for agent %s, IP %s: %v", agentID, ipAddress, err)

		// The rule IS on the host now. Roll the agent back so that the kernel and
		// the database agree again, and tell the operator exactly what happened.
		message := fmt.Sprintf("%s was blocked on the agent but could not be recorded - the block was rolled back", req.IPAddress)
		if rollbackErr := sendUnblockCommandToAgent(g, agentID, req.IPAddress); rollbackErr != nil {
			logger.Error("Rollback of the unrecorded block for %s on agent %s FAILED: %v - the host still blocks this IP with no decision row", req.IPAddress, agentID, rollbackErr)
			message = fmt.Sprintf("%s was blocked on the agent but could NOT be recorded and the rollback failed - the agent still blocks this IP", req.IPAddress)
		}

		respondWithError(w, http.StatusInternalServerError, message, err)
		return
	}

	reason := ""
	if req.Reason != nil {
		reason = *req.Reason
	}
	duration := "default"
	if req.Duration != nil && *req.Duration != "" {
		duration = *req.Duration
	}
	g.auditManualBan(r, "IP_BANNED", fmt.Sprintf("Banned %s on %s for %s. Reason: %s", req.IPAddress, agentID, duration, reason))

	// Broadcast and notify
	broadcastDecisionUpdates(g, decision)

	// Sync manual ban to ALL other connected agents (each one is asked and only
	// the agents that confirm the rule get a decision row).
	fanout := g.syncManualBanToAllAgents(r.Context(), agentID, ipAddress, req, username, banConfig)

	response := map[string]interface{}{
		"success":     true,
		"message":     fmt.Sprintf("%s blocked successfully", req.IPAddress),
		"decision_id": decision.ID,
		"is_cidr":     isCIDR,
	}
	if fanout != nil {
		response["synced_agents"] = fanout.Synced
		response["skipped_agents"] = fanout.Skipped
		response["failed_agents"] = fanout.Failed
		if len(fanout.Failed) > 0 {
			response["message"] = fmt.Sprintf("%s blocked on %s, but NOT applied on %d other agent(s)",
				req.IPAddress, agentID, len(fanout.Failed))
		}
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// handleUnblockIP manually unblocks an IP address
func (g *Gateway) handleUnblockIP(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req struct {
		IPAddress string `json:"ip_address"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate IP address
	ipAddress := net.ParseIP(req.IPAddress)
	if ipAddress == nil {
		respondWithError(w, http.StatusBadRequest, "Invalid IP address", nil)
		return
	}

	// Remove the rule on the agent FIRST and wait for its answer. Deleting the
	// row before the agent has confirmed would make the database stop reporting
	// a ban that the host still enforces - the same lie, only inverted: the
	// operator would see "unblocked" while the IP stays locked out.
	// cscli treats "no decision found" as success, so a benign no-op still
	// confirms and does not raise a false alarm.
	if err := sendUnblockCommandToAgent(g, agentID, req.IPAddress); err != nil {
		logger.Error("Manual unblock of %s NOT applied on agent %s: %v", req.IPAddress, agentID, err)
		respondWithError(w, http.StatusBadGateway,
			fmt.Sprintf("IP %s was NOT unblocked: the agent did not remove the rule, the ban is still in force", req.IPAddress), err)
		return
	}

	// Delete decision from database - the agent has confirmed the rule is gone
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.DeleteDecision(r.Context(), agentID, ipAddress); errors.Is(err, errNoActiveDecision) {
		// Nothing active to remove: the address is not banned (any more).
		logger.Info("Unblock of %s on agent %s: no active ban record, nothing to remove", req.IPAddress, agentID)
	} else if err != nil {
		logger.Error("Failed to delete decision for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError,
			fmt.Sprintf("IP %s was unblocked on the agent but the ban record could not be removed", req.IPAddress), err)
		return
	}

	logger.Info("[SUCCESS] Manual unblock confirmed by agent %s (IP: %s)", agentID, req.IPAddress)
	g.auditManualBan(r, "IP_UNBANNED", fmt.Sprintf("Unbanned %s on %s", req.IPAddress, agentID))

	// Broadcast updates to frontend
	g.broadcastActiveBansCount()
	g.broadcastSecurityAlertCount()

	// Sync unblock to ALL other agents (remove manual ban everywhere)
	fanout := g.syncManualUnbanToAllAgents(r.Context(), agentID, ipAddress, req.IPAddress)

	response := map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("IP %s unblocked successfully on all agents", req.IPAddress),
	}
	if fanout != nil {
		response["synced_agents"] = fanout.Synced
		response["skipped_agents"] = fanout.Skipped
		response["failed_agents"] = fanout.Failed
		if len(fanout.Failed) > 0 {
			response["message"] = fmt.Sprintf("IP %s unblocked on %s, but still blocked on %d other agent(s)",
				req.IPAddress, agentID, len(fanout.Failed))
		}
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// handleGetCrowdSecStatistics returns aggregated statistics
func (g *Gateway) handleGetCrowdSecStatistics(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	stats, err := repo.GetStatistics(r.Context(), agentID)
	if err != nil {
		logger.Error("Failed to get CrowdSec statistics for agent %s: %v", agentID, err)
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Failed to get statistics",
		})
		return
	}

	// Recalculate active_bans with expired filter (exclude expired bans)
	var activeBansCount int
	if err := repository.NewCrowdSecBroadcastSQL(g.dbManager.GetDB()).
		CountActiveBansForAgentRow(r.Context(), agentID).Scan(&activeBansCount); err != nil {
		logger.Error("Failed to count non-expired active bans for agent %s: %v", agentID, err)
		// Continue with original stats.ActiveBans if query fails
	} else {
		// Override active_bans with real-time filtered count
		stats.ActiveBans = activeBansCount
		logger.Debug("Recalculated active_bans for agent %s: %d (non-expired only)", agentID, activeBansCount)
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":    true,
		"statistics": stats,
	})
}

// handleGetCrowdSecAlertStatistics retrieves lightweight alert count statistics (COUNT-only query)
// GET /api/v1/admin/agent/{agent_id}/crowdsec/alert-statistics?time_range={range}
func (g *Gateway) handleGetCrowdSecAlertStatistics(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	timeRange := r.URL.Query().Get("time_range")

	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	stats, err := repo.GetAlertStatistics(r.Context(), agentID, timeRange)
	if r.Context().Err() != nil {
		return // the browser is gone, its query was cancelled with it
	}
	if err != nil {
		logger.Error("Failed to get CrowdSec alert statistics for agent %s: %v", agentID, err)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   "Failed to retrieve alert statistics",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":    true,
		"statistics": stats,
	})
}

// handleGetCrowdSecDecisionStatistics retrieves lightweight decision count statistics (COUNT-only query)
// GET /api/v1/admin/agent/{agent_id}/crowdsec/decision-statistics?time_range={range}
func (g *Gateway) handleGetCrowdSecDecisionStatistics(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	timeRange := r.URL.Query().Get("time_range")

	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	stats, err := repo.GetDecisionStatistics(r.Context(), agentID, timeRange)
	if r.Context().Err() != nil {
		return // the browser is gone, its query was cancelled with it
	}
	if err != nil {
		logger.Error("Failed to get CrowdSec decision statistics for agent %s: %v", agentID, err)
		g.respondJSON(w, map[string]interface{}{
			"success": false,
			"error":   "Failed to retrieve decision statistics",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":    true,
		"statistics": stats,
	})
}
