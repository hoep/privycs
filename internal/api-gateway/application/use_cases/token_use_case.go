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
	auditLogger      repositories.AuditLogger
	eventPublisher   repositories.EventPublisher
	cacheManager     repositories.CacheManager
	metricsCollector repositories.MetricsCollector
	jwtSecret        string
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
		auditLogger:      auditLogger,
		eventPublisher:   eventPublisher,
		cacheManager:     cacheManager,
		metricsCollector: metricsCollector,
		jwtSecret:        jwtSecret,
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
	existingTokens, err := uc.tokenRepo.GetByUser(ctx, req.UserID)
	if err != nil {
		uc.metricsCollector.RecordError("token.create", err)
		return nil, fmt.Errorf("failed to check existing tokens: %w", err)
	}

	activeCount := 0
	for _, token := range existingTokens {
		if !token.IsExpired() && !token.Revoked {
			activeCount++
		}
	}

	if activeCount >= uc.maxTokensPerUser {
		err := fmt.Errorf("maximum tokens per user exceeded: %d", uc.maxTokensPerUser)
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
	jwtString, err := uc.generateJWT(token)
	if err != nil {
		uc.metricsCollector.RecordError("token.create", err)
		return nil, fmt.Errorf("failed to generate JWT: %w", err)
	}
	token.JWT = jwtString

	// Validate nonce uniqueness
	if token.Claims.Nonce != "" {
		valid, err := uc.tokenRepo.ValidateNonce(ctx, token.Claims.Nonce)
		if err != nil || !valid {
			uc.metricsCollector.RecordError("token.create", fmt.Errorf("nonce validation failed"))
			return nil, fmt.Errorf("nonce validation failed (possible replay attack)")
		}

		// Store nonce
		if err := uc.tokenRepo.StoreNonce(ctx, token.Claims.Nonce, token.Expiry); err != nil {
			uc.metricsCollector.RecordError("token.create", err)
			return nil, fmt.Errorf("failed to store nonce: %w", err)
		}
	}

	// Create token
	if err := uc.tokenRepo.Create(ctx, token); err != nil {
		uc.metricsCollector.RecordError("token.create", err)
		return nil, fmt.Errorf("failed to create token: %w", err)
	}

	// Cache token for quick validation
	cacheKey := fmt.Sprintf("token:jwt:%s", jwtString)
	uc.cacheManager.Set(ctx, cacheKey, token, time.Until(token.Expiry))

	// Audit logging
	uc.auditLogger.LogCreate(ctx, "token", string(token.ID), map[string]interface{}{
		"user_id": token.UserID,
		"type":    token.Type,
		"expiry":  token.Expiry,
	})

	// Publish event
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      "token.created",
		Entity:    "token",
		EntityID:  string(token.ID),
		Timestamp: time.Now(),
		UserID:    token.UserID,
		Data: map[string]interface{}{
			"token_id":   token.ID,
			"token_type": token.Type,
			"user_id":    token.UserID,
			"expires_at": token.Expiry,
		},
	}
	uc.eventPublisher.Publish(ctx, event)

	uc.metricsCollector.RecordSuccess("token.create")
	return dto.FromTokenEntity(token), nil
}

// ValidateToken validates a JWT token with comprehensive security checks
func (uc *TokenUseCase) ValidateToken(ctx context.Context, req *dto.TokenValidationRequest) (*dto.TokenValidationResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("token.validate", time.Since(start))
	}()

	// Check cache first
	cacheKey := fmt.Sprintf("token:jwt:%s", req.JWT)
	if cached, err := uc.cacheManager.Get(ctx, cacheKey); err == nil {
		if token, ok := cached.(*entities.Token); ok {
			if token.IsValid() {
				// Record usage
				token.RecordUsage()
				uc.tokenRepo.RecordUsage(ctx, token.ID)

				response := &dto.TokenValidationResponse{
					Valid:       true,
					Token:       dto.FromTokenEntity(token),
					Claims:      dto.FromTokenEntity(token).Claims,
					ExpiresIn:   time.Until(token.Expiry),
					Permissions: token.Claims.Permissions,
					Roles:       token.Claims.Roles,
				}

				uc.metricsCollector.RecordSuccess("token.validate")
				return response, nil
			}
		}
	}

	// Get token from database
	token, err := uc.tokenRepo.GetByJWT(ctx, req.JWT)
	if err != nil {
		response := &dto.TokenValidationResponse{
			Valid:  false,
			Reason: "Token not found",
		}
		uc.metricsCollector.RecordSuccess("token.validate")
		return response, nil
	}

	// Validate JWT signature
	if err := uc.validateJWTSignature(req.JWT); err != nil {
		response := &dto.TokenValidationResponse{
			Valid:  false,
			Reason: "Invalid JWT signature",
		}
		uc.metricsCollector.RecordSuccess("token.validate")
		return response, nil
	}

	// Security checks - ULTRATHINK
	response := &dto.TokenValidationResponse{
		Valid: true,
		Token: dto.FromTokenEntity(token),
	}

	if err := token.Validate(); err != nil {
		response.Valid = false
		response.Reason = err.Error()
	} else {
		// Additional security validations
		if req.IPAddress != nil && token.IPAddress != nil && !req.IPAddress.Equal(token.IPAddress) {
			response.Valid = false
			response.Reason = "IP address mismatch"
		} else if req.UserAgent != "" && token.UserAgent != "" && req.UserAgent != token.UserAgent {
			response.Valid = false
			response.Reason = "User agent mismatch"
		} else if req.Fingerprint != "" && token.Fingerprint != "" && req.Fingerprint != token.Fingerprint {
			response.Valid = false
			response.Reason = "Device fingerprint mismatch"
		} else {
			// Token is valid - record usage
			token.RecordUsage()
			uc.tokenRepo.RecordUsage(ctx, token.ID)

			response.Claims = dto.FromTokenEntity(token).Claims
			response.ExpiresIn = time.Until(token.Expiry)
			response.Permissions = token.Claims.Permissions
			response.Roles = token.Claims.Roles

			// Update cache
			uc.cacheManager.Set(ctx, cacheKey, token, time.Until(token.Expiry))
		}
	}

	// Audit logging
	uc.auditLogger.LogRead(ctx, "token", string(token.ID))

	// Publish event for failed validations
	if !response.Valid {
		event := repositories.DomainEvent{
			ID:        generateEventID(),
			Type:      "token.validation_failed",
			Entity:    "token",
			EntityID:  string(token.ID),
			Timestamp: time.Now(),
			UserID:    token.UserID,
			Data: map[string]interface{}{
				"reason":      response.Reason,
				"ip_address":  req.IPAddress,
				"user_agent":  req.UserAgent,
				"fingerprint": req.Fingerprint,
			},
		}
		uc.eventPublisher.Publish(ctx, event)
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

	// Get refresh token
	refreshToken, err := uc.tokenRepo.GetByJWT(ctx, req.RefreshToken)
	if err != nil {
		uc.metricsCollector.RecordError("token.refresh", err)
		return nil, fmt.Errorf("refresh token not found")
	}

	// Validate refresh token
	if refreshToken.Type != entities.TokenTypeRefresh {
		err := fmt.Errorf("invalid token type for refresh: %s", refreshToken.Type)
		uc.metricsCollector.RecordError("token.refresh", err)
		return nil, err
	}

	if !refreshToken.IsValid() {
		err := fmt.Errorf("refresh token is invalid")
		uc.metricsCollector.RecordError("token.refresh", err)
		return nil, err
	}

	// Set default duration
	duration := 15 * time.Minute
	if req.Duration > 0 {
		duration = req.Duration
	}

	// Create new access token
	newToken, err := refreshToken.Refresh(duration)
	if err != nil {
		uc.metricsCollector.RecordError("token.refresh", err)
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
	jwtString, err := uc.generateJWT(newToken)
	if err != nil {
		uc.metricsCollector.RecordError("token.refresh", err)
		return nil, fmt.Errorf("failed to generate JWT: %w", err)
	}
	newToken.JWT = jwtString

	// Create new token
	if err := uc.tokenRepo.Create(ctx, newToken); err != nil {
		uc.metricsCollector.RecordError("token.refresh", err)
		return nil, fmt.Errorf("failed to create refreshed token: %w", err)
	}

	// Update refresh token
	if err := uc.tokenRepo.Update(ctx, refreshToken); err != nil {
		uc.metricsCollector.RecordError("token.refresh", err)
		return nil, fmt.Errorf("failed to update refresh token: %w", err)
	}

	// Cache new token
	cacheKey := fmt.Sprintf("token:jwt:%s", jwtString)
	uc.cacheManager.Set(ctx, cacheKey, newToken, time.Until(newToken.Expiry))

	// Audit logging
	uc.auditLogger.LogCreate(ctx, "token", string(newToken.ID), map[string]interface{}{
		"refresh_token_id": refreshToken.ID,
		"user_id":          refreshToken.UserID,
		"type":             newToken.Type,
	})

	// Publish event
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      "token.refreshed",
		Entity:    "token",
		EntityID:  string(newToken.ID),
		Timestamp: time.Now(),
		UserID:    newToken.UserID,
		Data: map[string]interface{}{
			"new_token_id":     newToken.ID,
			"refresh_token_id": refreshToken.ID,
			"user_id":          newToken.UserID,
		},
	}
	uc.eventPublisher.Publish(ctx, event)

	response := &dto.TokenRefreshResponse{
		AccessToken: dto.FromTokenEntity(newToken),
		ExpiresIn:   time.Until(newToken.Expiry),
	}

	uc.metricsCollector.RecordSuccess("token.refresh")
	return response, nil
}

// RevokeToken revokes one or more tokens
func (uc *TokenUseCase) RevokeToken(ctx context.Context, req *dto.TokenRevokeRequest) (*dto.TokenRevokeResponse, error) {
	start := time.Now()
	defer func() {
		uc.metricsCollector.RecordLatency("token.revoke", time.Since(start))
	}()

	var revokedCount int64
	var err error

	if req.TokenID != nil {
		// Revoke single token
		err = uc.tokenRepo.Revoke(ctx, *req.TokenID, req.Reason)
		if err == nil {
			revokedCount = 1
		}
	} else if req.UserID != nil {
		// Revoke all tokens for user
		revokedCount, err = uc.tokenRepo.RevokeByUser(ctx, *req.UserID, req.Reason)
	} else if req.SessionID != nil {
		// Revoke all tokens for session
		revokedCount, err = uc.tokenRepo.RevokeBySession(ctx, *req.SessionID, req.Reason)
	} else if req.JWT != nil {
		// Revoke by JWT
		token, getErr := uc.tokenRepo.GetByJWT(ctx, *req.JWT)
		if getErr != nil {
			err = fmt.Errorf("token not found")
		} else {
			err = uc.tokenRepo.Revoke(ctx, token.ID, req.Reason)
			if err == nil {
				revokedCount = 1
			}
		}
	} else {
		err = fmt.Errorf("no revocation criteria specified")
	}

	if err != nil {
		uc.metricsCollector.RecordError("token.revoke", err)
		return &dto.TokenRevokeResponse{
			Success: false,
			Reason:  err.Error(),
		}, nil
	}

	// Clear relevant cache
	uc.cacheManager.Delete(ctx, "tokens:*")

	// Audit logging
	uc.auditLogger.LogUpdate(ctx, "token", "bulk_revoke", req)

	// Publish event
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      "tokens.revoked",
		Entity:    "token",
		EntityID:  "bulk",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"revoked_count": revokedCount,
			"reason":        req.Reason,
		},
	}
	uc.eventPublisher.Publish(ctx, event)

	uc.metricsCollector.RecordSuccess("token.revoke")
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
	uc.cacheManager.Clear(ctx)

	// Audit logging
	uc.auditLogger.LogDelete(ctx, "token", "expired", map[string]interface{}{
		"before":        before,
		"deleted_count": deletedCount,
	})

	// Publish event
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      "tokens.cleaned_up",
		Entity:    "token",
		EntityID:  "cleanup",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"deleted_count": deletedCount,
			"before":        before,
		},
	}
	uc.eventPublisher.Publish(ctx, event)

	uc.metricsCollector.RecordSuccess("token.cleanup")
	return deletedCount, nil
}

// Helper methods

func (uc *TokenUseCase) generateJWT(token *entities.Token) (string, error) {
	// Simplified JWT generation - in production, use proper JWT library
	// This is a placeholder implementation
	return fmt.Sprintf("jwt.%s.%d", token.ID, token.IssuedAt.Unix()), nil
}

func (uc *TokenUseCase) validateJWTSignature(jwt string) error {
	// Simplified JWT signature validation - in production, use proper JWT library
	// This is a placeholder implementation
	if len(jwt) < 10 {
		return fmt.Errorf("invalid JWT format")
	}
	return nil
}
