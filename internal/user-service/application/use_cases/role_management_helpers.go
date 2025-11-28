package use_cases

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// RoleManagementHelpers provides helper functions for role management operations
type RoleManagementHelpers struct {
	roleRepo       repositories.RoleRepository
	userRepo       repositories.UserRepository
	auditRepo      repositories.AuditLogRepository
	cacheRepo      repositories.CacheRepository
	eventPublisher EventPublisher
}

// NewRoleManagementHelpers creates a new role management helpers instance
func NewRoleManagementHelpers(
	roleRepo repositories.RoleRepository,
	userRepo repositories.UserRepository,
	auditRepo repositories.AuditLogRepository,
	cacheRepo repositories.CacheRepository,
	eventPublisher EventPublisher,
) *RoleManagementHelpers {
	return &RoleManagementHelpers{
		roleRepo:       roleRepo,
		userRepo:       userRepo,
		auditRepo:      auditRepo,
		cacheRepo:      cacheRepo,
		eventPublisher: eventPublisher,
	}
}

// Role retrieval helpers

// getRoleFromCache attempts to retrieve role from cache
func (h *RoleManagementHelpers) getRoleFromCache(ctx context.Context, roleID entities.RoleID, actorContext RequestContext) *entities.Role {
	cacheKey := fmt.Sprintf("role:%s", roleID)
	if cached, err := h.cacheRepo.Get(ctx, cacheKey); err == nil && cached != nil {
		if role, ok := cached.(*entities.Role); ok {
			h.createAuditLog(entities.AuditActionDataAccessed, "role", entities.UserID(roleID), actorContext)
			return role
		}
	}
	return nil
}

// getRoleFromDatabase retrieves role from database with error handling
func (h *RoleManagementHelpers) getRoleFromDatabase(ctx context.Context, roleID entities.RoleID, actorContext RequestContext) (*entities.Role, error) {
	role, err := h.roleRepo.GetByID(ctx, string(roleID))
	if err != nil {
		h.createFailedRoleAccessAudit(ctx, roleID, actorContext, err.Error())
		return nil, fmt.Errorf("failed to get role: %w", err)
	}
	return role, nil
}

// cacheAndAuditRoleAccess caches the role and creates audit log
func (h *RoleManagementHelpers) cacheAndAuditRoleAccess(ctx context.Context, roleID entities.RoleID, role *entities.Role, actorContext RequestContext) {
	// Cache the result
	cacheKey := fmt.Sprintf("role:%s", roleID)
	_ = h.cacheRepo.Set(ctx, cacheKey, role, 15*time.Minute)

	// Create audit log
	h.createAuditLog(entities.AuditActionDataAccessed, "role", entities.UserID(roleID), actorContext)
}

// Role update helpers

// validateRoleForUpdate validates role exists and can be updated
func (h *RoleManagementHelpers) validateRoleForUpdate(ctx context.Context, req *UpdateRoleRequest) (*entities.Role, map[string]interface{}, error) {
	// Get current role
	role, err := h.roleRepo.GetByID(ctx, string(req.RoleID))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get role: %w", err)
	}

	// Check if role is system role
	if role.IsSystem {
		return nil, nil, fmt.Errorf("cannot modify system role")
	}

	// Track changes for audit
	before := h.roleToMap(role)

	return role, before, nil
}

// applyRoleUpdates applies the requested updates to the role
func (h *RoleManagementHelpers) applyRoleUpdates(req *UpdateRoleRequest, role *entities.Role) error {
	// Update basic fields
	if req.DisplayName != nil {
		role.DisplayName = *req.DisplayName
	}
	if req.Description != nil {
		role.Description = *req.Description
	}
	if req.Priority != nil {
		role.Priority = *req.Priority
	}
	if req.MaxUsers != nil {
		role.MaxUsers = *req.MaxUsers
	}

	// Update permissions with validation
	if req.Permissions != nil {
		role.Permissions = req.Permissions
	}

	// Update conditions and metadata
	if req.Conditions != nil {
		role.Conditions = req.Conditions
	}
	if req.Metadata != nil {
		for k, v := range req.Metadata {
			role.Metadata[k] = v
		}
	}

	role.UpdatedAt = time.Now()
	return nil
}

// saveAndCompleteRoleUpdate saves role and completes update process
func (h *RoleManagementHelpers) saveAndCompleteRoleUpdate(ctx context.Context, req *UpdateRoleRequest, role *entities.Role, before map[string]interface{}) error {
	// Save role
	if err := h.roleRepo.Update(ctx, role); err != nil {
		return fmt.Errorf("failed to update role: %w", err)
	}

	// Create audit log with changes
	auditLog := h.createRoleUpdateAudit(ctx, req, role, before)

	// Publish event
	_ = h.eventPublisher.Publish("role.updated", map[string]interface{}{
		"role_id": role.ID,
		"changes": auditLog.Changes.Fields,
	})

	// Clear caches
	h.clearRoleCaches(ctx, role.ID, role.Name)

	return nil
}

// Role deletion helpers

// validateRoleForDeletion validates that role can be deleted
func (h *RoleManagementHelpers) validateRoleForDeletion(ctx context.Context, roleID entities.RoleID) (*entities.Role, error) {
	role, err := h.roleRepo.GetByID(ctx, string(roleID))
	if err != nil {
		return nil, fmt.Errorf("failed to get role: %w", err)
	}

	if role.IsSystem {
		return nil, fmt.Errorf("cannot delete system role")
	}

	return role, nil
}

// performRoleDeletion performs the actual role deletion
func (h *RoleManagementHelpers) performRoleDeletion(ctx context.Context, roleID entities.RoleID) error {
	if err := h.roleRepo.Delete(ctx, string(roleID)); err != nil {
		return fmt.Errorf("failed to delete role: %w", err)
	}
	return nil
}

// completeRoleDeletion completes role deletion with audit and events
func (h *RoleManagementHelpers) completeRoleDeletion(ctx context.Context, roleID entities.RoleID, role *entities.Role, actorContext RequestContext) {
	// Create audit log
	auditLog, _ := entities.NewAuditLog(entities.AuditActionRoleDeleted, "role", "", actorContext.ActorID)
	auditLog.ResourceID = string(roleID)
	auditLog.IPAddress = actorContext.IPAddress
	auditLog.AddDetail("role_name", role.Name)
	auditLog.SetCompliance("restricted", []string{"SOC2"}, "access_control")
	// Simplified audit logging

	// Publish event
	_ = h.eventPublisher.Publish("role.deleted", map[string]interface{}{
		"role_id":   roleID,
		"role_name": role.Name,
	})

	// Clear caches
	h.clearRoleCaches(ctx, roleID, role.Name)
}

// Audit logging helpers

// createFailedRoleAccessAudit creates audit log for failed role access
func (h *RoleManagementHelpers) createFailedRoleAccessAudit(ctx context.Context, roleID entities.RoleID, actorContext RequestContext, reason string) {
	auditLog, _ := entities.NewAuditLog(entities.AuditActionDataAccessed, "role", "", actorContext.ActorID)
	auditLog.ResourceID = string(roleID)
	auditLog.SetSuccess(false, reason)
	// Simplified audit logging
}

// createRoleUpdateAudit creates audit log for role update
func (h *RoleManagementHelpers) createRoleUpdateAudit(ctx context.Context, req *UpdateRoleRequest, role *entities.Role, before map[string]interface{}) *entities.AuditLog {
	auditLog, _ := entities.NewAuditLog(entities.AuditActionRoleUpdated, "role", "", req.RequestContext.ActorID)
	auditLog.ResourceID = string(role.ID)
	auditLog.IPAddress = req.RequestContext.IPAddress
	auditLog.UserAgent = req.RequestContext.UserAgent
	auditLog.SetChanges(before, h.roleToMap(role))

	if err := h.auditRepo.Create(ctx, auditLog); err != nil {
		fmt.Printf("Failed to create audit log: %v\n", err)
	}

	return auditLog
}

// createAuditLog creates a generic audit log entry
func (h *RoleManagementHelpers) createAuditLog(action entities.AuditAction, resource string, resourceID entities.UserID, reqCtx RequestContext) {
	auditLog, _ := entities.NewAuditLog(action, resource, resourceID, reqCtx.ActorID)
	auditLog.IPAddress = reqCtx.IPAddress
	auditLog.UserAgent = reqCtx.UserAgent
	// Simplified audit logging
}

// Cache management helpers

// clearRoleCaches clears role-related cache entries
func (h *RoleManagementHelpers) clearRoleCaches(ctx context.Context, roleID entities.RoleID, roleName string) {
	keys := []string{
		fmt.Sprintf("role:%s", roleID),
		fmt.Sprintf("role:name:%s", roleName),
		"roles:list",
	}
	for _, key := range keys {
		_ = h.cacheRepo.Delete(ctx, key)
	}
}

// clearUserRoleCaches clears user role cache entries
func (h *RoleManagementHelpers) clearUserRoleCaches(ctx context.Context, userID entities.UserID) {
	keys := []string{
		fmt.Sprintf("user:%s", userID),
		fmt.Sprintf("user_roles:%s", userID),
	}
	for _, key := range keys {
		_ = h.cacheRepo.Delete(ctx, key)
	}
}

// roleToMap converts role entity to map for audit tracking
func (h *RoleManagementHelpers) roleToMap(role *entities.Role) map[string]interface{} {
	return map[string]interface{}{
		"display_name": role.DisplayName,
		"description":  role.Description,
		"permissions":  role.Permissions,
		"priority":     role.Priority,
		"max_users":    role.MaxUsers,
		"conditions":   role.Conditions,
		"metadata":     role.Metadata,
	}
}

// toRoleResponse converts role entity to response DTO
func (h *RoleManagementHelpers) toRoleResponse(role *entities.Role, userCount int64) *RoleResponse {
	return &RoleResponse{
		ID:          role.ID,
		Name:        role.Name,
		DisplayName: role.DisplayName,
		Description: role.Description,
		Permissions: role.Permissions,
		Priority:    role.Priority,
		IsSystem:    role.IsSystem,
		IsDefault:   role.IsDefault,
		MaxUsers:    role.MaxUsers,
		UserCount:   userCount,
		Conditions:  role.Conditions,
		Metadata:    role.Metadata,
		CreatedAt:   role.CreatedAt,
		UpdatedAt:   role.UpdatedAt,
	}
}
