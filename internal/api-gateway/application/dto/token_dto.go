package dto

import (
	"time"

	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
)

// TokenResponse represents a token in API responses
type TokenResponse struct {
	ID           entities.TokenID     `json:"id"`
	Type         entities.TokenType   `json:"type"`
	Status       entities.TokenStatus `json:"status"`
	UserID       string               `json:"user_id"`
	SessionID    string               `json:"session_id,omitempty"`
	DeviceID     string               `json:"device_id,omitempty"`
	IPAddress    string               `json:"ip_address,omitempty"`
	UserAgent    string               `json:"user_agent,omitempty"`
	Fingerprint  string               `json:"fingerprint,omitempty"`
	CreatedAt    time.Time            `json:"created_at"`
	UpdatedAt    time.Time            `json:"updated_at"`
	Expiry       time.Time            `json:"expiry"`
	NotBefore    time.Time            `json:"not_before"`
	LastUsed     time.Time            `json:"last_used,omitempty"`
	Revoked      bool                 `json:"revoked"`
	RevokedAt    *time.Time           `json:"revoked_at,omitempty"`
	RevokeReason string               `json:"revoke_reason,omitempty"`
	UsageCount   int64                `json:"usage_count"`
	RefreshCount int                  `json:"refresh_count"`
}

// CreateTokenRequest represents a request to create a new token
type CreateTokenRequest struct {
	Type      entities.TokenType `json:"type" validate:"required"`
	UserID    string             `json:"user_id" validate:"required"`
	Duration  time.Duration      `json:"duration" validate:"required"`
	SessionID string             `json:"session_id,omitempty"`
	DeviceID  string             `json:"device_id,omitempty"`
	IPAddress string             `json:"ip_address,omitempty"`
	UserAgent string             `json:"user_agent,omitempty"`
}

// RefreshTokenRequest represents a request to refresh a token
type RefreshTokenRequest struct {
	TokenID  entities.TokenID `json:"token_id" validate:"required"`
	Duration time.Duration    `json:"duration" validate:"required"`
}

// RevokeTokenRequest represents a request to revoke a token
type RevokeTokenRequest struct {
	TokenID entities.TokenID `json:"token_id" validate:"required"`
	Reason  string           `json:"reason" validate:"required"`
}

// TokenValidationRequest represents a request to validate a token
type TokenValidationRequest struct {
	TokenID entities.TokenID `json:"token_id,omitempty"`
	JWT     string           `json:"jwt,omitempty" validate:"required"`
}

// TokenValidationResponse represents the result of token validation
type TokenValidationResponse struct {
	Valid     bool           `json:"valid"`
	Token     *TokenResponse `json:"token,omitempty"`
	Claims    *TokenClaims   `json:"claims,omitempty"`
	Error     string         `json:"error,omitempty"`
	Reason    string         `json:"reason,omitempty"`
	ExpiresIn time.Duration  `json:"expires_in,omitempty"`
}

// TokenRefreshRequest represents a token refresh request
type TokenRefreshRequest struct {
	RefreshToken string        `json:"refresh_token" validate:"required"`
	Duration     time.Duration `json:"duration,omitempty"`
}

// TokenRefreshResponse represents a token refresh response
type TokenRefreshResponse struct {
	AccessToken  string        `json:"access_token"`
	TokenType    string        `json:"token_type"`
	ExpiresIn    time.Duration `json:"expires_in"`
	RefreshToken string        `json:"refresh_token,omitempty"`
}

// TokenRevokeRequest represents a token revocation request
type TokenRevokeRequest struct {
	Token string `json:"token" validate:"required"`
}

// TokenRevokeResponse represents a token revocation response
type TokenRevokeResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

// TokenClaims represents token claims for API responses
type TokenClaims struct {
	UserID      string    `json:"user_id"`
	Email       string    `json:"email,omitempty"`
	Roles       []string  `json:"roles,omitempty"`
	Permissions []string  `json:"permissions,omitempty"`
	Nonce       string    `json:"nonce"`
	IssuedAt    time.Time `json:"iat"`
	ExpiresAt   time.Time `json:"exp"`
	NotBefore   time.Time `json:"nbf"`
	Issuer      string    `json:"iss"`
	Subject     string    `json:"sub"`
	Audience    string    `json:"aud"`
}

// ToEntity converts CreateTokenRequest to Token entity
func (r *CreateTokenRequest) ToEntity() (*entities.Token, error) {
	return entities.NewToken(r.Type, r.UserID, r.Duration)
}

// FromTokenEntity converts Token entity to TokenResponse
func FromTokenEntity(token *entities.Token) *TokenResponse {
	response := &TokenResponse{
		ID:           token.ID,
		Type:         token.Type,
		Status:       token.Status,
		UserID:       token.UserID,
		SessionID:    token.SessionID,
		DeviceID:     token.DeviceID,
		UserAgent:    token.UserAgent,
		Fingerprint:  token.Fingerprint,
		CreatedAt:    token.CreatedAt,
		UpdatedAt:    token.UpdatedAt,
		Expiry:       token.Expiry,
		NotBefore:    token.NotBefore,
		LastUsed:     token.LastUsed,
		Revoked:      token.Revoked,
		RevokedAt:    token.RevokedAt,
		RevokeReason: token.RevokeReason,
		UsageCount:   token.UsageCount,
		RefreshCount: token.RefreshCount,
	}

	if token.IPAddress != nil {
		response.IPAddress = token.IPAddress.String()
	}

	return response
}

// FromTokenClaims converts TokenClaims entity to TokenClaims DTO
func FromTokenClaims(claims *entities.TokenClaims) *TokenClaims {
	if claims == nil {
		return nil
	}

	return &TokenClaims{
		UserID:      claims.UserID,
		Email:       claims.Email,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
		Nonce:       claims.Nonce,
		IssuedAt:    claims.IssuedAt,
		ExpiresAt:   claims.ExpiresAt,
		NotBefore:   claims.NotBefore,
		Issuer:      claims.Issuer,
		Subject:     claims.Subject,
		Audience:    claims.Audience,
	}
}
