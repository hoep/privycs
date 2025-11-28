package use_cases

import (
	"context"
	"fmt"
	"strings"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// RoleCreationHelpers provides helper functions for role creation operations
type RoleCreationHelpers struct {
	roleRepo       repositories.RoleRepository
	auditRepo      repositories.AuditLogRepository
	cacheRepo      repositories.CacheRepository
	eventPublisher EventPublisher
	validator      Validator
}

// NewRoleCreationHelpers creates a new role creation helpers instance
func NewRoleCreationHelpers(
	roleRepo repositories.RoleRepository,
	auditRepo repositories.AuditLogRepository,
	cacheRepo repositories.CacheRepository,
	eventPublisher EventPublisher,
	validator Validator,
) *RoleCreationHelpers {
	return &RoleCreationHelpers{
		roleRepo:       roleRepo,
		auditRepo:      auditRepo,
		cacheRepo:      cacheRepo,
		eventPublisher: eventPublisher,
		validator:      validator,
	}
}

// validateAndCreateRole validates request and creates role entity
func (h *RoleCreationHelpers) validateAndCreateRole(ctx context.Context, req *CreateRoleRequest) (*entities.Role, error) {
	// Check if role name already exists
	if existing, err := h.roleRepo.GetByName(ctx, req.Name); err == nil && existing != nil {
		return nil, fmt.Errorf("role with name %s already exists", req.Name)
	}

	// Validate permissions
	for _, perm := range req.Permissions {
		if !h.isValidPermission(perm) {
			return nil, fmt.Errorf("invalid permission: %s", perm)
		}
	}

	// Create role entity
	role, err := entities.NewRole(req.Name, req.DisplayName, req.Description)
	if err != nil {
		return nil, fmt.Errorf("failed to create role entity: %w", err)
	}

	return role, nil
}

// configureAndSaveRole configures role properties and saves to repository
func (h *RoleCreationHelpers) configureAndSaveRole(ctx context.Context, req *CreateRoleRequest, role *entities.Role) error {
	// Set role properties
	role.Priority = req.Priority
	role.MaxUsers = req.MaxUsers
	role.IsDefault = req.IsDefault
	role.Permissions = req.Permissions

	// Add conditions
	for _, condition := range req.Conditions {
		if err := role.AddCondition(condition); err != nil {
			return fmt.Errorf("failed to add condition: %w", err)
		}
	}

	// Set metadata
	if req.Metadata != nil {
		role.Metadata = req.Metadata
	}

	// Save role
	if err := h.roleRepo.Create(ctx, role); err != nil {
		return fmt.Errorf("failed to create role: %w", err)
	}

	return nil
}

// completeRoleCreation completes role creation with audit logging and events
func (h *RoleCreationHelpers) completeRoleCreation(ctx context.Context, req *CreateRoleRequest, role *entities.Role) error {
	// Create audit log
	h.createRoleCreationAudit(ctx, req, role)

	// Publish event
	_ = h.eventPublisher.Publish("role.created", map[string]interface{}{
		"role_id":     role.ID,
		"role_name":   role.Name,
		"permissions": role.Permissions,
	})

	// Clear caches
	h.clearRoleCaches(ctx, role.ID, role.Name)

	return nil
}

// createRoleCreationAudit creates audit log for role creation
func (h *RoleCreationHelpers) createRoleCreationAudit(ctx context.Context, req *CreateRoleRequest, role *entities.Role) {
	auditLog, _ := entities.NewAuditLog(entities.AuditActionRoleCreated, "role", "", req.RequestContext.ActorID)
	auditLog.ResourceID = string(role.ID)
	auditLog.IPAddress = req.RequestContext.IPAddress
	auditLog.UserAgent = req.RequestContext.UserAgent
	auditLog.AddDetail("role_name", req.Name)
	auditLog.AddDetail("permissions", req.Permissions)
	auditLog.SetCompliance("internal", []string{"SOC2"}, "access_control")

	if err := h.auditRepo.Create(ctx, auditLog); err != nil {
		fmt.Printf("Failed to create audit log: %v\n", err)
	}
}

// clearRoleCaches clears role-related cache entries
func (h *RoleCreationHelpers) clearRoleCaches(ctx context.Context, roleID entities.RoleID, roleName string) {
	keys := []string{
		fmt.Sprintf("role:%s", roleID),
		fmt.Sprintf("role:name:%s", roleName),
		"roles:list",
	}
	for _, key := range keys {
		_ = h.cacheRepo.Delete(ctx, key)
	}
}

// isValidPermission validates a permission string format
func (h *RoleCreationHelpers) isValidPermission(permission entities.Permission) bool {
	// Basic validation - in a real implementation, this would check against
	// a registry of valid permissions
	permStr := string(permission)
	if len(permStr) < 3 {
		return false
	}

	// Must contain a colon separator
	parts := strings.Split(permStr, ":")
	if len(parts) != 2 {
		return false
	}

	// Resource and action must not be empty
	return parts[0] != "" && parts[1] != ""
}
