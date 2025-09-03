package services

import (
	"context"
	"crypto/rsa"

	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
)

// TokenClaims represents JWT token claims
type TokenClaims struct {
	UserID      string   `json:"user_id"`
	Username    string   `json:"username"`
	Email       string   `json:"email"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
	MFAVerified bool     `json:"mfa_verified"`
	SessionID   string   `json:"session_id"`
	Issuer      string   `json:"iss"`
	Subject     string   `json:"sub"`
	Audience    []string `json:"aud"`
	ExpiresAt   int64    `json:"exp"`
	IssuedAt    int64    `json:"iat"`
	NotBefore   int64    `json:"nbf"`
}

// TokenRequest holds parameters for token generation
type TokenRequest struct {
	UserID      string   `json:"user_id"`
	Username    string   `json:"username"`
	Email       string   `json:"email"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
	MFAVerified bool     `json:"mfa_verified"`
}

// TokenService defines interface for JWT token operations
type TokenService interface {
	// GenerateToken creates a new JWT token
	GenerateToken(ctx context.Context, req TokenRequest) (*entities.Token, error)

	// ValidateToken validates and parses JWT token
	ValidateToken(ctx context.Context, tokenString string) (*TokenClaims, error)

	// RefreshToken creates new token from existing valid token
	RefreshToken(ctx context.Context, tokenString string) (*entities.Token, error)

	// RevokeToken invalidates a token
	RevokeToken(ctx context.Context, tokenString string) error

	// GetTokenClaims extracts claims without validation
	GetTokenClaims(ctx context.Context, tokenString string) (*TokenClaims, error)
}

// KeyManager defines interface for cryptographic key management
type KeyManager interface {
	// GetPrivateKey returns the current private key
	GetPrivateKey(ctx context.Context) (*rsa.PrivateKey, error)

	// GetPublicKey returns the current public key
	GetPublicKey(ctx context.Context) (*rsa.PublicKey, error)

	// RotateKeys generates and stores new key pair
	RotateKeys(ctx context.Context) error

	// LoadKeys loads existing keys or generates new ones
	LoadKeys(ctx context.Context) error
}
