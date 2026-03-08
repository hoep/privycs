package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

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
			// Cap at maximum of 500 for exit points (larger dataset)
			if ps > 500 {
				ps = 500
			}
			filter.PageSize = ps
		}
	}

	// Query repository
	result, err := g.unifiedVPNRepo.ListExitPoints(ctx, filter)
	if err != nil {
		log.Printf("[ERROR] HandleListUnifiedExitPoints: %v", err)
		http.Error(w, "failed to list exit points", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Printf("[ERROR] HandleListUnifiedExitPoints encode: %v", err)
	}
}

// HandleGetUnifiedExitPoint handles GET /api/v1/vpn/exits/{protocol}/{id}
func (g *Gateway) HandleGetUnifiedExitPoint(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	idStr := vars["id"]
	if protocol == "" || idStr == "" {
		http.Error(w, "protocol and id are required", http.StatusBadRequest)
		return
	}

	// Validate protocol
	if protocol != "wireguard" && protocol != "openvpn" && protocol != "ipsec" {
		http.Error(w, "unsupported protocol", http.StatusBadRequest)
		return
	}

	exitPoint, err := g.unifiedVPNRepo.GetExitPoint(ctx, protocol, idStr)
	if err != nil {
		log.Printf("[ERROR] HandleGetUnifiedExitPoint: %v", err)
		http.Error(w, "failed to get exit point", http.StatusInternalServerError)
		return
	}

	if exitPoint == nil {
		http.Error(w, "exit point not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(exitPoint); err != nil {
		log.Printf("[ERROR] HandleGetUnifiedExitPoint encode: %v", err)
	}
}

// HandleGetExitPointStats handles GET /api/v1/vpn/exits/stats
func (g *Gateway) HandleGetExitPointStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	stats, err := g.unifiedVPNRepo.GetExitPointStats(ctx)
	if err != nil {
		log.Printf("[ERROR] HandleGetExitPointStats: %v", err)
		http.Error(w, "failed to get exit point stats", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(stats); err != nil {
		log.Printf("[ERROR] HandleGetExitPointStats encode: %v", err)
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
		http.Error(w, "protocol and id are required", http.StatusBadRequest)
		return
	}

	interfaceID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid interface ID", http.StatusBadRequest)
		return
	}

	// Validate protocol
	if protocol != "wireguard" && protocol != "openvpn" && protocol != "ipsec" {
		http.Error(w, "unsupported protocol", http.StatusBadRequest)
		return
	}

	// First verify the interface exists and is a provider interface
	iface, err := g.unifiedVPNRepo.GetInterface(ctx, protocol, interfaceID)
	if err != nil {
		log.Printf("[ERROR] HandleGetInterfaceExitPoints get interface: %v", err)
		http.Error(w, "failed to get interface", http.StatusInternalServerError)
		return
	}
	if iface == nil {
		http.Error(w, "interface not found", http.StatusNotFound)
		return
	}

	// Get exit points for this interface
	exits, err := g.unifiedVPNRepo.GetInterfaceExitPoints(ctx, protocol, interfaceID)
	if err != nil {
		log.Printf("[ERROR] HandleGetInterfaceExitPoints: %v", err)
		http.Error(w, "failed to get exit points", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"exits": exits,
		"total": len(exits),
	}); err != nil {
		log.Printf("[ERROR] HandleGetInterfaceExitPoints encode: %v", err)
	}
}
