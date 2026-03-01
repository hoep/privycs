package main

import (
	"encoding/json"
	"fmt"
	"log"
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
	Timestamp                 time.Time `json:"timestamp"`
	TotalAgents               int       `json:"total_agents"`
	VPNEndpoints              int       `json:"vpn_endpoints"`
	ConnectedClients          int       `json:"connected_clients"`
	ConnectedPeers            int       `json:"connected_peers"`
	TotalPeers                int       `json:"total_peers"`
	WireguardEndpoints        int       `json:"wireguard_endpoints"`
	OpenVPNEndpoints          int       `json:"openvpn_endpoints"`
	IPSecEndpoints            int       `json:"ipsec_endpoints"`
	VPNProviderPeersConnected int       `json:"vpn_provider_peers_connected"`
	VPNProviderPeersHealthy   int       `json:"vpn_provider_peers_healthy"`
	VPNProviderPeersTotal     int       `json:"vpn_provider_peers_total"`
	TotalUsers                int       `json:"total_users"`
	ConnectedUsers            int       `json:"connected_users"`
	TotalInterfaces           int       `json:"total_interfaces"`
	// OpenVPN Client Statistics
	OpenVPNClientsConnected int `json:"openvpn_clients_connected"`
	OpenVPNClientsTotal     int `json:"openvpn_clients_total"`
	OpenVPNExitsConnected   int `json:"openvpn_exits_connected"`
	OpenVPNExitsHealthy     int `json:"openvpn_exits_healthy"`
	OpenVPNExitsTotal       int `json:"openvpn_exits_total"`
	// IPSec Client Statistics
	IPSecConnectionsConnected int    `json:"ipsec_connections_connected"`
	IPSecConnectionsTotal     int    `json:"ipsec_connections_total"`
	IPSecExitsConnected       int    `json:"ipsec_exits_connected"`
	IPSecExitsHealthy         int    `json:"ipsec_exits_healthy"`
	IPSecExitsTotal           int    `json:"ipsec_exits_total"`
	Source                    string `json:"source"`
	QueryWindow               string `json:"query_window"`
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
	Status             string    `json:"status"`
	LastUpdateTime     time.Time `json:"last_update_time"`
	SecondsSinceUpdate int       `json:"seconds_since_update"`
	Healthy            bool      `json:"healthy"`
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

// respondJSON encodes and sends JSON response, logging any encoding errors
func (h *AgentMetricsAPIHandler) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("ERROR: Failed to encode JSON response: %v", err)
	}
}

// HandleAgentSummary returns aggregated summary of all active agents
func (h *AgentMetricsAPIHandler) HandleAgentSummary(w http.ResponseWriter, r *http.Request) {
	if h.gateway.dbManager == nil {
		agents := h.gateway.GetConnectedAgents()
		response := AgentSummaryResponse{
			Timestamp:          time.Now(),
			TotalAgents:        len(agents),
			VPNEndpoints:       0,
			ConnectedClients:   0,
			WireguardEndpoints: 0,
			OpenVPNEndpoints:   0,
			Source:             "live_agents_fallback",
			QueryWindow:        "current_connections",
		}
		h.sendJSON(w, response)
		return
	}

	summary, err := h.gateway.dbManager.GetAgentSummary()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get agent summary: %v", err), http.StatusInternalServerError)
		return
	}

	response := AgentSummaryResponse{
		Timestamp:                 time.Now(),
		TotalAgents:               summary.TotalAgents,
		VPNEndpoints:              summary.VPNEndpoints,
		ConnectedClients:          summary.ConnectedClients,
		ConnectedPeers:            summary.ConnectedPeers,
		TotalPeers:                summary.TotalPeers,
		WireguardEndpoints:        summary.WireguardEndpoints,
		OpenVPNEndpoints:          summary.OpenVPNEndpoints,
		IPSecEndpoints:            summary.IPSecEndpoints,
		VPNProviderPeersConnected: summary.VPNProviderPeersConnected,
		VPNProviderPeersHealthy:   summary.VPNProviderPeersHealthy,
		VPNProviderPeersTotal:     summary.VPNProviderPeersTotal,
		TotalUsers:                summary.TotalUsers,
		ConnectedUsers:            summary.ConnectedUsers,
		TotalInterfaces:           summary.TotalInterfaces,
		OpenVPNClientsConnected:   summary.OpenVPNClientsConnected,
		OpenVPNClientsTotal:       summary.OpenVPNClientsTotal,
		OpenVPNExitsConnected:     summary.OpenVPNExitsConnected,
		OpenVPNExitsHealthy:       summary.OpenVPNExitsHealthy,
		OpenVPNExitsTotal:         summary.OpenVPNExitsTotal,
		IPSecConnectionsConnected: summary.IPSecConnectionsConnected,
		IPSecConnectionsTotal:     summary.IPSecConnectionsTotal,
		IPSecExitsConnected:       summary.IPSecExitsConnected,
		IPSecExitsHealthy:         summary.IPSecExitsHealthy,
		IPSecExitsTotal:           summary.IPSecExitsTotal,
		Source:                    "database_aggregated",
		QueryWindow:               "2_minutes_active",
	}
	h.sendJSON(w, response)
}

// HandleVPNAggregated returns aggregated VPN metrics across all active agents
func (h *AgentMetricsAPIHandler) HandleVPNAggregated(w http.ResponseWriter, r *http.Request) {
	now := time.Now()

	if h.gateway.dbManager == nil {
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

	vpnMetrics, err := h.gateway.dbManager.GetVPNAggregatedMetrics()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get VPN aggregated metrics: %v", err), http.StatusInternalServerError)
		return
	}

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
				VPNEndpoints:     0,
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
func (h *AgentMetricsAPIHandler) RegisterAgentMetricsRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/agents/summary",
		authMiddleware.RequireAuthentication(h.HandleAgentSummary)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/agents/vpn/aggregated",
		authMiddleware.RequireAuthentication(h.HandleVPNAggregated)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/agents/status",
		authMiddleware.RequireAuthentication(h.HandleAgentStatus)).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/metrics/server/history",
		authMiddleware.RequireAuthentication(h.handleServerMetricsHistory)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/metrics/vpn/history",
		authMiddleware.RequireAuthentication(h.handleVPNMetricsHistory)).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/agents/bandwidth/current",
		authMiddleware.RequireAuthentication(h.handleCurrentBandwidth)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/agents/bandwidth/history",
		authMiddleware.RequireAuthentication(h.handleBandwidthHistory)).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/agents/connected-clients/history/{range}",
		authMiddleware.RequireAuthentication(h.handleConnectedClientsHistory)).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/agents/{agentId}/system/history",
		authMiddleware.RequireAuthentication(h.handleAgentSystemHistory)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/agents/{agentId}/network/history",
		authMiddleware.RequireAuthentication(h.handleAgentNetworkHistory)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/agents/{agentId}/clients/breakdown",
		authMiddleware.RequireAuthentication(h.handleAgentClientBreakdown)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/agents/{agentId}/clients/history",
		authMiddleware.RequireAuthentication(h.handleAgentClientHistory)).Methods("GET", "OPTIONS")
}

// checkMetricsFlow checks the health of VPN metrics data flow using WebSocket heartbeat
func (h *AgentMetricsAPIHandler) checkMetricsFlow(now time.Time) MetricsFlow {
	// Access agent connections directly to get heartbeat timestamps
	h.gateway.agentsMutex.RLock()
	agentCount := len(h.gateway.agents)

	if agentCount == 0 {
		h.gateway.agentsMutex.RUnlock()
		return MetricsFlow{
			Status:             "disconnected",
			LastUpdateTime:     time.Time{},
			SecondsSinceUpdate: 0,
			Healthy:            false,
		}
	}

	// Use WebSocket heartbeat for real-time metrics flow health
	// Find the most recent heartbeat across all connected agents
	var mostRecentHeartbeat time.Time
	for _, agent := range h.gateway.agents {
		heartbeat := agent.GetLastHeartbeat()
		if heartbeat.After(mostRecentHeartbeat) {
			mostRecentHeartbeat = heartbeat
		}
	}
	h.gateway.agentsMutex.RUnlock()

	if mostRecentHeartbeat.IsZero() {
		// No heartbeats received yet
		return MetricsFlow{
			Status:             "disconnected",
			LastUpdateTime:     time.Time{},
			SecondsSinceUpdate: 0,
			Healthy:            false,
		}
	}

	// Calculate seconds since last heartbeat (real-time connection health)
	secondsSinceHeartbeat := int(now.Sub(mostRecentHeartbeat).Seconds())
	healthy := secondsSinceHeartbeat <= 30
	status := "active"
	if !healthy {
		status = "disconnected"
	}

	// Optional: Fallback check for metrics in DB (detects if agent connected but not sending metrics)
	// This provides additional debugging insight but is not the primary health indicator
	if healthy {
		lastMetricTime, err := h.gateway.dbManager.GetLastVPNMetricTime()
		if err == nil {
			secondsSinceMetric := int(now.Sub(lastMetricTime).Seconds())
			// If metrics are significantly older than heartbeat, mark as degraded
			if secondsSinceMetric > secondsSinceHeartbeat+10 {
				status = "degraded"
				healthy = false
			}
		}
	}

	return MetricsFlow{
		Status:             status,
		LastUpdateTime:     mostRecentHeartbeat,
		SecondsSinceUpdate: secondsSinceHeartbeat,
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
