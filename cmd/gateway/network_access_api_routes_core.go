package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// NetworkAccessAPIHandler handles HTTP API requests for network access management
type NetworkAccessAPIHandler struct {
	repo       *NetworkAccessRepository
	groupsRepo *UserGroupsRepository
	peersRepo  *repository.VPNPeersRepository
	gateway    *Gateway // for triggering network access sync to agents
}

// NewNetworkAccessAPIHandler creates a new network access API handler
func NewNetworkAccessAPIHandler(repo *NetworkAccessRepository, groupsRepo *UserGroupsRepository, peersRepo *repository.VPNPeersRepository) *NetworkAccessAPIHandler {
	return &NetworkAccessAPIHandler{
		repo:       repo,
		groupsRepo: groupsRepo,
		peersRepo:  peersRepo,
	}
}

// SetGateway sets the gateway reference for sync triggers
func (h *NetworkAccessAPIHandler) SetGateway(g *Gateway) {
	h.gateway = g
}

// triggerAccessSync triggers a network access sync to all agents and rebuilds
// NGINX access control directives if gateway is set.
func (h *NetworkAccessAPIHandler) triggerAccessSync() {
	if h.gateway != nil {
		go h.gateway.syncNetworkAccessToAllAgents()
		go h.gateway.rebuildWebPKINginx()
	}
}

// RegisterNetworkAccessRoutes registers all network access API routes
func (h *NetworkAccessAPIHandler) RegisterNetworkAccessRoutes(router *mux.Router) {
	// User network access routes
	router.HandleFunc("/api/v1/users/{user_id}/network-access", h.GrantUserNetworkAccess).Methods("POST")
	router.HandleFunc("/api/v1/users/{user_id}/network-access", h.ListUserNetworkAccess).Methods("GET")
	router.HandleFunc("/api/v1/users/{user_id}/network-access/{network_id}", h.RevokeUserNetworkAccess).Methods("DELETE")
	router.HandleFunc("/api/v1/users/{user_id}/network-access/{network_id}", h.CheckUserNetworkAccess).Methods("GET")
	router.HandleFunc("/api/v1/users/{user_id}/network-access/combined", h.GetUserCombinedAccess).Methods("GET")

	// Network users routes
	router.HandleFunc("/api/v1/networks/{network_id}/users", h.ListNetworkUsers).Methods("GET")

	// Bulk operations
	router.HandleFunc("/api/v1/network-access/bulk-grant", h.BulkGrantNetworkAccess).Methods("POST")
	router.HandleFunc("/api/v1/network-access/expiring", h.ListExpiringAccess).Methods("GET")

	// List all network access grants (for Network Access Matrix view)
	router.HandleFunc("/api/v1/network-access", h.ListAllNetworkAccess).Methods("GET")

	// Manual sync trigger
	router.HandleFunc("/api/v1/network-access/sync", h.TriggerSyncAll).Methods("POST")

	// Register other route modules
	h.RegisterUserGroupsRoutes(router)
	h.RegisterVPNPeersRoutes(router)
	h.RegisterAccessControlRoutes(router) // NEW: Unified access control matrix routes
}

// GrantUserNetworkAccessRequest represents the request body for granting access
type GrantUserNetworkAccessRequest struct {
	NetworkID        string     `json:"network_id"`
	AccessType       string     `json:"access_type"`
	AllowedProtocols []string   `json:"allowed_protocols,omitempty"`
	AllowedPorts     []int      `json:"allowed_ports,omitempty"`
	DeniedPorts      []int      `json:"denied_ports,omitempty"`
	Priority         int        `json:"priority,omitempty"`
	StartsAt         *time.Time `json:"starts_at,omitempty"`
	ExpiresAt        *time.Time `json:"expires_at,omitempty"`
}

// GrantUserNetworkAccess grants network access to a user
func (h *NetworkAccessAPIHandler) GrantUserNetworkAccess(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]

	var req GrantUserNetworkAccessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Validate required fields
	if req.NetworkID == "" {
		respondWithError(w, http.StatusBadRequest, "network_id is required", nil)
		return
	}

	if req.AccessType == "" {
		respondWithError(w, http.StatusBadRequest, "access_type is required", nil)
		return
	}

	// Get authenticated user from context (set by auth middleware)
	authenticatedUserID := r.Context().Value(ctxKeyUserID)
	var createdBy *string
	if authenticatedUserID != nil {
		userIDStr := authenticatedUserID.(string)
		createdBy = &userIDStr
	}

	// Handle "all" networks - grant access to all active networks
	if req.NetworkID == "all" {
		networks, err := h.repo.ListNetworks(r.Context())
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to retrieve networks", err)
			return
		}

		var grantedAccess []interface{}
		var failedGrants []string

		for _, network := range networks {
			networkID, ok := network["id"].(string)
			if !ok {
				continue
			}

			grantReq := &GrantNetworkAccessRequest{
				UserID:           userID,
				NetworkID:        networkID,
				AccessType:       req.AccessType,
				AllowedProtocols: req.AllowedProtocols,
				AllowedPorts:     req.AllowedPorts,
				DeniedPorts:      req.DeniedPorts,
				Priority:         req.Priority,
				StartsAt:         req.StartsAt,
				ExpiresAt:        req.ExpiresAt,
				CreatedBy:        createdBy,
			}

			access, err := h.repo.GrantNetworkAccess(r.Context(), grantReq)
			if err != nil {
				failedGrants = append(failedGrants, networkID)
				continue
			}
			grantedAccess = append(grantedAccess, access)
		}

		message := fmt.Sprintf("Granted access to %d networks", len(grantedAccess))
		if len(failedGrants) > 0 {
			message += fmt.Sprintf(" (%d failed)", len(failedGrants))
		}

		respondWithJSON(w, http.StatusOK, map[string]interface{}{
			"success":       true,
			"message":       message,
			"granted_count": len(grantedAccess),
			"failed_count":  len(failedGrants),
			"data":          grantedAccess,
		})
		return
	}

	// Single network grant
	grantReq := &GrantNetworkAccessRequest{
		UserID:           userID,
		NetworkID:        req.NetworkID,
		AccessType:       req.AccessType,
		AllowedProtocols: req.AllowedProtocols,
		AllowedPorts:     req.AllowedPorts,
		DeniedPorts:      req.DeniedPorts,
		Priority:         req.Priority,
		StartsAt:         req.StartsAt,
		ExpiresAt:        req.ExpiresAt,
		CreatedBy:        createdBy,
	}

	access, err := h.repo.GrantNetworkAccess(r.Context(), grantReq)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to grant network access", err)
		return
	}

	// Trigger network access enforcement sync
	h.triggerAccessSync()

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Network access granted successfully",
		"data":    access,
	})
}

// ListUserNetworkAccess lists all network access grants for a user
func (h *NetworkAccessAPIHandler) ListUserNetworkAccess(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]

	accessList, err := h.repo.ListUserNetworkAccess(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list user network access", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    accessList,
		"count":   len(accessList),
	})
}

// RevokeUserNetworkAccess revokes network access for a user
func (h *NetworkAccessAPIHandler) RevokeUserNetworkAccess(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]
	networkID := vars["network_id"]

	err := h.repo.RevokeNetworkAccess(r.Context(), userID, networkID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to revoke network access", err)
		return
	}

	// Trigger network access enforcement sync
	h.triggerAccessSync()

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Network access revoked successfully",
	})
}

// CheckUserNetworkAccess checks if a user has access to a network
func (h *NetworkAccessAPIHandler) CheckUserNetworkAccess(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]
	networkID := vars["network_id"]

	hasAccess, access, err := h.repo.CheckUserCanAccessNetwork(r.Context(), userID, networkID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to check network access", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"has_access": hasAccess,
		"data":       access,
	})
}

// GetUserCombinedAccess gets combined access (direct + group-based) for a user
func (h *NetworkAccessAPIHandler) GetUserCombinedAccess(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]

	accessList, err := h.groupsRepo.GetUserCombinedNetworkAccess(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get combined network access", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    accessList,
		"count":   len(accessList),
	})
}

// ListNetworkUsers lists all users with access to a network
func (h *NetworkAccessAPIHandler) ListNetworkUsers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	networkID := vars["network_id"]

	userList, err := h.repo.ListNetworkUsers(r.Context(), networkID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list network users", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    userList,
		"count":   len(userList),
	})
}

// BulkGrantNetworkAccessRequest represents the request for bulk granting access
type BulkGrantNetworkAccessRequest struct {
	UserIDs    []string `json:"user_ids"`
	NetworkID  string   `json:"network_id"`
	AccessType string   `json:"access_type"`
}

// BulkGrantNetworkAccess grants network access to multiple users
func (h *NetworkAccessAPIHandler) BulkGrantNetworkAccess(w http.ResponseWriter, r *http.Request) {
	var req BulkGrantNetworkAccessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Validate
	if len(req.UserIDs) == 0 {
		respondWithError(w, http.StatusBadRequest, "user_ids is required and must not be empty", nil)
		return
	}

	if req.NetworkID == "" {
		respondWithError(w, http.StatusBadRequest, "network_id is required", nil)
		return
	}

	if req.AccessType == "" {
		respondWithError(w, http.StatusBadRequest, "access_type is required", nil)
		return
	}

	// Get authenticated user
	authenticatedUserID := r.Context().Value(ctxKeyUserID)
	var createdBy *string
	if authenticatedUserID != nil {
		userIDStr := authenticatedUserID.(string)
		createdBy = &userIDStr
	}

	err := h.repo.BulkGrantAccess(r.Context(), req.UserIDs, req.NetworkID, req.AccessType, createdBy)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to bulk grant access", err)
		return
	}

	// Trigger network access enforcement sync
	h.triggerAccessSync()

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Network access granted to all users successfully",
		"count":   len(req.UserIDs),
	})
}

// ListExpiringAccess lists access grants expiring soon
func (h *NetworkAccessAPIHandler) ListExpiringAccess(w http.ResponseWriter, r *http.Request) {
	expiredList, err := h.repo.FindExpiredAccessGrants(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list expiring access", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    expiredList,
		"count":   len(expiredList),
	})
}

// Helper functions for HTTP responses

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		logger.Warning("Failed to encode JSON response: %v", err)
	}
}

func respondWithError(w http.ResponseWriter, code int, message string, err error) {
	errorResponse := map[string]interface{}{
		"success": false,
		"message": message,
	}

	if err != nil {
		errorResponse["error"] = err.Error()
	}

	respondWithJSON(w, code, errorResponse)
}

// ListAllNetworkAccess lists all network access grants across all users
// TriggerSyncAll manually triggers a network access sync to all connected agents
func (h *NetworkAccessAPIHandler) TriggerSyncAll(w http.ResponseWriter, r *http.Request) {
	h.triggerAccessSync()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Network access sync triggered",
	})
}

func (h *NetworkAccessAPIHandler) ListAllNetworkAccess(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get user access grants
	userGrants, err := h.repo.ListAllNetworkAccess(ctx)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list user network access grants", err)
		return
	}

	// Get all group access grants
	groupGrants, err := h.groupsRepo.ListAllGroupNetworkAccess(ctx)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list group network access grants", err)
		return
	}

	// Convert group grants to a format compatible with user grants for frontend display
	var allGrants []interface{}

	// Add user grants
	for _, grant := range userGrants {
		grantMap := map[string]interface{}{
			"id":           grant.ID,
			"user_id":      grant.UserID,
			"network_id":   grant.NetworkID,
			"access_type":  grant.AccessType,
			"is_active":    grant.IsActive,
			"priority":     grant.Priority,
			"created_at":   grant.CreatedAt,
			"updated_at":   grant.UpdatedAt,
			"user_email":   grant.UserEmail,
			"network_name": grant.NetworkName,
			"network_cidr": grant.NetworkCIDR,
			"grant_source": "user",
			"expires_at":   grant.ExpiresAt,
		}
		allGrants = append(allGrants, grantMap)
	}

	// Add group grants (expanded per group member)
	for _, groupGrant := range groupGrants {
		grantMap := map[string]interface{}{
			"id":           groupGrant.ID,
			"group_id":     groupGrant.UserGroupID,
			"network_id":   groupGrant.NetworkID,
			"access_type":  groupGrant.AccessType,
			"is_active":    groupGrant.IsActive,
			"priority":     groupGrant.Priority,
			"created_at":   groupGrant.CreatedAt,
			"updated_at":   groupGrant.UpdatedAt,
			"group_name":   groupGrant.GroupName,
			"network_name": groupGrant.NetworkName,
			"network_cidr": groupGrant.NetworkCIDR,
			"grant_source": "group",
			"expires_at":   groupGrant.ExpiresAt,
		}
		allGrants = append(allGrants, grantMap)
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":       true,
		"access_grants": allGrants,
		"user_count":    len(userGrants),
		"group_count":   len(groupGrants),
		"total_count":   len(allGrants),
	})
}

// ListNetworks returns all available networks for access control
func (h *NetworkAccessAPIHandler) ListNetworks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get networks from repository
	networks, err := h.repo.ListNetworks(ctx)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve networks", err)
		return
	}

	// Handle empty result
	if networks == nil {
		networks = []map[string]interface{}{}
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"networks": networks,
		"count":    len(networks),
	})
}

// Note: AuthMiddleware and AdminMiddleware are already defined in auth_middleware.go
// They are used by the routes registered in RegisterNetworkAccessRoutes()
