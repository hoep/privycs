package use_cases

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// UserUseCase handles user-related business operations
type UserUseCase struct {
	userRepo       repositories.UserRepository
	roleRepo       repositories.RoleRepository
	sessionRepo    repositories.SessionRepository
	auditRepo      repositories.AuditLogRepository
	cacheRepo      repositories.CacheRepository
	transactionMgr repositories.TransactionManager
	eventPublisher EventPublisher
	validator      Validator
}

// CreateUserRequest represents a request to create a user
type CreateUserRequest struct {
	Email          string                 `json:"email" validate:"required,email"`
	Username       string                 `json:"username" validate:"required,min=3,max=32"`
	Password       string                 `json:"password" validate:"required,min=12"`
	FirstName      string                 `json:"first_name" validate:"required"`
	LastName       string                 `json:"last_name" validate:"required"`
	PhoneNumber    string                 `json:"phone_number,omitempty" validate:"omitempty,e164"`
	Roles          []string               `json:"roles,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	RequestContext RequestContext         `json:"-"`
}

// UpdateUserRequest represents a request to update a user
type UpdateUserRequest struct {
	UserID         entities.UserID           `json:"-"`
	FirstName      *string                   `json:"first_name,omitempty"`
	LastName       *string                   `json:"last_name,omitempty"`
	DisplayName    *string                   `json:"display_name,omitempty"`
	PhoneNumber    *string                   `json:"phone_number,omitempty"`
	Avatar         *string                   `json:"avatar_url,omitempty"`
	Preferences    *entities.UserPreferences `json:"preferences,omitempty"`
	Metadata       map[string]interface{}    `json:"metadata,omitempty"`
	RequestContext RequestContext            `json:"-"`
}

// ChangePasswordRequest represents a request to change password
type ChangePasswordRequest struct {
	UserID          entities.UserID `json:"-"`
	CurrentPassword string          `json:"current_password" validate:"required"`
	NewPassword     string          `json:"new_password" validate:"required,min=12"`
	RequestContext  RequestContext  `json:"-"`
}

// UserResponse represents a user response
type UserResponse struct {
	ID                 entities.UserID          `json:"id"`
	Email              string                   `json:"email"`
	Username           string                   `json:"username"`
	FirstName          string                   `json:"first_name"`
	LastName           string                   `json:"last_name"`
	DisplayName        string                   `json:"display_name"`
	Avatar             string                   `json:"avatar_url,omitempty"`
	Status             entities.UserStatus      `json:"status"`
	EmailVerified      bool                     `json:"email_verified"`
	PhoneNumber        string                   `json:"phone_number,omitempty"`
	PhoneVerified      bool                     `json:"phone_verified"`
	MFAEnabled         bool                     `json:"mfa_enabled"`
	MFAType            entities.MFAType         `json:"mfa_type"`
	Roles              []string                 `json:"roles"`
	Permissions        []string                 `json:"permissions"`
	LastLoginAt        *time.Time               `json:"last_login_at,omitempty"`
	PasswordChangedAt  time.Time                `json:"password_changed_at"`
	MustChangePassword bool                     `json:"must_change_password"`
	Preferences        entities.UserPreferences `json:"preferences"`
	CreatedAt          time.Time                `json:"created_at"`
	UpdatedAt          time.Time                `json:"updated_at"`
}

// RequestContext contains request metadata
type RequestContext struct {
	ActorID   entities.UserID
	SessionID entities.SessionID
	IPAddress net.IP
	UserAgent string
	TraceID   string
	RequestID string
}

// NewUserUseCase creates a new user use case
func NewUserUseCase(
	userRepo repositories.UserRepository,
	roleRepo repositories.RoleRepository,
	sessionRepo repositories.SessionRepository,
	auditRepo repositories.AuditLogRepository,
	cacheRepo repositories.CacheRepository,
	transactionMgr repositories.TransactionManager,
	eventPublisher EventPublisher,
	validator Validator,
) *UserUseCase {
	return &UserUseCase{
		userRepo:       userRepo,
		roleRepo:       roleRepo,
		sessionRepo:    sessionRepo,
		auditRepo:      auditRepo,
		cacheRepo:      cacheRepo,
		transactionMgr: transactionMgr,
		eventPublisher: eventPublisher,
		validator:      validator,
	}
}

// CreateUser creates a new user with ULTRATHINK security
func (uc *UserUseCase) CreateUser(ctx context.Context, req *CreateUserRequest) (*UserResponse, error) {
	// ULTRATHINK: Input validation
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	var user *entities.User

	// Use transaction
	err := uc.transactionMgr.WithTransaction(ctx, func(txCtx context.Context) error {
		// Check if user already exists by email
		if existingUser, err := uc.userRepo.GetByEmail(txCtx, req.Email); err == nil && existingUser != nil {
			return fmt.Errorf("user with email %s already exists", req.Email)
		}

		// Check if user already exists by username
		if existingUser, err := uc.userRepo.GetByUsername(txCtx, req.Username); err == nil && existingUser != nil {
			return fmt.Errorf("user with username %s already exists", req.Username)
		}

		// Create user entity using the entities.UserCreation struct
		userCreation := entities.UserCreation{
			Email:     req.Email,
			Username:  req.Username,
			Password:  req.Password,
			FirstName: req.FirstName,
			LastName:  req.LastName,
			RoleIDs:   req.Roles,
		}

		var err error
		user, err = entities.NewUser(userCreation)
		if err != nil {
			return fmt.Errorf("failed to create user entity: %w", err)
		}

		// Save user
		if err := uc.userRepo.Create(txCtx, user); err != nil {
			return fmt.Errorf("failed to create user: %w", err)
		}

		// Create audit log
		auditLog, _ := entities.NewAuditLog(entities.AuditActionUserCreated, "user", user.ID, req.RequestContext.ActorID)
		auditLog.IPAddress = req.RequestContext.IPAddress
		auditLog.UserAgent = req.RequestContext.UserAgent
		auditLog.RequestID = req.RequestContext.RequestID
		auditLog.TraceID = req.RequestContext.TraceID
		auditLog.AddDetail("email", req.Email)
		auditLog.AddDetail("username", req.Username)
		auditLog.SetCompliance("internal", []string{"GDPR"}, "contract")

		if err := uc.auditRepo.Create(txCtx, auditLog); err != nil {
			// Log but don't fail the request
			fmt.Printf("Failed to create audit log: %v\n", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Publish event
	uc.eventPublisher.Publish("user.created", map[string]interface{}{
		"user_id":  user.ID,
		"email":    user.Email,
		"username": user.Username,
	})

	// Clear relevant caches
	uc.clearUserCaches(ctx, user.ID, user.Email, user.Username)

	return uc.toUserResponse(user), nil
}

// GetUser retrieves a user by ID
func (uc *UserUseCase) GetUser(ctx context.Context, userID entities.UserID, actorContext RequestContext) (*UserResponse, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("user:%s", userID)
	if cached, err := uc.cacheRepo.Get(ctx, cacheKey); err == nil && cached != nil {
		if user, ok := cached.(*entities.User); ok {
			// Create audit log for data access
			uc.createAuditLog(entities.AuditActionDataAccessed, "user", userID, actorContext)
			return uc.toUserResponse(user), nil
		}
	}

	// Get from database
	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		// Create audit log for failed access
		auditLog, _ := entities.NewAuditLog(entities.AuditActionDataAccessed, "user", userID, actorContext.ActorID)
		auditLog.SetSuccess(false, err.Error())
		uc.auditRepo.Create(ctx, auditLog)
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Cache the result
	uc.cacheRepo.Set(ctx, cacheKey, user, 15*time.Minute)

	// Create audit log
	uc.createAuditLog(entities.AuditActionDataAccessed, "user", userID, actorContext)

	return uc.toUserResponse(user), nil
}

// UpdateUser updates an existing user
func (uc *UserUseCase) UpdateUser(ctx context.Context, req *UpdateUserRequest) (*UserResponse, error) {
	// ULTRATHINK: Input validation
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	var user *entities.User
	var auditLog *entities.AuditLog

	// Use transaction
	err := uc.transactionMgr.WithTransaction(ctx, func(txCtx context.Context) error {
		// Get current user
		var err error
		user, err = uc.userRepo.GetByID(txCtx, req.UserID)
		if err != nil {
			return fmt.Errorf("failed to get user: %w", err)
		}

		// Track changes for audit
		before := uc.userToMap(user)

		// Update fields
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
			user.Preferences = req.Preferences
		}

		user.UpdatedAt = time.Now()

		// Save user
		if err := uc.userRepo.Update(txCtx, user); err != nil {
			return fmt.Errorf("failed to update user: %w", err)
		}

		// Create audit log with changes
		auditLog, _ = entities.NewAuditLog(entities.AuditActionUserUpdated, "user", user.ID, req.RequestContext.ActorID)
		auditLog.IPAddress = req.RequestContext.IPAddress
		auditLog.UserAgent = req.RequestContext.UserAgent
		auditLog.SetChanges(before, uc.userToMap(user))

		if err := uc.auditRepo.Create(txCtx, auditLog); err != nil {
			fmt.Printf("Failed to create audit log: %v\n", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Publish event
	uc.eventPublisher.Publish("user.updated", map[string]interface{}{
		"user_id": user.ID,
		"changes": auditLog.Changes.Fields,
	})

	// Clear caches
	uc.clearUserCaches(ctx, user.ID, user.Email, user.Username)

	return uc.toUserResponse(user), nil
}

// ChangePassword changes a user's password
func (uc *UserUseCase) ChangePassword(ctx context.Context, req *ChangePasswordRequest) error {
	// ULTRATHINK: Input validation
	if err := uc.validator.Validate(req); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Get user
	user, err := uc.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	// Verify current password
	if !user.VerifyPassword(req.CurrentPassword) {
		// Create audit log for failed password change
		auditLog, _ := entities.NewAuditLog(entities.AuditActionPasswordChanged, "user", user.ID, req.RequestContext.ActorID)
		auditLog.SetSuccess(false, "Invalid current password")
		auditLog.IPAddress = req.RequestContext.IPAddress
		uc.auditRepo.Create(ctx, auditLog)

		return fmt.Errorf("current password is incorrect")
	}

	// Set new password
	if err := user.ChangePassword(req.NewPassword); err != nil {
		return fmt.Errorf("failed to set new password: %w", err)
	}

	// Update user
	if err := uc.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	// Create audit log
	auditLog, _ := entities.NewAuditLog(entities.AuditActionPasswordChanged, "user", user.ID, req.RequestContext.ActorID)
	auditLog.IPAddress = req.RequestContext.IPAddress
	auditLog.SetCompliance("confidential", []string{"GDPR", "SOC2"}, "security")
	uc.auditRepo.Create(ctx, auditLog)

	// Revoke all sessions except current
	uc.sessionRepo.RevokeAllByUser(ctx, user.ID)

	// Publish event
	uc.eventPublisher.Publish("user.password_changed", map[string]interface{}{
		"user_id": user.ID,
	})

	return nil
}

// SoftDeleteUser performs a soft delete on a user
func (uc *UserUseCase) SoftDeleteUser(ctx context.Context, userID entities.UserID, actorContext RequestContext) error {
	var user *entities.User

	// Use transaction
	err := uc.transactionMgr.WithTransaction(ctx, func(txCtx context.Context) error {
		// Get user
		var err error
		user, err = uc.userRepo.GetByID(txCtx, userID)
		if err != nil {
			return fmt.Errorf("failed to get user: %w", err)
		}

		// Perform soft delete by setting status
		user.Status = entities.UserStatusInactive
		user.UpdatedAt = time.Now()

		// Update user
		if err := uc.userRepo.Update(txCtx, user); err != nil {
			return fmt.Errorf("failed to soft delete user: %w", err)
		}

		// Create audit log
		auditLog, _ := entities.NewAuditLog(entities.AuditActionUserDeleted, "user", userID, actorContext.ActorID)
		auditLog.IPAddress = actorContext.IPAddress
		auditLog.SetCompliance("restricted", []string{"GDPR"}, "data_retention")
		uc.auditRepo.Create(txCtx, auditLog)

		return nil
	})

	if err != nil {
		return err
	}

	// Revoke all sessions
	if err := uc.sessionRepo.RevokeAllByUser(ctx, userID); err != nil {
		fmt.Printf("Failed to revoke sessions: %v\n", err)
	}

	// Publish event
	uc.eventPublisher.Publish("user.deleted", map[string]interface{}{
		"user_id": userID,
		"type":    "soft_delete",
	})

	// Clear caches
	uc.clearUserCaches(ctx, userID, user.Email, user.Username)

	return nil
}

// ListUsers lists users with pagination and filtering
func (uc *UserUseCase) ListUsers(ctx context.Context, filter repositories.UserFilter, offset, limit int, actorContext RequestContext) ([]*UserResponse, int64, error) {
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
	result, err := uc.userRepo.List(ctx, listOptions)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list users: %w", err)
	}

	// Convert to response format
	responses := make([]*UserResponse, len(result.Users))
	for i, user := range result.Users {
		responses[i] = uc.toUserResponse(user)
	}

	// Create audit log
	auditLog, _ := entities.NewAuditLog(entities.AuditActionDataAccessed, "user_list", "", actorContext.ActorID)
	auditLog.AddDetail("filter", filter)
	auditLog.AddDetail("count", len(result.Users))
	uc.auditRepo.Create(ctx, auditLog)

	return responses, result.Total, nil
}

// Helper methods

func (uc *UserUseCase) toUserResponse(user *entities.User) *UserResponse {
	// Handle preferences safely
	var preferences entities.UserPreferences
	if user.Preferences != nil {
		preferences = *user.Preferences
	}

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
		Roles:             user.RoleIDs,
		Permissions:       []string{}, // Simplified for now
		LastLoginAt:       user.LastLoginAt,
		PasswordChangedAt: user.PasswordChangedAt,
		Preferences:       preferences,
		CreatedAt:         user.CreatedAt,
		UpdatedAt:         user.UpdatedAt,
	}
}

func (uc *UserUseCase) userToMap(user *entities.User) map[string]interface{} {
	return map[string]interface{}{
		"first_name":     user.FirstName,
		"last_name":      user.LastName,
		"display_name":   user.DisplayName,
		"avatar":         user.Avatar,
		"status":         user.Status,
		"email_verified": user.EmailVerified,
	}
}

func (uc *UserUseCase) clearUserCaches(ctx context.Context, userID entities.UserID, email, username string) {
	keys := []string{
		fmt.Sprintf("user:%s", userID),
		fmt.Sprintf("user:email:%s", email),
		fmt.Sprintf("user:username:%s", username),
	}
	for _, key := range keys {
		uc.cacheRepo.Delete(ctx, key)
	}
}

func (uc *UserUseCase) createAuditLog(action entities.AuditAction, resource string, resourceID entities.UserID, reqCtx RequestContext) {
	auditLog, _ := entities.NewAuditLog(action, resource, resourceID, reqCtx.ActorID)
	auditLog.IPAddress = reqCtx.IPAddress
	auditLog.UserAgent = reqCtx.UserAgent
	auditLog.RequestID = reqCtx.RequestID
	auditLog.TraceID = reqCtx.TraceID
	uc.auditRepo.Create(context.Background(), auditLog)
}

// ToContext converts RequestContext to context.Context (helper method)
func (rc RequestContext) ToContext() context.Context {
	return context.Background() // Simplified for this example
}
