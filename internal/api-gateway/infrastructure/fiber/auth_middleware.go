package fiber

import (
	"context"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/hoep/privycs/internal/api-gateway/application/use_cases"
	"github.com/hoep/privycs/internal/api-gateway/domain/services"
)

// AuthMiddleware provides Fiber authentication middleware using Clean Architecture
type AuthMiddleware struct {
	authUseCases *use_cases.AuthUseCases
}

// NewAuthMiddleware creates new authentication middleware
func NewAuthMiddleware(authUseCases *use_cases.AuthUseCases) *AuthMiddleware {
	return &AuthMiddleware{
		authUseCases: authUseCases,
	}
}

// RequiredAuth creates middleware that requires authentication
func (am *AuthMiddleware) RequiredAuth() fiber.Handler {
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

		// Validate token using use case
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		claims, err := am.authUseCases.ValidateTokenUseCase(ctx, tokenParts[1])
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Invalid token",
				"message": err.Error(),
			})
		}

		// Store claims in context for use by handlers
		am.storeClaims(c, claims)

		return c.Next()
	}
}

// OptionalAuth creates middleware that allows both authenticated and anonymous access
func (am *AuthMiddleware) OptionalAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			// No authorization header - proceed as anonymous
			return c.Next()
		}

		// Try to validate token
		tokenParts := strings.SplitN(authHeader, " ", 2)
		if len(tokenParts) == 2 && tokenParts[0] == "Bearer" {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			if claims, err := am.authUseCases.ValidateTokenUseCase(ctx, tokenParts[1]); err == nil {
				// Valid token - store claims
				am.storeClaims(c, claims)
			}
		}

		return c.Next()
	}
}

// RequirePermission creates middleware that requires specific permission
func (am *AuthMiddleware) RequirePermission(permission string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims := am.getClaimsFromContext(c)
		if claims == nil {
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
			"message": "Permission '" + permission + "' required",
		})
	}
}

// RequireRole creates middleware that requires specific role
func (am *AuthMiddleware) RequireRole(role string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims := am.getClaimsFromContext(c)
		if claims == nil {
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
			"message": "Role '" + role + "' required",
		})
	}
}

// storeClaims stores token claims in Fiber context
func (am *AuthMiddleware) storeClaims(c *fiber.Ctx, claims *services.TokenClaims) {
	c.Locals("user_id", claims.UserID)
	c.Locals("username", claims.Username)
	c.Locals("email", claims.Email)
	c.Locals("roles", claims.Roles)
	c.Locals("permissions", claims.Permissions)
	c.Locals("mfa_verified", claims.MFAVerified)
	c.Locals("session_id", claims.SessionID)
	c.Locals("claims", claims)
}

// getClaimsFromContext extracts token claims from Fiber context
func (am *AuthMiddleware) getClaimsFromContext(c *fiber.Ctx) *services.TokenClaims {
	claims, ok := c.Locals("claims").(*services.TokenClaims)
	if !ok {
		return nil
	}
	return claims
}

// GetUserFromContext extracts user information from Fiber context
func GetUserFromContext(c *fiber.Ctx) (*services.TokenClaims, bool) {
	claims, ok := c.Locals("claims").(*services.TokenClaims)
	return claims, ok
}
