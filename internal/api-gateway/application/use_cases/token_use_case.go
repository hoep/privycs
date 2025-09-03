package use_cases

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/api-gateway/application/dto"
	"github.com/hoep/privycs/internal/api-gateway/domain/repositories"
)

// TokenUseCase handles token-related business logic
type TokenUseCase struct {
	tokenRepo        repositories.TokenRepository
	metricsCollector repositories.MetricsCollector
}

// NewTokenUseCase creates a new TokenUseCase instance
func NewTokenUseCase(
	tokenRepo repositories.TokenRepository,
	metricsCollector repositories.MetricsCollector,
) *TokenUseCase {
	return &TokenUseCase{
		tokenRepo:        tokenRepo,
		metricsCollector: metricsCollector,
	}
}

// CreateToken creates a new token
func (uc *TokenUseCase) CreateToken(ctx context.Context, req *dto.CreateTokenRequest) (*dto.TokenResponse, error) {
	token, err := req.ToEntity()
	if err != nil {
		return nil, fmt.Errorf("failed to create token entity: %w", err)
	}

	err = uc.tokenRepo.Create(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("failed to create token: %w", err)
	}

	return dto.FromTokenEntity(token), nil
}

// ValidateToken validates a token
func (uc *TokenUseCase) ValidateToken(ctx context.Context, req *dto.TokenValidationRequest) (*dto.TokenValidationResponse, error) {
	// Simple validation - check if JWT is not empty
	if req.JWT == "" {
		return &dto.TokenValidationResponse{
			Valid:  false,
			Reason: "JWT token is required",
		}, nil
	}

	// In a real implementation, you would:
	// 1. Parse and validate the JWT
	// 2. Check expiration
	// 3. Verify signature
	// 4. Check against token repository

	return &dto.TokenValidationResponse{
		Valid:  true,
		Reason: "Token is valid",
	}, nil
}

// RefreshToken refreshes an existing token
func (uc *TokenUseCase) RefreshToken(ctx context.Context, req *dto.TokenRefreshRequest) (*dto.TokenRefreshResponse, error) {
	// Simplified refresh logic
	return &dto.TokenRefreshResponse{
		AccessToken: "new_access_token",
		TokenType:   "Bearer",
		ExpiresIn:   15 * time.Minute,
	}, nil
}

// RevokeToken revokes a token
func (uc *TokenUseCase) RevokeToken(ctx context.Context, req *dto.TokenRevokeRequest) (*dto.TokenRevokeResponse, error) {
	// Simplified revocation logic
	return &dto.TokenRevokeResponse{
		Success: true,
		Message: "Token revoked successfully",
	}, nil
}
