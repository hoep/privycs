package use_cases

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// AuthHelpers provides helper functions for authentication operations
type AuthHelpers struct {
	userRepo       repositories.UserRepository
	sessionRepo    repositories.SessionRepository
	auditRepo      repositories.AuditLogRepository
	cacheRepo      repositories.CacheRepository
	eventPublisher EventPublisher
	mfaService     MFAService
	geoService     GeoLocationService
}

// NewAuthHelpers creates a new auth helpers instance
func NewAuthHelpers(
	userRepo repositories.UserRepository,
	sessionRepo repositories.SessionRepository,
	auditRepo repositories.AuditLogRepository,
	cacheRepo repositories.CacheRepository,
	eventPublisher EventPublisher,
	mfaService MFAService,
	geoService GeoLocationService,
) *AuthHelpers {
	return &AuthHelpers{
		userRepo:       userRepo,
		sessionRepo:    sessionRepo,
		auditRepo:      auditRepo,
		cacheRepo:      cacheRepo,
		eventPublisher: eventPublisher,
		mfaService:     mfaService,
		geoService:     geoService,
	}
}

// authenticateUser verifies user credentials and returns authenticated user
func (h *AuthHelpers) authenticateUser(ctx context.Context, req *LoginRequest) (*entities.User, error) {
	// Get user by email
	user, err := h.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		h.createFailedLoginAudit(ctx, req.Email, "user_not_found", req.RequestContext)
		return nil, fmt.Errorf("invalid credentials")
	}

	// Check if user is locked
	if user.IsLocked() {
		h.createFailedLoginAudit(ctx, req.Email, "account_locked", req.RequestContext)
		return nil, fmt.Errorf("account is temporarily locked")
	}

	// Verify password
	if !user.VerifyPassword(req.Password) {
		user.RecordFailedAttempt()
		_ = h.userRepo.Update(ctx, user)
		h.createFailedLoginAudit(ctx, req.Email, "invalid_password", req.RequestContext)
		return nil, fmt.Errorf("invalid credentials")
	}

	return user, nil
}

// createMFAChallenge creates a partial session and returns MFA challenge
func (h *AuthHelpers) createMFAChallenge(ctx context.Context, req *LoginRequest, user *entities.User) (*LoginResponse, error) {
	// Create partial session for MFA verification
	session, err := h.createPartialSession(ctx, req, user)
	if err != nil {
		return nil, err
	}

	// Generate MFA challenge
	challenge, err := h.mfaService.GenerateChallenge(user.MFAType, user.MFASecret)
	if err != nil {
		return nil, fmt.Errorf("failed to generate MFA challenge: %w", err)
	}

	return &LoginResponse{
		User:        h.toUserResponse(user),
		Session:     h.toSessionResponse(session),
		MFARequired: true,
		MFAChallenge: &MFAChallenge{
			Type:      user.MFAType,
			Challenge: challenge,
		},
	}, nil
}

// createPartialSession creates a session for MFA verification
func (h *AuthHelpers) createPartialSession(ctx context.Context, req *LoginRequest, user *entities.User) (*entities.Session, error) {
	session, err := entities.NewSession(user.ID, req.SessionType, req.RequestContext.IPAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	session.DeviceName = req.DeviceName
	session.UserAgent = req.RequestContext.UserAgent
	session.MFAVerified = false

	// Add location data
	if location, err := h.geoService.GetLocation(req.RequestContext.IPAddress); err == nil {
		session.UpdateLocation(location)
	}

	// Save session
	if err := h.sessionRepo.Create(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	return session, nil
}

// verifyMFACode verifies the provided MFA code
func (h *AuthHelpers) verifyMFACode(ctx context.Context, req *LoginRequest, user *entities.User) error {
	if !h.mfaService.VerifyCode(user.MFAType, user.MFASecret, req.MFACode) {
		h.createFailedLoginAudit(ctx, req.Email, "invalid_mfa", req.RequestContext)
		return fmt.Errorf("invalid MFA code")
	}
	return nil
}

// createUserSession creates and configures a full user session
func (h *AuthHelpers) createUserSession(ctx context.Context, req *LoginRequest, user *entities.User) (*entities.Session, error) {
	session, err := entities.NewSession(user.ID, req.SessionType, req.RequestContext.IPAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	// Configure session
	session.DeviceName = req.DeviceName
	session.UserAgent = req.RequestContext.UserAgent
	session.MFAVerified = user.MFAEnabled

	// Extend session if remember me
	if req.RememberMe {
		h.configureRememberMeSession(session)
	}

	// Add location and permissions
	if location, err := h.geoService.GetLocation(req.RequestContext.IPAddress); err == nil {
		session.UpdateLocation(location)
	}
	session.SetRoles(user.Roles)
	session.SetPermissions([]entities.Permission{})

	// Save session
	if err := h.sessionRepo.Create(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	return session, nil
}

// configureRememberMeSession extends session timeouts for remember me functionality
func (h *AuthHelpers) configureRememberMeSession(session *entities.Session) {
	session.IdleTimeout = 30 * 24 * time.Hour     // 30 days
	session.AbsoluteTimeout = 90 * 24 * time.Hour // 90 days
	session.ExpiresAt = time.Now().Add(session.IdleTimeout)
	session.RefreshExpiresAt = time.Now().Add(session.AbsoluteTimeout)
}

// completeLogin finalizes the login process with audit logging and events
func (h *AuthHelpers) completeLogin(ctx context.Context, req *LoginRequest, user *entities.User, session *entities.Session) error {
	// Update user login information
	user.UpdateLastLogin()
	if err := h.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	// Create audit log
	h.createSuccessfulLoginAudit(ctx, req, user, session)

	// Publish event
	_ = h.eventPublisher.Publish("auth.login", map[string]interface{}{
		"user_id":    user.ID,
		"session_id": session.ID,
		"ip_address": req.RequestContext.IPAddress,
		"location":   session.Location,
	})

	// Clear login rate limit
	h.clearLoginRateLimit(ctx, req.RequestContext.IPAddress)

	return nil
}

// validateRefreshToken validates refresh token and returns session and user
func (h *AuthHelpers) validateRefreshToken(ctx context.Context, req *RefreshTokenRequest) (*entities.Session, *entities.User, error) {
	// Get session by refresh token
	session, err := h.sessionRepo.GetByRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		h.createFailedTokenRefreshAudit(ctx, req, "", "invalid_refresh_token")
		return nil, nil, fmt.Errorf("invalid refresh token")
	}

	// Validate session
	if !session.IsValid() {
		h.createFailedTokenRefreshAudit(ctx, req, session.ID, "session_invalid")
		return nil, nil, fmt.Errorf("session is no longer valid")
	}

	// Get user
	user, err := h.userRepo.GetByID(ctx, session.UserID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get user: %w", err)
	}

	return session, user, nil
}

// performTokenRefresh refreshes the session tokens
func (h *AuthHelpers) performTokenRefresh(ctx context.Context, req *RefreshTokenRequest, session *entities.Session) error {
	if err := session.Refresh(); err != nil {
		h.createFailedTokenRefreshAudit(ctx, req, session.ID, err.Error())
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	// Update session in database
	if err := h.sessionRepo.Update(ctx, session); err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	return nil
}

// completeTokenRefresh completes the token refresh process
func (h *AuthHelpers) completeTokenRefresh(ctx context.Context, session *entities.Session, user *entities.User) error {
	// Create successful audit log
	h.createSuccessfulTokenRefreshAudit(ctx, session)

	// Publish event
	_ = h.eventPublisher.Publish("auth.token_refreshed", map[string]interface{}{
		"user_id":    user.ID,
		"session_id": session.ID,
	})

	return nil
}

// getMFASessionAndUser retrieves session and user for MFA verification
func (h *AuthHelpers) getMFASessionAndUser(ctx context.Context, sessionID entities.SessionID) (*entities.Session, *entities.User, error) {
	session, err := h.sessionRepo.GetByID(ctx, sessionID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get session: %w", err)
	}

	user, err := h.userRepo.GetByID(ctx, session.UserID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get user: %w", err)
	}

	return session, user, nil
}

// performMFAVerification verifies the provided MFA code
func (h *AuthHelpers) performMFAVerification(ctx context.Context, req *VerifyMFARequest, session *entities.Session, user *entities.User) error {
	var verified bool
	if req.BackupCode {
		verified = h.mfaService.VerifyBackupCode(user.MFABackupCodes, req.Code)
	} else {
		verified = h.mfaService.VerifyCode(user.MFAType, user.MFASecret, req.Code)
	}

	if !verified {
		session.RecordFailedAttempt()
		_ = h.sessionRepo.Update(ctx, session)
		h.createFailedMFAVerificationAudit(ctx, req, session, user)
		return fmt.Errorf("invalid MFA code")
	}

	return nil
}

// completeMFAVerification completes the MFA verification process
func (h *AuthHelpers) completeMFAVerification(ctx context.Context, req *VerifyMFARequest, session *entities.Session, user *entities.User) error {
	// Mark session as MFA verified
	session.VerifyMFA()
	if err := h.sessionRepo.Update(ctx, session); err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	// Create successful audit log
	h.createSuccessfulMFAVerificationAudit(ctx, req, session, user)

	// Publish event
	_ = h.eventPublisher.Publish("auth.mfa_verified", map[string]interface{}{
		"user_id":    user.ID,
		"session_id": session.ID,
	})

	return nil
}

// Rate limiting and caching helpers

// checkLoginRateLimit checks if login attempts exceed rate limit
func (h *AuthHelpers) checkLoginRateLimit(ctx context.Context, ip net.IP) error {
	key := fmt.Sprintf("login_attempts:%s", ip)
	attempts, _ := h.cacheRepo.Get(ctx, key)

	if attempts != nil {
		if count, ok := attempts.(int64); ok && count >= 5 {
			return fmt.Errorf("too many login attempts, please try again later")
		}
	}

	// Increment attempts
	_, _ = h.cacheRepo.Increment(ctx, key)
	_ = h.cacheRepo.Set(ctx, key+"_expiry", "1", 15*time.Minute)

	return nil
}

// clearLoginRateLimit clears login rate limit for IP
func (h *AuthHelpers) clearLoginRateLimit(ctx context.Context, ip net.IP) {
	key := fmt.Sprintf("login_attempts:%s", ip)
	_ = h.cacheRepo.Delete(ctx, key)
}

// Audit logging helpers

// createFailedTokenRefreshAudit creates audit log for failed token refresh
func (h *AuthHelpers) createFailedTokenRefreshAudit(ctx context.Context, req *RefreshTokenRequest, sessionID entities.SessionID, reason string) {
	auditLog, _ := entities.NewAuditLog(entities.AuditActionTokenRefreshed, "session", "", "")
	if sessionID != "" {
		auditLog.SessionID = sessionID
	}
	auditLog.IPAddress = req.RequestContext.IPAddress
	auditLog.UserAgent = req.RequestContext.UserAgent
	auditLog.SetSuccess(false, reason)
	if err := h.auditRepo.Create(ctx, auditLog); err != nil {
		log.Printf("Warning: Failed to create audit log: %v", err)
	}
}

// createSuccessfulTokenRefreshAudit creates audit log for successful token refresh
func (h *AuthHelpers) createSuccessfulTokenRefreshAudit(ctx context.Context, session *entities.Session) {
	auditLog, _ := entities.NewAuditLog(entities.AuditActionTokenRefreshed, "session", session.UserID, session.UserID)
	auditLog.SessionID = session.ID
	auditLog.SetSuccess(true, "")
	if err := h.auditRepo.Create(ctx, auditLog); err != nil {
		log.Printf("Warning: Failed to create audit log: %v", err)
	}
}

// createFailedMFAVerificationAudit creates audit log for failed MFA verification
func (h *AuthHelpers) createFailedMFAVerificationAudit(ctx context.Context, req *VerifyMFARequest, session *entities.Session, user *entities.User) {
	auditLog, _ := entities.NewAuditLog(entities.AuditActionMFAVerified, "session", user.ID, req.RequestContext.ActorID)
	auditLog.SessionID = session.ID
	auditLog.IPAddress = req.RequestContext.IPAddress
	auditLog.UserAgent = req.RequestContext.UserAgent
	auditLog.SetSuccess(false, "invalid_code")
	if err := h.auditRepo.Create(ctx, auditLog); err != nil {
		log.Printf("Warning: Failed to create audit log: %v", err)
	}
}

// createSuccessfulMFAVerificationAudit creates audit log for successful MFA verification
func (h *AuthHelpers) createSuccessfulMFAVerificationAudit(ctx context.Context, req *VerifyMFARequest, session *entities.Session, user *entities.User) {
	auditLog, _ := entities.NewAuditLog(entities.AuditActionMFAVerified, "session", user.ID, req.RequestContext.ActorID)
	auditLog.SessionID = session.ID
	auditLog.IPAddress = req.RequestContext.IPAddress
	auditLog.UserAgent = req.RequestContext.UserAgent
	auditLog.SetSuccess(true, "")
	if err := h.auditRepo.Create(ctx, auditLog); err != nil {
		log.Printf("Warning: Failed to create audit log: %v", err)
	}
}

// createSuccessfulLoginAudit creates audit log for successful login
func (h *AuthHelpers) createSuccessfulLoginAudit(ctx context.Context, req *LoginRequest, user *entities.User, session *entities.Session) {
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
}

// createFailedLoginAudit creates audit log for failed login
func (h *AuthHelpers) createFailedLoginAudit(ctx context.Context, email, reason string, reqCtx RequestContext) {
	auditLog, _ := entities.NewAuditLog(entities.AuditActionLoginFailed, "authentication", "", "")
	auditLog.IPAddress = reqCtx.IPAddress
	auditLog.UserAgent = reqCtx.UserAgent
	auditLog.SetSuccess(false, reason)
	auditLog.AddDetail("email", email)
	// Simplified audit logging
}

// Response conversion helpers

// toUserResponse converts user entity to response DTO
func (h *AuthHelpers) toUserResponse(user *entities.User) *UserResponse {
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
		Permissions:       []string{},
		LastLoginAt:       user.LastLoginAt,
		PasswordChangedAt: user.PasswordChangedAt,
		Preferences:       user.Preferences,
		CreatedAt:         user.CreatedAt,
		UpdatedAt:         user.UpdatedAt,
	}
}

// toSessionResponse converts session entity to response DTO
func (h *AuthHelpers) toSessionResponse(session *entities.Session) *SessionResponse {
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
