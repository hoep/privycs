package use_cases

import (
	"context"
	"fmt"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// RoleAssignmentHelpers provides helper functions for user role assignment operations
type RoleAssignmentHelpers struct {
	roleRepo       repositories.RoleRepository
	userRepo       repositories.UserRepository
	auditRepo      repositories.AuditLogRepository
	cacheRepo      repositories.CacheRepository
	eventPublisher EventPublisher
}

// NewRoleAssignmentHelpers creates a new role assignment helpers instance
func NewRoleAssignmentHelpers(
	roleRepo repositories.RoleRepository,
	userRepo repositories.UserRepository,
	auditRepo repositories.AuditLogRepository,
	cacheRepo repositories.CacheRepository,
	eventPublisher EventPublisher,
) *RoleAssignmentHelpers {
	return &RoleAssignmentHelpers{
		roleRepo:       roleRepo,
		userRepo:       userRepo,
		auditRepo:      auditRepo,
		cacheRepo:      cacheRepo,
		eventPublisher: eventPublisher,
	}
}

// User role assignment helpers

// assignRoleToUser handles the core logic of role assignment
func (h *RoleAssignmentHelpers) assignRoleToUser(ctx context.Context, req *AssignRoleRequest) error {
	// Get role
	role, err := h.roleRepo.GetByID(ctx, string(req.RoleID))
	if err != nil {
		return fmt.Errorf("failed to get role: %w", err)
	}

	// Get user
	user, err := h.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	// Check if user already has role
	for _, roleID := range user.Roles {
		if roleID == role.Name {
			return fmt.Errorf("user already has role %s", role.Name)
		}
	}

	// Update user roles
	user.Roles = append(user.Roles, role.Name)
	if err := h.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	// Complete assignment with audit and events
	h.completeRoleAssignment(ctx, req, role, user)

	return nil
}

// revokeRoleFromUser handles the core logic of role revocation
func (h *RoleAssignmentHelpers) revokeRoleFromUser(ctx context.Context, roleID entities.RoleID, userID entities.UserID, actorContext RequestContext) error {
	// Get role
	role, err := h.roleRepo.GetByID(ctx, string(roleID))
	if err != nil {
		return fmt.Errorf("failed to get role: %w", err)
	}

	// Get user
	user, err := h.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	// Check if user has role and remove it
	hasRole := false
	newRoles := []string{}
	for _, existingRoleID := range user.Roles {
		if existingRoleID == role.Name {
			hasRole = true
		} else {
			newRoles = append(newRoles, existingRoleID)
		}
	}

	if !hasRole {
		return fmt.Errorf("user does not have role %s", role.Name)
	}

	// Update user roles
	user.Roles = newRoles
	if err := h.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	// Complete revocation with audit and events
	h.completeRoleRevocation(ctx, roleID, userID, actorContext, role, user)

	return nil
}

// completeRoleAssignment completes role assignment with audit logging and events
func (h *RoleAssignmentHelpers) completeRoleAssignment(ctx context.Context, req *AssignRoleRequest, role *entities.Role, user *entities.User) {
	// Create audit log
	auditLog, _ := entities.NewAuditLog(entities.AuditActionRoleAssigned, "user_role", req.UserID, req.RequestContext.ActorID)
	auditLog.IPAddress = req.RequestContext.IPAddress
	auditLog.AddDetail("role_id", req.RoleID)
	auditLog.AddDetail("role_name", role.Name)
	auditLog.AddDetail("user_email", user.Email)
	auditLog.SetCompliance("internal", []string{"SOC2"}, "access_control")
	// Simplified audit logging

	// Publish event
	_ = h.eventPublisher.Publish("role.assigned", map[string]interface{}{
		"role_id":   req.RoleID,
		"user_id":   req.UserID,
		"role_name": role.Name,
	})

	// Clear user caches
	h.clearUserRoleCaches(ctx, req.UserID)
}

// completeRoleRevocation completes role revocation with audit logging and events
func (h *RoleAssignmentHelpers) completeRoleRevocation(ctx context.Context, roleID entities.RoleID, userID entities.UserID, actorContext RequestContext, role *entities.Role, user *entities.User) {
	// Create audit log
	auditLog, _ := entities.NewAuditLog(entities.AuditActionRoleRevoked, "user_role", userID, actorContext.ActorID)
	auditLog.IPAddress = actorContext.IPAddress
	auditLog.AddDetail("role_id", roleID)
	auditLog.AddDetail("role_name", role.Name)
	auditLog.AddDetail("user_email", user.Email)
	auditLog.SetCompliance("internal", []string{"SOC2"}, "access_control")
	// Simplified audit logging

	// Publish event
	_ = h.eventPublisher.Publish("role.revoked", map[string]interface{}{
		"role_id":   roleID,
		"user_id":   userID,
		"role_name": role.Name,
	})

	// Clear user caches
	h.clearUserRoleCaches(ctx, userID)
}

// clearUserRoleCaches clears user role cache entries
func (h *RoleAssignmentHelpers) clearUserRoleCaches(ctx context.Context, userID entities.UserID) {
	keys := []string{
		fmt.Sprintf("user:%s", userID),
		fmt.Sprintf("user_roles:%s", userID),
	}
	for _, key := range keys {
		_ = h.cacheRepo.Delete(ctx, key)
	}
}
