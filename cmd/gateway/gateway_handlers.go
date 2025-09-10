package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

// APIHandlers contains all HTTP API handlers
type APIHandlers struct {
	gateway *Gateway
}

// NewAPIHandlers creates new API handlers
func NewAPIHandlers(gateway *Gateway) *APIHandlers {
	return &APIHandlers{gateway: gateway}
}

// HandleStatus returns gateway and agents status
func (h *APIHandlers) HandleStatus(w http.ResponseWriter, r *http.Request) {
	agents := h.gateway.GetConnectedAgents()
	
	response := map[string]interface{}{
		"gateway_status": "operational",
		"agents_count":   len(agents),
		"agents":         agents,
		"database":       h.gateway.dbManager.HealthCheck(),
		"timestamp":      time.Now(),
	}

	h.sendJSON(w, response)
}

// HandleMetrics returns latest metrics from database
func (h *APIHandlers) HandleMetrics(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	limitStr := r.URL.Query().Get("limit")
	
	limit := 100
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	metrics, err := h.gateway.dbManager.GetLatestMetrics(agentID, limit)
	if err != nil {
		h.sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.sendJSON(w, metrics)
}

// HandleCommand sends command to agent
func (h *APIHandlers) HandleCommand(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var cmd struct {
		AgentID string                 `json:"agent_id"`
		Command map[string]interface{} `json:"command"`
	}

	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		h.sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.gateway.SendCommandToAgent(cmd.AgentID, cmd.Command); err != nil {
		h.sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.sendJSON(w, map[string]string{
		"status":   "command sent",
		"agent_id": cmd.AgentID,
	})
}

// HandleAgentList returns list of connected agents
func (h *APIHandlers) HandleAgentList(w http.ResponseWriter, r *http.Request) {
	agents := h.gateway.GetConnectedAgents()
	h.sendJSON(w, agents)
}

// HandleHealth returns health status
func (h *APIHandlers) HandleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// HandleDashboardStats returns dashboard statistics
func (h *APIHandlers) HandleDashboardStats(w http.ResponseWriter, r *http.Request) {
	stats := h.gateway.GetDashboardStats()
	h.sendJSON(w, stats)
}

// HandleServers returns server information
func (h *APIHandlers) HandleServers(w http.ResponseWriter, r *http.Request) {
	servers := h.gateway.GetServerList()
	h.sendJSON(w, servers)
}

// HandleInterfaces returns network interfaces
func (h *APIHandlers) HandleInterfaces(w http.ResponseWriter, r *http.Request) {
	interfaces := h.gateway.GetNetworkInterfaces()
	h.sendJSON(w, interfaces)
}

// sendJSON sends JSON response
func (h *APIHandlers) sendJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// sendError sends error response
func (h *APIHandlers) sendError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}