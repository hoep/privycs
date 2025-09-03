package use_cases

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
	"github.com/hoep/privycs/internal/api-gateway/domain/repositories"
	"github.com/hoep/privycs/internal/api-gateway/domain/services"
)

// AuthUseCases handles authentication business logic
type AuthUseCases struct {
	tokenService services.TokenService
	sessionRepo  repositories.SessionRepository
	keyManager   services.KeyManager
	tokenExpiry  time.Duration
	mfaRequired  bool
}

// NewAuthUseCases creates new authentication use cases
func NewAuthUseCases(
	tokenService services.TokenService,
	sessionRepo repositories.SessionRepository,
	keyManager services.KeyManager,
	tokenExpiry time.Duration,
	mfaRequired bool,
) *AuthUseCases {
	return &AuthUseCases{
		tokenService: tokenService,
		sessionRepo:  sessionRepo,
		keyManager:   keyManager,
		tokenExpiry:  tokenExpiry,
		mfaRequired:  mfaRequired,
	}
}

// GenerateTokenUseCase generates JWT token for authenticated user
func (uc *AuthUseCases) GenerateTokenUseCase(ctx context.Context, req services.TokenRequest) (*entities.Token, error) {
	// Validate MFA requirement
	if uc.mfaRequired && !req.MFAVerified {
		return nil, fmt.Errorf("MFA verification required")
	}

	// Generate token directly (session management is optional)
	token, err := uc.tokenService.GenerateToken(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Optionally create session if repository is available
	if uc.sessionRepo != nil {
		session := &entities.Session{
			ID:          token.SessionID,
			UserID:      req.UserID,
			MFAVerified: req.MFAVerified,
			CreatedAt:   time.Now(),
			ExpiresAt:   time.Now().Add(uc.tokenExpiry),
			Active:      true,
		}

		// Ignore errors for session creation to keep token generation working
		_ = uc.sessionRepo.CreateSession(ctx, session)
	}

	return token, nil
}

// ValidateTokenUseCase validates JWT token and returns claims
func (uc *AuthUseCases) ValidateTokenUseCase(ctx context.Context, tokenString string) (*services.TokenClaims, error) {
	// Validate token format and signature
	claims, err := uc.tokenService.ValidateToken(ctx, tokenString)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	// Validate session if sessionRepo is available and sessionID exists
	if uc.sessionRepo != nil && claims.SessionID != "" {
		session, err := uc.sessionRepo.ValidateSession(ctx, claims.SessionID)
		if err != nil {
			return nil, fmt.Errorf("invalid session: %w", err)
		}

		if !session.IsValid() {
			return nil, fmt.Errorf("session expired or inactive")
		}
	}

	// Check MFA requirement
	if uc.mfaRequired && !claims.MFAVerified {
		return nil, fmt.Errorf("MFA verification required")
	}

	return claims, nil
}

// RefreshTokenUseCase creates new token from existing valid token
func (uc *AuthUseCases) RefreshTokenUseCase(ctx context.Context, tokenString string) (*entities.Token, error) {
	// Validate existing token
	claims, err := uc.ValidateTokenUseCase(ctx, tokenString)
	if err != nil {
		return nil, err
	}

	// Create new token request
	req := services.TokenRequest{
		UserID:      claims.UserID,
		Username:    claims.Username,
		Email:       claims.Email,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
		MFAVerified: claims.MFAVerified,
	}

	// Generate new token
	return uc.GenerateTokenUseCase(ctx, req)
}

// RevokeTokenUseCase invalidates a token
func (uc *AuthUseCases) RevokeTokenUseCase(ctx context.Context, tokenString string) error {
	// Extract session from token
	claims, err := uc.tokenService.GetTokenClaims(ctx, tokenString)
	if err != nil {
		return fmt.Errorf("failed to extract token claims: %w", err)
	}

	// Deactivate session
	if err := uc.sessionRepo.DeleteSession(ctx, claims.SessionID); err != nil {
		return fmt.Errorf("failed to revoke session: %w", err)
	}

	// Revoke token
	return uc.tokenService.RevokeToken(ctx, tokenString)
}

// RevokeUserSessionsUseCase revokes all sessions for user
func (uc *AuthUseCases) RevokeUserSessionsUseCase(ctx context.Context, userID string) error {
	return uc.sessionRepo.ExpireSessions(ctx, userID)
}

// CleanupExpiredSessionsUseCase removes expired sessions
func (uc *AuthUseCases) CleanupExpiredSessionsUseCase(ctx context.Context) error {
	return uc.sessionRepo.CleanupExpiredSessions(ctx, time.Now())
}

// generateSessionID generates unique session ID
func generateSessionID() string {
	return fmt.Sprintf("sess_%d", time.Now().UnixNano())
}
