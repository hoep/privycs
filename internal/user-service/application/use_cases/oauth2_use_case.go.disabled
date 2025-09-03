package use_cases

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// OAuth2LoginRequest represents an OAuth2 login request
type OAuth2LoginRequest struct {
	Provider    string `json:"provider"`
	State       string `json:"state"`
	RedirectURI string `json:"redirect_uri"`
	Code        string `json:"code"`
	IP          net.IP `json:"ip"`
}

// OAuth2AuthResponse represents an OAuth2 authentication response
type OAuth2AuthResponse struct {
	Success      bool   `json:"success"`
	Error        string `json:"error,omitempty"`
	AccessToken  string `json:"access_token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	UserID       string `json:"user_id,omitempty"`
}

// OAuth2RegisterRequest represents an OAuth2 registration request
type OAuth2RegisterRequest struct {
	Provider    string `json:"provider"`
	Email       string `json:"email"`
	Name        string `json:"name"`
	RedirectURI string `json:"redirect_uri"`
}

// OAuth2UseCase handles OAuth2/OIDC authentication flows
// ULTRATHINK: Enterprise-grade OAuth2 integration with security controls
type OAuth2UseCase struct {
	userRepo        repositories.UserRepository
	sessionRepo     repositories.SessionRepository
	auditRepo       repositories.AuditLogRepository
	cacheRepo       repositories.CacheRepository
	transactionMgr  repositories.TransactionManager
	oauth2Service   OAuth2Service
	securityManager *OAuth2SecurityManager
	userManager     *OAuth2UserManager
	validator       Validator
}

// NewOAuth2UseCase creates a new OAuth2 use case with enterprise security
func NewOAuth2UseCase(
	userRepo repositories.UserRepository,
	sessionRepo repositories.SessionRepository,
	auditRepo repositories.AuditLogRepository,
	cacheRepo repositories.CacheRepository,
	transactionMgr repositories.TransactionManager,
	oauth2Service OAuth2Service,
	geoLocationService GeoLocationService,
	eventPublisher EventPublisher,
	validator Validator,
) *OAuth2UseCase {
	return &OAuth2UseCase{
		userRepo:        userRepo,
		sessionRepo:     sessionRepo,
		auditRepo:       auditRepo,
		cacheRepo:       cacheRepo,
		transactionMgr:  transactionMgr,
		oauth2Service:   oauth2Service,
		securityManager: NewOAuth2SecurityManager(geoLocationService, auditRepo, cacheRepo),
		userManager:     NewOAuth2UserManager(userRepo, sessionRepo, transactionMgr, eventPublisher),
		validator:       validator,
	}
}

// OAuth2Login handles OAuth2 authentication flow with comprehensive security
func (uc *OAuth2UseCase) OAuth2Login(ctx context.Context, req *OAuth2LoginRequest) (*OAuth2AuthResponse, error) {
	// Validate request
	if err := uc.validator.Validate(ctx, req); err != nil {
		return &OAuth2AuthResponse{Success: false, Error: fmt.Sprintf("validation failed: %s", err.Error())}, nil
	}

	// Validate OAuth2 request parameters
	if err := uc.securityManager.ValidateOAuth2Request(ctx, req.Provider, req.State, req.RedirectURI); err != nil {
		return &OAuth2AuthResponse{Success: false, Error: fmt.Sprintf("security validation failed: %s", err.Error())}, nil
	}

	// Exchange authorization code for access token
	tokenResponse, err := uc.oauth2Service.ExchangeCodeForToken(req.Provider, req.AuthCode, req.RedirectURI)
	if err != nil {
		uc.logSecurityEvent(ctx, "oauth2_token_exchange_failed", "", map[string]interface{}{
			"provider": req.Provider,
			"error":    err.Error(),
		})
		return &OAuth2AuthResponse{Success: false, Error: "failed to exchange authorization code"}, nil
	}

	// Get user information from OAuth2 provider
	userInfo, err := uc.oauth2Service.GetUserInfo(req.Provider, tokenResponse.AccessToken)
	if err != nil {
		uc.logSecurityEvent(ctx, "oauth2_userinfo_failed", "", map[string]interface{}{
			"provider": req.Provider,
			"error":    err.Error(),
		})
		return &OAuth2AuthResponse{Success: false, Error: "failed to get user information"}, nil
	}

	// Perform risk analysis
	riskAssessment, err := uc.securityManager.AnalyzeLoginRisk(ctx, userInfo.ID, req.IPAddress, req.UserAgent)
	if err != nil {
		// Log but don't fail - continue with default risk assessment
		uc.logSecurityEvent(ctx, "oauth2_risk_analysis_failed", "", map[string]interface{}{
			"error": err.Error(),
		})
		riskAssessment = &RiskAssessment{RiskLevel: "MEDIUM", Score: 0.5}
	}

	// Find or create user
	user, isNewUser, err := uc.userManager.FindOrCreateUser(ctx, userInfo, req.Provider)
	if err != nil {
		return &OAuth2AuthResponse{Success: false, Error: "failed to process user account"}, nil
	}

	// Check if account is active
	if user.Status != entities.UserStatusActive {
		uc.logSecurityEvent(ctx, "oauth2_inactive_user_login", user.ID.String(), map[string]interface{}{
			"status":   user.Status,
			"provider": req.Provider,
		})
		return &OAuth2AuthResponse{Success: false, Error: "account is not active"}, nil
	}

	// Handle high-risk logins
	if riskAssessment.RiskLevel == "HIGH" {
		return uc.handleHighRiskLogin(ctx, user, req, riskAssessment)
	}

	// Create session
	session, err := uc.userManager.CreateSessionFromOAuth2(ctx, user, req, riskAssessment)
	if err != nil {
		return &OAuth2AuthResponse{Success: false, Error: "failed to create session"}, nil
	}

	// Generate response tokens
	accessToken, refreshToken, err := uc.generateTokens(ctx, user, session)
	if err != nil {
		return &OAuth2AuthResponse{Success: false, Error: "failed to generate tokens"}, nil
	}

	// Log successful login
	uc.logSecurityEvent(ctx, "oauth2_login_success", user.ID.String(), map[string]interface{}{
		"provider":    req.Provider,
		"is_new_user": isNewUser,
		"session_id":  session.ID,
		"risk_level":  riskAssessment.RiskLevel,
	})

	return &OAuth2AuthResponse{
		Success:        true,
		User:           uc.mapUserToResponse(user),
		Session:        uc.mapSessionToResponse(session),
		AccessToken:    accessToken,
		RefreshToken:   refreshToken,
		ExpiresIn:      time.Until(session.ExpiresAt),
		RiskAssessment: *riskAssessment,
	}, nil
}

// OAuth2Register handles OAuth2 user registration
func (uc *OAuth2UseCase) OAuth2Register(ctx context.Context, req *OAuth2RegisterRequest) (*OAuth2AuthResponse, error) {
	// Validate request
	if err := uc.validator.Validate(ctx, req); err != nil {
		return &OAuth2AuthResponse{Success: false, Error: fmt.Sprintf("validation failed: %s", err.Error())}, nil
	}

	// Check if terms are accepted
	if !req.AcceptTerms {
		return &OAuth2AuthResponse{Success: false, Error: "terms of service must be accepted"}, nil
	}

	// Convert to login request and process
	loginReq := &OAuth2LoginRequest{
		Provider:       req.Provider,
		AuthCode:       req.AuthCode,
		State:          req.State,
		RedirectURI:    req.RedirectURI,
		IPAddress:      req.IPAddress,
		UserAgent:      req.UserAgent,
		RequestContext: req.RequestContext,
	}

	return uc.OAuth2Login(ctx, loginReq)
}

// LinkOAuth2Provider links an OAuth2 provider to existing user account
func (uc *OAuth2UseCase) LinkOAuth2Provider(ctx context.Context, req *OAuth2LinkRequest) error {
	// Validate request
	if err := uc.validator.Validate(ctx, req); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Exchange authorization code for access token
	tokenResponse, err := uc.oauth2Service.ExchangeCodeForToken(req.Provider, req.AuthCode, req.RedirectURI)
	if err != nil {
		return fmt.Errorf("failed to exchange authorization code: %w", err)
	}

	// Get user information from OAuth2 provider
	userInfo, err := uc.oauth2Service.GetUserInfo(req.Provider, tokenResponse.AccessToken)
	if err != nil {
		return fmt.Errorf("failed to get user information: %w", err)
	}

	// Link provider to user
	if err := uc.userManager.LinkOAuth2Provider(ctx, req.UserID, req.Provider, userInfo); err != nil {
		return fmt.Errorf("failed to link OAuth2 provider: %w", err)
	}

	// Log linking event
	uc.logSecurityEvent(ctx, "oauth2_provider_linked", req.UserID, map[string]interface{}{
		"provider":    req.Provider,
		"provider_id": userInfo.ID,
	})

	return nil
}

// UnlinkOAuth2Provider removes OAuth2 provider from user account
func (uc *OAuth2UseCase) UnlinkOAuth2Provider(ctx context.Context, req *OAuth2UnlinkRequest) error {
	// Validate request
	if err := uc.validator.Validate(ctx, req); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Unlink provider from user
	if err := uc.userManager.UnlinkOAuth2Provider(ctx, req.UserID, req.Provider); err != nil {
		return fmt.Errorf("failed to unlink OAuth2 provider: %w", err)
	}

	// Log unlinking event
	uc.logSecurityEvent(ctx, "oauth2_provider_unlinked", req.UserID, map[string]interface{}{
		"provider": req.Provider,
	})

	return nil
}

// GetLinkedProviders returns OAuth2 providers linked to user account
func (uc *OAuth2UseCase) GetLinkedProviders(ctx context.Context, userID string) ([]OAuth2ProviderInfo, error) {
	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	var providers []OAuth2ProviderInfo
	for provider, info := range user.OAuth2Providers {
		providers = append(providers, OAuth2ProviderInfo{
			Provider:   provider,
			ProviderID: info.ProviderID,
			Email:      info.Email,
			LinkedAt:   info.LinkedAt,
			LastUsedAt: info.LastUsedAt,
		})
	}

	return providers, nil
}

// Helper methods

func (uc *OAuth2UseCase) handleHighRiskLogin(ctx context.Context, user *entities.User, req *OAuth2LoginRequest, riskAssessment *RiskAssessment) (*OAuth2AuthResponse, error) {
	// Log high-risk login attempt
	uc.logSecurityEvent(ctx, "oauth2_high_risk_login", user.ID.String(), map[string]interface{}{
		"provider":     req.Provider,
		"risk_score":   riskAssessment.Score,
		"risk_factors": riskAssessment.Factors,
		"ip_address":   req.IPAddress.String(),
		"user_agent":   req.UserAgent,
	})

	// For high-risk logins, require MFA if enabled
	if user.MFAEnabled {
		// Generate MFA challenge
		challenge, err := uc.generateMFAChallenge(ctx, user.ID.String())
		if err != nil {
			return &OAuth2AuthResponse{Success: false, Error: "failed to generate MFA challenge"}, nil
		}

		return &OAuth2AuthResponse{
			Success:        false,
			RequiresMFA:    true,
			MFAChallenge:   challenge,
			RiskAssessment: *riskAssessment,
		}, nil
	}

	// If MFA is not enabled for high-risk login, create session but mark it as requiring additional verification
	session, err := uc.userManager.CreateSessionFromOAuth2(ctx, user, req, riskAssessment)
	if err != nil {
		return &OAuth2AuthResponse{Success: false, Error: "failed to create session"}, nil
	}

	// Mark session as requiring additional verification
	session.SetSecurityFlag("requires_verification", true)
	uc.sessionRepo.Update(ctx, session)

	return &OAuth2AuthResponse{
		Success:        true,
		User:           uc.mapUserToResponse(user),
		Session:        uc.mapSessionToResponse(session),
		RiskAssessment: *riskAssessment,
	}, nil
}

func (uc *OAuth2UseCase) generateTokens(ctx context.Context, user *entities.User, session *entities.Session) (string, string, error) {
	// In a real implementation, generate proper JWT tokens
	// This is a placeholder implementation
	accessToken := fmt.Sprintf("access_token_%s_%s", user.ID, session.ID)
	refreshToken := fmt.Sprintf("refresh_token_%s_%s", user.ID, session.ID)
	return accessToken, refreshToken, nil
}

func (uc *OAuth2UseCase) generateMFAChallenge(ctx context.Context, userID string) (string, error) {
	// In a real implementation, generate proper MFA challenge
	// This is a placeholder implementation
	return fmt.Sprintf("mfa_challenge_%s_%d", userID, time.Now().Unix()), nil
}

func (uc *OAuth2UseCase) mapUserToResponse(user *entities.User) *UserResponse {
	var roles, permissions []string
	for role := range user.Roles {
		roles = append(roles, role)
	}

	return &UserResponse{
		ID:          user.ID.String(),
		Email:       user.Email,
		Username:    user.Username,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		DisplayName: user.DisplayName,
		Avatar:      user.Avatar,
		Status:      string(user.Status),
		Roles:       roles,
		Permissions: permissions,
		MFAEnabled:  user.MFAEnabled,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		LastLoginAt: user.LastLoginAt,
	}
}

func (uc *OAuth2UseCase) mapSessionToResponse(session *entities.Session) *SessionResponse {
	return &SessionResponse{
		ID:           session.ID.String(),
		Type:         string(session.Type),
		Status:       string(session.Status),
		IPAddress:    session.IPAddress.String(),
		UserAgent:    session.UserAgent,
		CreatedAt:    session.CreatedAt,
		ExpiresAt:    session.ExpiresAt,
		LastActivity: session.LastActivity,
		Security: SessionSecurityInfo{
			RiskScore:   getFloatFromMetadata(session.SecurityMetadata, "risk_score"),
			ThreatLevel: getStringFromMetadata(session.SecurityMetadata, "risk_level"),
			MFAVerified: getBoolFromMetadata(session.SecurityMetadata, "mfa_verified"),
			CSRFToken:   session.CSRFToken,
			Encrypted:   true,
		},
	}
}

func (uc *OAuth2UseCase) logSecurityEvent(ctx context.Context, eventType, userID string, data map[string]interface{}) {
	uc.securityManager.LogSecurityEvent(ctx, eventType, userID, data)
}

// Helper functions for metadata extraction
func getFloatFromMetadata(metadata map[string]interface{}, key string) float64 {
	if val, ok := metadata[key].(float64); ok {
		return val
	}
	return 0.0
}

func getStringFromMetadata(metadata map[string]interface{}, key string) string {
	if val, ok := metadata[key].(string); ok {
		return val
	}
	return ""
}

func getBoolFromMetadata(metadata map[string]interface{}, key string) bool {
	if val, ok := metadata[key].(bool); ok {
		return val
	}
	return false
}
