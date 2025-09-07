package crypto

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v4"

	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
	"github.com/hoep/privycs/internal/api-gateway/domain/services"
)

// tokenService implements TokenService interface
type tokenService struct {
	keyManager  services.KeyManager
	tokenExpiry time.Duration
}

// NewTokenService creates new token service
func NewTokenService(keyManager services.KeyManager, tokenExpiry time.Duration) services.TokenService {
	return &tokenService{
		keyManager:  keyManager,
		tokenExpiry: tokenExpiry,
	}
}

// GenerateToken creates new JWT token
func (ts *tokenService) GenerateToken(ctx context.Context, req services.TokenRequest) (*entities.Token, error) {
	privateKey, err := ts.keyManager.GetPrivateKey(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get private key: %w", err)
	}

	now := time.Now()
	exp := now.Add(ts.tokenExpiry)

	claims := jwt.MapClaims{
		"user_id":      req.UserID,
		"username":     req.Username,
		"email":        req.Email,
		"roles":        req.Roles,
		"permissions":  req.Permissions,
		"mfa_verified": req.MFAVerified,
		"session_id":   ts.generateSessionID(),
		"iss":          "privycs-api-gateway",
		"sub":          req.UserID,
		"aud":          []string{"privycs"},
		"exp":          exp.Unix(),
		"iat":          now.Unix(),
		"nbf":          now.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tokenString, err := token.SignedString(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to sign token: %w", err)
	}

	return &entities.Token{
		Value:     tokenString,
		UserID:    req.UserID,
		SessionID: claims["session_id"].(string),
		ExpiresAt: exp,
		IssuedAt:  now,
	}, nil
}

// ValidateToken validates JWT token and returns claims
func (ts *tokenService) ValidateToken(ctx context.Context, tokenString string) (*services.TokenClaims, error) {
	publicKey, err := ts.keyManager.GetPublicKey(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get public key: %w", err)
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return publicKey, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	// Validate issuer
	if iss, ok := claims["iss"].(string); !ok || iss != "privycs-api-gateway" {
		return nil, fmt.Errorf("invalid token issuer")
	}

	return ts.mapClaimsToTokenClaims(claims)
}

// RefreshToken creates new token from existing valid token
func (ts *tokenService) RefreshToken(ctx context.Context, tokenString string) (*entities.Token, error) {
	claims, err := ts.ValidateToken(ctx, tokenString)
	if err != nil {
		return nil, err
	}

	req := services.TokenRequest{
		UserID:      claims.UserID,
		Username:    claims.Username,
		Email:       claims.Email,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
		MFAVerified: claims.MFAVerified,
	}

	return ts.GenerateToken(ctx, req)
}

// RevokeToken invalidates token (placeholder - requires token blacklist)
func (ts *tokenService) RevokeToken(ctx context.Context, tokenString string) error {
	// In a real implementation, this would add the token to a blacklist
	// For now, we return success as session revocation handles access control
	return nil
}

// GetTokenClaims extracts claims without validation
func (ts *tokenService) GetTokenClaims(ctx context.Context, tokenString string) (*services.TokenClaims, error) {
	token, _, err := new(jwt.Parser).ParseUnverified(tokenString, jwt.MapClaims{})
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	return ts.mapClaimsToTokenClaims(claims)
}

// mapClaimsToTokenClaims converts jwt.MapClaims to TokenClaims
func (ts *tokenService) mapClaimsToTokenClaims(claims jwt.MapClaims) (*services.TokenClaims, error) {
	tokenClaims := &services.TokenClaims{}

	ts.mapBasicClaims(claims, tokenClaims)
	ts.mapAuthClaims(claims, tokenClaims)
	ts.mapArrayClaims(claims, tokenClaims)

	return ts.mapTimestampClaims(claims, tokenClaims)
}

// mapBasicClaims maps basic user claims
func (ts *tokenService) mapBasicClaims(claims jwt.MapClaims, tokenClaims *services.TokenClaims) {
	if userID, ok := claims["user_id"].(string); ok {
		tokenClaims.UserID = userID
	}
	if username, ok := claims["username"].(string); ok {
		tokenClaims.Username = username
	}
	if email, ok := claims["email"].(string); ok {
		tokenClaims.Email = email
	}
}

// mapAuthClaims maps authentication-related claims
func (ts *tokenService) mapAuthClaims(claims jwt.MapClaims, tokenClaims *services.TokenClaims) {
	if sessionID, ok := claims["session_id"].(string); ok {
		tokenClaims.SessionID = sessionID
	}
	if mfaVerified, ok := claims["mfa_verified"].(bool); ok {
		tokenClaims.MFAVerified = mfaVerified
	}
	if issuer, ok := claims["iss"].(string); ok {
		tokenClaims.Issuer = issuer
	}
	if subject, ok := claims["sub"].(string); ok {
		tokenClaims.Subject = subject
	}
}

// mapArrayClaims maps array-based claims like roles and permissions
func (ts *tokenService) mapArrayClaims(claims jwt.MapClaims, tokenClaims *services.TokenClaims) {
	if roles, ok := claims["roles"].([]interface{}); ok {
		for _, role := range roles {
			if roleStr, ok := role.(string); ok {
				tokenClaims.Roles = append(tokenClaims.Roles, roleStr)
			}
		}
	}

	if permissions, ok := claims["permissions"].([]interface{}); ok {
		for _, permission := range permissions {
			if permStr, ok := permission.(string); ok {
				tokenClaims.Permissions = append(tokenClaims.Permissions, permStr)
			}
		}
	}

	if aud, ok := claims["aud"].([]interface{}); ok {
		for _, a := range aud {
			if audStr, ok := a.(string); ok {
				tokenClaims.Audience = append(tokenClaims.Audience, audStr)
			}
		}
	}
}

// mapTimestampClaims maps timestamp-related claims
func (ts *tokenService) mapTimestampClaims(claims jwt.MapClaims, tokenClaims *services.TokenClaims) (*services.TokenClaims, error) {
	if exp, ok := claims["exp"].(float64); ok {
		tokenClaims.ExpiresAt = int64(exp)
	}
	if iat, ok := claims["iat"].(float64); ok {
		tokenClaims.IssuedAt = int64(iat)
	}
	if nbf, ok := claims["nbf"].(float64); ok {
		tokenClaims.NotBefore = int64(nbf)
	}
	return tokenClaims, nil
}

// generateSessionID generates cryptographically secure session ID
func (ts *tokenService) generateSessionID() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return fmt.Sprintf("%x", bytes)
}
