package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// UserManagementHandlers contains all HTTP handlers for user management
type UserManagementHandlers struct {
	service *UserManagementService
	gateway *Gateway
}

// NewUserManagementHandlers creates new user management handlers
func NewUserManagementHandlers(service *UserManagementService) *UserManagementHandlers {
	return &UserManagementHandlers{
		service: service,
	}
}

// GetUsers handles GET /api/v1/users
// respondJSON encodes and sends JSON response, logging any encoding errors
func (h *UserManagementHandlers) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("Failed to encode JSON response: %v", err)
	}
}

func (h *UserManagementHandlers) GetUsers(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	params := h.parseUserQueryParams(r)

	// Get users from service
	response, err := h.service.GetUsers(r.Context(), params)
	if err != nil {
		logger.Error("Failed to get users: %v", err)
		h.sendJSONError(w, "Failed to retrieve users", http.StatusInternalServerError)
		return
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, response)
}

// GetUser handles GET /api/v1/users/{id}
func (h *UserManagementHandlers) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	user, err := h.service.GetUser(r.Context(), userID)
	if err != nil {
		if err == sql.ErrNoRows {
			h.sendJSONError(w, "User not found", http.StatusNotFound)
		} else {
			logger.Error("Failed to get user: %v", err)
			h.sendJSONError(w, "Failed to retrieve user", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, user)
}

// UpdateUser handles PUT /api/v1/users/{id}
func (h *UserManagementHandlers) UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	var updateReq UserUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&updateReq); err != nil {
		h.sendJSONError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Same guard as PUT /users/{id}/role and toggle-active: an admin cannot
	// demote or deactivate their own account (the last admin would lock
	// everyone out).
	if claims, ok := GetUserClaims(r); ok && claims.UserID == userID {
		if updateReq.Role != "" && updateReq.Role != claims.Role {
			h.sendJSONError(w, "Cannot change your own role", http.StatusForbidden)
			return
		}
		if updateReq.IsActive != nil && !*updateReq.IsActive {
			h.sendJSONError(w, "Cannot deactivate your own account", http.StatusForbidden)
			return
		}
	}

	err := h.service.UpdateUser(r.Context(), userID, updateReq)
	if err != nil {
		switch {
		case err == sql.ErrNoRows:
			h.sendJSONError(w, "User not found", http.StatusNotFound)
		case err.Error() == "email already exists":
			h.sendJSONError(w, "Email already exists", http.StatusConflict)
		case err.Error() == "invalid role: "+updateReq.Role:
			h.sendJSONError(w, "Invalid role", http.StatusBadRequest)
		default:
			logger.Error("Failed to update user: %v", err)
			h.sendJSONError(w, "Failed to update user", http.StatusInternalServerError)
		}
		return
	}

	if updateReq.IsActive != nil {
		h.resyncUserAccess()
	}
	h.sendJSONSuccess(w, "User updated successfully")
}

// UpdateUserRole handles PUT /api/v1/users/{id}/role
func (h *UserManagementHandlers) UpdateUserRole(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	var req RoleUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendJSONError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get current user from context
	claims, _ := GetUserClaims(r)

	err := h.service.UpdateUserRole(r.Context(), userID, req.Role, claims.UserID)
	if err != nil {
		switch {
		case err == sql.ErrNoRows:
			h.sendJSONError(w, "User not found", http.StatusNotFound)
		case err.Error() == "invalid role: "+req.Role:
			h.sendJSONError(w, "Invalid role. Must be one of: admin, user, api", http.StatusBadRequest)
		case err.Error() == "cannot remove admin role from yourself":
			h.sendJSONError(w, "Cannot remove admin role from yourself", http.StatusForbidden)
		default:
			logger.Error("Failed to update user role: %v", err)
			h.sendJSONError(w, "Failed to update user role", http.StatusInternalServerError)
		}
		return
	}

	// Log the role change in audit log
	h.service.LogAuditEvent(r.Context(), claims.UserID, "USER_ROLE_CHANGED", fmt.Sprintf("Changed role for user %s to %s", userID, req.Role))

	h.sendJSONSuccess(w, fmt.Sprintf("User role updated to %s", req.Role))
}

// ToggleUserActive handles POST /api/v1/users/{id}/toggle-active
func (h *UserManagementHandlers) ToggleUserActive(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	// Get current user from context
	claims, _ := GetUserClaims(r)

	newStatus, err := h.service.ToggleUserActive(r.Context(), userID, claims.UserID)
	if err != nil {
		switch {
		case err == sql.ErrNoRows:
			h.sendJSONError(w, "User not found", http.StatusNotFound)
		case err.Error() == "cannot deactivate your own account":
			h.sendJSONError(w, "Cannot deactivate your own account", http.StatusForbidden)
		default:
			logger.Error("Failed to toggle user active status: %v", err)
			h.sendJSONError(w, "Failed to update user status", http.StatusInternalServerError)
		}
		return
	}

	statusText := "activated"
	if !newStatus {
		statusText = "deactivated"
	}

	h.service.LogAuditEvent(r.Context(), claims.UserID, "USER_STATUS_CHANGED", fmt.Sprintf("User %s %s", userID, statusText))
	h.resyncUserAccess()
	h.sendJSONSuccess(w, fmt.Sprintf("User %s successfully", statusText))
}

// DeleteUser handles DELETE /api/v1/users/{id}
func (h *UserManagementHandlers) DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	// Get current user from context
	claims, _ := GetUserClaims(r)

	// The devices go first, while the account still exists to try again. It is
	// deactivated before that, so nothing keeps its access if a site is offline.
	if h.gateway != nil && userID != claims.UserID && userID != "system" {
		ctx := context.WithoutCancel(r.Context())
		inactive := false
		err := h.service.UpdateUser(ctx, userID, UserUpdateRequest{IsActive: &inactive})
		if err != nil {
			logger.Error("User %s not deleted, deactivating failed: %v", userID, err)
			h.sendJSONError(w, "Failed to delete user", http.StatusInternalServerError)
			return
		}
		if err := h.gateway.removeUserDevices(ctx, userID); err != nil {
			h.resyncUserAccess()
			h.sendJSONError(w, "The user is deactivated but not deleted: "+err.Error(), http.StatusBadGateway)
			return
		}
	}

	err := h.service.DeleteUser(r.Context(), userID, claims.UserID)
	if err != nil {
		switch {
		case err == sql.ErrNoRows:
			h.sendJSONError(w, "User not found", http.StatusNotFound)
		case err.Error() == "cannot delete your own account":
			h.sendJSONError(w, "Cannot delete your own account", http.StatusForbidden)
		case err.Error() == "the built-in system account cannot be deleted":
			h.sendJSONError(w, "The built-in system account cannot be deleted", http.StatusForbidden)
		default:
			logger.Error("Failed to delete user: %v", err)
			h.sendJSONError(w, "Failed to delete user", http.StatusInternalServerError)
		}
		return
	}

	h.service.LogAuditEvent(r.Context(), claims.UserID, "USER_DELETED", fmt.Sprintf("Deleted user %s", userID))

	// The deleted user's devices and web access lose every grant.
	h.resyncUserAccess()

	h.sendJSONSuccess(w, "User deleted successfully")
}

// resyncUserAccess pushes the access rules again after a user was
// activated, deactivated or deleted: the agents' per-client firewall rules
// and the nginx web-access rules both follow users.is_active.
func (h *UserManagementHandlers) resyncUserAccess() {
	// rebuildWebPKINginx writes certificates and nginx config on the host.
	if h.gateway == nil || testing.Testing() {
		return
	}
	h.gateway.resyncUserAccess()
}

// GetUserStats handles GET /api/v1/users/stats
func (h *UserManagementHandlers) GetUserStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.GetUserStats(r.Context())
	if err != nil {
		logger.Error("Failed to get user stats: %v", err)
		h.sendJSONError(w, "Failed to retrieve user statistics", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, stats)
}

// CreateUser handles POST /api/v1/users
func (h *UserManagementHandlers) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req UserCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode request body: %v", err)
		h.sendJSONError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	newUser, err := h.service.CreateUser(r.Context(), req)
	if err != nil {
		var policy *passwordPolicyError
		switch {
		case errors.As(err, &policy):
			// The individual requirement failures go back verbatim, the same as
			// the set-password endpoint: "invalid password" leaves the caller
			// guessing which of five rules it missed.
			h.sendJSONError(w, policy.Error(), http.StatusBadRequest)
		case err.Error() == "missing required fields: email, password, first_name, last_name":
			h.sendJSONError(w, "Missing required fields: email, password, first_name, last_name", http.StatusBadRequest)
		case err.Error() == "user with this email already exists":
			h.sendJSONError(w, "User with this email already exists", http.StatusConflict)
		case err.Error() == "invalid role: "+req.Role:
			h.sendJSONError(w, "Invalid role. Must be one of: admin, user, api", http.StatusBadRequest)
		default:
			logger.Error("Failed to create user: %v", err)
			h.sendJSONError(w, "Failed to create user", http.StatusInternalServerError)
		}
		return
	}

	// Log the user creation
	// Note: we need access to gateway.authManager for this, will need to be injected
	// For now, we'll skip this logging or move it to the service layer

	// Rebuild NGINX access control (new user may be granted access via applies_to_all_users rules)
	if h.gateway != nil {
		go h.gateway.refreshWebPKINginx()
	}

	// Return success response with user data
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	h.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "User created successfully",
		"user":    newUser,
	})

	logger.Info("User created successfully: %s (%s)", req.Email, newUser.ID)
}

// Helper methods

func (h *UserManagementHandlers) sendJSONError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	h.respondJSON(w, map[string]interface{}{
		"success": false,
		"message": message,
	})
}

func (h *UserManagementHandlers) sendJSONSuccess(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": message,
	})
}

func (h *UserManagementHandlers) parseUserQueryParams(r *http.Request) UserQueryParams {
	params := UserQueryParams{
		Page:      1,
		PageSize:  50,
		SortBy:    "created_at",
		SortOrder: "DESC",
	}

	// Parse page
	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
			params.Page = page
		}
	}

	// Parse page size
	if pageSizeStr := r.URL.Query().Get("page_size"); pageSizeStr != "" {
		if pageSize, err := strconv.Atoi(pageSizeStr); err == nil && pageSize > 0 && pageSize <= 100 {
			params.PageSize = pageSize
		}
	}

	// Parse sort parameters
	if sortBy := r.URL.Query().Get("sort"); sortBy != "" {
		params.SortBy = sortBy
	}

	if sortOrder := r.URL.Query().Get("order"); sortOrder != "" {
		params.SortOrder = sortOrder
	}

	// Parse filter parameters
	params.SearchTerm = r.URL.Query().Get("search")
	params.RoleFilter = r.URL.Query().Get("role")
	params.ActiveFilter = r.URL.Query().Get("active")

	return params
}
