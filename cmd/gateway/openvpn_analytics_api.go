package main

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// ============================================================================
// OpenVPN Analytics API Handlers
// ============================================================================

// HandleGetOpenVPNMetrics returns aggregated OpenVPN metrics.
// GET /api/v1/openvpn/metrics
func (g *Gateway) HandleGetOpenVPNMetrics(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	interfaceID := r.URL.Query().Get("interface_id")

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	analyticsRepo := repository.NewOpenVPNAnalyticsRepository(g.dbManager.GetDB())

	var filters *OpenVPNInterfaceListFilters
	if agentID != "" || interfaceID != "" {
		filters = &OpenVPNInterfaceListFilters{}
		if agentID != "" {
			filters.AgentID = &agentID
		}
	}

	interfaces, _, err := interfaceRepo.GetAll(r.Context(), filters)
	if err != nil {
		logger.Error("Failed to get interfaces for metrics: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve metrics", nil)
		return
	}

	type InterfaceMetrics struct {
		InterfaceID    int    `json:"interface_id"`
		InterfaceName  string `json:"interface_name"`
		AgentID        string `json:"agent_id"`
		Status         string `json:"status"`
		TotalClients   int    `json:"total_clients"`
		ActiveClients  int    `json:"active_clients"`
		RevokedClients int    `json:"revoked_clients"`
		TotalBytesIn   int64  `json:"total_bytes_in"`
		TotalBytesOut  int64  `json:"total_bytes_out"`
	}

	var metrics []InterfaceMetrics
	var totalBytesIn, totalBytesOut int64
	var totalClients, totalActive, totalRevoked int

	for _, iface := range interfaces {
		if interfaceID != "" {
			ifaceIDInt, _ := strconv.Atoi(interfaceID)
			if iface.ID != ifaceIDInt {
				continue
			}
		}

		stats, err := analyticsRepo.GetInterfaceStats(r.Context(), iface.ID)
		if err != nil {
			logger.Warning("Failed to get stats for interface %d: %v", iface.ID, err)
			continue
		}

		metrics = append(metrics, InterfaceMetrics{
			InterfaceID:    iface.ID,
			InterfaceName:  iface.InterfaceName,
			AgentID:        iface.AgentID,
			Status:         iface.Status,
			TotalClients:   stats.TotalClients,
			ActiveClients:  stats.ActiveClients,
			RevokedClients: stats.RevokedClients,
			TotalBytesIn:   stats.TotalBytesIn,
			TotalBytesOut:  stats.TotalBytesOut,
		})

		totalBytesIn += stats.TotalBytesIn
		totalBytesOut += stats.TotalBytesOut
		totalClients += stats.TotalClients
		totalActive += stats.ActiveClients
		totalRevoked += stats.RevokedClients
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"interfaces": metrics,
		"summary": map[string]interface{}{
			"total_interfaces":  len(metrics),
			"total_clients":     totalClients,
			"active_clients":    totalActive,
			"revoked_clients":   totalRevoked,
			"total_bytes_in":    totalBytesIn,
			"total_bytes_out":   totalBytesOut,
			"total_bytes_total": totalBytesIn + totalBytesOut,
		},
	})
}

// HandleGetOpenVPNClientStats returns statistics for a specific client.
// GET /api/v1/openvpn/clients/{id}/stats
func (g *Gateway) HandleGetOpenVPNClientStats(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid client ID", nil)
		return
	}

	analyticsRepo := repository.NewOpenVPNAnalyticsRepository(g.dbManager.GetDB())
	stats, err := analyticsRepo.GetClientStats(r.Context(), id)
	if err != nil {
		logger.Error("Failed to get client stats for %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve client statistics", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, stats)
}

// HandleGetOpenVPNInterfaceStats returns detailed statistics for an interface.
// GET /api/v1/openvpn/interfaces/{id}/stats
func (g *Gateway) HandleGetOpenVPNInterfaceStats(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	analyticsRepo := repository.NewOpenVPNAnalyticsRepository(g.dbManager.GetDB())
	stats, err := analyticsRepo.GetInterfaceStats(r.Context(), id)
	if err != nil {
		logger.Error("Failed to get interface stats for %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface statistics", nil)
		return
	}

	limit := 10
	limitStr := r.URL.Query().Get("top_clients_limit")
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	topClients, err := analyticsRepo.GetTopClients(r.Context(), id, limit)
	if err != nil {
		logger.Warning("Failed to get top clients for interface %d: %v", id, err)
		topClients = []repository.OpenVPNClientStats{}
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"interface_stats": stats,
		"top_clients":     topClients,
	})
}

// HandleGetOpenVPNTopClients returns top clients by data usage for an interface.
// GET /api/v1/openvpn/interfaces/{id}/top-clients
func (g *Gateway) HandleGetOpenVPNTopClients(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	limit := 10
	limitStr := r.URL.Query().Get("limit")
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	_, err = interfaceRepo.GetByID(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	analyticsRepo := repository.NewOpenVPNAnalyticsRepository(g.dbManager.GetDB())
	topClients, err := analyticsRepo.GetTopClients(r.Context(), id, limit)
	if err != nil {
		logger.Error("Failed to get top clients for interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve top clients", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"interface_id": id,
		"limit":        limit,
		"clients":      topClients,
		"total":        len(topClients),
	})
}

// HandleGetOpenVPNConnectionHistory returns connection history for an interface.
// GET /api/v1/openvpn/interfaces/{id}/connection-history
func (g *Gateway) HandleGetOpenVPNConnectionHistory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}

	hours := 24
	hoursStr := r.URL.Query().Get("hours")
	if hoursStr != "" {
		if h, err := strconv.Atoi(hoursStr); err == nil && h > 0 && h <= 720 {
			hours = h
		}
	}

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	_, err = interfaceRepo.GetByID(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	analyticsRepo := repository.NewOpenVPNAnalyticsRepository(g.dbManager.GetDB())
	history, err := analyticsRepo.GetConnectionHistory(r.Context(), id, hours)
	if err != nil {
		logger.Error("Failed to get connection history for interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve connection history", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"interface_id": id,
		"hours":        hours,
		"history":      history,
	})
}
