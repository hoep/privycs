package main

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// AgentOverlayConfig represents overlay network configuration for an agent
type AgentOverlayConfig struct {
	OverlayVethBaseSubnet   string `json:"overlay_veth_base_subnet"`
	OverlayVethPrefixLength int    `json:"overlay_veth_prefix_length"`
}

// handleGetAgentOverlayConfig returns current overlay configuration for an agent
func (g *Gateway) handleGetAgentOverlayConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id required", nil)
		return
	}

	var config AgentOverlayConfig

	query := `
		SELECT
			COALESCE(overlay_veth_base_subnet::text, '10.200.0.0/16'),
			COALESCE(overlay_veth_prefix_length, 30)
		FROM agent_configurations
		WHERE agent_id = $1
	`

	err := g.dbManager.GetDB().QueryRowContext(r.Context(), query, agentID).Scan(
		&config.OverlayVethBaseSubnet,
		&config.OverlayVethPrefixLength,
	)

	if err == sql.ErrNoRows {
		// Agent not found, return defaults
		config = AgentOverlayConfig{
			OverlayVethBaseSubnet:   "10.200.0.0/16",
			OverlayVethPrefixLength: 30,
		}
	} else if err != nil {
		logger.Error("Failed to load overlay config for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load configuration", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":        true,
		"overlay_config": config,
	})
}

// handleUpdateAgentOverlayConfig updates overlay configuration for an agent
func (g *Gateway) handleUpdateAgentOverlayConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id required", nil)
		return
	}

	var config AgentOverlayConfig
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate inputs
	if config.OverlayVethBaseSubnet == "" {
		config.OverlayVethBaseSubnet = "10.200.0.0/16"
	}
	if config.OverlayVethPrefixLength < 24 || config.OverlayVethPrefixLength > 32 {
		config.OverlayVethPrefixLength = 30
	}

	// Update database
	query := `
		UPDATE agent_configurations
		SET
			overlay_veth_base_subnet = $1::cidr,
			overlay_veth_prefix_length = $2,
			updated_at = NOW()
		WHERE agent_id = $3
	`

	result, err := g.dbManager.GetDB().ExecContext(r.Context(), query,
		config.OverlayVethBaseSubnet,
		config.OverlayVethPrefixLength,
		agentID,
	)

	if err != nil {
		logger.Error("Failed to update overlay config for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update configuration", nil)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		respondWithError(w, http.StatusNotFound, "Agent not found", nil)
		return
	}

	logger.Info("Updated overlay config for agent %s: subnet=%s, prefix=%d",
		agentID, config.OverlayVethBaseSubnet, config.OverlayVethPrefixLength)

	// Send updated config to connected agent via WebSocket
	g.sendOverlayConfigToAgent(agentID, config)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Overlay configuration updated",
		"config":  config,
	})
}

// sendOverlayConfigToAgent sends updated overlay config to connected agent
func (g *Gateway) sendOverlayConfigToAgent(agentID string, config AgentOverlayConfig) {
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists || agent.Conn == nil {
		logger.Warning("Agent %s not connected, config will be applied on next connect", agentID)
		return
	}

	// Send overlay config update message
	msg := GatewayMessage{
		Type: "overlay_config_update",
		Data: map[string]interface{}{
			"overlay_veth_base_subnet":   config.OverlayVethBaseSubnet,
			"overlay_veth_prefix_length": config.OverlayVethPrefixLength,
		},
	}

	if err := agent.SendMessage(msg); err != nil {
		logger.Error("Failed to send overlay config to agent %s: %v", agentID, err)
	} else {
		logger.Info("Sent overlay config update to agent %s", agentID)
	}
}
