package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// validateStreamAuth authenticates a browser stream handshake (WebSocket or SSE)
// that cannot carry an Authorization header. It prefers the httpOnly auth-token
// cookie -- the browser attaches it automatically on same-origin handshakes -- and
// falls back to a ?token= query param for backward compatibility. Preferring the
// cookie lets the frontend stop putting the JWT in the URL (which leaks into nginx
// access logs and browser history). Returns validated claims or an error.
func (g *Gateway) validateStreamAuth(r *http.Request) (*JWTClaims, error) {
	if c, err := r.Cookie("auth-token"); err == nil && c.Value != "" {
		if claims, err := g.ValidateSessionToken(r.Context(), c.Value); err == nil {
			return claims, nil
		}
	}
	if tok := r.URL.Query().Get("token"); tok != "" {
		return g.ValidateSessionToken(r.Context(), tok)
	}
	return nil, fmt.Errorf("no authentication token (auth-token cookie or token query param)")
}

// AuthManager manages the authentication system for the gateway
type AuthManager struct {
	authService *AuthService
	authSeeder  *AuthSeeder
	migration   *AuthMigration
	initialized bool
}

// NewAuthManager creates a new authentication manager
func NewAuthManager(getDB func() *sql.DB) *AuthManager {
	// Create auth configuration from gateway config - use same secret as JWTManager
	authConfig := &AuthConfig{
		JWTSecret:          "", // Will be set from gateway config
		TokenExpiry:        24 * time.Hour,
		RefreshTokenExpiry: 7 * 24 * time.Hour,
		BcryptCost:         12,
		MaxFailedAttempts:  5,
		LockoutDuration:    30 * time.Minute,
		PasswordMinLength:  8,
	}

	// Initialize services
	authService := NewAuthService(getDB, authConfig)
	migration := NewAuthMigration(getDB)
	seeder := NewAuthSeeder(getDB, authService)

	return &AuthManager{
		authService: authService,
		authSeeder:  seeder,
		migration:   migration,
		initialized: false,
	}
}

// Initialize sets up the authentication system
func (am *AuthManager) Initialize() error {
	if am.initialized {
		return nil
	}

	logger.Info("Initializing authentication system")

	// Step 1: Run database migrations
	logger.Info("Running authentication database migrations")
	if err := am.migration.RunMigration(); err != nil {
		return fmt.Errorf("failed to run auth migrations: %w", err)
	}

	// Step 2: Verify migration status
	logger.Info("Verifying migration status")
	if err := am.migration.CheckMigrationStatus(); err != nil {
		return fmt.Errorf("migration verification failed: %w", err)
	}

	// Step 3: Seed default users
	logger.Info("Seeding default users")
	if err := am.authSeeder.SeedDefaultUsers(); err != nil {
		logger.Warning("Failed to seed default users: %v", err)
		// Don't fail startup for seeding issues
	}

	// Run daily maintenance
	if err := am.authSeeder.RunDailyMaintenance(); err != nil {
		logger.Warning("Daily maintenance had issues: %v", err)
	}

	am.initialized = true
	logger.Info("Authentication system initialized successfully")

	// Log system statistics
	if stats, err := am.authSeeder.GetUserStats(); err == nil {
		logger.Info("Authentication system stats: %+v", stats)
	}

	return nil
}

// GetAuthService returns the authentication service
func (am *AuthManager) GetAuthService() *AuthService {
	return am.authService
}

// GetAuthSeeder returns the authentication seeder
func (am *AuthManager) GetAuthSeeder() *AuthSeeder {
	return am.authSeeder
}

// IsInitialized returns whether the auth system is initialized
func (am *AuthManager) IsInitialized() bool {
	return am.initialized
}

// invalidateAllSessions marks all user sessions as revoked
func (am *AuthManager) invalidateAllSessions(reason string) error {
	if !am.initialized {
		return fmt.Errorf("auth manager not properly initialized")
	}

	result, err := repository.NewAuthSQL(am.authService.getDB()).RevokeAllSessions(context.Background())
	if err != nil {
		return fmt.Errorf("failed to invalidate sessions: %w", err)
	}

	rowsAffected, raErr := result.RowsAffected()
	if raErr != nil {
		logger.Warning("Failed to get rows affected for session invalidation: %v", raErr)
	}
	logger.Info("Invalidated %d active sessions due to: %s", rowsAffected, reason)

	return nil
}

// HealthCheck performs a health check on the authentication system
func (am *AuthManager) HealthCheck() map[string]interface{} {
	health := map[string]interface{}{
		"initialized": am.initialized,
		"timestamp":   time.Now(),
	}

	if !am.initialized {
		health["status"] = "not_initialized"
		health["message"] = "Authentication system not initialized"
		return health
	}

	// Test database connectivity and user system
	stats, err := am.authSeeder.GetUserStats()
	if err != nil {
		health["status"] = "unhealthy"
		health["message"] = fmt.Sprintf("Database connectivity issue: %v", err)
		health["database"] = false
		health["user_system"] = false
	} else {
		health["database"] = true
		health["user_system"] = true

		// Check if there are any active admin users
		if roleStats, ok := stats["users_by_role"].(map[string]int); ok {
			adminCount := roleStats["admin"]
			if adminCount > 0 {
				health["admin_users_available"] = true
			} else {
				health["status"] = "degraded"
				health["message"] = "No admin users available"
				health["admin_users_available"] = false
			}
		}
	}

	// Overall status
	if health["database"] == true && health["user_system"] == true {
		if _, hasAdmins := health["admin_users_available"]; !hasAdmins || health["admin_users_available"] == true {
			health["status"] = "healthy"
			health["message"] = "Authentication system operational"
		}
	}

	return health
}

// Gateway integration functions

// InitializeGatewayAuth initializes authentication for the gateway
func (g *Gateway) InitializeGatewayAuth() error {
	if g.authManager != nil {
		return nil // Already initialized
	}

	logger.Info("Starting gateway authentication initialization")

	// Create auth manager
	g.authManager = NewAuthManager(func() *sql.DB { return g.connectionPool.GetDB() })

	// Use the JWT secret from the gateway config. Starting does not sign
	// anyone out; sessions are revoked only when the secret differs from the
	// one the previous start used (checked below, once the store is ready).
	if g.config == nil || g.config.JWTSecret == "" {
		return fmt.Errorf("JWT secret not configured in privycs.json security section")
	}
	g.authManager.setJWTSecret(g.config.JWTSecret)
	if as := g.authManager.GetAuthService(); as != nil {
		as.onAuthEvent = g.noteAuthEvent
	}

	// Initialize the authentication system
	if err := g.authManager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize gateway authentication: %w", err)
	}
	g.authManager.revokeSessionsIfJWTSecretChanged(context.Background(), g.config.JWTSecret)

	// Initialize PasskeyService for WebAuthn - read from config
	rpID := "localhost"                 // fallback
	rpOrigin := "http://localhost:8090" // fallback
	var consoleOrigins []string

	if g.config != nil {
		// Read domain configuration from privycs.json
		configData, err := os.ReadFile(privycsConfigPath())
		if err != nil {
			logger.Warning("Could not read config/privycs.json for WebAuthn: %v", err)
		} else {
			var config map[string]interface{}
			if err := json.Unmarshal(configData, &config); err != nil {
				logger.Warning("Could not parse config/privycs.json for WebAuthn: %v", err)
			} else if systemConfig, exists := config["system_config"].(map[string]interface{}); exists {
				consoleOrigins = consoleOriginsFromConfig(config)
				if domain, ok := systemConfig["domain"].(string); ok {
					rpID = domain

					// Build origin from config
					if subdomains, ok := systemConfig["subdomains"].(map[string]interface{}); ok {
						if appSubdomain, ok := subdomains["app"].(string); ok {
							rpOrigin = fmt.Sprintf("https://%s.%s", appSubdomain, domain)
						}
					}
				}
			}
		}

		// Only override with gateway host if no domain was found in config
		// and the host is a real hostname (not an IP address)
		if rpID == "localhost" && g.config.Host != "" && g.config.Host != "0.0.0.0" && g.config.Host != "127.0.0.1" && g.config.Host != "localhost" {
			if g.config.TLSEnabled {
				rpOrigin = fmt.Sprintf("https://%s:%d", g.config.Host, g.config.Port)
			} else {
				rpOrigin = fmt.Sprintf("http://%s:%d", g.config.Host, g.config.Port)
			}
			rpID = g.config.Host
		}
	}

	passkeyService, err := NewPasskeyService(g, rpID, rpOrigin, consoleOrigins...)
	if err != nil {
		logger.Warning("Failed to initialize passkey service: %v", err)
		logger.Info("Continuing without passkey support")
	} else {
		g.passkeyService = passkeyService
		logger.Info("Passkey service initialized successfully for RPID: %s, RPOrigin: %s", rpID, rpOrigin)
	}

	// Wire up LDAP authentication callback so LDAP users authenticate via LDAP bind
	authSvc := g.authManager.GetAuthService()
	if authSvc != nil {
		authSvc.ldapAuthFunc = func(email, password string) error {
			return authenticateViaLDAP(context.Background(), g, email, password)
		}
		logger.Info("LDAP authentication callback registered")
	}

	logger.Info("Gateway authentication initialization completed")
	return nil
}

// GetAuthService returns the gateway's authentication service
func (g *Gateway) GetAuthService() *AuthService {
	if g.authManager == nil {
		return nil
	}
	return g.authManager.GetAuthService()
}

// GetAuthManager returns the gateway's authentication manager
func (g *Gateway) GetAuthManager() *AuthManager {
	return g.authManager
}

// AuthHealthCheck returns authentication system health status
func (g *Gateway) AuthHealthCheck() map[string]interface{} {
	if g.authManager == nil {
		return map[string]interface{}{
			"status":      "not_initialized",
			"message":     "Authentication manager not initialized",
			"initialized": false,
			"timestamp":   time.Now(),
		}
	}

	return g.authManager.HealthCheck()
}

// Helper method to add auth manager to gateway struct
// This needs to be added to the Gateway struct definition

// Add this to gateway_core.go Gateway struct:
/*
type Gateway struct {
	// ... existing fields ...
	authManager *AuthManager
}
*/

// ValidateAuthToken validates a JWT token and returns claims with rotation support
// securityLevelIntermediate marks the token a login returns while MFA is
// still due. It may be used for the MFA challenge only.
const securityLevelIntermediate = "intermediate"

// errMFAPending is returned for an intermediate (MFA pending) token outside
// the MFA challenge.
var errMFAPending = fmt.Errorf("MFA verification pending")

// ValidateSessionToken validates a token for a signed-in session: as
// ValidateAuthToken, but an intermediate token (password checked, MFA still
// due) is refused. Every gate except the MFA challenge endpoints uses this.
// Until v0.9.6.37 every gate used ValidateAuthToken, so the token a login
// hands out before MFA opened the whole API: MFA did not protect anything.
func (g *Gateway) ValidateSessionToken(ctx context.Context, tokenString string) (*JWTClaims, error) {
	claims, err := g.ValidateAuthToken(ctx, tokenString)
	if err != nil {
		return nil, err
	}
	if claims.SecurityLevel == securityLevelIntermediate {
		return nil, errMFAPending
	}
	return claims, nil
}

func (g *Gateway) ValidateAuthToken(ctx context.Context, tokenString string) (*JWTClaims, error) {
	// Try AuthService first (login tokens), then JWTManager as fallback (OAuth tokens)
	// Supports: JWT tokens (frontend), Session tokens (AuthService).

	// SECURITY (P0-2): the "agent-token-" prefix shortcut was REMOVED. It minted
	// synthetic agent claims from any such string with no cryptographic check -- an
	// HTTP-API auth bypass. Agent requests must now carry a real per-agent JWT, which
	// is validated below like any other token.
	if strings.HasPrefix(tokenString, "agent-token-") {
		return nil, fmt.Errorf("legacy agent-token- authentication is no longer accepted; re-enroll the agent for a JWT")
	}

	// Try AuthService first (most common: login tokens from AuthService.GenerateTokens)
	var authService *AuthService
	if g.authManager != nil {
		authService = g.authManager.GetAuthService()
	}
	if authService != nil {
		claims, err := authService.ValidateToken(ctx, tokenString)
		if err == nil {
			return claims, nil
		}
		// A login token is decided by its session row alone. Both issuers
		// sign with the same secret, so a logged-out, revoked or expired
		// session used to pass the JWTManager fallback below on its
		// signature: logout, deactivation and role changes did not end it.
		if exists, rerr := authService.HasSessionRecord(ctx, tokenString); rerr != nil || exists {
			return nil, fmt.Errorf("session is invalid or expired")
		}
	}

	// Fallback to JWTManager (OAuth tokens generated by JWTManager.GenerateToken)
	if g.jwtManager != nil {
		rotationClaims, err := g.jwtManager.ValidateToken(tokenString)
		if err == nil {
			role := rotationClaims.Role
			// OAuth tokens have no session row to revoke, so the account is
			// checked live: a deactivated user is refused and the role is the
			// current one, not the one in the token.
			if authService != nil {
				user, uerr := authService.GetUserByID(ctx, rotationClaims.UserID)
				if uerr != nil || !user.IsActive {
					return nil, fmt.Errorf("invalid authentication token")
				}
				role = user.Role
			}
			// Convert JWTRotationClaims to JWTClaims
			return &JWTClaims{
				UserID:           rotationClaims.UserID,
				Email:            rotationClaims.Email,
				Role:             role,
				SessionID:        rotationClaims.SessionID,
				RegisteredClaims: rotationClaims.RegisteredClaims,
			}, nil
		}
	}

	// Both validation methods failed
	return nil, fmt.Errorf("invalid authentication token")
}

// AuthLogin authenticates a user and returns tokens
func (g *Gateway) AuthLogin(ctx context.Context, req LoginRequest, ipAddress, userAgent string) (*LoginResponse, error) {
	if g.authManager == nil {
		return nil, fmt.Errorf("authentication manager not initialized")
	}

	authService := g.authManager.GetAuthService()
	if authService == nil {
		return nil, fmt.Errorf("authentication service not available")
	}

	// Perform login
	loginResp, err := authService.Login(ctx, req, ipAddress, userAgent)

	// Parse IP address for logging
	ip := services.ParseIPAddress(ipAddress)

	// Log login attempt
	if err != nil || !loginResp.Success {
		// Failed login
		g.LogUserLogin("unknown", req.Email, ip, "", false)
		return loginResp, err
	}

	// Successful login - extract session ID from token
	sessionID := ""
	if loginResp.Token != "" {
		claims, err := authService.ValidateToken(ctx, loginResp.Token)
		if err == nil {
			sessionID = claims.SessionID
		}
	}

	// Check if user object is populated
	if loginResp.User != nil {
		g.LogUserLogin(loginResp.User.ID, loginResp.User.Email, ip, sessionID, true)
	} else {
		// Fallback: try to extract user info from token
		if loginResp.Token != "" {
			claims, err := authService.ValidateToken(ctx, loginResp.Token)
			if err == nil {
				g.LogUserLogin(claims.UserID, claims.Email, ip, sessionID, true)
			} else {
				g.LogUserLogin("unknown", req.Email, ip, sessionID, true)
			}
		} else {
			g.LogUserLogin("unknown", req.Email, ip, sessionID, true)
		}
	}

	return loginResp, nil
}

// AuthLogout logs out a user session
func (g *Gateway) AuthLogout(ctx context.Context, sessionID, userID, email, ipAddress, userAgent string) error {
	if g.authManager == nil {
		return fmt.Errorf("authentication manager not initialized")
	}

	authService := g.authManager.GetAuthService()
	if authService == nil {
		return fmt.Errorf("authentication service not available")
	}

	// Perform logout
	err := authService.Logout(ctx, sessionID, userID, email, ipAddress, userAgent)

	// Log logout event
	g.LogUserLogout(userID, email, sessionID)

	return err
}

// parseIPAddress moved to internal/gateway/services.ParseIPAddress

// AuthChangePassword changes a user's password
func (g *Gateway) AuthChangePassword(ctx context.Context, userID string, req PasswordChangeRequest, ipAddress, userAgent string) error {
	if g.authManager == nil {
		return fmt.Errorf("authentication manager not initialized")
	}

	authService := g.authManager.GetAuthService()
	if authService == nil {
		return fmt.Errorf("authentication service not available")
	}

	return authService.ChangePassword(ctx, userID, req, ipAddress, userAgent)
}

// AuthRefreshToken refreshes a user's token
func (g *Gateway) AuthRefreshToken(ctx context.Context, refreshToken, ipAddress, userAgent string) (*LoginResponse, error) {
	if g.authManager == nil {
		return nil, fmt.Errorf("authentication manager not initialized")
	}

	authService := g.authManager.GetAuthService()
	if authService == nil {
		return nil, fmt.Errorf("authentication service not available")
	}

	return authService.RefreshSession(ctx, refreshToken, ipAddress, userAgent)
}

// StartAuthMaintenanceScheduler starts a background scheduler for auth maintenance
func (g *Gateway) StartAuthMaintenanceScheduler() {
	if g.authManager == nil {
		return
	}

	go func() {
		ticker := time.NewTicker(24 * time.Hour) // Run daily
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				if err := g.authManager.authSeeder.RunDailyMaintenance(); err != nil {
					logger.Info("Auth maintenance error: %v", err)
				}
			case <-g.shutdownCh:
				logger.Info("Auth maintenance scheduler shutting down")
				return
			}
		}
	}()

	logger.Info("Auth maintenance scheduler started")
}

// consoleOriginsFromConfig returns the origins the console is served from, as
// written by the installer: gateway.cors_origins and frontend.api_base_url.
func consoleOriginsFromConfig(config map[string]interface{}) []string {
	var out []string
	if gw, ok := config["gateway"].(map[string]interface{}); ok {
		if list, ok := gw["cors_origins"].([]interface{}); ok {
			for _, v := range list {
				if s, ok := v.(string); ok && s != "" {
					out = append(out, s)
				}
			}
		}
	}
	if fe, ok := config["frontend"].(map[string]interface{}); ok {
		if s, ok := fe["api_base_url"].(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}
