package use_cases

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/api-gateway/application/dto"
	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
	"github.com/hoep/privycs/internal/api-gateway/domain/repositories"
)

// TokenUseCase handles token-related business logic with ULTRATHINK security
type TokenUseCase struct {
	tokenRepo        repositories.TokenRepository
	validator        *TokenValidator
	cacheManager     *TokenCacheManager
	eventPublisher   *TokenEventPublisher
	metricsCollector repositories.MetricsCollector
	maxTokensPerUser int
}

// NewTokenUseCase creates a new token use case
func NewTokenUseCase(
	tokenRepo repositories.TokenRepository,
	auditLogger repositories.AuditLogger,
	eventPublisher repositories.EventPublisher,
	cacheManager repositories.CacheManager,
	metricsCollector repositories.MetricsCollector,
	jwtSecret string,
	maxTokensPerUser int,
) *TokenUseCase {
	return &TokenUseCase{
		tokenRepo:        tokenRepo,
		validator:        NewTokenValidator(tokenRepo, cacheManager, metricsCollector, jwtSecret),
		cacheManager:     NewTokenCacheManager(cacheManager),
		eventPublisher:   NewTokenEventPublisher(eventPublisher, auditLogger, metricsCollector),
		metricsCollector: metricsCollector,
		maxTokensPerUser: maxTokensPerUser,
	}
}

// CreateToken creates a new token with ULTRATHINK security validation
func (uc *TokenUseCase) CreateToken(ctx context.Context, req *dto.CreateTokenRequest) (*dto.TokenResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("token.create", time.Since(start))
	}()

	// Check token limits per user
	if err := uc.validateTokenLimits(ctx, req.UserID); err != nil {
		uc.metricsCollector.RecordError("token.create", err)
		return nil, err
	}

	// Convert DTO to entity
	token, err := req.ToEntity()
	if err != nil {
		uc.metricsCollector.RecordError("token.create", err)
		return nil, fmt.Errorf("invalid token data: %w", err)
	}

	// Generate JWT
	jwtString, err := uc.validator.GenerateJWT(token)
	if err != nil {
		uc.metricsCollector.RecordError("token.create", err)
		return nil, fmt.Errorf("failed to generate JWT: %w", err)
	}
	token.JWT = jwtString

	// Validate and store nonce if present
	if err := uc.handleNonceValidation(ctx, token); err != nil {
		uc.metricsCollector.RecordError("token.create", err)
		return nil, err
	}

	// Create token
	if err := uc.tokenRepo.Create(ctx, token); err != nil {
		uc.metricsCollector.RecordError("token.create", err)
		return nil, fmt.Errorf("failed to create token: %w", err)
	}

	// Cache token for quick validation
	uc.cacheManager.CacheToken(ctx, jwtString, token)

	// Publish events and audit logs
	uc.eventPublisher.PublishTokenCreated(ctx, token)

	return dto.FromTokenEntity(token), nil
}

// ValidateToken validates a JWT token with comprehensive security checks
func (uc *TokenUseCase) ValidateToken(ctx context.Context, req *dto.TokenValidationRequest) (*dto.TokenValidationResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("token.validate", time.Since(start))
	}()

	// Check cache first
	if token, found := uc.cacheManager.GetCachedToken(ctx, req.JWT); found {
		if token.IsValid() {
			return uc.handleValidTokenFromCache(ctx, token)
		}
	}

	// Get token from database
	token, err := uc.tokenRepo.GetByJWT(ctx, req.JWT)
	if err != nil {
		return &dto.TokenValidationResponse{
			Valid:  false,
			Reason: "Token not found",
		}, nil
	}

	// Validate JWT signature
	if err := uc.validator.ValidateJWTSignature(req.JWT); err != nil {
		return &dto.TokenValidationResponse{
			Valid:  false,
			Reason: "Invalid JWT signature",
		}, nil
	}

	// Comprehensive security validation
	response := uc.performSecurityChecks(ctx, token, req)

	// Audit logging for validation
	uc.eventPublisher.auditLogger.LogRead(ctx, "token", string(token.ID))

	// Publish event for failed validations
	if !response.Valid {
		uc.eventPublisher.PublishTokenValidationFailed(
			ctx, token, response.Reason,
			getIPString(req.IPAddress), req.UserAgent, req.Fingerprint,
		)
	}

	uc.metricsCollector.RecordSuccess("token.validate")
	return response, nil
}

// RefreshToken creates a new access token from a refresh token
func (uc *TokenUseCase) RefreshToken(ctx context.Context, req *dto.TokenRefreshRequest) (*dto.TokenRefreshResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("token.refresh", time.Since(start))
	}()

	// Get and validate refresh token
	refreshToken, err := uc.validateRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		uc.metricsCollector.RecordError("token.refresh", err)
		return nil, err
	}

	// Create new access token
	newToken, err := uc.createRefreshedToken(ctx, refreshToken, req)
	if err != nil {
		uc.metricsCollector.RecordError("token.refresh", err)
		return nil, err
	}

	// Update refresh token and cache
	if err := uc.updateTokensAfterRefresh(ctx, refreshToken, newToken); err != nil {
		uc.metricsCollector.RecordError("token.refresh", err)
		return nil, err
	}

	// Publish events
	uc.eventPublisher.PublishTokenRefreshed(ctx, newToken, refreshToken)

	return &dto.TokenRefreshResponse{
		AccessToken: dto.FromTokenEntity(newToken),
		ExpiresIn:   time.Until(newToken.Expiry),
	}, nil
}

// RevokeToken revokes one or more tokens
func (uc *TokenUseCase) RevokeToken(ctx context.Context, req *dto.TokenRevokeRequest) (*dto.TokenRevokeResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("token.revoke", time.Since(start))
	}()

	revokedCount, err := uc.performTokenRevocation(ctx, req)
	if err != nil {
		uc.metricsCollector.RecordError("token.revoke", err)
		return &dto.TokenRevokeResponse{
			Success: false,
			Reason:  err.Error(),
		}, nil
	}

	// Clear relevant cache
	uc.cacheManager.ClearTokenCache(ctx, "tokens:*")

	// Publish events
	uc.eventPublisher.PublishTokensRevoked(ctx, revokedCount, req.Reason)

	return &dto.TokenRevokeResponse{
		Success:      true,
		RevokedCount: revokedCount,
	}, nil
}

// CleanupExpiredTokens removes expired and revoked tokens
func (uc *TokenUseCase) CleanupExpiredTokens(ctx context.Context, before time.Time) (int64, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("token.cleanup", time.Since(start))
	}()

	deletedCount, err := uc.tokenRepo.CleanupExpired(ctx, before)
	if err != nil {
		uc.metricsCollector.RecordError("token.cleanup", err)
		return 0, fmt.Errorf("failed to cleanup expired tokens: %w", err)
	}

	// Clear cache
	uc.cacheManager.cacheManager.Clear(ctx)

	// Publish events
	uc.eventPublisher.PublishTokensCleanedUp(ctx, deletedCount, before)

	return deletedCount, nil
}

// Helper methods extracted to reduce complexity

func (uc *TokenUseCase) validateTokenLimits(ctx context.Context, userID string) error {
	existingTokens, err := uc.tokenRepo.GetByUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to check existing tokens: %w", err)
	}

	activeCount := 0
	for _, token := range existingTokens {
		if !token.IsExpired() && !token.Revoked {
			activeCount++
		}
	}

	if activeCount >= uc.maxTokensPerUser {
		return fmt.Errorf("maximum tokens per user exceeded: %d", uc.maxTokensPerUser)
	}

	return nil
}

func (uc *TokenUseCase) handleNonceValidation(ctx context.Context, token *entities.Token) error {
	if token.Claims.Nonce == "" {
		return nil
	}

	valid, err := uc.tokenRepo.ValidateNonce(ctx, token.Claims.Nonce)
	if err != nil || !valid {
		return fmt.Errorf("nonce validation failed (possible replay attack)")
	}

	return uc.tokenRepo.StoreNonce(ctx, token.Claims.Nonce, token.Expiry)
}

func (uc *TokenUseCase) handleValidTokenFromCache(ctx context.Context, token *entities.Token) (*dto.TokenValidationResponse, error) {
	token.RecordUsage()
	uc.tokenRepo.RecordUsage(ctx, token.ID)

	uc.metricsCollector.RecordSuccess("token.validate")
	return &dto.TokenValidationResponse{
		Valid:       true,
		Token:       dto.FromTokenEntity(token),
		Claims:      dto.FromTokenEntity(token).Claims,
		ExpiresIn:   time.Until(token.Expiry),
		Permissions: token.Claims.Permissions,
		Roles:       token.Claims.Roles,
	}, nil
}

func (uc *TokenUseCase) performSecurityChecks(ctx context.Context, token *entities.Token, req *dto.TokenValidationRequest) *dto.TokenValidationResponse {
	response := &dto.TokenValidationResponse{
		Valid: true,
		Token: dto.FromTokenEntity(token),
	}

	if err := token.Validate(); err != nil {
		response.Valid = false
		response.Reason = err.Error()
		return response
	}

	// IP address check
	if req.IPAddress != nil && token.IPAddress != nil && !req.IPAddress.Equal(token.IPAddress) {
		response.Valid = false
		response.Reason = "IP address mismatch"
		return response
	}

	// User agent check
	if req.UserAgent != "" && token.UserAgent != "" && req.UserAgent != token.UserAgent {
		response.Valid = false
		response.Reason = "User agent mismatch"
		return response
	}

	// Device fingerprint check
	if req.Fingerprint != "" && token.Fingerprint != "" && req.Fingerprint != token.Fingerprint {
		response.Valid = false
		response.Reason = "Device fingerprint mismatch"
		return response
	}

	// Token is valid - record usage and set response data
	token.RecordUsage()
	uc.tokenRepo.RecordUsage(ctx, token.ID)

	response.Claims = dto.FromTokenEntity(token).Claims
	response.ExpiresIn = time.Until(token.Expiry)
	response.Permissions = token.Claims.Permissions
	response.Roles = token.Claims.Roles

	// Update cache
	uc.cacheManager.CacheToken(ctx, token.JWT, token)

	return response
}

func (uc *TokenUseCase) validateRefreshToken(ctx context.Context, refreshTokenJWT string) (*entities.Token, error) {
	refreshToken, err := uc.tokenRepo.GetByJWT(ctx, refreshTokenJWT)
	if err != nil {
		return nil, fmt.Errorf("refresh token not found")
	}

	if refreshToken.Type != entities.TokenTypeRefresh {
		return nil, fmt.Errorf("invalid token type for refresh: %s", refreshToken.Type)
	}

	if !refreshToken.IsValid() {
		return nil, fmt.Errorf("refresh token is invalid")
	}

	return refreshToken, nil
}

func (uc *TokenUseCase) createRefreshedToken(ctx context.Context, refreshToken *entities.Token, req *dto.TokenRefreshRequest) (*entities.Token, error) {
	duration := 15 * time.Minute
	if req.Duration > 0 {
		duration = req.Duration
	}

	newToken, err := refreshToken.Refresh(duration)
	if err != nil {
		return nil, fmt.Errorf("failed to refresh token: %w", err)
	}

	// Update context information
	if req.IPAddress != nil {
		newToken.IPAddress = req.IPAddress
		newToken.Claims.IPAddress = req.IPAddress.String()
	}
	if req.UserAgent != "" {
		newToken.UserAgent = req.UserAgent
	}
	if req.Fingerprint != "" {
		newToken.Fingerprint = req.Fingerprint
		newToken.Claims.Fingerprint = req.Fingerprint
	}

	// Generate JWT for new token
	jwtString, err := uc.validator.GenerateJWT(newToken)
	if err != nil {
		return nil, fmt.Errorf("failed to generate JWT: %w", err)
	}
	newToken.JWT = jwtString

	return newToken, nil
}

func (uc *TokenUseCase) updateTokensAfterRefresh(ctx context.Context, refreshToken, newToken *entities.Token) error {
	if err := uc.tokenRepo.Create(ctx, newToken); err != nil {
		return fmt.Errorf("failed to create refreshed token: %w", err)
	}

	if err := uc.tokenRepo.Update(ctx, refreshToken); err != nil {
		return fmt.Errorf("failed to update refresh token: %w", err)
	}

	uc.cacheManager.CacheToken(ctx, newToken.JWT, newToken)
	return nil
}

func (uc *TokenUseCase) performTokenRevocation(ctx context.Context, req *dto.TokenRevokeRequest) (int64, error) {
	var revokedCount int64
	var err error

	switch {
	case req.TokenID != nil:
		err = uc.tokenRepo.Revoke(ctx, *req.TokenID, req.Reason)
		if err == nil {
			revokedCount = 1
		}
	case req.UserID != nil:
		revokedCount, err = uc.tokenRepo.RevokeByUser(ctx, *req.UserID, req.Reason)
	case req.SessionID != nil:
		revokedCount, err = uc.tokenRepo.RevokeBySession(ctx, *req.SessionID, req.Reason)
	case req.JWT != nil:
		token, getErr := uc.tokenRepo.GetByJWT(ctx, *req.JWT)
		if getErr != nil {
			err = fmt.Errorf("token not found")
		} else {
			err = uc.tokenRepo.Revoke(ctx, token.ID, req.Reason)
			if err == nil {
				revokedCount = 1
			}
		}
	default:
		err = fmt.Errorf("no revocation criteria specified")
	}

	return revokedCount, err
}

// Utility function
func getIPString(ip interface{}) string {
	if ip == nil {
		return ""
	}
	return fmt.Sprintf("%v", ip)
}
