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
	WireguardMonitorInterval   string `json:"wireguard_monitor_interval"`
	CrowdSecReportInterval     string `json:"crowdsec_report_interval"`
	FirewallDriftCheckInterval string `json:"firewall_drift_check_interval"`
}

// handleGetAgentIntervals returns current intervals for an agent
func (g *Gateway) handleGetAgentIntervals(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	if agentID == "" {
		http.Error(w, "agent_id required", http.StatusBadRequest)
		return
	}

	var intervals AgentIntervalsConfig

	query := `
		SELECT
			COALESCE(metrics_collection_interval, '2s'),
			COALESCE(wireguard_monitor_interval, '2s'),
			COALESCE(crowdsec_report_interval, '5m'),
			COALESCE(firewall_drift_check_interval, '30s')
		FROM agent_configurations
		WHERE agent_id = $1
	`

	err := g.dbManager.GetDB().QueryRow(query, agentID).Scan(
		&intervals.MetricsCollectionInterval,
		&intervals.WireguardMonitorInterval,
		&intervals.CrowdSecReportInterval,
		&intervals.FirewallDriftCheckInterval,
	)

	if err == sql.ErrNoRows {
		// Agent not found, return defaults
		intervals = AgentIntervalsConfig{
			MetricsCollectionInterval:  "2s",
			WireguardMonitorInterval:   "2s",
			CrowdSecReportInterval:     "5m",
			FirewallDriftCheckInterval: "30s",
		}
	} else if err != nil {
		logger.Error("Failed to load intervals for agent %s: %v", agentID, err)
		http.Error(w, "Failed to load configuration", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":   true,
		"intervals": intervals,
	})
}

// handleUpdateAgentIntervals updates intervals for an agent
func (g *Gateway) handleUpdateAgentIntervals(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	if agentID == "" {
		http.Error(w, "agent_id required", http.StatusBadRequest)
		return
	}

	var intervals AgentIntervalsConfig
	if err := json.NewDecoder(r.Body).Decode(&intervals); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Update database
	query := `
		UPDATE agent_configurations
		SET
			metrics_collection_interval = $1,
			wireguard_monitor_interval = $2,
			crowdsec_report_interval = $3,
			firewall_drift_check_interval = $4,
			updated_at = NOW()
		WHERE agent_id = $5
	`

	result, err := g.dbManager.GetDB().Exec(query,
		intervals.MetricsCollectionInterval,
		intervals.WireguardMonitorInterval,
		intervals.CrowdSecReportInterval,
		intervals.FirewallDriftCheckInterval,
		agentID,
	)

	if err != nil {
		logger.Error("Failed to update intervals for agent %s: %v", agentID, err)
		http.Error(w, "Failed to update configuration", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Agent not found", http.StatusNotFound)
		return
	}

	logger.Info("Updated intervals for agent %s: Metrics=%s, WireGuard=%s, CrowdSec=%s, Firewall=%s",
		agentID, intervals.MetricsCollectionInterval, intervals.WireguardMonitorInterval,
		intervals.CrowdSecReportInterval, intervals.FirewallDriftCheckInterval)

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
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Configuration updated successfully",
	})
}
