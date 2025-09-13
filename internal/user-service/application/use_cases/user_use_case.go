package use_cases

import (
	"context"
	"net"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// UserUseCase handles user-related business operations
type UserUseCase struct {
	creationHelpers   *UserCreationHelpers
	managementHelpers *UserManagementHelpers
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
	// Initialize helper components
	creationHelpers := NewUserCreationHelpers(
		userRepo,
		auditRepo,
		cacheRepo,
		transactionMgr,
		eventPublisher,
		validator,
	)

	managementHelpers := NewUserManagementHelpers(
		userRepo,
		sessionRepo,
		auditRepo,
		cacheRepo,
		transactionMgr,
		eventPublisher,
		validator,
	)

	return &UserUseCase{
		creationHelpers:   creationHelpers,
		managementHelpers: managementHelpers,
	}
}

// CreateUser creates a new user with enterprise security
func (uc *UserUseCase) CreateUser(ctx context.Context, req *CreateUserRequest) (*UserResponse, error) {
	return uc.creationHelpers.CreateUser(ctx, req)
}

// GetUser retrieves a user by ID
func (uc *UserUseCase) GetUser(ctx context.Context, userID entities.UserID, actorContext RequestContext) (*UserResponse, error) {
	return uc.managementHelpers.GetUser(ctx, userID, actorContext)
}

// UpdateUser updates an existing user
func (uc *UserUseCase) UpdateUser(ctx context.Context, req *UpdateUserRequest) (*UserResponse, error) {
	return uc.managementHelpers.UpdateUser(ctx, req)
}

// ChangePassword changes a user's password
func (uc *UserUseCase) ChangePassword(ctx context.Context, req *ChangePasswordRequest) error {
	return uc.managementHelpers.ChangePassword(ctx, req)
}

// SoftDeleteUser performs a soft delete on a user
func (uc *UserUseCase) SoftDeleteUser(ctx context.Context, userID entities.UserID, actorContext RequestContext) error {
	return uc.managementHelpers.SoftDeleteUser(ctx, userID, actorContext)
}

// ListUsers lists users with pagination and filtering
func (uc *UserUseCase) ListUsers(ctx context.Context, filter repositories.UserFilter, offset, limit int, actorContext RequestContext) ([]*UserResponse, int64, error) {
	return uc.managementHelpers.ListUsers(ctx, filter, offset, limit, actorContext)
}

// ToContext converts RequestContext to context.Context (helper method)
func (rc RequestContext) ToContext() context.Context {
	return context.Background() // Simplified for this example
}
