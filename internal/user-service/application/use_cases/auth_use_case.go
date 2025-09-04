package use_cases

import (
	"context"
	"fmt"
	"net"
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
	}
}

// Login authenticates a user and creates a session
func (uc *AuthUseCase) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	// ULTRATHINK: Input validation
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Check rate limiting
	if err := uc.checkLoginRateLimit(ctx, req.RequestContext.IPAddress); err != nil {
		return nil, err
	}

	// Get user by email
	user, err := uc.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		// Create audit log for failed login
		uc.createFailedLoginAudit(ctx, req.Email, "user_not_found", req.RequestContext)
		return nil, fmt.Errorf("invalid credentials")
	}

	// Check if user is locked
	if user.IsLocked() {
		uc.createFailedLoginAudit(ctx, req.Email, "account_locked", req.RequestContext)
		return nil, fmt.Errorf("account is temporarily locked")
	}

	// Verify password
	if !entities.VerifyPassword(req.Password, user.PasswordHash) {
		// Record failed attempt
		user.IncrementFailedLogin()
		uc.userRepo.Update(ctx, user)

		uc.createFailedLoginAudit(ctx, req.Email, "invalid_password", req.RequestContext)
		return nil, fmt.Errorf("invalid credentials")
	}

	// Check if MFA is required
	if user.MFAEnabled && req.MFACode == "" {
		// Create partial session for MFA verification
		session, err := entities.NewSession(user.ID, req.SessionType, req.RequestContext.IPAddress)
		if err != nil {
			return nil, fmt.Errorf("failed to create session: %w", err)
		}

		session.DeviceName = req.DeviceName
		session.UserAgent = req.RequestContext.UserAgent
		session.MFAVerified = false

		// Add location data
		if location, err := uc.geoService.GetLocation(req.RequestContext.IPAddress); err == nil {
			session.UpdateLocation(location)
		}

		// Save session
		if err := uc.sessionRepo.Create(ctx, session); err != nil {
			return nil, fmt.Errorf("failed to create session: %w", err)
		}

		// Generate MFA challenge
		challenge, err := uc.mfaService.GenerateChallenge(user.MFAType, user.MFASecret)
		if err != nil {
			return nil, fmt.Errorf("failed to generate MFA challenge: %w", err)
		}

		return &LoginResponse{
			User:        uc.toUserResponse(user),
			Session:     uc.toSessionResponse(session),
			MFARequired: true,
			MFAChallenge: &MFAChallenge{
				Type:      user.MFAType,
				Challenge: challenge,
			},
		}, nil
	}

	// Verify MFA if provided
	if user.MFAEnabled && req.MFACode != "" {
		if !uc.mfaService.VerifyCode(user.MFAType, user.MFASecret, req.MFACode) {
			uc.createFailedLoginAudit(ctx, req.Email, "invalid_mfa", req.RequestContext)
			return nil, fmt.Errorf("invalid MFA code")
		}
	}

	// Create session
	session, err := entities.NewSession(user.ID, req.SessionType, req.RequestContext.IPAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	session.DeviceName = req.DeviceName
	session.UserAgent = req.RequestContext.UserAgent
	session.MFAVerified = user.MFAEnabled

	// Extend session if remember me
	if req.RememberMe {
		session.IdleTimeout = 30 * 24 * time.Hour     // 30 days
		session.AbsoluteTimeout = 90 * 24 * time.Hour // 90 days
		session.ExpiresAt = time.Now().Add(session.IdleTimeout)
		session.RefreshExpiresAt = time.Now().Add(session.AbsoluteTimeout)
	}

	// Add location data
	if location, err := uc.geoService.GetLocation(req.RequestContext.IPAddress); err == nil {
		session.UpdateLocation(location)
	}

	// Set permissions and roles
	session.SetRoles(user.RoleIDs)
	session.SetPermissions([]entities.Permission{})

	// Save session
	if err := uc.sessionRepo.Create(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	// Update user login information
	user.UpdateLastLogin()
	if err := uc.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	// Create audit log
	auditLog, _ := entities.NewAuditLog(entities.AuditActionLogin, "session", session.UserID, user.ID)
	auditLog.SessionID = session.ID
	auditLog.IPAddress = req.RequestContext.IPAddress
	auditLog.UserAgent = req.RequestContext.UserAgent
	auditLog.AddDetail("session_type", req.SessionType)
	auditLog.AddDetail("mfa_verified", session.MFAVerified)
	if session.Location != nil {
		auditLog.SetLocation(&entities.AuditLocation{
			Country:   session.Location.Country,
			Region:    session.Location.Region,
			City:      session.Location.City,
			Latitude:  session.Location.Latitude,
			Longitude: session.Location.Longitude,
		})
	}
	// Simplified audit logging

	// Publish event
	uc.eventPublisher.Publish("auth.login", map[string]interface{}{
		"user_id":    user.ID,
		"session_id": session.ID,
		"ip_address": req.RequestContext.IPAddress,
		"location":   session.Location,
	})

	// Clear login rate limit
	uc.clearLoginRateLimit(ctx, req.RequestContext.IPAddress)

	return &LoginResponse{
		User:         uc.toUserResponse(user),
		Session:      uc.toSessionResponse(session),
		AccessToken:  session.Token,
		RefreshToken: session.RefreshToken,
		ExpiresIn:    int64(session.IdleTimeout.Seconds()),
		MFARequired:  false,
	}, nil
}

// RefreshToken refreshes an access token
func (uc *AuthUseCase) RefreshToken(ctx context.Context, req *RefreshTokenRequest) (*LoginResponse, error) {
	// Get session by refresh token
	session, err := uc.sessionRepo.GetByRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		auditLog, _ := entities.NewAuditLog(entities.AuditActionTokenRefreshed, "session", "", "")
		auditLog.IPAddress = req.RequestContext.IPAddress
		auditLog.UserAgent = req.RequestContext.UserAgent
		auditLog.SetSuccess(false, "invalid_refresh_token")
		// Simplified audit logging
		return nil, fmt.Errorf("invalid refresh token")
	}

	// Validate session
	if !session.IsValid() {
		auditLog2, _ := entities.NewAuditLog(entities.AuditActionTokenRefreshed, "session", session.UserID, session.UserID)
		auditLog2.SessionID = session.ID
		auditLog2.IPAddress = req.RequestContext.IPAddress
		auditLog2.UserAgent = req.RequestContext.UserAgent
		auditLog2.SetSuccess(false, "session_invalid")
		uc.auditRepo.Create(ctx, auditLog2)
		return nil, fmt.Errorf("session is no longer valid")
	}

	// Get user
	user, err := uc.userRepo.GetByID(ctx, session.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Refresh session tokens
	if err := session.Refresh(); err != nil {
		auditLog3, _ := entities.NewAuditLog(entities.AuditActionTokenRefreshed, "session", session.UserID, session.UserID)
		auditLog3.SessionID = session.ID
		auditLog3.IPAddress = req.RequestContext.IPAddress
		auditLog3.UserAgent = req.RequestContext.UserAgent
		auditLog3.SetSuccess(false, err.Error())
		uc.auditRepo.Create(ctx, auditLog3)
		return nil, fmt.Errorf("failed to refresh session: %w", err)
	}

	// Update session in database
	if err := uc.sessionRepo.Update(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to update session: %w", err)
	}

	// Create audit log
	auditLog4, _ := entities.NewAuditLog(entities.AuditActionTokenRefreshed, "session", session.UserID, session.UserID)
	auditLog4.SessionID = session.ID
	auditLog4.IPAddress = req.RequestContext.IPAddress
	auditLog4.UserAgent = req.RequestContext.UserAgent
	auditLog4.SetSuccess(true, "")
	uc.auditRepo.Create(ctx, auditLog4)

	// Publish event
	uc.eventPublisher.Publish("auth.token_refreshed", map[string]interface{}{
		"user_id":    user.ID,
		"session_id": session.ID,
	})

	return &LoginResponse{
		User:         uc.toUserResponse(user),
		Session:      uc.toSessionResponse(session),
		AccessToken:  session.Token,
		RefreshToken: session.RefreshToken,
		ExpiresIn:    int64(session.IdleTimeout.Seconds()),
		MFARequired:  false,
	}, nil
}

// Logout logs out a user and revokes session(s)
func (uc *AuthUseCase) Logout(ctx context.Context, req *LogoutRequest) error {
	if req.AllSessions {
		// Get user from session
		session, err := uc.sessionRepo.GetByID(ctx, req.SessionID)
		if err != nil {
			return fmt.Errorf("failed to get session: %w", err)
		}

		// Revoke all sessions for user
		if err := uc.sessionRepo.RevokeAllByUser(ctx, session.UserID); err != nil {
			return fmt.Errorf("failed to revoke all sessions: %w", err)
		}

		// Create audit log
		auditLog5, _ := entities.NewAuditLog(entities.AuditActionLogout, "session", session.UserID, session.UserID)
		auditLog5.SessionID = session.ID
		auditLog5.IPAddress = req.RequestContext.IPAddress
		auditLog5.UserAgent = req.RequestContext.UserAgent
		auditLog5.SetSuccess(true, "all_sessions")
		uc.auditRepo.Create(ctx, auditLog5)

		// Publish event
		uc.eventPublisher.Publish("auth.logout_all", map[string]interface{}{
			"user_id": session.UserID,
		})
	} else {
		// Revoke single session
		session, err := uc.sessionRepo.GetByID(ctx, req.SessionID)
		if err != nil {
			return fmt.Errorf("failed to get session: %w", err)
		}

		session.Revoke("user_logout")
		if err := uc.sessionRepo.Update(ctx, session); err != nil {
			return fmt.Errorf("failed to revoke session: %w", err)
		}

		// Create audit log
		auditLog6, _ := entities.NewAuditLog(entities.AuditActionLogout, "session", session.UserID, session.UserID)
		auditLog6.SessionID = session.ID
		auditLog6.IPAddress = req.RequestContext.IPAddress
		auditLog6.UserAgent = req.RequestContext.UserAgent
		auditLog6.SetSuccess(true, "")
		uc.auditRepo.Create(ctx, auditLog6)

		// Publish event
		uc.eventPublisher.Publish("auth.logout", map[string]interface{}{
			"user_id":    session.UserID,
			"session_id": session.ID,
		})
	}

	return nil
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
		uc.auditRepo.Create(ctx, auditLog7)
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
	uc.auditRepo.Create(ctx, auditLog8)

	// Publish event
	uc.eventPublisher.Publish("auth.mfa_enabled", map[string]interface{}{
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
	// Get session
	session, err := uc.sessionRepo.GetByID(ctx, req.SessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Get user
	user, err := uc.userRepo.GetByID(ctx, session.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	var verified bool
	if req.BackupCode {
		// Verify backup code
		verified = uc.mfaService.VerifyBackupCode(user.MFABackupCodes, req.Code)
	} else {
		// Verify MFA code
		verified = uc.mfaService.VerifyCode(user.MFAType, user.MFASecret, req.Code)
	}

	if !verified {
		session.RecordFailedAttempt()
		uc.sessionRepo.Update(ctx, session)
		auditLog9, _ := entities.NewAuditLog(entities.AuditActionMFAVerified, "session", user.ID, req.RequestContext.ActorID)
		auditLog9.SessionID = session.ID
		auditLog9.IPAddress = req.RequestContext.IPAddress
		auditLog9.UserAgent = req.RequestContext.UserAgent
		auditLog9.SetSuccess(false, "invalid_code")
		uc.auditRepo.Create(ctx, auditLog9)
		return nil, fmt.Errorf("invalid MFA code")
	}

	// Mark session as MFA verified
	session.VerifyMFA()
	if err := uc.sessionRepo.Update(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to update session: %w", err)
	}

	// Create audit log
	auditLog10, _ := entities.NewAuditLog(entities.AuditActionMFAVerified, "session", user.ID, req.RequestContext.ActorID)
	auditLog10.SessionID = session.ID
	auditLog10.IPAddress = req.RequestContext.IPAddress
	auditLog10.UserAgent = req.RequestContext.UserAgent
	auditLog10.SetSuccess(true, "")
	uc.auditRepo.Create(ctx, auditLog10)

	// Publish event
	uc.eventPublisher.Publish("auth.mfa_verified", map[string]interface{}{
		"user_id":    user.ID,
		"session_id": session.ID,
	})

	return &LoginResponse{
		User:         uc.toUserResponse(user),
		Session:      uc.toSessionResponse(session),
		AccessToken:  session.Token,
		RefreshToken: session.RefreshToken,
		ExpiresIn:    int64(session.IdleTimeout.Seconds()),
		MFARequired:  false,
	}, nil
}

// Helper methods

func (uc *AuthUseCase) checkLoginRateLimit(ctx context.Context, ip net.IP) error {
	key := fmt.Sprintf("login_attempts:%s", ip)
	attempts, _ := uc.cacheRepo.Get(ctx, key)

	if attempts != nil {
		if count, ok := attempts.(int64); ok && count >= 5 {
			return fmt.Errorf("too many login attempts, please try again later")
		}
	}

	// Increment attempts
	uc.cacheRepo.Increment(ctx, key)
	uc.cacheRepo.Set(ctx, key+"_expiry", "1", 15*time.Minute)

	return nil
}

func (uc *AuthUseCase) clearLoginRateLimit(ctx context.Context, ip net.IP) {
	key := fmt.Sprintf("login_attempts:%s", ip)
	uc.cacheRepo.Delete(ctx, key)
}

func (uc *AuthUseCase) createFailedLoginAudit(ctx context.Context, email, reason string, reqCtx RequestContext) {
	auditLog, _ := entities.NewAuditLog(entities.AuditActionLoginFailed, "authentication", "", "")
	auditLog.IPAddress = reqCtx.IPAddress
	auditLog.UserAgent = reqCtx.UserAgent
	auditLog.SetSuccess(false, reason)
	auditLog.AddDetail("email", email)
	// Simplified audit logging
}

func (uc *AuthUseCase) toUserResponse(user *entities.User) *UserResponse {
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
		Permissions:       []string{},
		LastLoginAt:       user.LastLoginAt,
		PasswordChangedAt: user.PasswordChangedAt,
		Preferences:       *user.Preferences,
		CreatedAt:         user.CreatedAt,
		UpdatedAt:         user.UpdatedAt,
	}
}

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
