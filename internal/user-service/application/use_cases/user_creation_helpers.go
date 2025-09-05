package use_cases

import (
	"context"
	"fmt"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// UserCreationHelpers provides helper functions for user creation operations
type UserCreationHelpers struct {
	userRepo       repositories.UserRepository
	auditRepo      repositories.AuditLogRepository
	cacheRepo      repositories.CacheRepository
	transactionMgr repositories.TransactionManager
	eventPublisher EventPublisher
	validator      Validator
}

// NewUserCreationHelpers creates a new user creation helpers instance
func NewUserCreationHelpers(
	userRepo repositories.UserRepository,
	auditRepo repositories.AuditLogRepository,
	cacheRepo repositories.CacheRepository,
	transactionMgr repositories.TransactionManager,
	eventPublisher EventPublisher,
	validator Validator,
) *UserCreationHelpers {
	return &UserCreationHelpers{
		userRepo:       userRepo,
		auditRepo:      auditRepo,
		cacheRepo:      cacheRepo,
		transactionMgr: transactionMgr,
		eventPublisher: eventPublisher,
		validator:      validator,
	}
}

// CreateUser creates a new user with ULTRATHINK security
func (h *UserCreationHelpers) CreateUser(ctx context.Context, req *CreateUserRequest) (*UserResponse, error) {
	// ULTRATHINK: Input validation
	if err := h.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	var user *entities.User

	// Create user in transaction
	err := h.transactionMgr.WithTransaction(ctx, func(txCtx context.Context) error {
		var err error
		user, err = h.validateAndCreateUser(txCtx, req)
		return err
	})

	if err != nil {
		return nil, err
	}

	// Complete user creation process
	h.completeUserCreation(ctx, user)

	return h.toUserResponse(user), nil
}

// validateAndCreateUser validates uniqueness and creates user entity
func (h *UserCreationHelpers) validateAndCreateUser(ctx context.Context, req *CreateUserRequest) (*entities.User, error) {
	// Check if user already exists by email
	if existingUser, err := h.userRepo.GetByEmail(ctx, req.Email); err == nil && existingUser != nil {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}

	// Check if user already exists by username
	if existingUser, err := h.userRepo.GetByUsername(ctx, req.Username); err == nil && existingUser != nil {
		return nil, fmt.Errorf("user with username %s already exists", req.Username)
	}

	// Create and save user
	user, err := h.createAndSaveUser(ctx, req)
	if err != nil {
		return nil, err
	}

	// Create audit log
	h.createUserCreationAudit(ctx, req, user)

	return user, nil
}

// createAndSaveUser creates user entity and saves to repository
func (h *UserCreationHelpers) createAndSaveUser(ctx context.Context, req *CreateUserRequest) (*entities.User, error) {
	// Create user entity
	creation := entities.UserCreation{
		Email:     req.Email,
		Username:  req.Username,
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		RoleIDs:   req.Roles,
	}
	user, err := entities.NewUser(creation)
	if err != nil {
		return nil, fmt.Errorf("failed to create user entity: %w", err)
	}

	// Set additional user properties
	user.DisplayName = req.FirstName + " " + req.LastName

	// Save user
	if err := h.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// createUserCreationAudit creates audit log for user creation
func (h *UserCreationHelpers) createUserCreationAudit(ctx context.Context, req *CreateUserRequest, user *entities.User) {
	auditLog, _ := entities.NewAuditLog(entities.AuditActionUserCreated, "user", user.ID, req.RequestContext.ActorID)
	auditLog.IPAddress = req.RequestContext.IPAddress
	auditLog.UserAgent = req.RequestContext.UserAgent
	auditLog.RequestID = req.RequestContext.RequestID
	auditLog.TraceID = req.RequestContext.TraceID
	auditLog.AddDetail("email", req.Email)
	auditLog.AddDetail("username", req.Username)
	auditLog.SetCompliance("internal", []string{"GDPR"}, "contract")

	if err := h.auditRepo.Create(ctx, auditLog); err != nil {
		fmt.Printf("Failed to create audit log: %v\n", err)
	}
}

// completeUserCreation completes user creation with events and cache clearing
func (h *UserCreationHelpers) completeUserCreation(ctx context.Context, user *entities.User) {
	// Publish event
	h.eventPublisher.Publish("user.created", map[string]interface{}{
		"user_id":  user.ID,
		"email":    user.Email,
		"username": user.Username,
	})

	// Clear relevant caches
	h.clearUserCaches(ctx, user.ID, user.Email, user.Username)
}

// clearUserCaches clears user-related cache entries
func (h *UserCreationHelpers) clearUserCaches(ctx context.Context, userID entities.UserID, email, username string) {
	keys := []string{
		fmt.Sprintf("user:%s", userID),
		fmt.Sprintf("user:email:%s", email),
		fmt.Sprintf("user:username:%s", username),
	}
	for _, key := range keys {
		h.cacheRepo.Delete(ctx, key)
	}
}

// toUserResponse converts user entity to response DTO
func (h *UserCreationHelpers) toUserResponse(user *entities.User) *UserResponse {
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
