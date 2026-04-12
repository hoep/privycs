package main

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// AgentIntervalsConfig represents agent monitoring intervals
type AgentIntervalsConfig struct {
	MetricsCollectionInterval  string `json:"metrics_collection_interval"`
	VPNMonitorInterval         string `json:"vpn_monitor_interval"` // Renamed from wireguard_monitor_interval
	CrowdSecReportInterval     string `json:"crowdsec_report_interval"`
	FirewallDriftCheckInterval string `json:"firewall_drift_check_interval"`
	VPNTrafficMetricsInterval  string `json:"vpn_traffic_metrics_interval"`  // NEW: Shield + OpenVPN traffic
	OverlayHealthCheckInterval string `json:"overlay_health_check_interval"` // NEW: WG + OVPN overlay health
}

// handleGetAgentIntervals returns current intervals for an agent

func (g *Gateway) handleGetAgentIntervals(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id required", nil)
		return
	}

	var intervals AgentIntervalsConfig

	query := `
		SELECT
			COALESCE(metrics_collection_interval, '2s'),
			COALESCE(vpn_monitor_interval, '2s'),
			COALESCE(crowdsec_report_interval, '5m'),
			COALESCE(firewall_drift_check_interval, '30s'),
			COALESCE(vpn_traffic_metrics_interval, '30s'),
			COALESCE(overlay_health_check_interval, '1m')
		FROM agent_configurations
		WHERE agent_id = $1
	`

	err := g.dbManager.GetDB().QueryRowContext(r.Context(), query, agentID).Scan(
		&intervals.MetricsCollectionInterval,
		&intervals.VPNMonitorInterval,
		&intervals.CrowdSecReportInterval,
		&intervals.FirewallDriftCheckInterval,
		&intervals.VPNTrafficMetricsInterval,
		&intervals.OverlayHealthCheckInterval,
	)

	if err == sql.ErrNoRows {
		// Agent not found, return defaults
		// CRITICAL: OverlayHealthCheckInterval reduced from 5m to 1m for faster exit failure detection
		intervals = AgentIntervalsConfig{
			MetricsCollectionInterval:  "2s",
			VPNMonitorInterval:         "2s",
			CrowdSecReportInterval:     "5m",
			FirewallDriftCheckInterval: "30s",
			VPNTrafficMetricsInterval:  "30s",
			OverlayHealthCheckInterval: "1m",
		}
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

	var intervals AgentIntervalsConfig
	if err := json.NewDecoder(r.Body).Decode(&intervals); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Update database
	query := `
		UPDATE agent_configurations
		SET
			metrics_collection_interval = $1,
			vpn_monitor_interval = $2,
			crowdsec_report_interval = $3,
			firewall_drift_check_interval = $4,
			vpn_traffic_metrics_interval = $5,
			overlay_health_check_interval = $6,
			updated_at = NOW()
		WHERE agent_id = $7
	`

	result, err := g.dbManager.GetDB().ExecContext(r.Context(), query,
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
