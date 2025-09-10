package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"

	"github.com/hoep/privycs/internal/api-gateway/config"
)

// JWTManager handles JWT operations with filesystem key storage
// ULTRATHINK: Enterprise-grade JWT management with secure key storage
type JWTManager struct {
	publicKey  *rsa.PublicKey
	privateKey *rsa.PrivateKey
	config     *config.SecurityConfig
}

// Claims represents JWT claims with enterprise fields
type Claims struct {
	UserID      string   `json:"user_id"`
	Username    string   `json:"username"`
	Email       string   `json:"email"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
	MFAVerified bool     `json:"mfa_verified"`
	SessionID   string   `json:"session_id"`
	jwt.RegisteredClaims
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

// NewJWTManager creates a new JWT manager with filesystem key storage
func NewJWTManager(config *config.SecurityConfig) (*JWTManager, error) {
	manager := &JWTManager{
		config: config,
	}

	// ULTRATHINK: Load keys from secure filesystem storage
	if err := manager.loadKeys(); err != nil {
		return nil, fmt.Errorf("failed to load JWT keys: %w", err)
	}

	return manager, nil
}

// loadKeys loads RSA public/private keys from filesystem
func (j *JWTManager) loadKeys() error {
	if j.config.JWT.KeyPath == "" {
		return fmt.Errorf("JWT key path not configured")
	}

	if err := j.loadPrivateKey(); err != nil {
		return err
	}

	return j.loadPublicKey()
}

// loadPrivateKey loads and parses the private key
func (j *JWTManager) loadPrivateKey() error {
	privateKeyPath := j.config.JWT.KeyPath + "/private.pem"
	privateKeyData, err := os.ReadFile(privateKeyPath)
	if err != nil {
		if os.IsNotExist(err) {
			return j.generateAndStoreKeys()
		}
		return fmt.Errorf("failed to read private key: %w", err)
	}

	privateKey, err := j.parsePrivateKeyData(privateKeyData)
	if err != nil {
		return err
	}

	j.privateKey = privateKey
	return nil
}

// loadPublicKey loads and parses the public key
func (j *JWTManager) loadPublicKey() error {
	publicKeyPath := j.config.JWT.KeyPath + "/public.pem"
	publicKeyData, err := os.ReadFile(publicKeyPath)
	if err != nil {
		return fmt.Errorf("failed to read public key: %w", err)
	}

	publicKey, err := j.parsePublicKeyData(publicKeyData)
	if err != nil {
		return err
	}

	j.publicKey = publicKey
	return nil
}

// parsePrivateKeyData parses PEM-encoded private key data
func (j *JWTManager) parsePrivateKeyData(data []byte) (*rsa.PrivateKey, error) {
	privateKeyBlock, _ := pem.Decode(data)
	if privateKeyBlock == nil {
		return nil, fmt.Errorf("failed to decode private key PEM")
	}

	return x509.ParsePKCS1PrivateKey(privateKeyBlock.Bytes)
}

// parsePublicKeyData parses PEM-encoded public key data
func (j *JWTManager) parsePublicKeyData(data []byte) (*rsa.PublicKey, error) {
	publicKeyBlock, _ := pem.Decode(data)
	if publicKeyBlock == nil {
		return nil, fmt.Errorf("failed to decode public key PEM")
	}

	publicKeyInterface, err := x509.ParsePKIXPublicKey(publicKeyBlock.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse public key: %w", err)
	}

	publicKey, ok := publicKeyInterface.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("public key is not RSA")
	}

	return publicKey, nil
}

// generateAndStoreKeys generates new RSA key pair and stores in filesystem
func (j *JWTManager) generateAndStoreKeys() error {
	// Create key directory with secure permissions
	if err := os.MkdirAll(j.config.JWT.KeyPath, 0700); err != nil {
		return fmt.Errorf("failed to create key directory: %w", err)
	}

	// Generate RSA key pair (4096 bits for enterprise security)
	privateKey, err := rsa.GenerateKey(rand.Reader, 4096)
	if err != nil {
		return fmt.Errorf("failed to generate RSA key: %w", err)
	}

	// Store private key
	privateKeyBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privateKeyBytes,
	})

	privateKeyPath := j.config.JWT.KeyPath + "/private.pem"
	if err := os.WriteFile(privateKeyPath, privateKeyPEM, 0600); err != nil {
		return fmt.Errorf("failed to write private key: %w", err)
	}

	// Store public key
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return fmt.Errorf("failed to marshal public key: %w", err)
	}

	publicKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
	})

	publicKeyPath := j.config.JWT.KeyPath + "/public.pem"
	if err := os.WriteFile(publicKeyPath, publicKeyPEM, 0644); err != nil {
		return fmt.Errorf("failed to write public key: %w", err)
	}

	j.privateKey = privateKey
	j.publicKey = &privateKey.PublicKey

	return nil
}

// GenerateToken creates a new JWT token with enterprise claims
func (j *JWTManager) GenerateToken(req TokenRequest) (string, error) {
	now := time.Now()
	claims := &Claims{
		UserID:      req.UserID,
		Username:    req.Username,
		Email:       req.Email,
		Roles:       req.Roles,
		Permissions: req.Permissions,
		MFAVerified: req.MFAVerified,
		SessionID:   generateSessionID(),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(j.config.JWT.TokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "privycs-api-gateway",
			Subject:   req.UserID,
			Audience:  []string{"privycs"},
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(j.privateKey)
}

// ValidateToken validates and parses JWT token
func (j *JWTManager) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return j.publicKey, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		// ULTRATHINK: Additional validation for enterprise security
		if claims.Issuer != "privycs-api-gateway" {
			return nil, fmt.Errorf("invalid token issuer")
		}

		// Check if MFA is required but not verified
		if j.config.Authentication.MFARequired && !claims.MFAVerified {
			return nil, fmt.Errorf("MFA verification required")
		}

		return claims, nil
	}

	return nil, fmt.Errorf("invalid token claims")
}

// Middleware creates Fiber middleware for JWT authentication
func (j *JWTManager) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Extract token from Authorization header
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Authorization header required",
				"message": "Missing Authorization header",
			})
		}

		// Check Bearer token format
		tokenParts := strings.SplitN(authHeader, " ", 2)
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Invalid authorization format",
				"message": "Authorization header must be 'Bearer <token>'",
			})
		}

		// Validate token
		claims, err := j.ValidateToken(tokenParts[1])
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Invalid token",
				"message": err.Error(),
			})
		}

		// Store claims in context for use by handlers
		c.Locals("user_id", claims.UserID)
		c.Locals("username", claims.Username)
		c.Locals("email", claims.Email)
		c.Locals("roles", claims.Roles)
		c.Locals("permissions", claims.Permissions)
		c.Locals("mfa_verified", claims.MFAVerified)
		c.Locals("session_id", claims.SessionID)
		c.Locals("claims", claims)

		return c.Next()
	}
}

// OptionalMiddleware creates middleware that allows both authenticated and anonymous access
func (j *JWTManager) OptionalMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			// No authorization header - proceed as anonymous
			return c.Next()
		}

		// Try to validate token
		tokenParts := strings.SplitN(authHeader, " ", 2)
		if len(tokenParts) == 2 && tokenParts[0] == "Bearer" {
			if claims, err := j.ValidateToken(tokenParts[1]); err == nil {
				// Valid token - store claims
				c.Locals("user_id", claims.UserID)
				c.Locals("username", claims.Username)
				c.Locals("email", claims.Email)
				c.Locals("roles", claims.Roles)
				c.Locals("permissions", claims.Permissions)
				c.Locals("mfa_verified", claims.MFAVerified)
				c.Locals("session_id", claims.SessionID)
				c.Locals("claims", claims)
			}
		}

		return c.Next()
	}
}

// RequirePermission creates middleware that requires specific permission
func (j *JWTManager) RequirePermission(permission string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims, ok := c.Locals("claims").(*Claims)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Authentication required",
				"message": "Valid JWT token required",
			})
		}

		// Check if user has required permission
		for _, perm := range claims.Permissions {
			if perm == permission || perm == "*" {
				return c.Next()
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   "Insufficient permissions",
			"message": fmt.Sprintf("Permission '%s' required", permission),
		})
	}
}

// RequireRole creates middleware that requires specific role
func (j *JWTManager) RequireRole(role string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims, ok := c.Locals("claims").(*Claims)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Authentication required",
				"message": "Valid JWT token required",
			})
		}

		// Check if user has required role
		for _, userRole := range claims.Roles {
			if userRole == role || userRole == "admin" {
				return c.Next()
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   "Insufficient role",
			"message": fmt.Sprintf("Role '%s' required", role),
		})
	}
}

// GetUserFromContext extracts user information from Fiber context
func GetUserFromContext(c *fiber.Ctx) (*Claims, bool) {
	claims, ok := c.Locals("claims").(*Claims)
	return claims, ok
}

// generateSessionID generates a unique session ID
func generateSessionID() string {
	// Generate cryptographically secure session ID
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return fmt.Sprintf("%x", bytes)
}
