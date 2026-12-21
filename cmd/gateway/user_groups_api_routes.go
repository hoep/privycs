package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// CreateUserGroupRequest represents the request to create a user group
type CreateUserGroupRequest struct {
	GroupName   string `json:"group_name"`
	Description string `json:"description"`
	// IsActive switches the group off without deleting it: its members lose
	// the group's grants until it is switched on again. Omitted = unchanged
	// (on create: active).
	IsActive *bool `json:"is_active,omitempty"`
}

// CreateUserGroup creates a new user group
func (h *NetworkAccessAPIHandler) CreateUserGroup(w http.ResponseWriter, r *http.Request) {
	logger.Info("[DEBUG] CreateUserGroup called")
	var req CreateUserGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("CreateUserGroup: Failed to decode request body: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	logger.Debug("CreateUserGroup: Request data: group_name=%s, description=%s", req.GroupName, req.Description)

	if req.GroupName == "" {
		logger.Info("[ERROR] CreateUserGroup: group_name is empty")
		respondWithError(w, http.StatusBadRequest, "group_name is required", nil)
		return
	}

	createdBy := uuidAttributionUserID(r)

	logger.Debug("CreateUserGroup: Calling repository CreateUserGroup")
	group, err := h.groupsRepo.CreateUserGroup(r.Context(), req.GroupName, req.Description, createdBy)
	if err != nil {
		logger.Error("CreateUserGroup: Repository error: %v", err)
		if strings.Contains(err.Error(), "already exists") {
			respondWithError(w, http.StatusConflict, "A user group with this name already exists", err)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to create user group", err)
		return
	}

	if req.IsActive != nil && !*req.IsActive {
		if err := h.groupsRepo.SetUserGroupActive(r.Context(), group.ID, false, createdBy); err != nil {
			respondWithError(w, http.StatusInternalServerError, "User group created but could not be switched off", err)
			return
		}
		group.IsActive = false
	}

	logger.Debug("CreateUserGroup: Success - created group ID: %s", group.ID)
	recordAccessChange(h.groupsRepo.db, r, "user_group_created", "user_group", group.ID, group.GroupName,
		map[string]interface{}{"description": group.Description, "is_active": group.IsActive})

	respondWithJSON(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"message": "User group created successfully",
		"data":    group,
	})
}

// ListUserGroups lists all user groups
func (h *NetworkAccessAPIHandler) ListUserGroups(w http.ResponseWriter, r *http.Request) {
	activeOnly := r.URL.Query().Get("active_only") == "true"

	groups, err := h.groupsRepo.ListUserGroups(r.Context(), activeOnly)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list user groups", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    groups,
		"count":   len(groups),
	})
}

// GetUserGroup retrieves a user group by ID
func (h *NetworkAccessAPIHandler) GetUserGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID := vars["group_id"]

	group, err := h.groupsRepo.GetUserGroup(r.Context(), groupID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "User group not found", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    group,
	})
}

// UpdateUserGroup updates a user group
func (h *NetworkAccessAPIHandler) UpdateUserGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID := vars["group_id"]

	var req CreateUserGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	updatedBy := uuidAttributionUserID(r)

	group, err := h.groupsRepo.UpdateUserGroup(r.Context(), groupID, req.GroupName, req.Description, updatedBy)
	if err != nil {
		switch {
		case strings.Contains(err.Error(), "not found"):
			respondWithError(w, http.StatusNotFound, "User group not found", nil)
		case strings.Contains(err.Error(), "already exists"):
			respondWithError(w, http.StatusConflict, "A user group with this name already exists", nil)
		default:
			respondWithError(w, http.StatusInternalServerError, "Failed to update user group", err)
		}
		return
	}
	if req.IsActive != nil && *req.IsActive != group.IsActive {
		if err := h.groupsRepo.SetUserGroupActive(r.Context(), groupID, *req.IsActive, updatedBy); err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to switch the user group on or off", err)
			return
		}
		group.IsActive = *req.IsActive
		// The members gain or lose the group's grants on the sites.
		h.triggerAccessSync()
	}

	recordAccessChange(h.groupsRepo.db, r, "user_group_updated", "user_group", groupID, group.GroupName,
		map[string]interface{}{"description": group.Description, "is_active": group.IsActive})

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "User group updated successfully",
		"data":    group,
	})
}

// DeleteUserGroup deletes a user group
func (h *NetworkAccessAPIHandler) DeleteUserGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID := vars["group_id"]

	err := h.groupsRepo.DeleteUserGroup(r.Context(), groupID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete user group", err)
		return
	}
	recordAccessChange(h.groupsRepo.db, r, "user_group_deleted", "user_group", groupID, "", nil)

	// Trigger network access enforcement sync (group deletion removes all member access)
	h.triggerAccessSync()

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "User group deleted successfully",
	})
}

// AddGroupMemberRequest represents the request to add a member to a group
type AddGroupMemberRequest struct {
	UserID string `json:"user_id"`
}

// AddGroupMember adds a user to a group
func (h *NetworkAccessAPIHandler) AddGroupMember(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID := vars["group_id"]

	var req AddGroupMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if req.UserID == "" {
		respondWithError(w, http.StatusBadRequest, "user_id is required", nil)
		return
	}

	addedBy := uuidAttributionUserID(r)

	member, err := h.groupsRepo.AddGroupMember(r.Context(), groupID, req.UserID, addedBy)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to add group member", err)
		return
	}
	recordAccessChange(h.groupsRepo.db, r, "user_group_member_added", "user_group", groupID, req.UserID, nil)

	// Trigger network access enforcement sync (group membership change affects access)
	h.triggerAccessSync()

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Group member added successfully",
		"data":    member,
	})
}

// ListGroupMembers lists all members of a group
func (h *NetworkAccessAPIHandler) ListGroupMembers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID := vars["group_id"]

	members, err := h.groupsRepo.ListGroupMembers(r.Context(), groupID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list group members", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    members,
		"count":   len(members),
	})
}

// RemoveGroupMember removes a user from a group
func (h *NetworkAccessAPIHandler) RemoveGroupMember(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID := vars["group_id"]
	userID := vars["user_id"]

	err := h.groupsRepo.RemoveGroupMember(r.Context(), groupID, userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to remove group member", err)
		return
	}
	recordAccessChange(h.groupsRepo.db, r, "user_group_member_removed", "user_group", groupID, userID, nil)

	// Trigger network access enforcement sync (group membership change affects access)
	h.triggerAccessSync()

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Group member removed successfully",
	})
}

// GrantGroupNetworkAccessRequest represents the request to grant group network access
type GrantGroupNetworkAccessRequest struct {
	NetworkID  string `json:"network_id"`
	AccessType string `json:"access_type"`
}

// GrantGroupNetworkAccess grants network access to a group
func (h *NetworkAccessAPIHandler) GrantGroupNetworkAccess(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID := vars["group_id"]

	var req GrantGroupNetworkAccessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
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
	// This endpoint stores no port or protocol list, and the agents open the
	// whole network for a custom grant without one.
	if !grantAccessTypes[req.AccessType] || req.AccessType == "custom" || req.AccessType == "restricted" {
		respondWithError(w, http.StatusBadRequest,
			"access_type must be full, deny, ssh_only, web_only or rdp_only here; use /api/v1/access-control for port lists", nil)
		return
	}

	createdBy := uuidAttributionUserID(r)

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

			access, err := h.groupsRepo.GrantGroupNetworkAccess(r.Context(), groupID, networkID, req.AccessType, createdBy)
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

		// Trigger network access enforcement sync (bulk grant changes access)
		h.triggerAccessSync()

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
	access, err := h.groupsRepo.GrantGroupNetworkAccess(r.Context(), groupID, req.NetworkID, req.AccessType, createdBy)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to grant group network access", err)
		return
	}

	// Trigger network access enforcement sync
	h.triggerAccessSync()

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Group network access granted successfully",
		"data":    access,
	})
}

// ListGroupNetworkAccess lists all network access grants for a group
func (h *NetworkAccessAPIHandler) ListGroupNetworkAccess(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID := vars["group_id"]

	accessList, err := h.groupsRepo.ListGroupNetworkAccess(r.Context(), groupID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list group network access", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    accessList,
		"count":   len(accessList),
	})
}

// RevokeGroupNetworkAccess revokes network access from a group
func (h *NetworkAccessAPIHandler) RevokeGroupNetworkAccess(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID := vars["group_id"]
	networkID := vars["network_id"]

	err := h.groupsRepo.RevokeGroupNetworkAccess(r.Context(), groupID, networkID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to revoke group network access", err)
		return
	}

	// Trigger network access enforcement sync
	h.triggerAccessSync()

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Group network access revoked successfully",
	})
}
