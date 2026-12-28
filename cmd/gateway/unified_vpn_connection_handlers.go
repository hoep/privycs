package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// NOTE: sendUnifiedVPNCommand helper is defined in unified_vpn_interface_handlers.go

// ============================================================================
// UNIFIED VPN CONNECTION HANDLERS - HTTP handlers for connection operations
// ============================================================================
// Reference: Unified_Architecture.md, Unified_Architecture_TODO.md
// Compliance: CLAUDE.md - Proper error handling, parameterized queries
// Architecture: Gateway handles HTTP, dispatches to protocol-specific logic
// ============================================================================

// HandleListUnifiedConnections handles GET /api/v1/vpn/connections
func (g *Gateway) HandleListUnifiedConnections(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters into filter
	filter := UnifiedConnectionFilter{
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
	if agentID := r.URL.Query().Get("agent_id"); agentID != "" {
		filter.AgentID = &agentID
	}
	if isConnected := r.URL.Query().Get("is_connected"); isConnected != "" {
		connected := isConnected == "true"
		filter.IsConnected = &connected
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
			filter.PageSize = ps
		}
	}

	// Query repository
	result, err := g.unifiedVPNRepo.ListConnections(ctx, filter)
	if err != nil {
		logger.Error("HandleListUnifiedConnections: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to list connections", nil)
		return
	}

	// Enrich overlay_clients connections with MTU fragmentation warnings
	// Enrich overlay_clients connections with MTU fragmentation warnings (all protocols)
	if g.mtuFragHandler != nil {
		for i := range result.Connections {
			conn := &result.Connections[i]
			if conn.InterfaceRole != "overlay_clients" {
				continue
			}
			recommended := services.RecommendedMTUForProtocol(conn.InterfaceRole, conn.Protocol)
			if stats := g.mtuFragHandler.GetFragStats(conn.AgentID); stats != nil {
				// Find fragmentation evidence for this connection's protocol
				var fragEvidence *InterfaceFragStat
				hasEvidence := false

				// Direct match by kernel interface name (WireGuard)
				if ifStat, ok := stats.PerInterface[conn.InterfaceName]; ok {
					if ifStat.TxErrors > 0 || ifStat.TxDropped > 0 {
						fragEvidence = ifStat
						hasEvidence = true
					}
				}
				// OpenVPN: kernel uses tun* but DB uses ovnShield1 etc.
				if !hasEvidence && conn.Protocol == "openvpn" {
					for _, ifStat := range stats.PerInterface {
						if strings.HasPrefix(ifStat.InterfaceName, "tun") && (ifStat.TxErrors > 0 || ifStat.TxDropped > 0) {
							fragEvidence = ifStat
							hasEvidence = true
							break
						}
					}
				}
				// IPSec: xfrm has no kernel interface, use global IPFragFails
				if !hasEvidence && conn.Protocol == "ipsec" && stats.IPFragFails > 0 {
					hasEvidence = true
				}

				if hasEvidence {
					severity := "warning"
					mtu := 1420
					txDropped := int64(0)
					txErrors := int64(0)
					if fragEvidence != nil {
						mtu = fragEvidence.MTU
						txDropped = fragEvidence.TxDropped
						txErrors = fragEvidence.TxErrors
					}
					if mtu > 0 && mtu-recommended > 60 {
						severity = "critical"
					}
					conn.MtuWarning = map[string]interface{}{
						"severity":        severity,
						"interface_mtu":   mtu,
						"recommended_mtu": recommended,
						"tx_dropped":      txDropped,
						"tx_errors":       txErrors,
						"protocol":        conn.Protocol,
					}
				}
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		logger.Error("HandleListUnifiedConnections encode: %v", err)
	}
}

// HandleGetInterfaceConnections handles GET /api/v1/vpn/interfaces/{protocol}/{id}/connections
func (g *Gateway) HandleGetInterfaceConnections(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid interface ID", nil)
		return
	}

	// Validate protocol
	if protocol != "wireguard" && protocol != "openvpn" && protocol != "ipsec" {
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
		return
	}

	// Verify interface exists
	iface, err := g.unifiedVPNRepo.GetInterface(ctx, protocol, id)
	if err != nil {
		logger.Error("HandleGetInterfaceConnections get interface: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get interface", nil)
		return
	}
	if iface == nil {
		respondWithError(w, http.StatusNotFound, "interface not found", nil)
		return
	}

	// Get connections for this interface
	connections, err := g.unifiedVPNRepo.GetInterfaceConnections(ctx, protocol, id)
	if err != nil {
		logger.Error("HandleGetInterfaceConnections: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get connections", nil)
		return
	}
	if protocol == "openvpn" && iface.InterfaceRole == "overlay_providers" {
		exits, err := g.unifiedVPNRepo.GetOpenVPNInterfaceExits(ctx, id)
		if err != nil {
			logger.Error("HandleGetInterfaceConnections exits: %v", err)
			respondWithError(w, http.StatusInternalServerError, "failed to get connections", nil)
			return
		}
		connections = append(connections, exits...)
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"connections": connections,
		"total":       len(connections),
	}); err != nil {
		logger.Error("HandleGetInterfaceConnections encode: %v", err)
	}
}

// HandleGetUnifiedConnection handles GET /api/v1/vpn/connections/{protocol}/{id}
func (g *Gateway) HandleGetUnifiedConnection(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)

	protocol := vars["protocol"]
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid connection ID", nil)
		return
	}

	// Validate protocol
	if protocol != "wireguard" && protocol != "openvpn" && protocol != "ipsec" {
		respondWithError(w, http.StatusBadRequest, "unsupported protocol", nil)
		return
	}

	conn, err := g.unifiedVPNRepo.GetConnection(ctx, protocol, id)
	if err != nil {
		logger.Error("HandleGetUnifiedConnection: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to get connection", nil)
		return
	}

	if conn == nil {
		respondWithError(w, http.StatusNotFound, "connection not found", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(conn); err != nil {
		logger.Error("HandleGetUnifiedConnection encode: %v", err)
	}
}
