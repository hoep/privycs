package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// ACCESS CONTROL MATRIX API ROUTES
// ============================================================================
// Unified API for Network Groups and Access Control Matrix management

// ============================================================================
// NETWORK GROUPS API HANDLERS
// ============================================================================

// CreateNetworkGroupRequest represents request body for creating network group
type CreateNetworkGroupRequest struct {
	GroupName   string `json:"group_name"`
	Description string `json:"description,omitempty"`
	Color       string `json:"color,omitempty"`
	Icon        string `json:"icon,omitempty"`
}

// CreateNetworkGroup creates a new network group
func (h *NetworkAccessAPIHandler) CreateNetworkGroup(w http.ResponseWriter, r *http.Request) {
	var req CreateNetworkGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.GroupName == "" {
		respondWithError(w, http.StatusBadRequest, "group_name is required", nil)
		return
	}

	// Get authenticated user
	createdBy := uuidAttributionUserID(r)

	// Use AccessControlRepository
	accessControlRepo := NewAccessControlRepository(h.repo.db)
	group, err := accessControlRepo.CreateNetworkGroup(r.Context(), req.GroupName, req.Description, req.Color, req.Icon, createdBy)
	if err != nil {
		if errors.Is(err, ErrDuplicateNetworkGroup) {
			respondWithError(w, http.StatusConflict, "A network group with this name already exists", err)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to create network group", err)
		return
	}

	respondWithJSON(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"message": "Network group created successfully",
		"data":    group,
	})
}

// ListNetworkGroups returns all network groups
func (h *NetworkAccessAPIHandler) ListNetworkGroups(w http.ResponseWriter, r *http.Request) {
	accessControlRepo := NewAccessControlRepository(h.repo.db)
	groups, err := accessControlRepo.ListNetworkGroups(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list network groups", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    groups,
		"count":   len(groups),
	})
}

// GetNetworkGroup returns a single network group by ID
func (h *NetworkAccessAPIHandler) GetNetworkGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID := vars["group_id"]

	accessControlRepo := NewAccessControlRepository(h.repo.db)
	groups, err := accessControlRepo.ListNetworkGroups(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get network group", err)
		return
	}

	// Find group by ID
	for _, group := range groups {
		if group.ID == groupID {
			respondWithJSON(w, http.StatusOK, map[string]interface{}{
				"success": true,
				"data":    group,
			})
			return
		}
	}

	respondWithError(w, http.StatusNotFound, "Network group not found", nil)
}

// UpdateNetworkGroup updates a network group
func (h *NetworkAccessAPIHandler) UpdateNetworkGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID := vars["group_id"]

	var req CreateNetworkGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.GroupName == "" {
		respondWithError(w, http.StatusBadRequest, "group_name is required", nil)
		return
	}

	// Get authenticated user
	updatedBy := uuidAttributionUserID(r)

	accessControlRepo := NewAccessControlRepository(h.repo.db)
	group, err := accessControlRepo.UpdateNetworkGroup(r.Context(), groupID, req.GroupName, req.Description, req.Color, req.Icon, updatedBy)
	if err != nil {
		respondRoutingFailure(w, "save the network group", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Network group updated successfully",
		"data":    group,
	})
}

// DeleteNetworkGroup deletes a network group
func (h *NetworkAccessAPIHandler) DeleteNetworkGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID := vars["group_id"]

	accessControlRepo := NewAccessControlRepository(h.repo.db)
	err := accessControlRepo.DeleteNetworkGroup(r.Context(), groupID)
	if err != nil {
		if errors.Is(err, ErrNetworkGroupInUse) {
			respondWithError(w, http.StatusConflict, "Could not delete the group, "+strings.TrimPrefix(err.Error(), "the network group is ")+". Remove them first", nil)
			return
		}
		respondRoutingFailure(w, "delete the network group", err)
		return
	}

	// Trigger network access enforcement sync (group deletion may cascade-remove grants)
	h.triggerAccessSync()

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Network group deleted successfully",
	})
}

// AddNetworkToGroupRequest represents request body for adding network to group
type AddNetworkToGroupRequest struct {
	NetworkID string `json:"network_id"`
}

// AddNetworkToGroup adds a network to a network group
func (h *NetworkAccessAPIHandler) AddNetworkToGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID := vars["group_id"]

	var req AddNetworkToGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.NetworkID == "" {
		respondWithError(w, http.StatusBadRequest, "network_id is required", nil)
		return
	}

	// Get authenticated user
	createdBy := uuidAttributionUserID(r)

	accessControlRepo := NewAccessControlRepository(h.repo.db)
	err := accessControlRepo.AddNetworkToGroup(r.Context(), groupID, req.NetworkID, createdBy)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to add network to group", err)
		return
	}

	// Trigger network access enforcement sync (new network in group expands group-level grants)
	h.triggerAccessSync()

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Network added to group successfully",
	})
}

// RemoveNetworkFromGroup removes a network from a network group
func (h *NetworkAccessAPIHandler) RemoveNetworkFromGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID := vars["group_id"]
	networkID := vars["network_id"]

	accessControlRepo := NewAccessControlRepository(h.repo.db)
	err := accessControlRepo.RemoveNetworkFromGroup(r.Context(), groupID, networkID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to remove network from group", err)
		return
	}

	// Trigger network access enforcement sync (removed network shrinks group-level grants)
	h.triggerAccessSync()

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Network removed from group successfully",
	})
}

// GetNetworkGroupMembers returns all networks in a network group
func (h *NetworkAccessAPIHandler) GetNetworkGroupMembers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID := vars["group_id"]

	accessControlRepo := NewAccessControlRepository(h.repo.db)
	networks, err := accessControlRepo.GetNetworkGroupMembers(r.Context(), groupID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get network group members", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    networks,
		"count":   len(networks),
	})
}

// ============================================================================
// ACCESS CONTROL MATRIX API HANDLERS
// ============================================================================

// GrantAccessFromMatrixRequest represents request body for granting access
type GrantAccessFromMatrixRequest struct {
	// Subject (exactly one must be set)
	UserID            *string `json:"user_id,omitempty"`
	UserGroupID       *string `json:"user_group_id,omitempty"`
	AppliesToAllUsers bool    `json:"applies_to_all_users,omitempty"`

	// Object (exactly one must be set)
	NetworkID            *string `json:"network_id,omitempty"`
	NetworkGroupID       *string `json:"network_group_id,omitempty"`
	AppliesToAllNetworks bool    `json:"applies_to_all_networks,omitempty"`

	// Access Details
	AccessType       string     `json:"access_type"` // 'full', 'restricted', 'deny'
	AllowedProtocols []string   `json:"allowed_protocols,omitempty"`
	AllowedPorts     []int      `json:"allowed_ports,omitempty"`
	DeniedPorts      []int      `json:"denied_ports,omitempty"`
	Priority         int        `json:"priority,omitempty"`
	StartsAt         *time.Time `json:"starts_at,omitempty"`
	ExpiresAt        *time.Time `json:"expires_at,omitempty"`
}

// grantAccessTypes are the access types a grant may have: what the console
// offers and the agents enforce (restricted: only the listed ports).
var grantAccessTypes = map[string]bool{
	"full": true, "restricted": true, "deny": true,
	"ssh_only": true, "web_only": true, "rdp_only": true, "custom": true,
}

// normalizeAndValidate treats empty IDs from the form as not set and checks
// what the database would otherwise reject with a constraint error: a known
// access type, exactly one subject (user, user group or all users) and
// exactly one target (network, network group or all networks). It returns
// the message for a 400, or "" when the request is valid.
func (req *GrantAccessFromMatrixRequest) normalizeAndValidate() string {
	for _, p := range []**string{&req.UserID, &req.UserGroupID, &req.NetworkID, &req.NetworkGroupID} {
		if *p != nil && strings.TrimSpace(**p) == "" {
			*p = nil
		}
	}
	if !grantAccessTypes[req.AccessType] {
		return fmt.Sprintf("unknown access type %q", req.AccessType)
	}
	count := func(a, b *string, all bool) int {
		n := 0
		for _, set := range []bool{a != nil, b != nil, all} {
			if set {
				n++
			}
		}
		return n
	}
	if count(req.UserID, req.UserGroupID, req.AppliesToAllUsers) != 1 {
		return "choose exactly one of: a user, a user group, or all users"
	}
	if count(req.NetworkID, req.NetworkGroupID, req.AppliesToAllNetworks) != 1 {
		return "choose exactly one of: a network, a network group, or all networks"
	}
	// The agents open the whole network for a custom grant without a list
	// and nothing for a restricted one: either way not what was asked for.
	if (req.AccessType == "custom" || req.AccessType == "restricted") &&
		len(req.AllowedPorts) == 0 && len(req.AllowedProtocols) == 0 {
		return fmt.Sprintf("access type %q needs allowed_ports or allowed_protocols", req.AccessType)
	}
	// denied_ports was stored but no agent enforces it; refuse it rather than
	// pretend.
	if len(req.DeniedPorts) > 0 {
		return "denied_ports is not supported; grant only the allowed ports instead"
	}
	return ""
}

// GrantAccessFromMatrix grants access using the unified access control matrix
func (h *NetworkAccessAPIHandler) GrantAccessFromMatrix(w http.ResponseWriter, r *http.Request) {
	var req GrantAccessFromMatrixRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	if msg := req.normalizeAndValidate(); msg != "" {
		respondWithError(w, http.StatusBadRequest, msg, nil)
		return
	}

	// Get authenticated user
	createdBy := uuidAttributionUserID(r)

	accessControlRepo := NewAccessControlRepository(h.repo.db)
	grant, err := accessControlRepo.GrantAccess(r.Context(), &GrantAccessRequest{
		UserID:               req.UserID,
		UserGroupID:          req.UserGroupID,
		AppliesToAllUsers:    req.AppliesToAllUsers,
		NetworkID:            req.NetworkID,
		NetworkGroupID:       req.NetworkGroupID,
		AppliesToAllNetworks: req.AppliesToAllNetworks,
		AccessType:           req.AccessType,
		AllowedProtocols:     req.AllowedProtocols,
		AllowedPorts:         req.AllowedPorts,
		DeniedPorts:          req.DeniedPorts,
		Priority:             req.Priority,
		StartsAt:             req.StartsAt,
		ExpiresAt:            req.ExpiresAt,
		CreatedBy:            createdBy,
	})
	if err != nil {
		logger.Error("Failed to grant access: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to grant access", nil)
		return
	}

	recordAccessChange(h.repo.db, r, "access_grant_created", "access_grant", grant.ID, req.AccessType, map[string]interface{}{
		"user_id": req.UserID, "user_group_id": req.UserGroupID, "all_users": req.AppliesToAllUsers,
		"network_id": req.NetworkID, "network_group_id": req.NetworkGroupID, "all_networks": req.AppliesToAllNetworks,
		"access_type": req.AccessType, "allowed_ports": req.AllowedPorts, "allowed_protocols": req.AllowedProtocols,
		"starts_at": req.StartsAt, "expires_at": req.ExpiresAt,
	})

	// Trigger network access enforcement sync
	h.triggerAccessSync()

	respondWithJSON(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"message": "Access granted successfully",
		"data":    grant,
	})
}

// ListAllAccessFromMatrix returns all access grants from the unified matrix
func (h *NetworkAccessAPIHandler) ListAllAccessFromMatrix(w http.ResponseWriter, r *http.Request) {
	accessControlRepo := NewAccessControlRepository(h.repo.db)
	grants, err := accessControlRepo.ListAllAccessGrants(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list access grants", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    grants,
		"count":   len(grants),
	})
}

// RevokeAccessFromMatrix revokes an access grant
func (h *NetworkAccessAPIHandler) RevokeAccessFromMatrix(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	grantID := vars["grant_id"]

	accessControlRepo := NewAccessControlRepository(h.repo.db)
	err := accessControlRepo.RevokeAccess(r.Context(), grantID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to revoke access", err)
		return
	}
	// The grant row is deleted, so this record is the only trace of it.
	recordAccessChange(h.repo.db, r, "access_grant_revoked", "access_grant", grantID, "", nil)

	// Trigger network access enforcement sync
	h.triggerAccessSync()

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Access revoked successfully",
	})
}

// ResolveUserAccess resolves all access rules for a user+network combination
func (h *NetworkAccessAPIHandler) ResolveUserAccess(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]
	networkID := vars["network_id"]

	accessControlRepo := NewAccessControlRepository(h.repo.db)
	accesses, err := accessControlRepo.ResolveUserAccess(r.Context(), userID, networkID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to resolve user access", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    accesses,
		"count":   len(accesses),
	})
}

// CheckUserAccess checks if a user can access a network (boolean result)
func (h *NetworkAccessAPIHandler) CheckUserAccess(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["user_id"]
	networkID := vars["network_id"]

	accessControlRepo := NewAccessControlRepository(h.repo.db)
	canAccess, err := accessControlRepo.CanUserAccessNetwork(r.Context(), userID, networkID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to check user access", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"can_access": canAccess,
		"user_id":    userID,
		"network_id": networkID,
	})
}
