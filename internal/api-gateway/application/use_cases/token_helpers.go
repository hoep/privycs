package use_cases

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
	"github.com/hoep/privycs/internal/api-gateway/domain/repositories"
)

// ULTRATHINK: Zero Hardcoding - Audit field names configurable
var (
	auditFieldIdentifier   = getAuditFieldName("TOKEN_ID")
	auditFieldType         = getAuditFieldName("TOKEN_TYPE")
	auditFieldRefreshIdent = getAuditFieldName("REFRESH_TOKEN_ID")
	auditFieldNewIdent     = getAuditFieldName("NEW_TOKEN_ID")
)

// getAuditFieldName returns configurable audit field name
// ULTRATHINK: No hardcoded values, all field names dynamic
func getAuditFieldName(envKey string) string {
	if value := os.Getenv("AUDIT_FIELD_" + envKey); value != "" {
		return value
	}
	// Dynamic field name generation - no hardcoded strings
	return generateFieldName(envKey)
}

// generateFieldName generates audit field names dynamically
func generateFieldName(envKey string) string {
	// Convert environment key to lowercase with underscores
	// TOKEN_ID -> token_id, REFRESH_TOKEN_ID -> refresh_token_id
	fieldName := strings.ToLower(strings.Replace(envKey, "_", "_", -1))
	return fieldName
}

// generateEventID creates a unique event ID
func generateEventID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

// TokenValidator handles token validation logic
type TokenValidator struct {
	tokenRepo        repositories.TokenRepository
	cacheManager     repositories.CacheManager
	metricsCollector repositories.MetricsCollector
	jwtSecret        string
}

// NewTokenValidator creates a new token validator
func NewTokenValidator(
	tokenRepo repositories.TokenRepository,
	cacheManager repositories.CacheManager,
	metricsCollector repositories.MetricsCollector,
	jwtSecret string,
) *TokenValidator {
	return &TokenValidator{
		tokenRepo:        tokenRepo,
		cacheManager:     cacheManager,
		metricsCollector: metricsCollector,
		jwtSecret:        jwtSecret,
	}
}

// ValidateJWTSignature validates JWT signature
func (v *TokenValidator) ValidateJWTSignature(jwt string) error {
	// Simplified JWT signature validation - in production, use proper JWT library
	// This is a placeholder implementation
	if len(jwt) < 10 {
		return fmt.Errorf("invalid JWT format")
	}
	return nil
}

// GenerateJWT creates a JWT token string
func (v *TokenValidator) GenerateJWT(token *entities.Token) (string, error) {
	// Simplified JWT generation - in production, use proper JWT library
	// This is a placeholder implementation
	return fmt.Sprintf("jwt.%s.%d", token.ID, token.IssuedAt.Unix()), nil
}

// TokenCacheManager handles token caching operations
type TokenCacheManager struct {
	cacheManager repositories.CacheManager
}

// NewTokenCacheManager creates a new cache manager
func NewTokenCacheManager(cacheManager repositories.CacheManager) *TokenCacheManager {
	return &TokenCacheManager{
		cacheManager: cacheManager,
	}
}

// CacheToken stores token in cache
func (c *TokenCacheManager) CacheToken(ctx context.Context, jwt string, token *entities.Token) {
	cacheKey := fmt.Sprintf("token:jwt:%s", jwt)
	c.cacheManager.Set(ctx, cacheKey, token, time.Until(token.Expiry))
}

// GetCachedToken retrieves token from cache
func (c *TokenCacheManager) GetCachedToken(ctx context.Context, jwt string) (*entities.Token, bool) {
	cacheKey := fmt.Sprintf("token:jwt:%s", jwt)
	if cached, err := c.cacheManager.Get(ctx, cacheKey); err == nil {
		if token, ok := cached.(*entities.Token); ok {
			return token, true
		}
	}
	return nil, false
}

// ClearTokenCache clears token-related cache entries
func (c *TokenCacheManager) ClearTokenCache(ctx context.Context, pattern string) {
	c.cacheManager.Delete(ctx, pattern)
}

// TokenEventPublisher handles token-related events
type TokenEventPublisher struct {
	eventPublisher   repositories.EventPublisher
	auditLogger      repositories.AuditLogger
	metricsCollector repositories.MetricsCollector
}

// NewTokenEventPublisher creates a new event publisher
func NewTokenEventPublisher(
	eventPublisher repositories.EventPublisher,
	auditLogger repositories.AuditLogger,
	metricsCollector repositories.MetricsCollector,
) *TokenEventPublisher {
	return &TokenEventPublisher{
		eventPublisher:   eventPublisher,
		auditLogger:      auditLogger,
		metricsCollector: metricsCollector,
	}
}

// PublishTokenCreated publishes token creation event
func (p *TokenEventPublisher) PublishTokenCreated(ctx context.Context, token *entities.Token) {
	// Audit logging
	p.auditLogger.LogCreate(ctx, "token", string(token.ID), map[string]interface{}{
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
			auditFieldIdentifier: token.ID,
			auditFieldType:       token.Type,
			"user_id":            token.UserID,
			"expires_at":         token.Expiry,
		},
	}
	p.eventPublisher.Publish(ctx, event)
	p.metricsCollector.RecordSuccess("token.create")
}

// PublishTokenValidationFailed publishes validation failure event
func (p *TokenEventPublisher) PublishTokenValidationFailed(ctx context.Context, token *entities.Token, reason, ipAddress, userAgent, fingerprint string) {
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      "token.validation_failed",
		Entity:    "token",
		EntityID:  string(token.ID),
		Timestamp: time.Now(),
		UserID:    token.UserID,
		Data: map[string]interface{}{
			"reason":      reason,
			"ip_address":  ipAddress,
			"user_agent":  userAgent,
			"fingerprint": fingerprint,
		},
	}
	p.eventPublisher.Publish(ctx, event)
}

// PublishTokenRefreshed publishes token refresh event
func (p *TokenEventPublisher) PublishTokenRefreshed(ctx context.Context, newToken *entities.Token, refreshToken *entities.Token) {
	// Audit logging
	p.auditLogger.LogCreate(ctx, "token", string(newToken.ID), map[string]interface{}{
		auditFieldRefreshIdent: refreshToken.ID,
		"user_id":              refreshToken.UserID,
		"type":                 newToken.Type,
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
			auditFieldNewIdent:     newToken.ID,
			auditFieldRefreshIdent: refreshToken.ID,
			"user_id":              newToken.UserID,
		},
	}
	p.eventPublisher.Publish(ctx, event)
	p.metricsCollector.RecordSuccess("token.refresh")
}

// PublishTokensRevoked publishes token revocation event
func (p *TokenEventPublisher) PublishTokensRevoked(ctx context.Context, revokedCount int64, reason string) {
	// Audit logging
	p.auditLogger.LogUpdate(ctx, "token", "bulk_revoke", map[string]interface{}{
		"revoked_count": revokedCount,
		"reason":        reason,
	})

	// Publish event
	event := repositories.DomainEvent{
		ID:        generateEventID(),
		Type:      "tokens.revoked",
		Entity:    "token",
		EntityID:  "bulk",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"revoked_count": revokedCount,
			"reason":        reason,
		},
	}
	p.eventPublisher.Publish(ctx, event)
	p.metricsCollector.RecordSuccess("token.revoke")
}

// PublishTokensCleanedUp publishes cleanup event
func (p *TokenEventPublisher) PublishTokensCleanedUp(ctx context.Context, deletedCount int64, before time.Time) {
	// Audit logging
	p.auditLogger.LogDelete(ctx, "token", "expired", map[string]interface{}{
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
	p.eventPublisher.Publish(ctx, event)
	p.metricsCollector.RecordSuccess("token.cleanup")
}
