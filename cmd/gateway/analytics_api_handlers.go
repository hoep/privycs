package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// ============================================================================
// ANALYTICS HTTP API ENDPOINTS (Gateway)
// ============================================================================
//
// This file implements HTTP REST API endpoints for querying network and VPN
// analytics data with adaptive table selection based on time ranges.
//
// ENDPOINTS:
// GET /api/v1/analytics/network/metrics?agent_id={id}&from={timestamp}&to={timestamp}
// GET /api/v1/analytics/network/traffic?agent_id={id}&from={timestamp}&to={timestamp}
// GET /api/v1/analytics/network/interfaces?agent_id={id}&from={timestamp}&to={timestamp}
// GET /api/v1/analytics/vpn/metrics?agent_id={id}&from={timestamp}&to={timestamp}
// GET /api/v1/analytics/vpn/traffic?agent_id={id}&from={timestamp}&to={timestamp}
// GET /api/v1/analytics/vpn/peers?agent_id={id}&from={timestamp}&to={timestamp}
//
// COMPLIANCE: CLAUDE.md
// - All endpoints require authentication via RequireAdmin middleware
// - Parameterized queries via repository layer
// - Comprehensive error handling
// - Proper HTTP status codes
// - Max function complexity: <50 lines

// RegisterAnalyticsRoutes registers analytics API routes with authentication
func (g *Gateway) RegisterAnalyticsRoutes(router *mux.Router) {
	authMiddleware := NewAuthMiddleware(g)

	// Network Analytics endpoints (protected)
	router.HandleFunc("/api/v1/analytics/network/metrics",
		authMiddleware.RequireAdmin(g.handleGetNetworkMetrics)).Methods("GET")
	router.HandleFunc("/api/v1/analytics/network/traffic",
		authMiddleware.RequireAdmin(g.handleGetNetworkTraffic)).Methods("GET")
	router.HandleFunc("/api/v1/analytics/network/interfaces",
		authMiddleware.RequireAdmin(g.handleGetNetworkInterfaces)).Methods("GET")

	// VPN Analytics endpoints (protected)
	router.HandleFunc("/api/v1/analytics/vpn/metrics",
		authMiddleware.RequireAdmin(g.handleGetVPNMetrics)).Methods("GET")
	router.HandleFunc("/api/v1/analytics/vpn/traffic",
		authMiddleware.RequireAdmin(g.handleGetVPNTraffic)).Methods("GET")
	router.HandleFunc("/api/v1/analytics/vpn/peers",
		authMiddleware.RequireAdmin(g.handleGetVPNPeers)).Methods("GET")

	// Peer Analytics endpoints (protected)
	router.HandleFunc("/api/v1/analytics/peer-metrics",
		authMiddleware.RequireAdmin(g.HandleGetPeerAnalytics)).Methods("GET")

	// Fragmentation Analytics endpoint (protected)
	router.HandleFunc("/api/v1/analytics/fragmentation",
		authMiddleware.RequireAdmin(g.handleGetFragmentationAnalytics)).Methods("GET")

	// VPN Most Active -- today's top talkers across all protocols (protected)
	router.HandleFunc("/api/v1/vpn/top-talkers",
		authMiddleware.RequireAdmin(g.HandleGetVPNTopTalkers)).Methods("GET")

	logger.Info("Registered analytics API routes (9 endpoints with authentication)")
}

// ============================================================================
// NETWORK ANALYTICS HANDLERS
// ============================================================================

// handleGetNetworkMetrics returns aggregated network metrics
// Query params: agent_id, from (RFC3339), to (RFC3339)
func (g *Gateway) handleGetNetworkMetrics(w http.ResponseWriter, r *http.Request) {
	agentID, from, to, err := parseAnalyticsQueryParams(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	repo := repository.NewNetworkAnalyticsRepository(g.dbManager.GetDB)
	metrics, err := repo.GetNetworkMetrics(ctx, agentID, from, to)
	if err != nil {
		logger.Error("Failed to get network metrics for %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve network metrics", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(metrics); err != nil {
		logger.Error("Failed to encode network metrics response: %v", err)
	}
}

// handleGetNetworkTraffic returns time-series network traffic data
// Query params: agent_id, from (RFC3339), to (RFC3339)
func (g *Gateway) handleGetNetworkTraffic(w http.ResponseWriter, r *http.Request) {
	agentID, from, to, err := parseAnalyticsQueryParams(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	repo := repository.NewNetworkAnalyticsRepository(g.dbManager.GetDB)
	traffic, err := repo.GetNetworkTraffic(ctx, agentID, from, to)
	if err != nil {
		logger.Error("Failed to get network traffic for %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve network traffic", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(traffic); err != nil {
		logger.Error("Failed to encode network traffic response: %v", err)
	}
}

// handleGetNetworkInterfaces returns statistics per network interface
// Query params: agent_id, from (RFC3339), to (RFC3339)
func (g *Gateway) handleGetNetworkInterfaces(w http.ResponseWriter, r *http.Request) {
	agentID, from, to, err := parseAnalyticsQueryParams(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	repo := repository.NewNetworkAnalyticsRepository(g.dbManager.GetDB)
	interfaces, err := repo.GetInterfaceStats(ctx, agentID, from, to)
	if err != nil {
		logger.Error("Failed to get interface stats for %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface statistics", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(interfaces); err != nil {
		logger.Error("Failed to encode interface stats response: %v", err)
	}
}

// ============================================================================
// VPN ANALYTICS HANDLERS
// ============================================================================

// handleGetVPNMetrics returns aggregated VPN metrics
// Query params: agent_id, from (RFC3339), to (RFC3339)
func (g *Gateway) handleGetVPNMetrics(w http.ResponseWriter, r *http.Request) {
	agentID, from, to, err := parseAnalyticsQueryParams(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	repo := repository.NewVPNAnalyticsRepository(g.dbManager.GetDB)
	metrics, err := repo.GetVPNMetrics(ctx, agentID, from, to)
	if err != nil {
		logger.Error("Failed to get VPN metrics for %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve VPN metrics", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(metrics); err != nil {
		logger.Error("Failed to encode VPN metrics response: %v", err)
	}
}

// handleGetVPNTraffic returns time-series VPN traffic data
// Query params: agent_id, from (RFC3339), to (RFC3339)
func (g *Gateway) handleGetVPNTraffic(w http.ResponseWriter, r *http.Request) {
	agentID, from, to, err := parseAnalyticsQueryParams(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	repo := repository.NewVPNAnalyticsRepository(g.dbManager.GetDB)
	traffic, err := repo.GetVPNTraffic(ctx, agentID, from, to)
	if err != nil {
		logger.Error("Failed to get VPN traffic for %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve VPN traffic", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(traffic); err != nil {
		logger.Error("Failed to encode VPN traffic response: %v", err)
	}
}

// handleGetVPNPeers returns statistics per VPN peer
// Query params: agent_id, from (RFC3339), to (RFC3339)
func (g *Gateway) handleGetVPNPeers(w http.ResponseWriter, r *http.Request) {
	agentID, from, to, err := parseAnalyticsQueryParams(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	repo := repository.NewVPNAnalyticsRepository(g.dbManager.GetDB)
	peers, err := repo.GetPeerStats(ctx, agentID, from, to)
	if err != nil {
		logger.Error("Failed to get peer stats for %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve peer statistics", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(peers); err != nil {
		logger.Error("Failed to encode peer stats response: %v", err)
	}
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// parseAnalyticsQueryParams extracts and validates common query parameters
func parseAnalyticsQueryParams(r *http.Request) (agentID string, from time.Time, to time.Time, err error) {
	agentID = r.URL.Query().Get("agent_id")
	if agentID == "" {
		err = &repository.ValidationError{Message: "Missing required parameter: agent_id"}
		return
	}

	fromStr := r.URL.Query().Get("from")
	if fromStr == "" {
		err = &repository.ValidationError{Message: "Missing required parameter: from (RFC3339 timestamp)"}
		return
	}

	toStr := r.URL.Query().Get("to")
	if toStr == "" {
		err = &repository.ValidationError{Message: "Missing required parameter: to (RFC3339 timestamp)"}
		return
	}

	from, err = time.Parse(time.RFC3339, fromStr)
	if err != nil {
		err = &repository.ValidationError{Message: "Invalid 'from' timestamp format (use RFC3339)"}
		return
	}

	to, err = time.Parse(time.RFC3339, toStr)
	if err != nil {
		err = &repository.ValidationError{Message: "Invalid 'to' timestamp format (use RFC3339)"}
		return
	}

	// Validate time range
	if to.Before(from) {
		err = &repository.ValidationError{Message: "'to' timestamp must be after 'from' timestamp"}
		return
	}

	return agentID, from, to, nil
}
