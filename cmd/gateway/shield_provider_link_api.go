package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// SHIELD-PROVIDER LINK API HANDLERS
// ============================================================================
//
// HTTP REST API for managing Shield-Provider links.
// All endpoints require JWT authentication via RequireAdmin middleware.
//
// Supports all 4 protocol combinations:
// - WireGuard Shield -> WireGuard Provider
// - WireGuard Shield -> OpenVPN Provider
// - OpenVPN Shield -> WireGuard Provider
// - OpenVPN Shield -> OpenVPN Provider
//
// ENDPOINTS:
// POST   /api/v1/overlay/shield-links           - Create link
// GET    /api/v1/overlay/shield-links           - List links
// GET    /api/v1/overlay/available-providers    - List available providers
// POST   /api/v1/overlay/shield-links/{id}/activate    - Activate link
// POST   /api/v1/overlay/shield-links/{id}/deactivate  - Deactivate link
// DELETE /api/v1/overlay/shield-links/{id}      - Delete link
//
// COMPLIANCE: CLAUDE.md
// - All endpoints require authentication via RequireAdmin middleware
// - Parameterized SQL queries only
// - Comprehensive error handling
// - Proper HTTP status codes
// - Max function complexity: <50 lines

// ============================================================================
// REQUEST/RESPONSE TYPES
// ============================================================================

// CreateShieldLinkRequest represents request to create a shield-provider link
type CreateShieldLinkRequest struct {
	ShieldInterfaceID   int    `json:"shield_interface_id"`
	ShieldInterfaceType string `json:"shield_interface_type"` // "wireguard" or "openvpn"
	ProviderType        string `json:"provider_type"`         // "wireguard" or "openvpn"
	ProviderID          int    `json:"provider_id"`           // peer_id (WG) or exit_id (OVPN)
	AutoActivate        bool   `json:"auto_activate"`
}

// ShieldLinkResponse represents a shield-provider link in API responses
type ShieldLinkResponse struct {
	ID                   int        `json:"id"`
	ShieldInterfaceID    int        `json:"shield_interface_id"`
	ShieldInterfaceType  string     `json:"shield_interface_type"`
	ShieldInterfaceName  string     `json:"shield_interface_name"`
	ShieldClientSubnet   string     `json:"shield_client_subnet"`
	ShieldAgentID        string     `json:"shield_agent_id"`
	ProviderType         string     `json:"provider_type"`
	ProviderID           int        `json:"provider_id"`
	ProviderName         string     `json:"provider_name,omitempty"`
	ProviderNamespace    string     `json:"provider_namespace"`
	ProviderTunnelDevice string     `json:"provider_tunnel_device"`
	ProviderAgentID      string     `json:"provider_agent_id"`
	LinkStatus           string     `json:"link_status"`
	RoutingRulesCount    int        `json:"routing_rules_count"`
	NATRulesCount        int        `json:"nat_rules_count"`
	LastError            *string    `json:"last_error,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	ActivatedAt          *time.Time `json:"activated_at,omitempty"`
}

// ProviderInfoResponse represents a provider in API responses
type ProviderInfoResponse struct {
	ProviderType string  `json:"provider_type"`
	ProviderID   int     `json:"provider_id"`
	ProviderName string  `json:"provider_name"`
	Namespace    string  `json:"namespace"`
	TunnelDevice string  `json:"tunnel_device"`
	AgentID      string  `json:"agent_id"`
	CountryCode  *string `json:"country_code,omitempty"`
	City         *string `json:"city,omitempty"`
	LatencyMs    *int    `json:"latency_ms,omitempty"`
	HealthStatus *string `json:"health_status,omitempty"`
	IsActive     bool    `json:"is_active"`
}

// ShieldProviderLinkManager handles shield-provider link operations
type ShieldProviderLinkManager struct {
	getDB   func() *sql.DB
	gateway *Gateway
}

// NewShieldProviderLinkManager creates a new link manager
func NewShieldProviderLinkManager(getDB func() *sql.DB, gateway *Gateway) *ShieldProviderLinkManager {
	return &ShieldProviderLinkManager{
		getDB:   getDB,
		gateway: gateway,
	}
}

// ============================================================================
// API HANDLERS
// ============================================================================

// HandleCreateShieldProviderLink creates a new shield-provider link
// POST /api/v1/overlay/shield-links
func (g *Gateway) HandleCreateShieldProviderLink(w http.ResponseWriter, r *http.Request) {
	var req CreateShieldLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate request
	if err := validateCreateShieldLinkRequest(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	manager := NewShieldProviderLinkManager(g.dbManager.GetDB, g)

	// Get shield interface details
	shieldInfo, err := manager.getShieldInterfaceInfo(ctx, req.ShieldInterfaceID, req.ShieldInterfaceType)
	if err != nil {
		logger.Error("Shield interface not found: %v", err)
		respondWithError(w, http.StatusNotFound, "Shield interface not found", err)
		return
	}

	// Get provider details
	providerInfo, err := manager.getProviderInfo(ctx, req.ProviderType, req.ProviderID)
	if err != nil {
		logger.Error("Provider not found: %v", err)
		respondWithError(w, http.StatusNotFound, "Provider not found", err)
		return
	}

	// Create link in database
	link, err := manager.createLink(ctx, shieldInfo, providerInfo)
	if err != nil {
		logger.Error("Failed to create shield-provider link: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create link", nil)
		return
	}

	// Auto-activate if requested
	if req.AutoActivate {
		go g.activateShieldProviderLinkAsync(link.ID)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"link":   link,
	})
}

// HandleListShieldProviderLinks lists all shield-provider links
// GET /api/v1/overlay/shield-links
func (g *Gateway) HandleListShieldProviderLinks(w http.ResponseWriter, r *http.Request) {
	shieldInterfaceID := r.URL.Query().Get("shield_interface_id")
	shieldType := r.URL.Query().Get("shield_type")
	providerType := r.URL.Query().Get("provider_type")
	status := r.URL.Query().Get("status")
	agentID := r.URL.Query().Get("agent_id")

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// URL params -> repository filter struct. The dynamic-SQL builder
	// (1=1 anchor + optional AND clauses) lives in the repository.
	filter := repository.ShieldLinkListFilter{
		ShieldInterfaceType: shieldType,
		ProviderType:        providerType,
		Status:              status,
		AgentID:             agentID,
	}
	if shieldInterfaceID != "" {
		if id, err := strconv.Atoi(shieldInterfaceID); err == nil {
			filter.ShieldInterfaceID = id
		}
	}

	rows, err := repository.NewShieldProviderLinkSQL(db).ListShieldProviderLinksRows(ctx, filter)
	if err != nil {
		logger.Error("Failed to list shield-provider links: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list links", nil)
		return
	}
	defer rows.Close()

	links := []ShieldLinkResponse{}
	for rows.Next() {
		var link ShieldLinkResponse
		var wgPeerID, ovpnExitID sql.NullInt64
		var lastError sql.NullString
		var activatedAt sql.NullTime

		if err := rows.Scan(
			&link.ID, &link.ShieldInterfaceID, &link.ShieldInterfaceType, &link.ShieldInterfaceName,
			&link.ShieldClientSubnet, &link.ShieldAgentID, &link.ProviderType, &link.ProviderAgentID,
			&wgPeerID, &ovpnExitID, &link.ProviderNamespace,
			&link.ProviderTunnelDevice, &link.LinkStatus, &link.RoutingRulesCount, &link.NATRulesCount,
			&lastError, &link.CreatedAt, &activatedAt,
		); err != nil {
			logger.Warning("Failed to scan link row: %v", err)
			continue
		}

		if wgPeerID.Valid {
			link.ProviderID = int(wgPeerID.Int64)
		} else if ovpnExitID.Valid {
			link.ProviderID = int(ovpnExitID.Int64)
		}
		if lastError.Valid {
			link.LastError = &lastError.String
		}
		if activatedAt.Valid {
			link.ActivatedAt = &activatedAt.Time
		}

		links = append(links, link)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to list shield-provider links: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list links", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"links":  links,
		"count":  len(links),
	})
}

// HandleListAvailableProviders lists available VPN providers for shield linking
// GET /api/v1/overlay/available-providers
func (g *Gateway) HandleListAvailableProviders(w http.ResponseWriter, r *http.Request) {
	providerType := r.URL.Query().Get("type")
	agentID := r.URL.Query().Get("agent_id")

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	rows, err := repository.NewShieldProviderLinkSQL(db).ListAvailableProvidersRows(ctx, repository.AvailableProvidersFilter{
		ProviderType: providerType,
		AgentID:      agentID,
	})
	if err != nil {
		logger.Error("Failed to list available providers: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list providers", nil)
		return
	}
	defer rows.Close()

	providers := []ProviderInfoResponse{}
	for rows.Next() {
		var p ProviderInfoResponse
		var countryCode, city, healthStatus sql.NullString
		var latencyMs sql.NullInt64

		if err := rows.Scan(
			&p.ProviderType, &p.ProviderID, &p.ProviderName, &p.Namespace,
			&p.TunnelDevice, &p.AgentID, &countryCode, &city, &latencyMs,
			&healthStatus, &p.IsActive,
		); err != nil {
			logger.Warning("Failed to scan provider row: %v", err)
			continue
		}

		if countryCode.Valid {
			p.CountryCode = &countryCode.String
		}
		if city.Valid {
			p.City = &city.String
		}
		if latencyMs.Valid {
			ms := int(latencyMs.Int64)
			p.LatencyMs = &ms
		}
		if healthStatus.Valid {
			p.HealthStatus = &healthStatus.String
		}

		providers = append(providers, p)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to list available providers: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list providers", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "success",
		"providers": providers,
		"count":     len(providers),
	})
}

// HandleActivateShieldProviderLink activates a shield-provider link
// POST /api/v1/overlay/shield-links/{id}/activate
func (g *Gateway) HandleActivateShieldProviderLink(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	linkIDStr := vars["id"]

	linkID, err := strconv.Atoi(linkIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid link ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	manager := NewShieldProviderLinkManager(g.dbManager.GetDB, g)

	// Get link details
	link, err := manager.getLinkByID(ctx, linkID)
	if err != nil {
		logger.Error("Link not found: %v", err)
		respondWithError(w, http.StatusNotFound, "Link not found", nil)
		return
	}

	// Check if already active
	if link.LinkStatus == "active" {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status":      "success",
			"message":     "Link already active",
			"link_id":     linkID,
			"link_status": "active",
		})
		return
	}

	// Update status to activating
	if err := manager.updateLinkStatus(ctx, linkID, "activating", ""); err != nil {
		logger.Error("Failed to update link status: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update link status", nil)
		return
	}

	// Send activation command to agent
	go g.activateShieldProviderLinkAsync(linkID)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":      "success",
		"message":     "Link activation initiated",
		"link_id":     linkID,
		"link_status": "activating",
	})
}

// HandleDeactivateShieldProviderLink deactivates a shield-provider link
// POST /api/v1/overlay/shield-links/{id}/deactivate
func (g *Gateway) HandleDeactivateShieldProviderLink(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	linkIDStr := vars["id"]

	linkID, err := strconv.Atoi(linkIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid link ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	manager := NewShieldProviderLinkManager(g.dbManager.GetDB, g)

	// Get link details
	link, err := manager.getLinkByID(ctx, linkID)
	if err != nil {
		logger.Error("Link not found: %v", err)
		respondWithError(w, http.StatusNotFound, "Link not found", nil)
		return
	}

	// Check if already inactive
	if link.LinkStatus == "inactive" || link.LinkStatus == "pending" {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status":      "success",
			"message":     "Link already inactive",
			"link_id":     linkID,
			"link_status": link.LinkStatus,
		})
		return
	}

	// Update status to deactivating
	if err := manager.updateLinkStatus(ctx, linkID, "deactivating", ""); err != nil {
		logger.Error("Failed to update link status: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update link status", nil)
		return
	}

	// Send deactivation command to agent
	go g.deactivateShieldProviderLinkAsync(linkID)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":      "success",
		"message":     "Link deactivation initiated",
		"link_id":     linkID,
		"link_status": "deactivating",
	})
}

// HandleDeleteShieldProviderLink deletes a shield-provider link
// DELETE /api/v1/overlay/shield-links/{id}
func (g *Gateway) HandleDeleteShieldProviderLink(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	linkIDStr := vars["id"]

	linkID, err := strconv.Atoi(linkIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid link ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	manager := NewShieldProviderLinkManager(g.dbManager.GetDB, g)

	// Get link details for cleanup
	link, err := manager.getLinkByID(ctx, linkID)
	if err != nil {
		logger.Error("Link not found: %v", err)
		respondWithError(w, http.StatusNotFound, "Link not found", nil)
		return
	}

	// If link is active, deactivate first
	if link.LinkStatus == "active" {
		// Send deactivation command synchronously
		g.deactivateShieldProviderLinkSync(linkID)
	}

	// Delete from database
	db := g.dbManager.GetDB()
	err = repository.NewShieldProviderLinkSQL(db).DeleteLink(ctx, linkID)
	if err != nil {
		logger.Error("Failed to delete link: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete link", nil)
		return
	}

	logger.Info("Deleted shield-provider link %d", linkID)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Link deleted and routing cleaned up",
	})
}

// RegisterShieldProviderLinkRoutes registers all shield-provider link API routes
func (g *Gateway) RegisterShieldProviderLinkRoutes(router *mux.Router) {
	authMiddleware := NewAuthMiddleware(g)

	// Shield-Provider Link CRUD
	router.HandleFunc("/api/v1/overlay/shield-links",
		authMiddleware.RequireAdmin(g.HandleCreateShieldProviderLink)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/shield-links",
		authMiddleware.RequireAdmin(g.HandleListShieldProviderLinks)).Methods("GET", "OPTIONS")

	// Available providers
	router.HandleFunc("/api/v1/overlay/available-providers",
		authMiddleware.RequireAdmin(g.HandleListAvailableProviders)).Methods("GET", "OPTIONS")

	// Link operations
	router.HandleFunc("/api/v1/overlay/shield-links/{id}/activate",
		authMiddleware.RequireAdmin(g.HandleActivateShieldProviderLink)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/shield-links/{id}/deactivate",
		authMiddleware.RequireAdmin(g.HandleDeactivateShieldProviderLink)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/shield-links/{id}",
		authMiddleware.RequireAdmin(g.HandleDeleteShieldProviderLink)).Methods("DELETE", "OPTIONS")

	logger.Info("Registered Shield-Provider Link API routes (6 endpoints with JWT authentication)")
}
