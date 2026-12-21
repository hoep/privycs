package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// ============================================================================
// UNIFIED VPN EXIT POINT HANDLERS - HTTP handlers for overlay exit operations
// ============================================================================
// Reference: Unified_Architecture.md, Migration 070
// Compliance: CLAUDE.md - Proper error handling, parameterized queries
// Architecture: Gateway handles HTTP, queries unified_provider_exits view
// ============================================================================

// HandleListUnifiedExitPoints handles GET /api/v1/vpn/exits
// Returns all overlay exit points across WireGuard and OpenVPN protocols.
func (g *Gateway) HandleListUnifiedExitPoints(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters into filter
	filter := UnifiedExitPointFilter{
		Page:     1,
		PageSize: 20,
	}

	if protocol := r.URL.Query().Get("protocol"); protocol != "" {
		filter.Protocol = &protocol
	}
	if interfaceID := r.URL.Query().Get("interface_id"); interfaceID != "" {
		if id, err := strconv.Atoi(interfaceID); err == nil {
			filter.InterfaceID = &id
		}
	}
	if healthStatus := r.URL.Query().Get("health_status"); healthStatus != "" {
		filter.HealthStatus = &healthStatus
	}
	if countryCode := r.URL.Query().Get("country_code"); countryCode != "" {
		filter.CountryCode = &countryCode
	}
	if search := r.URL.Query().Get("search"); search != "" {
		filter.Search = &search
	}
	if page := r.URL.Query().Get("page"); page != "" {
		if p, err := strconv.Atoi(page); err == nil && p > 0 {
			filter.Page = p
		}
	}
	if pageSize := r.URL.Query().Get("page_size"); pageSize != "" {
		if ps, err := strconv.Atoi(pageSize); err == nil && ps > 0 {
			// Cap at 2000: the exits page loads every exit once and pages in
			// the browser; at 500 the rest silently did not show.
			if ps > 2000 {
				ps = 2000
			}
			filter.PageSize = ps
		}
	}

	// Query repository
	result, err := g.unifiedVPNRepo.ListExitPoints(ctx, filter)
	if err != nil {
		logger.Error("HandleListUnifiedExitPoints: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to list exit points", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		logger.Error("HandleListUnifiedExitPoints encode: %v", err)
	}
}

// HandleGetUnifiedExitPoint handles GET /api/v1/vpn/exits/{protocol}/{id}
func (g *Gateway) HandleGetUnifiedExitPoint(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	idStr := vars["id"]
	if protocol == "" || idStr == "" {
		respondWithError(w, http.StatusBadRequest, "protocol and id are required", nil)
		return
	}

	// Validate protocol
	if protocol != "wireguard" && protocol != "openvpn" && protocol != "ipsec" {
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
		return
	}

	exitPoint, err := g.unifiedVPNRepo.GetExitPoint(ctx, protocol, idStr)
	if err != nil {
		logger.Error("HandleGetUnifiedExitPoint: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get exit point", nil)
		return
	}

	if exitPoint == nil {
		respondWithError(w, http.StatusNotFound, "exit point not found", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(exitPoint); err != nil {
		logger.Error("HandleGetUnifiedExitPoint encode: %v", err)
	}
}

// HandleGetExitPointStats handles GET /api/v1/vpn/exits/stats
func (g *Gateway) HandleGetExitPointStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	stats, err := g.unifiedVPNRepo.GetExitPointStats(ctx)
	if err != nil {
		logger.Error("HandleGetExitPointStats: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get exit point stats", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(stats); err != nil {
		logger.Error("HandleGetExitPointStats encode: %v", err)
	}
}

// HandleGetInterfaceExitPoints handles GET /api/v1/vpn/interfaces/{protocol}/{id}/exits
// Returns all exit points assigned to a specific provider interface.
func (g *Gateway) HandleGetInterfaceExitPoints(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	idStr := vars["id"]
	if protocol == "" || idStr == "" {
		respondWithError(w, http.StatusBadRequest, "protocol and id are required", nil)
		return
	}

	interfaceID, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid interface ID", nil)
		return
	}

	// Validate protocol
	if protocol != "wireguard" && protocol != "openvpn" && protocol != "ipsec" {
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
		return
	}

	// First verify the interface exists and is a provider interface
	iface, err := g.unifiedVPNRepo.GetInterface(ctx, protocol, interfaceID)
	if err != nil {
		logger.Error("HandleGetInterfaceExitPoints get interface: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get interface", nil)
		return
	}
	if iface == nil {
		respondWithError(w, http.StatusNotFound, "interface not found", nil)
		return
	}

	// Get exit points for this interface
	exits, err := g.unifiedVPNRepo.GetInterfaceExitPoints(ctx, protocol, interfaceID)
	if err != nil {
		logger.Error("HandleGetInterfaceExitPoints: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get exit points", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"exits": exits,
		"total": len(exits),
	}); err != nil {
		logger.Error("HandleGetInterfaceExitPoints encode: %v", err)
	}
}
