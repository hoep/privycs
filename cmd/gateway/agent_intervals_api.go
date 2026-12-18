package main

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// handleGetAgentIntervals returns current intervals for an agent

func (g *Gateway) handleGetAgentIntervals(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id required", nil)
		return
	}

	var intervals services.AgentIntervalsConfig

	err := repository.NewAgentIntervalsSQL(g.dbManager.GetDB()).
		GetAgentIntervalsRow(r.Context(), agentID).Scan(
		&intervals.MetricsCollectionInterval,
		&intervals.VPNMonitorInterval,
		&intervals.CrowdSecReportInterval,
		&intervals.FirewallDriftCheckInterval,
		&intervals.VPNTrafficMetricsInterval,
		&intervals.OverlayHealthCheckInterval,
	)

	if err == sql.ErrNoRows {
		// Agent not found, return defaults.
		intervals = services.DefaultAgentIntervals()
	} else if err != nil {
		logger.Error("Failed to load intervals for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load configuration", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":   true,
		"intervals": intervals,
	})
}

// handleUpdateAgentIntervals updates intervals for an agent
func (g *Gateway) handleUpdateAgentIntervals(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id required", nil)
		return
	}

	var intervals services.AgentIntervalsConfig
	if err := json.NewDecoder(r.Body).Decode(&intervals); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if err := services.ValidateAgentIntervals(intervals); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	// Update database
	result, err := repository.NewAgentIntervalsSQL(g.dbManager.GetDB()).UpdateAgentIntervals(r.Context(),
		intervals.MetricsCollectionInterval,
		intervals.VPNMonitorInterval,
		intervals.CrowdSecReportInterval,
		intervals.FirewallDriftCheckInterval,
		intervals.VPNTrafficMetricsInterval,
		intervals.OverlayHealthCheckInterval,
		agentID,
	)

	if err != nil {
		logger.Error("Failed to update intervals for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update configuration", nil)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		respondWithError(w, http.StatusNotFound, "Agent not found", nil)
		return
	}

	logger.Info("Updated intervals for agent %s: Metrics=%s, VPNMonitor=%s, CrowdSec=%s, Firewall=%s, VPNTraffic=%s, OverlayHealth=%s",
		agentID, intervals.MetricsCollectionInterval, intervals.VPNMonitorInterval,
		intervals.CrowdSecReportInterval, intervals.FirewallDriftCheckInterval,
		intervals.VPNTrafficMetricsInterval, intervals.OverlayHealthCheckInterval)

	// Send updated config to agent via WebSocket if connected
	g.agentsMutex.RLock()
	agent, connected := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if connected {
		g.sendSystemConfig(agent)
		logger.Info("Sent updated config to connected agent %s", agentID)
	} else {
		logger.Debug("Agent %s not connected, config will be sent on next connect", agentID)
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Configuration updated successfully",
	})
}
