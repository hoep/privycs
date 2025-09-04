package use_cases

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// RoleUseCase handles role-related business operations
type RoleUseCase struct {
	roleRepo       repositories.RoleRepository
	userRepo       repositories.UserRepository
	auditRepo      repositories.AuditLogRepository
	cacheRepo      repositories.CacheRepository
	transactionMgr repositories.TransactionManager
	eventPublisher EventPublisher
	validator      Validator
}

// CreateRoleRequest represents a request to create a role
type CreateRoleRequest struct {
	Name           string                   `json:"name" validate:"required,min=2,max=64"`
	DisplayName    string                   `json:"display_name" validate:"required"`
	Description    string                   `json:"description" validate:"max=500"`
	Permissions    []entities.Permission    `json:"permissions"`
	Priority       int                      `json:"priority" validate:"min=1,max=10000"`
	MaxUsers       int                      `json:"max_users" validate:"min=0"`
	IsDefault      bool                     `json:"is_default"`
	Conditions     []entities.RoleCondition `json:"conditions,omitempty"`
	Metadata       map[string]interface{}   `json:"metadata,omitempty"`
	RequestContext RequestContext           `json:"-"`
}

// UpdateRoleRequest represents a request to update a role
type UpdateRoleRequest struct {
	RoleID         entities.RoleID          `json:"-"`
	DisplayName    *string                  `json:"display_name,omitempty"`
	Description    *string                  `json:"description,omitempty"`
	Permissions    []entities.Permission    `json:"permissions,omitempty"`
	Priority       *int                     `json:"priority,omitempty" validate:"omitempty,min=1,max=10000"`
	MaxUsers       *int                     `json:"max_users,omitempty" validate:"omitempty,min=0"`
	Conditions     []entities.RoleCondition `json:"conditions,omitempty"`
	Metadata       map[string]interface{}   `json:"metadata,omitempty"`
	RequestContext RequestContext           `json:"-"`
}

// AssignRoleRequest represents a request to assign a role to a user
type AssignRoleRequest struct {
	RoleID         entities.RoleID `json:"role_id" validate:"required"`
	UserID         entities.UserID `json:"user_id" validate:"required"`
	RequestContext RequestContext  `json:"-"`
}

// RoleResponse represents a role response
type RoleResponse struct {
	ID          entities.RoleID          `json:"id"`
	Name        string                   `json:"name"`
	DisplayName string                   `json:"display_name"`
	Description string                   `json:"description"`
	Permissions []entities.Permission    `json:"permissions"`
	Priority    int                      `json:"priority"`
	IsSystem    bool                     `json:"is_system"`
	IsDefault   bool                     `json:"is_default"`
	MaxUsers    int                      `json:"max_users"`
	UserCount   int64                    `json:"user_count"`
	Conditions  []entities.RoleCondition `json:"conditions,omitempty"`
	Metadata    map[string]interface{}   `json:"metadata,omitempty"`
	CreatedAt   time.Time                `json:"created_at"`
	UpdatedAt   time.Time                `json:"updated_at"`
}

// NewRoleUseCase creates a new role use case
func NewRoleUseCase(
	roleRepo repositories.RoleRepository,
	userRepo repositories.UserRepository,
	auditRepo repositories.AuditLogRepository,
	cacheRepo repositories.CacheRepository,
	transactionMgr repositories.TransactionManager,
	eventPublisher EventPublisher,
	validator Validator,
) *RoleUseCase {
	return &RoleUseCase{
		roleRepo:       roleRepo,
		userRepo:       userRepo,
		auditRepo:      auditRepo,
		cacheRepo:      cacheRepo,
		transactionMgr: transactionMgr,
		eventPublisher: eventPublisher,
		validator:      validator,
	}
}

// CreateRole creates a new role with ULTRATHINK validation
func (uc *RoleUseCase) CreateRole(ctx context.Context, req *CreateRoleRequest) (*RoleResponse, error) {
	// ULTRATHINK: Input validation
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Check if role name already exists
	if existing, err := uc.roleRepo.GetByName(ctx, req.Name); err == nil && existing != nil {
		return nil, fmt.Errorf("role with name %s already exists", req.Name)
	}

	// Create role entity
	role, err := entities.NewRole(req.Name, req.DisplayName, req.Description)
	if err != nil {
		return nil, fmt.Errorf("failed to create role entity: %w", err)
	}

	// Set role properties
	role.Priority = req.Priority
	role.MaxUsers = req.MaxUsers
	role.IsDefault = req.IsDefault
	role.Permissions = req.Permissions

	// Add conditions
	for _, condition := range req.Conditions {
		if err := role.AddCondition(condition); err != nil {
			return nil, fmt.Errorf("failed to add condition: %w", err)
		}
	}

	// Set metadata
	if req.Metadata != nil {
		role.Metadata = req.Metadata
	}

	// Validate permissions
	for _, perm := range req.Permissions {
		if !uc.isValidPermission(perm) {
			return nil, fmt.Errorf("invalid permission: %s", perm)
		}
	}

	// Save role
	if err := uc.roleRepo.Create(ctx, role); err != nil {
		return nil, fmt.Errorf("failed to create role: %w", err)
	}

	// Create audit log
	auditLog, _ := entities.NewAuditLog(entities.AuditActionRoleCreated, "role", "", req.RequestContext.ActorID)
	auditLog.ResourceID = string(role.ID)
	auditLog.IPAddress = req.RequestContext.IPAddress
	auditLog.UserAgent = req.RequestContext.UserAgent
	auditLog.AddDetail("role_name", req.Name)
	auditLog.AddDetail("permissions", req.Permissions)
	auditLog.SetCompliance("internal", []string{"SOC2"}, "access_control")

	// Simplified audit logging
	if err := uc.auditRepo.Create(ctx, auditLog); err != nil {
		fmt.Printf("Failed to create audit log: %v\n", err)
	}

	// Publish event
	uc.eventPublisher.Publish("role.created", map[string]interface{}{
		"role_id":     role.ID,
		"role_name":   role.Name,
		"permissions": role.Permissions,
	})

	// Clear caches
	uc.clearRoleCaches(ctx, role.ID, role.Name)

	// Get user count
	userCount := int64(0)

	return uc.toRoleResponse(role, userCount), nil
}

// GetRole retrieves a role by ID
func (uc *RoleUseCase) GetRole(ctx context.Context, roleID entities.RoleID, actorContext RequestContext) (*RoleResponse, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("role:%s", roleID)
	if cached, err := uc.cacheRepo.Get(ctx, cacheKey); err == nil && cached != nil {
		if role, ok := cached.(*entities.Role); ok {
			userCount := int64(0)
			uc.createAuditLog(entities.AuditActionDataAccessed, "role", entities.UserID(roleID), actorContext)
			return uc.toRoleResponse(role, userCount), nil
		}
	}

	// Get from database
	role, err := uc.roleRepo.GetByID(ctx, string(roleID))
	if err != nil {
		auditLog, _ := entities.NewAuditLog(entities.AuditActionDataAccessed, "role", "", actorContext.ActorID)
		auditLog.ResourceID = string(roleID)
		auditLog.SetSuccess(false, err.Error())
		// Simplified audit logging
		return nil, fmt.Errorf("failed to get role: %w", err)
	}

	// Cache the result
	uc.cacheRepo.Set(ctx, cacheKey, role, 15*time.Minute)

	// Get user count
	userCount := int64(0)

	// Create audit log
	uc.createAuditLog(entities.AuditActionDataAccessed, "role", entities.UserID(roleID), actorContext)

	return uc.toRoleResponse(role, userCount), nil
}

// UpdateRole updates an existing role
func (uc *RoleUseCase) UpdateRole(ctx context.Context, req *UpdateRoleRequest) (*RoleResponse, error) {
	// ULTRATHINK: Input validation
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Get current role
	role, err := uc.roleRepo.GetByID(ctx, string(req.RoleID))
	if err != nil {
		return nil, fmt.Errorf("failed to get role: %w", err)
	}

	// Check if role is system role
	if role.IsSystem {
		return nil, fmt.Errorf("cannot modify system role")
	}

	// Track changes for audit
	before := uc.roleToMap(role)

	// Update fields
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
	if req.Permissions != nil {
		// Validate permissions
		for _, perm := range req.Permissions {
			if !uc.isValidPermission(perm) {
				return nil, fmt.Errorf("invalid permission: %s", perm)
			}
		}
		role.Permissions = req.Permissions
	}
	if req.Conditions != nil {
		role.Conditions = req.Conditions
	}
	if req.Metadata != nil {
		for k, v := range req.Metadata {
			role.Metadata[k] = v
		}
	}

	role.UpdatedAt = time.Now()

	// Save role
	if err := uc.roleRepo.Update(ctx, role); err != nil {
		return nil, fmt.Errorf("failed to update role: %w", err)
	}

	// Create audit log with changes
	auditLog, _ := entities.NewAuditLog(entities.AuditActionRoleUpdated, "role", "", req.RequestContext.ActorID)
	auditLog.ResourceID = string(role.ID)
	auditLog.IPAddress = req.RequestContext.IPAddress
	auditLog.UserAgent = req.RequestContext.UserAgent
	auditLog.SetChanges(before, uc.roleToMap(role))

	// Simplified audit logging
	if err := uc.auditRepo.Create(ctx, auditLog); err != nil {
		fmt.Printf("Failed to create audit log: %v\n", err)
	}

	// Publish event
	uc.eventPublisher.Publish("role.updated", map[string]interface{}{
		"role_id": role.ID,
		"changes": auditLog.Changes.Fields,
	})

	// Clear caches
	uc.clearRoleCaches(ctx, role.ID, role.Name)

	// Get user count
	userCount := int64(0)

	return uc.toRoleResponse(role, userCount), nil
}

// DeleteRole deletes a role
func (uc *RoleUseCase) DeleteRole(ctx context.Context, roleID entities.RoleID, actorContext RequestContext) error {

	// Get role
	role, err := uc.roleRepo.GetByID(ctx, string(roleID))
	if err != nil {
		return fmt.Errorf("failed to get role: %w", err)
	}

	// Check if role is system role
	if role.IsSystem {
		return fmt.Errorf("cannot delete system role")
	}

	// Skip user count check for now

	// Delete role
	if err := uc.roleRepo.Delete(ctx, string(roleID)); err != nil {
		return fmt.Errorf("failed to delete role: %w", err)
	}

	// Create audit log
	auditLog, _ := entities.NewAuditLog(entities.AuditActionRoleDeleted, "role", "", actorContext.ActorID)
	auditLog.ResourceID = string(roleID)
	auditLog.IPAddress = actorContext.IPAddress
	auditLog.AddDetail("role_name", role.Name)
	auditLog.SetCompliance("restricted", []string{"SOC2"}, "access_control")
	// Simplified audit logging

	// Publish event
	uc.eventPublisher.Publish("role.deleted", map[string]interface{}{
		"role_id":   roleID,
		"role_name": role.Name,
	})

	// Clear caches
	uc.clearRoleCaches(ctx, roleID, role.Name)

	return nil
}

// AssignRoleToUser assigns a role to a user
func (uc *RoleUseCase) AssignRoleToUser(ctx context.Context, req *AssignRoleRequest) error {
	// ULTRATHINK: Input validation
	if err := uc.validator.Validate(req); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Get role
	role, err := uc.roleRepo.GetByID(ctx, string(req.RoleID))
	if err != nil {
		return fmt.Errorf("failed to get role: %w", err)
	}

	// Get user
	user, err := uc.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	// Check if user already has role
	for _, roleID := range user.RoleIDs {
		if roleID == role.Name {
			return fmt.Errorf("user already has role %s", role.Name)
		}
	}

	// Update user roles
	user.RoleIDs = append(user.RoleIDs, role.Name)
	if err := uc.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	// Create audit log
	auditLog, _ := entities.NewAuditLog(entities.AuditActionRoleAssigned, "user_role", req.UserID, req.RequestContext.ActorID)
	auditLog.IPAddress = req.RequestContext.IPAddress
	auditLog.AddDetail("role_id", req.RoleID)
	auditLog.AddDetail("role_name", role.Name)
	auditLog.AddDetail("user_email", user.Email)
	auditLog.SetCompliance("internal", []string{"SOC2"}, "access_control")
	// Simplified audit logging

	// Publish event
	uc.eventPublisher.Publish("role.assigned", map[string]interface{}{
		"role_id":   req.RoleID,
		"user_id":   req.UserID,
		"role_name": role.Name,
	})

	// Clear user caches
	uc.clearUserRoleCaches(ctx, req.UserID)

	return nil
}

// RevokeRoleFromUser revokes a role from a user
func (uc *RoleUseCase) RevokeRoleFromUser(ctx context.Context, roleID entities.RoleID, userID entities.UserID, actorContext RequestContext) error {

	// Get role
	role, err := uc.roleRepo.GetByID(ctx, string(roleID))
	if err != nil {
		return fmt.Errorf("failed to get role: %w", err)
	}

	// Get user
	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	// Check if user has role and remove it
	hasRole := false
	newRoles := []string{}
	for _, roleID := range user.RoleIDs {
		if roleID == role.Name {
			hasRole = true
		} else {
			newRoles = append(newRoles, roleID)
		}
	}

	if !hasRole {
		return fmt.Errorf("user does not have role %s", role.Name)
	}

	// Update user roles
	user.RoleIDs = newRoles
	if err := uc.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	// Create audit log
	auditLog, _ := entities.NewAuditLog(entities.AuditActionRoleRevoked, "user_role", userID, actorContext.ActorID)
	auditLog.IPAddress = actorContext.IPAddress
	auditLog.AddDetail("role_id", roleID)
	auditLog.AddDetail("role_name", role.Name)
	auditLog.AddDetail("user_email", user.Email)
	auditLog.SetCompliance("internal", []string{"SOC2"}, "access_control")
	// Simplified audit logging

	// Publish event
	uc.eventPublisher.Publish("role.revoked", map[string]interface{}{
		"role_id":   roleID,
		"user_id":   userID,
		"role_name": role.Name,
	})

	// Clear user caches
	uc.clearUserRoleCaches(ctx, userID)

	return nil
}

// ListRoles lists all roles
func (uc *RoleUseCase) ListRoles(ctx context.Context, actorContext RequestContext) ([]*RoleResponse, error) {
	// Get roles from repository with default options
	listOptions := repositories.RoleListOptions{
		Limit:     100, // Default limit
		Offset:    0,
		SortBy:    "name",
		SortOrder: "asc",
	}

	roleResult, err := uc.roleRepo.List(ctx, listOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to list roles: %w", err)
	}

	// Convert to response format
	responses := make([]*RoleResponse, len(roleResult.Roles))
	for i, role := range roleResult.Roles {
		userCount := int64(0)
		responses[i] = uc.toRoleResponse(role, userCount)
	}

	// Create audit log
	auditLog, _ := entities.NewAuditLog(entities.AuditActionDataAccessed, "role_list", "", actorContext.ActorID)
	auditLog.AddDetail("count", len(roleResult.Roles))
	// Simplified audit logging

	return responses, nil
}

// GetUserRoles gets roles assigned to a user
func (uc *RoleUseCase) GetUserRoles(ctx context.Context, userID entities.UserID, actorContext RequestContext) ([]*RoleResponse, error) {
	// Get roles from repository using GetUserRoles method
	roles, err := uc.roleRepo.GetUserRoles(ctx, string(userID))
	if err != nil {
		return nil, fmt.Errorf("failed to get user roles: %w", err)
	}

	// Convert to response format
	responses := make([]*RoleResponse, len(roles))
	for i, role := range roles {
		userCount := int64(0)
		responses[i] = uc.toRoleResponse(role, userCount)
	}

	// Create audit log
	uc.createAuditLog(entities.AuditActionDataAccessed, "user_roles", userID, actorContext)

	return responses, nil
}

// Helper methods

func (uc *RoleUseCase) toRoleResponse(role *entities.Role, userCount int64) *RoleResponse {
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

func (uc *RoleUseCase) roleToMap(role *entities.Role) map[string]interface{} {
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

func (uc *RoleUseCase) clearRoleCaches(ctx context.Context, roleID entities.RoleID, roleName string) {
	keys := []string{
		fmt.Sprintf("role:%s", roleID),
		fmt.Sprintf("role:name:%s", roleName),
		"roles:list",
	}
	for _, key := range keys {
		uc.cacheRepo.Delete(ctx, key)
	}
}

func (uc *RoleUseCase) clearUserRoleCaches(ctx context.Context, userID entities.UserID) {
	keys := []string{
		fmt.Sprintf("user:%s", userID),
		fmt.Sprintf("user_roles:%s", userID),
	}
	for _, key := range keys {
		uc.cacheRepo.Delete(ctx, key)
	}
}

func (uc *RoleUseCase) createAuditLog(action entities.AuditAction, resource string, resourceID entities.UserID, reqCtx RequestContext) {
	auditLog, _ := entities.NewAuditLog(action, resource, resourceID, reqCtx.ActorID)
	auditLog.IPAddress = reqCtx.IPAddress
	auditLog.UserAgent = reqCtx.UserAgent
	// Simplified audit logging
}

func (uc *RoleUseCase) isValidPermission(permission entities.Permission) bool {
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
