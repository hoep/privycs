package use_cases

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// AuthUseCase handles authentication-related business operations
type AuthUseCase struct {
	userRepo       repositories.UserRepository
	sessionRepo    repositories.SessionRepository
	auditRepo      repositories.AuditLogRepository
	cacheRepo      repositories.CacheRepository
	transactionMgr repositories.TransactionManager
	eventPublisher EventPublisher
	validator      Validator
	mfaService     MFAService
	geoService     GeoLocationService
	helpers        *AuthHelpers
}

// LoginRequest represents a login request
type LoginRequest struct {
	Email          string               `json:"email" validate:"required,email"`
	Password       string               `json:"password" validate:"required"`
	MFACode        string               `json:"mfa_code,omitempty"`
	RememberMe     bool                 `json:"remember_me"`
	DeviceName     string               `json:"device_name,omitempty"`
	SessionType    entities.SessionType `json:"session_type"`
	RequestContext RequestContext       `json:"-"`
}

// LoginResponse represents a login response
type LoginResponse struct {
	User         *UserResponse    `json:"user"`
	Session      *SessionResponse `json:"session"`
	AccessToken  string           `json:"access_token"`
	RefreshToken string           `json:"refresh_token"`
	ExpiresIn    int64            `json:"expires_in"`
	MFARequired  bool             `json:"mfa_required"`
	MFAChallenge *MFAChallenge    `json:"mfa_challenge,omitempty"`
}

// SessionResponse represents a session response
type SessionResponse struct {
	ID             entities.SessionID        `json:"id"`
	Type           entities.SessionType      `json:"type"`
	IPAddress      string                    `json:"ip_address"`
	DeviceName     string                    `json:"device_name,omitempty"`
	Location       *entities.SessionLocation `json:"location,omitempty"`
	LastActivityAt time.Time                 `json:"last_activity_at"`
	ExpiresAt      time.Time                 `json:"expires_at"`
	CreatedAt      time.Time                 `json:"created_at"`
}

// MFAChallenge represents an MFA challenge
type MFAChallenge struct {
	Type        entities.MFAType `json:"type"`
	Challenge   string           `json:"challenge,omitempty"`
	QRCode      string           `json:"qr_code,omitempty"`
	BackupCodes []string         `json:"backup_codes,omitempty"`
}

// RefreshTokenRequest represents a token refresh request
type RefreshTokenRequest struct {
	RefreshToken   string         `json:"refresh_token" validate:"required"`
	RequestContext RequestContext `json:"-"`
}

// LogoutRequest represents a logout request
type LogoutRequest struct {
	SessionID      entities.SessionID `json:"session_id,omitempty"`
	AllSessions    bool               `json:"all_sessions"`
	RequestContext RequestContext     `json:"-"`
}

// EnableMFARequest represents a request to enable MFA
type EnableMFARequest struct {
	UserID           entities.UserID  `json:"-"`
	MFAType          entities.MFAType `json:"mfa_type" validate:"required"`
	VerificationCode string           `json:"verification_code" validate:"required"`
	RequestContext   RequestContext   `json:"-"`
}

// VerifyMFARequest represents a request to verify MFA
type VerifyMFARequest struct {
	SessionID      entities.SessionID `json:"session_id" validate:"required"`
	Code           string             `json:"code" validate:"required"`
	BackupCode     bool               `json:"backup_code"`
	RequestContext RequestContext     `json:"-"`
}

// NewAuthUseCase creates a new auth use case
func NewAuthUseCase(
	userRepo repositories.UserRepository,
	sessionRepo repositories.SessionRepository,
	auditRepo repositories.AuditLogRepository,
	cacheRepo repositories.CacheRepository,
	transactionMgr repositories.TransactionManager,
	eventPublisher EventPublisher,
	validator Validator,
	mfaService MFAService,
	geoService GeoLocationService,
) *AuthUseCase {
	helpers := NewAuthHelpers(
		userRepo, sessionRepo, auditRepo, cacheRepo,
		eventPublisher, mfaService, geoService,
	)

	return &AuthUseCase{
		userRepo:       userRepo,
		sessionRepo:    sessionRepo,
		auditRepo:      auditRepo,
		cacheRepo:      cacheRepo,
		transactionMgr: transactionMgr,
		eventPublisher: eventPublisher,
		validator:      validator,
		mfaService:     mfaService,
		geoService:     geoService,
		helpers:        helpers,
	}
}

// Login authenticates a user and creates a session
func (uc *AuthUseCase) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	// Input validation
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Check rate limiting
	if err := uc.helpers.checkLoginRateLimit(ctx, req.RequestContext.IPAddress); err != nil {
		return nil, err
	}

	// Authenticate user
	user, err := uc.helpers.authenticateUser(ctx, req)
	if err != nil {
		return nil, err
	}

	// Handle MFA requirements
	if user.MFAEnabled && req.MFACode == "" {
		return uc.helpers.createMFAChallenge(ctx, req, user)
	}

	// Verify MFA if provided
	if user.MFAEnabled && req.MFACode != "" {
		if err := uc.helpers.verifyMFACode(ctx, req, user); err != nil {
			return nil, err
		}
	}

	// Create and configure session
	session, err := uc.helpers.createUserSession(ctx, req, user)
	if err != nil {
		return nil, err
	}

	// Complete login process
	if err := uc.helpers.completeLogin(ctx, req, user, session); err != nil {
		return nil, err
	}

	return &LoginResponse{
		User:         uc.helpers.toUserResponse(user),
		Session:      uc.helpers.toSessionResponse(session),
		AccessToken:  session.Token,
		RefreshToken: session.RefreshToken,
		ExpiresIn:    int64(session.IdleTimeout.Seconds()),
		MFARequired:  false,
	}, nil
}

// RefreshToken refreshes an access token
func (uc *AuthUseCase) RefreshToken(ctx context.Context, req *RefreshTokenRequest) (*LoginResponse, error) {
	// Get and validate session
	session, user, err := uc.helpers.validateRefreshToken(ctx, req)
	if err != nil {
		return nil, err
	}

	// Refresh session tokens
	if err := uc.helpers.performTokenRefresh(ctx, req, session); err != nil {
		return nil, err
	}

	// Complete refresh process
	if err := uc.helpers.completeTokenRefresh(ctx, session, user); err != nil {
		return nil, err
	}

	return &LoginResponse{
		User:         uc.helpers.toUserResponse(user),
		Session:      uc.helpers.toSessionResponse(session),
		AccessToken:  session.Token,
		RefreshToken: session.RefreshToken,
		ExpiresIn:    int64(session.IdleTimeout.Seconds()),
		MFARequired:  false,
	}, nil
}

// Logout logs out a user and revokes session(s)
func (uc *AuthUseCase) Logout(ctx context.Context, req *LogoutRequest) error {
	if req.AllSessions {
		return uc.logoutAllSessions(ctx, req)
	}
	return uc.logoutSingleSession(ctx, req)
}

// logoutAllSessions revokes all sessions for a user
func (uc *AuthUseCase) logoutAllSessions(ctx context.Context, req *LogoutRequest) error {
	// Get session to identify user
	session, err := uc.sessionRepo.GetByID(ctx, req.SessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	// Revoke all sessions for user
	if err := uc.sessionRepo.RevokeAllByUser(ctx, session.UserID); err != nil {
		return fmt.Errorf("failed to revoke all sessions: %w", err)
	}

	// Create audit log and publish event
	uc.createLogoutAuditLog(ctx, req, session, "all_sessions")
	_ = uc.eventPublisher.Publish("auth.logout_all", map[string]interface{}{
		"user_id": session.UserID,
	})

	return nil
}

// logoutSingleSession revokes a single session
func (uc *AuthUseCase) logoutSingleSession(ctx context.Context, req *LogoutRequest) error {
	// Get and revoke session
	session, err := uc.sessionRepo.GetByID(ctx, req.SessionID)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	session.Revoke("user_logout")
	if err := uc.sessionRepo.Update(ctx, session); err != nil {
		return fmt.Errorf("failed to revoke session: %w", err)
	}

	// Create audit log and publish event
	uc.createLogoutAuditLog(ctx, req, session, "")
	_ = uc.eventPublisher.Publish("auth.logout", map[string]interface{}{
		"user_id":    session.UserID,
		"session_id": session.ID,
	})

	return nil
}

// createLogoutAuditLog creates audit log for logout operations
func (uc *AuthUseCase) createLogoutAuditLog(ctx context.Context, req *LogoutRequest, session *entities.Session, details string) {
	auditLog, _ := entities.NewAuditLog(entities.AuditActionLogout, "session", session.UserID, session.UserID)
	auditLog.SessionID = session.ID
	auditLog.IPAddress = req.RequestContext.IPAddress
	auditLog.UserAgent = req.RequestContext.UserAgent
	auditLog.SetSuccess(true, details)
	_ = uc.auditRepo.Create(ctx, auditLog)
}

// EnableMFA enables multi-factor authentication for a user
func (uc *AuthUseCase) EnableMFA(ctx context.Context, req *EnableMFARequest) (*MFAChallenge, error) {
	// Get user
	user, err := uc.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Generate MFA secret
	secret, err := uc.mfaService.GenerateSecret(req.MFAType, user.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to generate MFA secret: %w", err)
	}

	// Verify the provided code with the secret
	if !uc.mfaService.VerifyCode(req.MFAType, secret, req.VerificationCode) {
		auditLog7, _ := entities.NewAuditLog(entities.AuditActionMFAEnabled, "user", user.ID, req.RequestContext.ActorID)
		auditLog7.IPAddress = req.RequestContext.IPAddress
		auditLog7.UserAgent = req.RequestContext.UserAgent
		auditLog7.SetSuccess(false, "invalid_verification_code")
		_ = uc.auditRepo.Create(ctx, auditLog7)
		return nil, fmt.Errorf("invalid verification code")
	}

	// Enable MFA for user
	if err := user.EnableMFA(req.MFAType, secret); err != nil {
		return nil, fmt.Errorf("failed to enable MFA: %w", err)
	}

	// Update user
	if err := uc.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	// Create audit log
	auditLog8, _ := entities.NewAuditLog(entities.AuditActionMFAEnabled, "user", user.ID, req.RequestContext.ActorID)
	auditLog8.IPAddress = req.RequestContext.IPAddress
	auditLog8.UserAgent = req.RequestContext.UserAgent
	auditLog8.SetSuccess(true, string(req.MFAType))
	_ = uc.auditRepo.Create(ctx, auditLog8)

	// Publish event
	_ = uc.eventPublisher.Publish("auth.mfa_enabled", map[string]interface{}{
		"user_id":  user.ID,
		"mfa_type": req.MFAType,
	})

	return &MFAChallenge{
		Type:        req.MFAType,
		BackupCodes: user.MFABackupCodes,
	}, nil
}

// VerifyMFA verifies MFA for a session
func (uc *AuthUseCase) VerifyMFA(ctx context.Context, req *VerifyMFARequest) (*LoginResponse, error) {
	// Get session and user
	session, user, err := uc.helpers.getMFASessionAndUser(ctx, req.SessionID)
	if err != nil {
		return nil, err
	}

	// Verify MFA code
	if err := uc.helpers.performMFAVerification(ctx, req, session, user); err != nil {
		return nil, err
	}

	// Complete MFA verification
	if err := uc.helpers.completeMFAVerification(ctx, req, session, user); err != nil {
		return nil, err
	}

	return &LoginResponse{
		User:         uc.helpers.toUserResponse(user),
		Session:      uc.helpers.toSessionResponse(session),
		AccessToken:  session.Token,
		RefreshToken: session.RefreshToken,
		ExpiresIn:    int64(session.IdleTimeout.Seconds()),
		MFARequired:  false,
	}, nil
}

// toUserResponse converts a user entity to a user response DTO
func (uc *AuthUseCase) toUserResponse(user *entities.User) *UserResponse {
	return &UserResponse{
		ID:          user.ID,
		Email:       user.Email,
		Username:    user.Username,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		DisplayName: user.DisplayName,
		Avatar:      user.Avatar,
		Status:      user.Status,
		Roles:       user.Roles,
		Permissions: user.Permissions,
		MFAEnabled:  user.MFAEnabled,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}
}

// toSessionResponse converts a session entity to a session response DTO
func (uc *AuthUseCase) toSessionResponse(session *entities.Session) *SessionResponse {
	return &SessionResponse{
		ID:             session.ID,
		Type:           session.Type,
		IPAddress:      session.IPAddress.String(),
		DeviceName:     session.DeviceName,
		Location:       session.Location,
		LastActivityAt: session.LastActivityAt,
		ExpiresAt:      session.ExpiresAt,
		CreatedAt:      session.CreatedAt,
	}
}

// Note: Helper methods have been moved to auth_use_case_helpers.go
// All complex authentication logic is now handled by the helpers
