package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/hoep/privycs/internal/api-gateway/application/dto"
	"github.com/hoep/privycs/internal/api-gateway/application/use_cases"
)

// JWTConfig represents JWT middleware configuration
type JWTConfig struct {
	TokenUseCase *use_cases.TokenUseCase
	SkipPaths    []string
	TokenLookup  string // "header:Authorization,query:token,cookie:jwt"
	AuthScheme   string // "Bearer"
	ContextKey   string // Key to store user info in context
	ErrorHandler fiber.Handler
}

// NewJWTMiddleware creates a new JWT authentication middleware
func NewJWTMiddleware(config *JWTConfig) fiber.Handler {
	// Set defaults
	if config.TokenLookup == "" {
		config.TokenLookup = "header:Authorization"
	}
	if config.AuthScheme == "" {
		config.AuthScheme = "Bearer"
	}
	if config.ContextKey == "" {
		config.ContextKey = "user"
	}
	if config.ErrorHandler == nil {
		config.ErrorHandler = defaultJWTErrorHandler
	}

	return func(c fiber.Ctx) error {
		// Skip authentication for certain paths
		path := c.Path()
		for _, skipPath := range config.SkipPaths {
			if strings.HasPrefix(path, skipPath) || path == skipPath {
				return c.Next()
			}
		}

		// Extract token from request
		token, err := extractToken(c, config)
		if err != nil {
			return config.ErrorHandler(c)
		}

		if token == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Missing authentication token",
				"code":    "TOKEN_MISSING",
				"message": "Authorization header is required",
			})
		}

		// Validate token
		validationReq := &dto.TokenValidationRequest{
			JWT:         token,
			IPAddress:   getClientIP(c),
			UserAgent:   c.Get("User-Agent"),
			Fingerprint: c.Get("X-Device-Fingerprint"),
		}

		validationResp, err := config.TokenUseCase.ValidateToken(c.Context(), validationReq)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "Token validation failed",
				"code":    "VALIDATION_ERROR",
				"message": err.Error(),
			})
		}

		if !validationResp.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Invalid token",
				"code":    "TOKEN_INVALID",
				"message": validationResp.Reason,
			})
		}

		// Store user information in context
		userInfo := &UserContext{
			UserID:      validationResp.Token.UserID,
			Email:       validationResp.Claims.Email,
			Roles:       validationResp.Roles,
			Permissions: validationResp.Permissions,
			TokenID:     validationResp.Token.ID,
			SessionID:   validationResp.Token.SessionID,
			DeviceID:    validationResp.Token.DeviceID,
			ExpiresAt:   validationResp.Token.Expiry,
		}

		c.Locals(config.ContextKey, userInfo)
		c.Locals("token", validationResp.Token)
		c.Locals("claims", validationResp.Claims)

		// Set response headers with token info
		c.Set("X-Token-Expires-In", validationResp.ExpiresIn.String())
		c.Set("X-User-ID", userInfo.UserID)

		return c.Next()
	}
}

// UserContext represents authenticated user information
type UserContext struct {
	UserID      string      `json:"user_id"`
	Email       string      `json:"email"`
	Roles       []string    `json:"roles"`
	Permissions []string    `json:"permissions"`
	TokenID     interface{} `json:"token_id"`
	SessionID   string      `json:"session_id"`
	DeviceID    string      `json:"device_id"`
	ExpiresAt   interface{} `json:"expires_at"`
}

// extractToken extracts JWT token from request based on configuration
func extractToken(c fiber.Ctx, config *JWTConfig) (string, error) {
	lookupMethods := strings.Split(config.TokenLookup, ",")

	for _, method := range lookupMethods {
		parts := strings.Split(strings.TrimSpace(method), ":")
		if len(parts) != 2 {
			continue
		}

		source := strings.TrimSpace(parts[0])
		key := strings.TrimSpace(parts[1])

		var token string

		switch source {
		case "header":
			token = c.Get(key)
			if token != "" && config.AuthScheme != "" {
				// Remove auth scheme (e.g., "Bearer ")
				if strings.HasPrefix(token, config.AuthScheme+" ") {
					token = strings.TrimPrefix(token, config.AuthScheme+" ")
				}
			}
		case "query":
			token = c.Query(key)
		case "cookie":
			token = c.Cookies(key)
		case "form":
			token = c.FormValue(key)
		}

		if token != "" {
			return token, nil
		}
	}

	return "", fiber.NewError(fiber.StatusUnauthorized, "Token not found")
}

// getClientIP gets the real client IP address
func getClientIP(c fiber.Ctx) interface{} {
	// Try to get real IP from context (set by security middleware)
	if realIP := c.Locals("real_ip"); realIP != nil {
		return realIP
	}

	// Fallback to Fiber's IP method
	return c.IP()
}

// defaultJWTErrorHandler handles JWT authentication errors
func defaultJWTErrorHandler(c fiber.Ctx) error {
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"error":   "Authentication required",
		"code":    "UNAUTHORIZED",
		"message": "Valid JWT token is required to access this resource",
	})
}

// RequireRole creates a middleware that requires specific roles
func RequireRole(roles ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		user := c.Locals("user")
		if user == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Authentication required",
				"code":    "UNAUTHORIZED",
				"message": "User context not found",
			})
		}

		userCtx, ok := user.(*UserContext)
		if !ok {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "Invalid user context",
				"code":    "INVALID_CONTEXT",
				"message": "User context is malformed",
			})
		}

		// Check if user has any of the required roles
		hasRole := false
		for _, requiredRole := range roles {
			for _, userRole := range userCtx.Roles {
				if userRole == requiredRole {
					hasRole = true
					break
				}
			}
			if hasRole {
				break
			}
		}

		if !hasRole {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error":          "Insufficient privileges",
				"code":           "FORBIDDEN",
				"message":        "User does not have required role",
				"required_roles": roles,
			})
		}

		return c.Next()
	}
}

// RequirePermission creates a middleware that requires specific permissions
func RequirePermission(permissions ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		user := c.Locals("user")
		if user == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Authentication required",
				"code":    "UNAUTHORIZED",
				"message": "User context not found",
			})
		}

		userCtx, ok := user.(*UserContext)
		if !ok {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "Invalid user context",
				"code":    "INVALID_CONTEXT",
				"message": "User context is malformed",
			})
		}

		// Check if user has all required permissions
		for _, requiredPerm := range permissions {
			hasPermission := false
			for _, userPerm := range userCtx.Permissions {
				if userPerm == requiredPerm {
					hasPermission = true
					break
				}
			}
			if !hasPermission {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"error":                "Insufficient permissions",
					"code":                 "FORBIDDEN",
					"message":              "User does not have required permission",
					"required_permissions": permissions,
					"missing_permission":   requiredPerm,
				})
			}
		}

		return c.Next()
	}
}

// RequireAnyPermission creates a middleware that requires any of the specified permissions
func RequireAnyPermission(permissions ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		user := c.Locals("user")
		if user == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "Authentication required",
				"code":    "UNAUTHORIZED",
				"message": "User context not found",
			})
		}

		userCtx, ok := user.(*UserContext)
		if !ok {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "Invalid user context",
				"code":    "INVALID_CONTEXT",
				"message": "User context is malformed",
			})
		}

		// Check if user has any of the required permissions
		hasPermission := false
		for _, requiredPerm := range permissions {
			for _, userPerm := range userCtx.Permissions {
				if userPerm == requiredPerm {
					hasPermission = true
					break
				}
			}
			if hasPermission {
				break
			}
		}

		if !hasPermission {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error":                "Insufficient permissions",
				"code":                 "FORBIDDEN",
				"message":              "User does not have any of the required permissions",
				"required_permissions": permissions,
			})
		}

		return c.Next()
	}
}

// OptionalAuth creates a middleware that performs optional authentication
func OptionalAuth(config *JWTConfig) fiber.Handler {
	return func(c fiber.Ctx) error {
		// Try to extract and validate token, but don't fail if not present
		token, err := extractToken(c, config)
		if err != nil || token == "" {
			// No token present, continue without authentication
			return c.Next()
		}

		// Validate token if present
		validationReq := &dto.TokenValidationRequest{
			JWT:         token,
			IPAddress:   getClientIP(c),
			UserAgent:   c.Get("User-Agent"),
			Fingerprint: c.Get("X-Device-Fingerprint"),
		}

		validationResp, err := config.TokenUseCase.ValidateToken(c.Context(), validationReq)
		if err != nil || !validationResp.Valid {
			// Invalid token, continue without authentication
			return c.Next()
		}

		// Valid token found, set user context
		userInfo := &UserContext{
			UserID:      validationResp.Token.UserID,
			Email:       validationResp.Claims.Email,
			Roles:       validationResp.Roles,
			Permissions: validationResp.Permissions,
			TokenID:     validationResp.Token.ID,
			SessionID:   validationResp.Token.SessionID,
			DeviceID:    validationResp.Token.DeviceID,
			ExpiresAt:   validationResp.Token.Expiry,
		}

		c.Locals(config.ContextKey, userInfo)
		c.Locals("token", validationResp.Token)
		c.Locals("claims", validationResp.Claims)

		return c.Next()
	}
}

// GetUserFromContext extracts user information from Fiber context
func GetUserFromContext(c fiber.Ctx) (*UserContext, bool) {
	user := c.Locals("user")
	if user == nil {
		return nil, false
	}

	userCtx, ok := user.(*UserContext)
	return userCtx, ok
}

// IsAuthenticated checks if the current request is authenticated
func IsAuthenticated(c fiber.Ctx) bool {
	_, ok := GetUserFromContext(c)
	return ok
}

// HasRole checks if the current user has a specific role
func HasRole(c fiber.Ctx, role string) bool {
	user, ok := GetUserFromContext(c)
	if !ok {
		return false
	}

	for _, userRole := range user.Roles {
		if userRole == role {
			return true
		}
	}
	return false
}

// HasPermission checks if the current user has a specific permission
func HasPermission(c fiber.Ctx, permission string) bool {
	user, ok := GetUserFromContext(c)
	if !ok {
		return false
	}

	for _, userPerm := range user.Permissions {
		if userPerm == permission {
			return true
		}
	}
	return false
}
