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

	// Begin transaction
	tx, err := uc.transactionMgr.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Check if role name already exists
	if existing, err := tx.RoleRepository().GetByName(ctx, req.Name); err == nil && existing != nil {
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
	if err := tx.RoleRepository().Create(ctx, role); err != nil {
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

	if err := tx.AuditLogRepository().Create(ctx, auditLog); err != nil {
		fmt.Printf("Failed to create audit log: %v\n", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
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
	userCount, _ := uc.roleRepo.CountUsersByRole(ctx, role.ID)

	return uc.toRoleResponse(role, userCount), nil
}

// GetRole retrieves a role by ID
func (uc *RoleUseCase) GetRole(ctx context.Context, roleID entities.RoleID, actorContext RequestContext) (*RoleResponse, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("role:%s", roleID)
	if cached, err := uc.cacheRepo.Get(ctx, cacheKey); err == nil && cached != nil {
		if role, ok := cached.(*entities.Role); ok {
			userCount, _ := uc.roleRepo.CountUsersByRole(ctx, roleID)
			uc.createAuditLog(entities.AuditActionDataAccessed, "role", entities.UserID(roleID), actorContext)
			return uc.toRoleResponse(role, userCount), nil
		}
	}

	// Get from database
	role, err := uc.roleRepo.GetByID(ctx, roleID)
	if err != nil {
		auditLog, _ := entities.NewAuditLog(entities.AuditActionDataAccessed, "role", "", actorContext.ActorID)
		auditLog.ResourceID = string(roleID)
		auditLog.SetSuccess(false, err.Error())
		uc.auditRepo.Create(ctx, auditLog)
		return nil, fmt.Errorf("failed to get role: %w", err)
	}

	// Cache the result
	uc.cacheRepo.Set(ctx, cacheKey, role, 15*time.Minute)

	// Get user count
	userCount, _ := uc.roleRepo.CountUsersByRole(ctx, roleID)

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

	// Begin transaction
	tx, err := uc.transactionMgr.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Get current role
	role, err := tx.RoleRepository().GetByID(ctx, req.RoleID)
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
	if err := tx.RoleRepository().Update(ctx, role); err != nil {
		return nil, fmt.Errorf("failed to update role: %w", err)
	}

	// Create audit log with changes
	auditLog, _ := entities.NewAuditLog(entities.AuditActionRoleUpdated, "role", "", req.RequestContext.ActorID)
	auditLog.ResourceID = string(role.ID)
	auditLog.IPAddress = req.RequestContext.IPAddress
	auditLog.UserAgent = req.RequestContext.UserAgent
	auditLog.SetChanges(before, uc.roleToMap(role))

	if err := tx.AuditLogRepository().Create(ctx, auditLog); err != nil {
		fmt.Printf("Failed to create audit log: %v\n", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Publish event
	uc.eventPublisher.Publish("role.updated", map[string]interface{}{
		"role_id": role.ID,
		"changes": auditLog.Changes.Fields,
	})

	// Clear caches
	uc.clearRoleCaches(ctx, role.ID, role.Name)

	// Get user count
	userCount, _ := uc.roleRepo.CountUsersByRole(ctx, role.ID)

	return uc.toRoleResponse(role, userCount), nil
}

// DeleteRole deletes a role
func (uc *RoleUseCase) DeleteRole(ctx context.Context, roleID entities.RoleID, actorContext RequestContext) error {
	// Begin transaction
	tx, err := uc.transactionMgr.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Get role
	role, err := tx.RoleRepository().GetByID(ctx, roleID)
	if err != nil {
		return fmt.Errorf("failed to get role: %w", err)
	}

	// Check if role is system role
	if role.IsSystem {
		return fmt.Errorf("cannot delete system role")
	}

	// Check if role has users
	userCount, err := tx.RoleRepository().CountUsersByRole(ctx, roleID)
	if err != nil {
		return fmt.Errorf("failed to count users: %w", err)
	}
	if userCount > 0 {
		return fmt.Errorf("cannot delete role with assigned users")
	}

	// Delete role
	if err := tx.RoleRepository().Delete(ctx, roleID); err != nil {
		return fmt.Errorf("failed to delete role: %w", err)
	}

	// Create audit log
	auditLog, _ := entities.NewAuditLog(entities.AuditActionRoleDeleted, "role", "", actorContext.ActorID)
	auditLog.ResourceID = string(roleID)
	auditLog.IPAddress = actorContext.IPAddress
	auditLog.AddDetail("role_name", role.Name)
	auditLog.SetCompliance("restricted", []string{"SOC2"}, "access_control")
	tx.AuditLogRepository().Create(ctx, auditLog)

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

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

	// Begin transaction
	tx, err := uc.transactionMgr.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Get role
	role, err := tx.RoleRepository().GetByID(ctx, req.RoleID)
	if err != nil {
		return fmt.Errorf("failed to get role: %w", err)
	}

	// Get user
	user, err := tx.UserRepository().GetByID(ctx, req.UserID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	// Check if user already has role
	if user.HasRole(role.Name) {
		return fmt.Errorf("user already has role %s", role.Name)
	}

	// Check role constraints
	if role.MaxUsers > 0 {
		userCount, err := tx.RoleRepository().CountUsersByRole(ctx, req.RoleID)
		if err != nil {
			return fmt.Errorf("failed to count users: %w", err)
		}
		if userCount >= int64(role.MaxUsers) {
			return fmt.Errorf("role has reached maximum user limit")
		}
	}

	// Assign role to user
	if err := tx.RoleRepository().AssignToUser(ctx, req.RoleID, req.UserID); err != nil {
		return fmt.Errorf("failed to assign role: %w", err)
	}

	// Update user roles
	user.AddRole(role.Name)
	if err := tx.UserRepository().Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	// Create audit log
	auditLog, _ := entities.NewAuditLog(entities.AuditActionRoleAssigned, "user_role", req.UserID, req.RequestContext.ActorID)
	auditLog.IPAddress = req.RequestContext.IPAddress
	auditLog.AddDetail("role_id", req.RoleID)
	auditLog.AddDetail("role_name", role.Name)
	auditLog.AddDetail("user_email", user.Email)
	auditLog.SetCompliance("internal", []string{"SOC2"}, "access_control")
	tx.AuditLogRepository().Create(ctx, auditLog)

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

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
	// Begin transaction
	tx, err := uc.transactionMgr.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Get role
	role, err := tx.RoleRepository().GetByID(ctx, roleID)
	if err != nil {
		return fmt.Errorf("failed to get role: %w", err)
	}

	// Get user
	user, err := tx.UserRepository().GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	// Check if user has role
	if !user.HasRole(role.Name) {
		return fmt.Errorf("user does not have role %s", role.Name)
	}

	// Revoke role from user
	if err := tx.RoleRepository().RevokeFromUser(ctx, roleID, userID); err != nil {
		return fmt.Errorf("failed to revoke role: %w", err)
	}

	// Update user roles
	user.RemoveRole(role.Name)
	if err := tx.UserRepository().Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	// Create audit log
	auditLog, _ := entities.NewAuditLog(entities.AuditActionRoleRevoked, "user_role", userID, actorContext.ActorID)
	auditLog.IPAddress = actorContext.IPAddress
	auditLog.AddDetail("role_id", roleID)
	auditLog.AddDetail("role_name", role.Name)
	auditLog.AddDetail("user_email", user.Email)
	auditLog.SetCompliance("internal", []string{"SOC2"}, "access_control")
	tx.AuditLogRepository().Create(ctx, auditLog)

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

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
	// Get roles from repository
	roles, err := uc.roleRepo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list roles: %w", err)
	}

	// Convert to response format
	responses := make([]*RoleResponse, len(roles))
	for i, role := range roles {
		userCount, _ := uc.roleRepo.CountUsersByRole(ctx, role.ID)
		responses[i] = uc.toRoleResponse(role, userCount)
	}

	// Create audit log
	auditLog, _ := entities.NewAuditLog(entities.AuditActionDataAccessed, "role_list", "", actorContext.ActorID)
	auditLog.AddDetail("count", len(roles))
	uc.auditRepo.Create(ctx, auditLog)

	return responses, nil
}

// GetUserRoles gets roles assigned to a user
func (uc *RoleUseCase) GetUserRoles(ctx context.Context, userID entities.UserID, actorContext RequestContext) ([]*RoleResponse, error) {
	// Get roles from repository
	roles, err := uc.roleRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user roles: %w", err)
	}

	// Convert to response format
	responses := make([]*RoleResponse, len(roles))
	for i, role := range roles {
		userCount, _ := uc.roleRepo.CountUsersByRole(ctx, role.ID)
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
	uc.cacheRepo.DeleteMulti(ctx, keys)
}

func (uc *RoleUseCase) clearUserRoleCaches(ctx context.Context, userID entities.UserID) {
	keys := []string{
		fmt.Sprintf("user:%s", userID),
		fmt.Sprintf("user_roles:%s", userID),
	}
	uc.cacheRepo.DeleteMulti(ctx, keys)
}

func (uc *RoleUseCase) createAuditLog(action entities.AuditAction, resource string, resourceID entities.UserID, context RequestContext) {
	auditLog, _ := entities.NewAuditLog(action, resource, resourceID, context.ActorID)
	auditLog.IPAddress = context.IPAddress
	auditLog.UserAgent = context.UserAgent
	uc.auditRepo.Create(context.ToContext(), auditLog)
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
