package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// ServerMetricsAPIHandler handles HTTP endpoints for server metrics
type ServerMetricsAPIHandler struct {
	gateway *Gateway
}

// NewServerMetricsAPIHandler creates a new server metrics API handler
func NewServerMetricsAPIHandler(gateway *Gateway) *ServerMetricsAPIHandler {
	return &ServerMetricsAPIHandler{gateway: gateway}
}

// HandleLatestServerMetrics returns the latest server metrics
// respondJSON encodes and sends JSON response, logging any encoding errors
func (h *ServerMetricsAPIHandler) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("Failed to encode JSON response: %v", err)
	}
}

func (h *ServerMetricsAPIHandler) HandleLatestServerMetrics(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	serverID := vars["serverID"]

	if serverID == "" {
		_, serverID = gatewayMetricsIdentity(h.gateway)
	}

	if h.gateway.dbManager == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Database not available", nil)
		return
	}

	metric, err := h.gateway.dbManager.GetLatestServerMetric(serverID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get latest metrics", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, metric)
}

// HandleServerMetricsHistory returns historical CPU/Memory data for dashboard
func (h *ServerMetricsAPIHandler) HandleServerMetricsHistory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	serverID := vars["serverID"]

	if serverID == "" {
		_, serverID = gatewayMetricsIdentity(h.gateway)
	}

	// Parse duration parameter (default: 1 hour)
	durationStr := r.URL.Query().Get("duration")
	duration := time.Hour
	if durationStr != "" {
		if parsed, err := time.ParseDuration(durationStr); err == nil {
			duration = parsed
		}
	}

	if h.gateway.dbManager == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Database not available", nil)
		return
	}

	cpuPoints, memoryPoints, err := h.gateway.dbManager.GetServerMetricsHistory(serverID, duration)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get metrics history", err)
		return
	}

	response := map[string]interface{}{
		"server_id": serverID,
		"duration":  duration.String(),
		"cpu":       cpuPoints,
		"memory":    memoryPoints,
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, response)
}

// HandleServerMetricsTimeSeries returns time-series data for a specific metric
func (h *ServerMetricsAPIHandler) HandleServerMetricsTimeSeries(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	serverID := vars["serverID"]
	metricName := vars["metricName"]

	if serverID == "" {
		_, serverID = gatewayMetricsIdentity(h.gateway)
	}

	// Parse time range parameters
	startTimeStr := r.URL.Query().Get("start")
	endTimeStr := r.URL.Query().Get("end")

	var startTime, endTime time.Time
	var err error

	if startTimeStr != "" {
		startTime, err = time.Parse(time.RFC3339, startTimeStr)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid start time format", nil)
			return
		}
	} else {
		startTime = time.Now().Add(-time.Hour)
	}

	if endTimeStr != "" {
		endTime, err = time.Parse(time.RFC3339, endTimeStr)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid end time format", nil)
			return
		}
	} else {
		endTime = time.Now()
	}

	if h.gateway.dbManager == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Database not available", nil)
		return
	}

	series, err := h.gateway.dbManager.GetServerMetricTimeSeries(serverID, metricName, startTime, endTime)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get time series", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, series)
}

// HandleServersList returns list of servers with latest metrics
func (h *ServerMetricsAPIHandler) HandleServersList(w http.ResponseWriter, r *http.Request) {
	if h.gateway.dbManager == nil {
		// Fallback to connected agents
		agents := h.gateway.GetConnectedAgents()
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"servers": agents,
			"source":  "connected_agents",
		})
		return
	}

	// Get latest metrics for all servers (this would need a new repository method)
	// For now, return the main server
	_, mainServerID := gatewayMetricsIdentity(h.gateway)
	metric, err := h.gateway.dbManager.GetLatestServerMetric(mainServerID)
	if err != nil {
		// Return empty list if no metrics available
		w.Header().Set("Content-Type", "application/json")
		h.respondJSON(w, map[string]interface{}{
			"servers": []interface{}{},
			"source":  "database_empty",
		})
		return
	}

	servers := []interface{}{
		map[string]interface{}{
			"server_id":    metric.ServerID,
			"hostname":     metric.Hostname,
			"last_update":  metric.Timestamp,
			"cpu_usage":    metric.CPUUsagePercent,
			"memory_usage": metric.MemoryUsagePercent,
			"disk_usage":   metric.DiskUsagePercent,
			"vpn_peers":    metric.VPNTotalPeers,
			"data_quality": metric.DataQualityScore,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]interface{}{
		"servers": servers,
		"source":  "database",
	})
}

// HandleServerMetricsCleanup manually triggers cleanup of old metrics
func (h *ServerMetricsAPIHandler) HandleServerMetricsCleanup(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		return
	}

	// Parse retention days (default: 30)
	retentionDaysStr := r.URL.Query().Get("retention_days")
	retentionDays := 30
	if retentionDaysStr != "" {
		if parsed, err := strconv.Atoi(retentionDaysStr); err == nil && parsed > 0 {
			retentionDays = parsed
		}
	}

	if h.gateway.dbManager == nil || h.gateway.dbManager.serverMetricsRepository == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Database not available", nil)
		return
	}

	deletedCount, err := h.gateway.dbManager.serverMetricsRepository.CleanupOldMetrics(r.Context(), retentionDays)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to cleanup metrics", err)
		return
	}

	response := map[string]interface{}{
		"deleted_count":  deletedCount,
		"retention_days": retentionDays,
		"message":        fmt.Sprintf("Successfully deleted %d old metrics records", deletedCount),
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, response)
}

// RegisterServerMetricsRoutes registers all server metrics API routes
func (h *ServerMetricsAPIHandler) RegisterServerMetricsRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Primary /sites routes (protected)
	router.HandleFunc("/api/v1/sites/{serverID}/metrics/latest", authMiddleware.RequireAdmin(h.HandleLatestServerMetrics)).Methods("GET")
	router.HandleFunc("/api/v1/sites/{serverID}/metrics/history", authMiddleware.RequireAdmin(h.HandleServerMetricsHistory)).Methods("GET")
	router.HandleFunc("/api/v1/sites/{serverID}/metrics/timeseries/{metricName}", authMiddleware.RequireAdmin(h.HandleServerMetricsTimeSeries)).Methods("GET")
	router.HandleFunc("/api/v1/sites", authMiddleware.RequireAdmin(h.HandleServersList)).Methods("GET")
	router.HandleFunc("/api/v1/sites/metrics/cleanup", authMiddleware.RequireAdmin(h.HandleServerMetricsCleanup)).Methods("POST")

	// Legacy /servers routes (backward compatibility, protected)
	router.HandleFunc("/api/v1/servers/{serverID}/metrics/latest", authMiddleware.RequireAdmin(h.HandleLatestServerMetrics)).Methods("GET")
	router.HandleFunc("/api/v1/servers/{serverID}/metrics/history", authMiddleware.RequireAdmin(h.HandleServerMetricsHistory)).Methods("GET")
	router.HandleFunc("/api/v1/servers/{serverID}/metrics/timeseries/{metricName}", authMiddleware.RequireAdmin(h.HandleServerMetricsTimeSeries)).Methods("GET")
	router.HandleFunc("/api/v1/servers", authMiddleware.RequireAdmin(h.HandleServersList)).Methods("GET")
	router.HandleFunc("/api/v1/servers/metrics/cleanup", authMiddleware.RequireAdmin(h.HandleServerMetricsCleanup)).Methods("POST")

	// Default server endpoints (privycs-server) - backward compatibility (protected)
	router.HandleFunc("/api/v1/server/metrics/latest", authMiddleware.RequireAPIAccess(h.HandleLatestServerMetrics)).Methods("GET")
	router.HandleFunc("/api/v1/server/metrics/history", authMiddleware.RequireAPIAccess(h.HandleServerMetricsHistory)).Methods("GET")
	router.HandleFunc("/api/v1/server/metrics/timeseries/{metricName}", authMiddleware.RequireAPIAccess(h.HandleServerMetricsTimeSeries)).Methods("GET")

	// Primary /site endpoint (protected)
	router.HandleFunc("/api/v1/site/metrics/latest", authMiddleware.RequireAPIAccess(h.HandleLatestServerMetrics)).Methods("GET")
	router.HandleFunc("/api/v1/site/metrics/history", authMiddleware.RequireAPIAccess(h.HandleServerMetricsHistory)).Methods("GET")
	router.HandleFunc("/api/v1/site/metrics/timeseries/{metricName}", authMiddleware.RequireAPIAccess(h.HandleServerMetricsTimeSeries)).Methods("GET")
}
