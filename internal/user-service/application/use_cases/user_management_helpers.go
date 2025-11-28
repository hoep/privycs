package use_cases

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// UserManagementHelpers provides helper functions for user management operations
type UserManagementHelpers struct {
	userRepo       repositories.UserRepository
	sessionRepo    repositories.SessionRepository
	auditRepo      repositories.AuditLogRepository
	cacheRepo      repositories.CacheRepository
	transactionMgr repositories.TransactionManager
	eventPublisher EventPublisher
	validator      Validator
}

// NewUserManagementHelpers creates a new user management helpers instance
func NewUserManagementHelpers(
	userRepo repositories.UserRepository,
	sessionRepo repositories.SessionRepository,
	auditRepo repositories.AuditLogRepository,
	cacheRepo repositories.CacheRepository,
	transactionMgr repositories.TransactionManager,
	eventPublisher EventPublisher,
	validator Validator,
) *UserManagementHelpers {
	return &UserManagementHelpers{
		userRepo:       userRepo,
		sessionRepo:    sessionRepo,
		auditRepo:      auditRepo,
		cacheRepo:      cacheRepo,
		transactionMgr: transactionMgr,
		eventPublisher: eventPublisher,
		validator:      validator,
	}
}

// GetUser retrieves a user by ID
func (h *UserManagementHelpers) GetUser(ctx context.Context, userID entities.UserID, actorContext RequestContext) (*UserResponse, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("user:%s", userID)
	if cached, err := h.cacheRepo.Get(ctx, cacheKey); err == nil && cached != nil {
		if user, ok := cached.(*entities.User); ok {
			// Create audit log for data access
			h.createAuditLog(entities.AuditActionDataAccessed, "user", userID, actorContext)
			return h.toUserResponse(user), nil
		}
	}

	// Get from database
	user, err := h.userRepo.GetByID(ctx, userID)
	if err != nil {
		// Create audit log for failed access
		auditLog, _ := entities.NewAuditLog(entities.AuditActionDataAccessed, "user", userID, actorContext.ActorID)
		auditLog.SetSuccess(false, err.Error())
		if err := h.auditRepo.Create(ctx, auditLog); err != nil {
			log.Printf("Warning: Failed to create audit log: %v", err)
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Cache the result
	_ = h.cacheRepo.Set(ctx, cacheKey, user, 15*time.Minute)

	// Create audit log
	h.createAuditLog(entities.AuditActionDataAccessed, "user", userID, actorContext)

	return h.toUserResponse(user), nil
}

// UpdateUser updates an existing user
func (h *UserManagementHelpers) UpdateUser(ctx context.Context, req *UpdateUserRequest) (*UserResponse, error) {
	// Input validation
	if err := h.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	var user *entities.User
	var auditLog *entities.AuditLog

	// Update user in transaction
	err := h.transactionMgr.WithTransaction(ctx, func(txCtx context.Context) error {
		var err error
		user, auditLog, err = h.performUserUpdate(txCtx, req)
		return err
	})

	if err != nil {
		return nil, err
	}

	// Complete update process
	h.completeUserUpdate(ctx, user, auditLog)

	return h.toUserResponse(user), nil
}

// ChangePassword changes a user's password
func (h *UserManagementHelpers) ChangePassword(ctx context.Context, req *ChangePasswordRequest) error {
	// Input validation
	if err := h.validator.Validate(req); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Get user
	user, err := h.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	// Verify current password
	if !user.VerifyPassword(req.CurrentPassword) {
		// Create audit log for failed password change
		auditLog, _ := entities.NewAuditLog(entities.AuditActionPasswordChanged, "user", user.ID, req.RequestContext.ActorID)
		auditLog.SetSuccess(false, "Invalid current password")
		auditLog.IPAddress = req.RequestContext.IPAddress
		if err := h.auditRepo.Create(ctx, auditLog); err != nil {
			log.Printf("Warning: Failed to create audit log: %v", err)
		}

		return fmt.Errorf("current password is incorrect")
	}

	// Set new password
	if err := user.ChangePassword(req.NewPassword); err != nil {
		return fmt.Errorf("failed to set new password: %w", err)
	}

	// Update user
	if err := h.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	// Create audit log
	auditLog, _ := entities.NewAuditLog(entities.AuditActionPasswordChanged, "user", user.ID, req.RequestContext.ActorID)
	auditLog.IPAddress = req.RequestContext.IPAddress
	auditLog.SetCompliance("confidential", []string{"GDPR", "SOC2"}, "security")
	if err := h.auditRepo.Create(ctx, auditLog); err != nil {
		log.Printf("Warning: Failed to create audit log: %v", err)
	}

	// Revoke all sessions except current
	_ = h.sessionRepo.RevokeAllByUser(ctx, user.ID)

	// Publish event
	_ = h.eventPublisher.Publish("user.password_changed", map[string]interface{}{
		"user_id": user.ID,
	})

	return nil
}

// SoftDeleteUser performs a soft delete on a user
func (h *UserManagementHelpers) SoftDeleteUser(ctx context.Context, userID entities.UserID, actorContext RequestContext) error {
	var user *entities.User

	// Use transaction
	err := h.transactionMgr.WithTransaction(ctx, func(txCtx context.Context) error {
		// Get user
		var err error
		user, err = h.userRepo.GetByID(txCtx, userID)
		if err != nil {
			return fmt.Errorf("failed to get user: %w", err)
		}

		// Perform soft delete by setting status
		user.Status = entities.UserStatusInactive
		user.UpdatedAt = time.Now()

		// Update user
		if err := h.userRepo.Update(txCtx, user); err != nil {
			return fmt.Errorf("failed to soft delete user: %w", err)
		}

		// Create audit log
		auditLog, _ := entities.NewAuditLog(entities.AuditActionUserDeleted, "user", userID, actorContext.ActorID)
		auditLog.IPAddress = actorContext.IPAddress
		auditLog.SetCompliance("restricted", []string{"GDPR"}, "data_retention")
		if err := h.auditRepo.Create(txCtx, auditLog); err != nil {
			log.Printf("Warning: Failed to create audit log: %v", err)
		}

		return nil
	})

	if err != nil {
		return err
	}

	// Revoke all sessions
	if err := h.sessionRepo.RevokeAllByUser(ctx, userID); err != nil {
		fmt.Printf("Failed to revoke sessions: %v\n", err)
	}

	// Publish event
	_ = h.eventPublisher.Publish("user.deleted", map[string]interface{}{
		"user_id": userID,
		"type":    "soft_delete",
	})

	// Clear caches
	h.clearUserCaches(ctx, userID, user.Email, user.Username)

	return nil
}

// ListUsers lists users with pagination and filtering
func (h *UserManagementHelpers) ListUsers(ctx context.Context, filter repositories.UserFilter, offset, limit int, actorContext RequestContext) ([]*UserResponse, int64, error) {
	// Convert filter to UserListOptions
	listOptions := repositories.UserListOptions{
		Limit:     limit,
		Offset:    offset,
		SortBy:    "created_at",
		SortOrder: "desc",
	}

	// Apply filter fields
	if filter.Status != nil {
		status := entities.UserStatus(*filter.Status)
		listOptions.Status = &status
	}
	if filter.RoleID != nil {
		listOptions.RoleIDs = []string{*filter.RoleID}
	}

	// Get users from repository
	result, err := h.userRepo.List(ctx, listOptions)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list users: %w", err)
	}

	// Convert to response format
	responses := make([]*UserResponse, len(result.Users))
	for i, user := range result.Users {
		responses[i] = h.toUserResponse(user)
	}

	// Create audit log
	auditLog, _ := entities.NewAuditLog(entities.AuditActionDataAccessed, "user_list", "", actorContext.ActorID)
	auditLog.AddDetail("filter", filter)
	auditLog.AddDetail("count", len(result.Users))
	if err := h.auditRepo.Create(ctx, auditLog); err != nil {
		log.Printf("Warning: Failed to create audit log: %v", err)
	}

	return responses, result.Total, nil
}

// performUserUpdate performs the actual user update with audit logging
func (h *UserManagementHelpers) performUserUpdate(ctx context.Context, req *UpdateUserRequest) (*entities.User, *entities.AuditLog, error) {
	// Get current user
	user, err := h.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Track changes for audit
	before := h.userToMap(user)

	// Apply updates
	h.applyUserUpdates(req, user)

	// Save user
	if err := h.userRepo.Update(ctx, user); err != nil {
		return nil, nil, fmt.Errorf("failed to update user: %w", err)
	}

	// Create audit log
	auditLog := h.createUserUpdateAudit(ctx, req, user, before)

	return user, auditLog, nil
}

// applyUserUpdates applies the requested updates to the user entity
func (h *UserManagementHelpers) applyUserUpdates(req *UpdateUserRequest, user *entities.User) {
	if req.FirstName != nil {
		user.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		user.LastName = *req.LastName
	}
	if req.DisplayName != nil {
		user.DisplayName = *req.DisplayName
	}
	if req.Avatar != nil {
		user.Avatar = *req.Avatar
	}
	if req.Preferences != nil {
		user.Preferences = *req.Preferences
	}
	user.UpdatedAt = time.Now()
}

// createUserUpdateAudit creates audit log for user update
func (h *UserManagementHelpers) createUserUpdateAudit(ctx context.Context, req *UpdateUserRequest, user *entities.User, before map[string]interface{}) *entities.AuditLog {
	auditLog, _ := entities.NewAuditLog(entities.AuditActionUserUpdated, "user", user.ID, req.RequestContext.ActorID)
	auditLog.IPAddress = req.RequestContext.IPAddress
	auditLog.UserAgent = req.RequestContext.UserAgent
	auditLog.SetChanges(before, h.userToMap(user))

	if err := h.auditRepo.Create(ctx, auditLog); err != nil {
		fmt.Printf("Failed to create audit log: %v\n", err)
	}

	return auditLog
}

// completeUserUpdate completes user update with events and cache clearing
func (h *UserManagementHelpers) completeUserUpdate(ctx context.Context, user *entities.User, auditLog *entities.AuditLog) {
	// Publish event
	_ = h.eventPublisher.Publish("user.updated", map[string]interface{}{
		"user_id": user.ID,
		"changes": auditLog.Changes.Fields,
	})

	// Clear caches
	h.clearUserCaches(ctx, user.ID, user.Email, user.Username)
}

// Helper methods

func (h *UserManagementHelpers) toUserResponse(user *entities.User) *UserResponse {
	// Handle preferences safely
	preferences := user.Preferences

	return &UserResponse{
		ID:                user.ID,
		Email:             user.Email,
		Username:          user.Username,
		FirstName:         user.FirstName,
		LastName:          user.LastName,
		DisplayName:       user.DisplayName,
		Avatar:            user.Avatar,
		Status:            user.Status,
		EmailVerified:     user.EmailVerified,
		MFAEnabled:        user.MFAEnabled,
		MFAType:           user.MFAType,
		Roles:             user.Roles,
		Permissions:       []string{}, // Simplified for now
		LastLoginAt:       user.LastLoginAt,
		PasswordChangedAt: user.PasswordChangedAt,
		Preferences:       preferences,
		CreatedAt:         user.CreatedAt,
		UpdatedAt:         user.UpdatedAt,
	}
}

func (h *UserManagementHelpers) userToMap(user *entities.User) map[string]interface{} {
	return map[string]interface{}{
		"first_name":     user.FirstName,
		"last_name":      user.LastName,
		"display_name":   user.DisplayName,
		"avatar":         user.Avatar,
		"status":         user.Status,
		"email_verified": user.EmailVerified,
	}
}

func (h *UserManagementHelpers) clearUserCaches(ctx context.Context, userID entities.UserID, email, username string) {
	keys := []string{
		fmt.Sprintf("user:%s", userID),
		fmt.Sprintf("user:email:%s", email),
		fmt.Sprintf("user:username:%s", username),
	}
	for _, key := range keys {
		_ = h.cacheRepo.Delete(ctx, key)
	}
}

func (h *UserManagementHelpers) createAuditLog(action entities.AuditAction, resource string, resourceID entities.UserID, reqCtx RequestContext) {
	auditLog, _ := entities.NewAuditLog(action, resource, resourceID, reqCtx.ActorID)
	auditLog.IPAddress = reqCtx.IPAddress
	auditLog.UserAgent = reqCtx.UserAgent
	auditLog.RequestID = reqCtx.RequestID
	auditLog.TraceID = reqCtx.TraceID
	if err := h.auditRepo.Create(context.Background(), auditLog); err != nil {
		log.Printf("Warning: Failed to create audit log: %v", err)
	}
}
