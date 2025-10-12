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

	// First decode into a generic map to handle collections_list and scenarios_list arrays
	var rawData map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&rawData); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate agent_id matches
	if rawAgentID, ok := rawData["agent_id"].(string); !ok || rawAgentID != agentID {
		http.Error(w, "Agent ID mismatch", http.StatusBadRequest)
		return
	}

	// Convert back to JSON and then to CrowdSecMetrics struct
	// This ensures arrays are properly converted to json.RawMessage
	jsonBytes, err := json.Marshal(rawData)
	if err != nil {
		log.Printf("ERROR: Failed to marshal metrics data: %v", err)
		http.Error(w, "Failed to process metrics", http.StatusInternalServerError)
		return
	}

	// Debug log to see what we're receiving
	log.Printf("[DEBUG] CrowdSec metrics received for agent %s - collections_list present: %v, scenarios_list present: %v",
		agentID, rawData["collections_list"] != nil, rawData["scenarios_list"] != nil)

	var req CrowdSecMetrics
	if err := json.Unmarshal(jsonBytes, &req); err != nil {
		log.Printf("ERROR: Failed to unmarshal metrics data: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Debug log after unmarshalling
	log.Printf("[DEBUG] CrowdSec metrics after unmarshal - CollectionsList length: %d, ScenariosList length: %d",
		len(req.CollectionsList), len(req.ScenariosList))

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

	// Accept raw JSON map from cscli alerts list -o json
	var rawAlert map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&rawAlert); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Convert raw cscli alert to CrowdSecAlert struct
	alert := g.convertRawAlertToStruct(agentID, rawAlert)

	// Store alert in database
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.CreateAlert(alert); err != nil {
		log.Printf("ERROR: Failed to create CrowdSec alert for agent %s: %v", agentID, err)
		http.Error(w, "Failed to create alert", http.StatusInternalServerError)
		return
	}

	// TODO: Trigger notification if configured

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"message":  "Alert recorded successfully",
		"alert_id": alert.ID,
	})
}

// convertRawAlertToStruct converts raw cscli JSON to CrowdSecAlert struct
func (g *Gateway) convertRawAlertToStruct(agentID string, raw map[string]interface{}) *CrowdSecAlert {
	alert := &CrowdSecAlert{
		AgentID: agentID,
	}

	// Extract basic fields
	if scenario, ok := raw["scenario"].(string); ok {
		alert.Scenario = scenario
	}
	if message, ok := raw["message"].(string); ok {
		alert.Message = message
	}
	if eventsCount, ok := raw["events_count"].(float64); ok {
		alert.EventsCount = int(eventsCount)
	}
	if capacity, ok := raw["capacity"].(float64); ok {
		cap := int(capacity)
		alert.Capacity = &cap
	}
	if leakspeed, ok := raw["leakspeed"].(string); ok {
		alert.Leakspeed = &leakspeed
	}
	if simulated, ok := raw["simulated"].(bool); ok {
		alert.Simulated = simulated
	}

	// Extract UUID as alert_id
	if uuid, ok := raw["uuid"].(string); ok {
		alert.AlertID = &uuid
	}

	// Extract timestamps
	if createdAt, ok := raw["created_at"].(string); ok {
		if t, err := time.Parse(time.RFC3339, createdAt); err == nil {
			alert.CreatedAt = t
		}
	}
	if startsAt, ok := raw["start_at"].(string); ok {
		if t, err := time.Parse(time.RFC3339, startsAt); err == nil {
			alert.StartsAt = &t
		}
	}
	if stopsAt, ok := raw["stop_at"].(string); ok {
		if t, err := time.Parse(time.RFC3339, stopsAt); err == nil {
			alert.StopsAt = &t
		}
	}

	// Extract source IP
	if source, ok := raw["source"].(map[string]interface{}); ok {
		if ipStr, ok := source["ip"].(string); ok {
			if ip := net.ParseIP(ipStr); ip != nil {
				alert.IPAddress = &ip
			}
		}
	}

	// Store full decisions and metadata as JSON
	if decisions, ok := raw["decisions"]; ok {
		if decisionsJSON, err := json.Marshal(decisions); err == nil {
			alert.Decisions = json.RawMessage(decisionsJSON)
		}
	}

	// Store meta, source, and events as metadata
	metadata := make(map[string]interface{})
	if meta, ok := raw["meta"]; ok {
		metadata["meta"] = meta
	}
	if source, ok := raw["source"]; ok {
		metadata["source"] = source
	}
	if events, ok := raw["events"]; ok {
		metadata["events"] = events
	}
	if len(metadata) > 0 {
		if metadataJSON, err := json.Marshal(metadata); err == nil {
			alert.Metadata = json.RawMessage(metadataJSON)
		}
	}

	return alert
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
	rangeParam := r.URL.Query().Get("range") // 1h, 1d, 1W, 1M, 1Y
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	// Determine time range
	to := time.Now()
	var from time.Time
	var interval string

	if rangeParam != "" {
		// Use predefined range
		switch rangeParam {
		case "1h":
			from = to.Add(-1 * time.Hour)
			interval = "1h"
		case "1d":
			from = to.Add(-24 * time.Hour)
			interval = "1d"
		case "1W":
			from = to.Add(-7 * 24 * time.Hour)
			interval = "1W"
		case "1M":
			from = to.Add(-30 * 24 * time.Hour)
			interval = "1M"
		case "1Y":
			from = to.Add(-365 * 24 * time.Hour)
			interval = "1Y"
		default:
			from = to.Add(-24 * time.Hour)
			interval = "1d"
		}
	} else {
		// Use custom from/to or default to 24h
		from = to.Add(-24 * time.Hour)
		interval = "1d"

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
	}

	repo := NewCrowdSecRepository(g.dbManager.GetDB)

	// Use aggregated query for better performance on longer time ranges
	var metrics []CrowdSecMetrics
	var err error

	if interval != "" && interval != "1h" {
		// Use aggregated query for ranges > 1h
		metrics, err = repo.GetAggregatedMetricsHistory(agentID, from, to, interval)
	} else {
		// Use raw query for 1h range or custom ranges
		metrics, err = repo.GetMetricsHistory(agentID, from, to)
	}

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
		"range":    rangeParam,
		"interval": interval,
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
	if req.Duration != nil && *req.Duration != "" {
		// Check if permanent ban (duration = "0")
		if *req.Duration == "0" {
			// Permanent ban: both duration and expiresAt remain nil
			log.Printf("INFO: Creating permanent ban for IP %s", req.IPAddress)
		} else {
			// Temporary ban: parse duration
			d, err := time.ParseDuration(*req.Duration)
			if err != nil {
				log.Printf("ERROR: Invalid duration format '%s': %v", *req.Duration, err)
				http.Error(w, fmt.Sprintf("Invalid duration format: %v", err), http.StatusBadRequest)
				return
			}
			duration = &d
			exp := time.Now().Add(d)
			expiresAt = &exp
			log.Printf("INFO: Creating temporary ban for IP %s with duration %s (expires at %s)", req.IPAddress, d.String(), exp.Format(time.RFC3339))
		}
	}

	// Create decision with proper JSON metadata
	emptyMetadata := json.RawMessage([]byte("{}"))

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
		Metadata:     emptyMetadata,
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
	// Extract duration string value (req.Duration is a pointer)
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

// handleCrowdSecDeploy installs and configures CrowdSec on the agent
func (g *Gateway) handleCrowdSecDeploy(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	log.Printf("INFO: Received request to deploy CrowdSec on agent %s", agentID)

	// Parse request body
	var req struct {
		ConfigureIPSet bool `json:"configure_ipset"`
		StartService   bool `json:"start_service"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("ERROR: Failed to parse deploy request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Find agent connection
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		log.Printf("ERROR: Agent %s not connected", agentID)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Agent not connected",
		})
		return
	}

	// Send crowdsec_deploy command via WebSocket
	message := GatewayMessage{
		Type: "command",
		Data: map[string]interface{}{
			"command":         "crowdsec_deploy",
			"configure_ipset": req.ConfigureIPSet,
			"start_service":   req.StartService,
		},
	}

	if err := agent.Conn.WriteJSON(message); err != nil {
		log.Printf("ERROR: Failed to send CrowdSec deploy command to agent %s: %v", agentID, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": fmt.Sprintf("Failed to send deploy command: %v", err),
		})
		return
	}

	log.Printf("INFO: Sent CrowdSec deploy command to agent %s (configure_ipset=%v, start_service=%v)",
		agentID, req.ConfigureIPSet, req.StartService)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "CrowdSec deployment initiated",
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

// handleCrowdSecMetrics handles CrowdSec metrics from agent via WebSocket
func (g *Gateway) handleCrowdSecMetrics(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID
	log.Printf("[DEBUG] Received CrowdSec metrics from agent %s via WebSocket", agentID)

	// Convert msg.Data to CrowdSecMetrics
	metrics := &CrowdSecMetrics{
		AgentID: agentID,
		Time:    msg.Timestamp,
	}

	// Extract fields from Data map
	if val, ok := msg.Data["service_running"].(bool); ok {
		metrics.ServiceRunning = val
	}
	if val, ok := msg.Data["bouncer_installed"].(bool); ok {
		metrics.BouncerInstalled = val
	}
	if val, ok := msg.Data["bouncer_mode"].(string); ok {
		metrics.BouncerMode = &val
	}
	if val, ok := msg.Data["total_decisions"].(float64); ok {
		intVal := int(val)
		metrics.TotalDecisions = intVal
	}
	if val, ok := msg.Data["active_bans"].(float64); ok {
		intVal := int(val)
		metrics.ActiveBans = intVal
	}
	if val, ok := msg.Data["active_captchas"].(float64); ok {
		intVal := int(val)
		metrics.ActiveCaptchas = intVal
	}
	if val, ok := msg.Data["active_throttles"].(float64); ok {
		intVal := int(val)
		metrics.ActiveThrottles = intVal
	}
	if val, ok := msg.Data["ipset_size_v4"].(float64); ok {
		intVal := int(val)
		metrics.IPSetSizeV4 = intVal
	}
	if val, ok := msg.Data["ipset_size_v6"].(float64); ok {
		intVal := int(val)
		metrics.IPSetSizeV6 = intVal
	}
	if val, ok := msg.Data["collections_count"].(float64); ok {
		intVal := int(val)
		metrics.CollectionsCount = intVal
	}
	if val, ok := msg.Data["scenarios_count"].(float64); ok {
		intVal := int(val)
		metrics.ScenariosCount = intVal
	}

	// Extract collections_list and scenarios_list arrays
	if val, ok := msg.Data["collections_list"]; ok && val != nil {
		// Convert to JSON
		if jsonBytes, err := json.Marshal(val); err == nil {
			metrics.CollectionsList = json.RawMessage(jsonBytes)
			log.Printf("[DEBUG] Extracted collections_list (%d bytes) for agent %s", len(jsonBytes), agentID)
		} else {
			log.Printf("[ERROR] Failed to marshal collections_list: %v", err)
		}
	}
	if val, ok := msg.Data["scenarios_list"]; ok && val != nil {
		// Convert to JSON
		if jsonBytes, err := json.Marshal(val); err == nil {
			metrics.ScenariosList = json.RawMessage(jsonBytes)
			log.Printf("[DEBUG] Extracted scenarios_list (%d bytes) for agent %s", len(jsonBytes), agentID)
		} else {
			log.Printf("[ERROR] Failed to marshal scenarios_list: %v", err)
		}
	}

	// Store in database
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.RecordMetrics(metrics); err != nil {
		log.Printf("[ERROR] Failed to store CrowdSec metrics for agent %s: %v", agentID, err)
		return
	}

	log.Printf("[SUCCESS] CrowdSec metrics stored for agent %s (collections: %d, scenarios: %d)",
		agentID, metrics.CollectionsCount, metrics.ScenariosCount)
}

// handleCrowdSecAlert handles CrowdSec alerts from agent via WebSocket
func (g *Gateway) handleCrowdSecAlert(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID
	log.Printf("[DEBUG] Received CrowdSec alert from agent %s via WebSocket", agentID)

	// Parse alert from msg.Data
	alert := g.convertRawAlertToStruct(agentID, msg.Data)

	// Store in database
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.CreateAlert(alert); err != nil {
		log.Printf("[ERROR] Failed to store CrowdSec alert for agent %s: %v", agentID, err)
		return
	}

	log.Printf("[SUCCESS] CrowdSec alert stored for agent %s", agentID)

	// Broadcast alert count update to frontend clients for badge updates
	g.broadcastSecurityAlertCount()
}

// handleCrowdSecDecision handles CrowdSec decisions from agent via WebSocket
func (g *Gateway) handleCrowdSecDecision(agent *AgentConnection, msg GatewayMessage) {
	agentID := agent.ID
	log.Printf("[DEBUG] Received CrowdSec decision from agent %s via WebSocket", agentID)
	log.Printf("[DEBUG] Decision Data keys: %v", getMapKeys(msg.Data))

	// Parse decision from msg.Data
	decision := &CrowdSecDecision{
		AgentID:  agentID,
		IsActive: true,
	}

	// Extract fields from Data map
	if val, ok := msg.Data["decision_id"].(string); ok {
		decision.DecisionID = &val
	}
	if val, ok := msg.Data["ip_address"].(string); ok {
		if ip := net.ParseIP(val); ip != nil {
			decision.IPAddress = ip
		}
	}
	if val, ok := msg.Data["decision_type"].(string); ok {
		decision.DecisionType = val
	}
	if val, ok := msg.Data["origin"].(string); ok {
		decision.Origin = val
	}
	if val, ok := msg.Data["scenario"].(string); ok {
		decision.Scenario = &val
	}
	if val, ok := msg.Data["scope"].(string); ok {
		decision.Scope = &val
	}
	if val, ok := msg.Data["value"].(string); ok {
		decision.Value = &val
	}
	if val, ok := msg.Data["duration"].(string); ok {
		if d, err := time.ParseDuration(val); err == nil {
			decision.Duration = &d
		}
	}
	if val, ok := msg.Data["expires_at"].(string); ok {
		if t, err := time.Parse(time.RFC3339, val); err == nil {
			decision.ExpiresAt = &t
		}
	}

	// Debug: Log extracted decision fields
	log.Printf("[DEBUG] Decision parsed - ID: %v, IP: %v, Type: %s, Origin: %s, Metadata: %v",
		decision.DecisionID, decision.IPAddress, decision.DecisionType, decision.Origin, decision.Metadata)

	// Store in database
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	if err := repo.CreateDecision(decision); err != nil {
		log.Printf("[ERROR] Failed to store CrowdSec decision for agent %s: %v", agentID, err)
		log.Printf("[ERROR] Decision details - IP: %v, Type: %s, Origin: %s", decision.IPAddress, decision.DecisionType, decision.Origin)
		return
	}

	log.Printf("[SUCCESS] CrowdSec decision stored for agent %s (IP: %s, Type: %s)", agentID, decision.IPAddress, decision.DecisionType)

	// Broadcast new ban event to frontend clients for real-time updates
	g.broadcastSecurityBanCreated(decision)

	// Update alert count for frontend badges
	g.broadcastSecurityAlertCount()

	// Update total active bans count for Security badge
	g.broadcastActiveBansCount()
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
			// Get decisions that will be expired (before expiring them)
			repo := NewCrowdSecRepository(g.dbManager.GetDB)
			expiredDecisions, err := repo.GetExpiredDecisions()
			if err != nil {
				log.Printf("ERROR: Failed to get expired decisions: %v", err)
			}

			// Expire the decisions
			if err := repo.ExpireDecisions(); err != nil {
				log.Printf("ERROR: Failed to expire CrowdSec decisions: %v", err)
			} else {
				log.Printf("DEBUG: CrowdSec decisions expiration check completed")

				// Broadcast expired bans to frontend clients
				if expiredDecisions != nil && len(expiredDecisions) > 0 {
					for _, decision := range expiredDecisions {
						g.broadcastSecurityBanExpired(&decision)
					}
					log.Printf("[INFO] Broadcast %d expired ban(s) to frontend clients", len(expiredDecisions))

					// Update total active bans count for Security badge
					g.broadcastActiveBansCount()
				}
			}
		}
	}
}

// ============================================================================
// WEBSOCKET BROADCAST FUNCTIONS
// ============================================================================

// broadcastSecurityBanCreated broadcasts new ban creation to frontend clients
func (g *Gateway) broadcastSecurityBanCreated(decision *CrowdSecDecision) {
	// Get scenario description (short)
	scenarioDesc := "security violation"
	if decision.Scenario != nil && *decision.Scenario != "" {
		scenarioDesc = *decision.Scenario
	}

	// Log to system_activity_events table for persistence
	activityEvent := &SystemActivityEvent{
		EventType:      "security_ban_created",
		EventCategory:  "security",
		EventTimestamp: time.Now(),
		ActorType:      "agent",
		ActorID:        decision.AgentID,
		TargetType:     "ip_address",
		TargetID:       decision.IPAddress.String(),
		TargetName:     decision.IPAddress.String(),
		Severity:       "warning",
		Success:        true,
		Metadata: map[string]interface{}{
			"ip_address":    decision.IPAddress.String(),
			"scenario":      scenarioDesc,
			"decision_type": decision.DecisionType,
			"origin":        decision.Origin,
		},
	}
	if err := g.LogSystemEvent(activityEvent); err != nil {
		log.Printf("[ERROR] Failed to log security ban created event: %v", err)
	}

	// Create broadcast message for Live Activity (real-time)
	message := map[string]interface{}{
		"type": "security_ban_created",
		"data": map[string]interface{}{
			"ip_address":    decision.IPAddress.String(),
			"agent_id":      decision.AgentID,
			"scenario":      scenarioDesc,
			"decision_type": decision.DecisionType,
			"origin":        decision.Origin,
			"timestamp":     time.Now().Unix(),
		},
	}

	g.BroadcastToFrontendClients(message)
	log.Printf("[DEBUG] Broadcast security_ban_created: IP %s by %s (%s)", decision.IPAddress, decision.AgentID, scenarioDesc)
}

// broadcastSecurityBanExpired broadcasts ban expiration to frontend clients
func (g *Gateway) broadcastSecurityBanExpired(decision *CrowdSecDecision) {
	// Log to system_activity_events table for persistence
	activityEvent := &SystemActivityEvent{
		EventType:      "security_ban_expired",
		EventCategory:  "security",
		EventTimestamp: time.Now(),
		ActorType:      "system",
		ActorID:        decision.AgentID,
		TargetType:     "ip_address",
		TargetID:       decision.IPAddress.String(),
		TargetName:     decision.IPAddress.String(),
		Severity:       "info",
		Success:        true,
		Metadata: map[string]interface{}{
			"ip_address": decision.IPAddress.String(),
		},
	}
	if err := g.LogSystemEvent(activityEvent); err != nil {
		log.Printf("[ERROR] Failed to log security ban expired event: %v", err)
	}

	// Create broadcast message for Live Activity (real-time)
	message := map[string]interface{}{
		"type": "security_ban_expired",
		"data": map[string]interface{}{
			"ip_address": decision.IPAddress.String(),
			"agent_id":   decision.AgentID,
			"timestamp":  time.Now().Unix(),
		},
	}

	g.BroadcastToFrontendClients(message)
	log.Printf("[DEBUG] Broadcast security_ban_expired: IP %s", decision.IPAddress)
}

// broadcastSecurityAlertCount broadcasts updated alert count to frontend clients
func (g *Gateway) broadcastSecurityAlertCount() {
	// Query alerts from last hour across all agents
	repo := NewCrowdSecRepository(g.dbManager.GetDB)

	// Get all agents
	query := `SELECT agent_id FROM agent_configurations WHERE status = 'active'`
	rows, err := g.dbManager.GetDB().Query(query)
	if err != nil {
		log.Printf("[ERROR] Failed to query agents for alert count: %v", err)
		return
	}
	defer rows.Close()

	totalAlerts := 0
	oneHourAgo := time.Now().Add(-1 * time.Hour)

	for rows.Next() {
		var agentID string
		if err := rows.Scan(&agentID); err != nil {
			continue
		}

		// Get recent alerts for this agent
		alerts, err := repo.GetAlerts(agentID, 100)
		if err != nil {
			continue
		}

		// Count alerts from last hour
		for _, alert := range alerts {
			if alert.CreatedAt.After(oneHourAgo) {
				totalAlerts++
			}
		}
	}

	// Broadcast alert count update
	message := map[string]interface{}{
		"type": "security_alert_count_update",
		"data": map[string]interface{}{
			"count":     totalAlerts,
			"timestamp": time.Now().Unix(),
		},
	}

	g.BroadcastToFrontendClients(message)
	log.Printf("[DEBUG] Broadcast security_alert_count_update: %d alerts in last hour", totalAlerts)
}

// broadcastActiveBansCount broadcasts total active bans count to frontend clients
func (g *Gateway) broadcastActiveBansCount() {
	// Query total active bans across all agents (Manual + CrowdSec)
	// Only count non-expired bans: is_active = true AND (expires_at IS NULL OR expires_at > NOW())
	query := `SELECT COUNT(*) FROM crowdsec_decisions WHERE is_active = true AND (expires_at IS NULL OR expires_at > NOW())`
	var totalBans int
	err := g.dbManager.GetDB().QueryRow(query).Scan(&totalBans)
	if err != nil {
		log.Printf("[ERROR] Failed to query active bans count: %v", err)
		return
	}

	// Broadcast active bans count update
	message := map[string]interface{}{
		"type": "security_ban_count_update",
		"data": map[string]interface{}{
			"count":     totalBans,
			"timestamp": time.Now().Unix(),
		},
	}

	g.BroadcastToFrontendClients(message)
	log.Printf("[DEBUG] Broadcast security_ban_count_update: %d active non-expired bans", totalBans)
}
