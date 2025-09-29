package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// AgentMetricsAPIHandler handles HTTP endpoints for agent metrics aggregation
type AgentMetricsAPIHandler struct {
	gateway *Gateway
}

// NewAgentMetricsAPIHandler creates a new agent metrics API handler
func NewAgentMetricsAPIHandler(gateway *Gateway) *AgentMetricsAPIHandler {
	return &AgentMetricsAPIHandler{gateway: gateway}
}

// AgentSummaryResponse represents the response structure for agent summary
type AgentSummaryResponse struct {
	Timestamp          time.Time `json:"timestamp"`
	TotalAgents        int       `json:"total_agents"`
	VPNEndpoints       int       `json:"vpn_endpoints"`
	ConnectedClients   int       `json:"connected_clients"`
	TotalPeers         int       `json:"total_peers"`
	WireguardEndpoints int       `json:"wireguard_endpoints"`
	OpenVPNEndpoints   int       `json:"openvpn_endpoints"`
	Source             string    `json:"source"`
	QueryWindow        string    `json:"query_window"`
}

// VPNAggregatedResponse represents the response structure for VPN aggregated metrics
type VPNAggregatedResponse struct {
	Timestamp          time.Time   `json:"timestamp"`
	TotalBandwidthMbps float64     `json:"total_bandwidth_mbps"`
	TotalTrafficBytes  int64       `json:"total_traffic_bytes"`
	TrafficFormatted   string      `json:"traffic_formatted"`
	AvgLatencyMs       float64     `json:"avg_latency_ms"`
	AvgPacketLoss      float64     `json:"avg_packet_loss"`
	Source             string      `json:"source"`
	MetricsFlow        MetricsFlow `json:"metrics_flow"`
}

// MetricsFlow represents the health status of metrics data flow
type MetricsFlow struct {
	Status             string    `json:"status"`               // "active" or "disconnected"
	LastUpdateTime     time.Time `json:"last_update_time"`     // Time of last metrics entry
	SecondsSinceUpdate int       `json:"seconds_since_update"` // Seconds since last update
	Healthy            bool      `json:"healthy"`              // true if <= 30s, false if > 30s
}

// AgentStatusResponse represents the response structure for per-agent status
type AgentStatusResponse struct {
	Timestamp time.Time           `json:"timestamp"`
	Agents    []AgentStatusDetail `json:"agents"`
	Source    string              `json:"source"`
}

// AgentStatusDetail represents individual agent status information
type AgentStatusDetail struct {
	AgentID          string    `json:"agent_id"`
	Status           string    `json:"status"`
	VPNEndpoints     int       `json:"vpn_endpoints"`
	ConnectedClients int       `json:"connected_clients"`
	BandwidthMbps    float64   `json:"bandwidth_mbps"`
	TrafficFormatted string    `json:"traffic_formatted"`
	LastSeen         time.Time `json:"last_seen"`
}

// HandleAgentSummary returns aggregated summary of all active agents
func (h *AgentMetricsAPIHandler) HandleAgentSummary(w http.ResponseWriter, r *http.Request) {
	if h.gateway.dbManager == nil {
		// Fallback to connected agents when database unavailable
		agents := h.gateway.GetConnectedAgents()
		response := AgentSummaryResponse{
			Timestamp:          time.Now(),
			TotalAgents:        len(agents),
			VPNEndpoints:       0, // Cannot aggregate without database
			ConnectedClients:   0,
			WireguardEndpoints: 0,
			OpenVPNEndpoints:   0,
			Source:             "live_agents_fallback",
			QueryWindow:        "current_connections",
		}

		h.sendJSON(w, response)
		return
	}

	// Get aggregated agent summary from database
	summary, err := h.gateway.dbManager.GetAgentSummary()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get agent summary: %v", err), http.StatusInternalServerError)
		return
	}

	response := AgentSummaryResponse{
		Timestamp:          time.Now(),
		TotalAgents:        summary.TotalAgents,
		VPNEndpoints:       summary.VPNEndpoints,
		ConnectedClients:   summary.ConnectedClients,
		TotalPeers:         summary.TotalPeers,
		WireguardEndpoints: summary.WireguardEndpoints,
		OpenVPNEndpoints:   summary.OpenVPNEndpoints,
		Source:             "database_aggregated",
		QueryWindow:        "2_minutes_active",
	}

	h.sendJSON(w, response)
}

// HandleVPNAggregated returns aggregated VPN metrics across all active agents
func (h *AgentMetricsAPIHandler) HandleVPNAggregated(w http.ResponseWriter, r *http.Request) {
	now := time.Now()

	if h.gateway.dbManager == nil {
		// Fallback response when database unavailable
		response := VPNAggregatedResponse{
			Timestamp:          now,
			TotalBandwidthMbps: 0,
			TotalTrafficBytes:  0,
			TrafficFormatted:   "0 B",
			AvgLatencyMs:       0,
			AvgPacketLoss:      0,
			Source:             "database_unavailable",
			MetricsFlow: MetricsFlow{
				Status:             "disconnected",
				LastUpdateTime:     time.Time{},
				SecondsSinceUpdate: 0,
				Healthy:            false,
			},
		}

		h.sendJSON(w, response)
		return
	}

	// Get aggregated VPN metrics from database
	vpnMetrics, err := h.gateway.dbManager.GetVPNAggregatedMetrics()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get VPN aggregated metrics: %v", err), http.StatusInternalServerError)
		return
	}

	// Check metrics flow health
	metricsFlow := h.checkMetricsFlow(now)

	response := VPNAggregatedResponse{
		Timestamp:          now,
		TotalBandwidthMbps: vpnMetrics.BandwidthMbps,
		TotalTrafficBytes:  vpnMetrics.TrafficBytes,
		TrafficFormatted:   vpnMetrics.TrafficFormatted,
		AvgLatencyMs:       vpnMetrics.AvgLatencyMs,
		AvgPacketLoss:      vpnMetrics.AvgPacketLoss,
		Source:             "database_aggregated",
		MetricsFlow:        metricsFlow,
	}

	h.sendJSON(w, response)
}

// HandleAgentStatus returns per-agent status breakdown
func (h *AgentMetricsAPIHandler) HandleAgentStatus(w http.ResponseWriter, r *http.Request) {
	if h.gateway.dbManager == nil {
		// Fallback to connected agents when database unavailable
		agents := h.gateway.GetConnectedAgents()
		agentDetails := make([]AgentStatusDetail, 0, len(agents))

		for _, agent := range agents {
			agentID, _ := agent["id"].(string)
			authenticated, _ := agent["authenticated"].(bool)
			lastHeartbeat, _ := agent["last_heartbeat"].(time.Time)

			status := "offline"
			if authenticated {
				status = "online"
			}

			detail := AgentStatusDetail{
				AgentID:          agentID,
				Status:           status,
				VPNEndpoints:     0, // Cannot determine without database
				ConnectedClients: 0,
				BandwidthMbps:    0,
				TrafficFormatted: "0 B",
				LastSeen:         lastHeartbeat,
			}
			agentDetails = append(agentDetails, detail)
		}

		response := AgentStatusResponse{
			Timestamp: time.Now(),
			Agents:    agentDetails,
			Source:    "live_agents_fallback",
		}

		h.sendJSON(w, response)
		return
	}

	// Get per-agent status from database
	agentStatus, err := h.gateway.dbManager.GetAgentStatusBreakdown()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get agent status breakdown: %v", err), http.StatusInternalServerError)
		return
	}

	agentDetails := make([]AgentStatusDetail, 0, len(agentStatus))
	for _, agent := range agentStatus {
		detail := AgentStatusDetail{
			AgentID:          agent.AgentID,
			Status:           agent.Status,
			VPNEndpoints:     agent.VPNEndpoints,
			ConnectedClients: agent.ConnectedClients,
			BandwidthMbps:    agent.BandwidthMbps,
			TrafficFormatted: agent.TrafficFormatted,
			LastSeen:         agent.LastSeen,
		}
		agentDetails = append(agentDetails, detail)
	}

	response := AgentStatusResponse{
		Timestamp: time.Now(),
		Agents:    agentDetails,
		Source:    "database_aggregated",
	}

	h.sendJSON(w, response)
}

// RegisterAgentMetricsRoutes registers all agent metrics API routes
func (h *AgentMetricsAPIHandler) RegisterAgentMetricsRoutes(router *mux.Router) {
	// Agent aggregation endpoints
	router.HandleFunc("/api/v1/agents/summary", h.HandleAgentSummary).Methods("GET")
	router.HandleFunc("/api/v1/agents/vpn/aggregated", h.HandleVPNAggregated).Methods("GET")
	router.HandleFunc("/api/v1/agents/status", h.HandleAgentStatus).Methods("GET")

	// Historical data endpoints
	router.HandleFunc("/api/v1/agents/connected-clients/history/{range}", h.handleConnectedClientsHistory).Methods("GET")

	// Current bandwidth endpoint
	router.HandleFunc("/api/v1/agents/bandwidth/current", h.handleCurrentBandwidth).Methods("GET")

	// Historical bandwidth endpoint
	router.HandleFunc("/api/v1/agents/bandwidth/history", h.handleBandwidthHistory).Methods("GET")
}

// checkMetricsFlow checks the health of VPN metrics data flow
func (h *AgentMetricsAPIHandler) checkMetricsFlow(now time.Time) MetricsFlow {
	// Check if there are any active agents first
	agents := h.gateway.GetConnectedAgents()
	if len(agents) == 0 {
		// No active agents - metrics flow is not expected
		return MetricsFlow{
			Status:             "active",
			LastUpdateTime:     now,
			SecondsSinceUpdate: 0,
			Healthy:            true,
		}
	}

	// Get the last VPN metric timestamp from database
	lastMetricTime, err := h.gateway.dbManager.GetLastVPNMetricTime()
	if err != nil {
		// No metrics found or database error
		return MetricsFlow{
			Status:             "disconnected",
			LastUpdateTime:     time.Time{},
			SecondsSinceUpdate: 0,
			Healthy:            false,
		}
	}

	// Calculate seconds since last update
	secondsSinceUpdate := int(now.Sub(lastMetricTime).Seconds())

	// Check if metrics are fresh (within 30 seconds)
	healthy := secondsSinceUpdate <= 30
	status := "active"
	if !healthy {
		status = "disconnected"
	}

	return MetricsFlow{
		Status:             status,
		LastUpdateTime:     lastMetricTime,
		SecondsSinceUpdate: secondsSinceUpdate,
		Healthy:            healthy,
	}
}

// sendJSON sends JSON response with proper headers
func (h *AgentMetricsAPIHandler) sendJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, fmt.Sprintf("Failed to encode JSON response: %v", err), http.StatusInternalServerError)
	}
}
