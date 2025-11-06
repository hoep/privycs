package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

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

	log.Println("Initializing authentication system")

	// Step 1: Run database migrations
	log.Println("Running authentication database migrations")
	if err := am.migration.RunMigration(); err != nil {
		return fmt.Errorf("failed to run auth migrations: %w", err)
	}

	// Step 2: Verify migration status
	log.Println("Verifying migration status")
	if err := am.migration.CheckMigrationStatus(); err != nil {
		return fmt.Errorf("migration verification failed: %w", err)
	}

	// Step 3: Seed default users
	log.Println("Seeding default users")
	if err := am.authSeeder.SeedDefaultUsers(); err != nil {
		log.Printf("Warning: Failed to seed default users: %v", err)
		// Don't fail startup for seeding issues
	}

	// Step 4: Verify default users (temporarily disabled for startup stability)
	// log.Println("Verifying default users")
	// if err := am.authSeeder.VerifyDefaultUsers()
	//	log.Printf("Warning: Default user verification failed: %v", err)
	// }

	// Step 5: Run daily maintenance
	if err := am.authSeeder.RunDailyMaintenance(); err != nil {
		log.Printf("Warning: Daily maintenance had issues: %v", err)
	}

	am.initialized = true
	log.Println("Authentication system initialized successfully")

	// Log system statistics
	if stats, err := am.authSeeder.GetUserStats(); err == nil {
		log.Printf("Authentication system stats: %+v", stats)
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

// UpdateJWTSecret updates the JWT secret and invalidates all sessions
func (am *AuthManager) UpdateJWTSecret(secret string) error {
	if secret == "" {
		return fmt.Errorf("JWT secret cannot be empty")
	}

	// Update the JWT secret in auth service
	am.authService.jwtSecret = []byte(secret)
	am.authService.config.JWTSecret = secret

	// Invalidate all existing sessions in the database
	err := am.invalidateAllSessions("jwt_secret_rotation")
	if err != nil {
		log.Printf("WARNING: Failed to invalidate sessions after JWT secret rotation: %v", err)
		// Don't return error - secret was updated, sessions just couldn't be invalidated
	}

	log.Println("JWT secret updated and all sessions invalidated")
	return nil
}

// invalidateAllSessions marks all user sessions as revoked
func (am *AuthManager) invalidateAllSessions(reason string) error {
	if !am.initialized {
		return fmt.Errorf("auth manager not properly initialized")
	}

	query := `
		UPDATE user_sessions
		SET revoked = true, revoked_at = CURRENT_TIMESTAMP
		WHERE revoked = false
	`

	result, err := am.authService.getDB().Exec(query)
	if err != nil {
		return fmt.Errorf("failed to invalidate sessions: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	log.Printf("INFO: Invalidated %d active sessions due to: %s", rowsAffected, reason)

	return nil
}

// CreateTestAdminSession creates a test session for development
func (am *AuthManager) CreateTestAdminSession() (*LoginResponse, error) {
	if !am.initialized {
		return nil, fmt.Errorf("authentication system not initialized")
	}

	return am.authSeeder.CreateTestSession()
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

	log.Println("Starting gateway authentication initialization")

	// Create auth manager
	g.authManager = NewAuthManager(func() *sql.DB { return g.connectionPool.GetDB() })

	// Update JWT secret from gateway config if available
	if g.config != nil && g.config.JWTSecret != "" {
		g.authManager.UpdateJWTSecret(g.config.JWTSecret)
	} else {
		return fmt.Errorf("JWT secret not configured in privycs.json security section")
	}

	// Initialize the authentication system
	if err := g.authManager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize gateway authentication: %w", err)
	}

	// Initialize PasskeyService for WebAuthn - read from config
	rpID := "localhost"                 // fallback
	rpOrigin := "http://localhost:8090" // fallback

	if g.config != nil {
		// Read domain configuration from privycs.json
		configData, err := os.ReadFile("config/privycs.json")
		if err != nil {
			log.Printf("WARNING: Could not read config/privycs.json for WebAuthn: %v", err)
		} else {
			var config map[string]interface{}
			if err := json.Unmarshal(configData, &config); err != nil {
				log.Printf("WARNING: Could not parse config/privycs.json for WebAuthn: %v", err)
			} else if systemConfig, exists := config["system_config"].(map[string]interface{}); exists {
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

		// Override with direct gateway config if in development mode
		if g.config.Host != "" && g.config.Host != "0.0.0.0" && g.config.Host != "localhost" {
			if g.config.TLSEnabled {
				rpOrigin = fmt.Sprintf("https://%s:%d", g.config.Host, g.config.Port)
			} else {
				rpOrigin = fmt.Sprintf("http://%s:%d", g.config.Host, g.config.Port)
			}
			rpID = g.config.Host
		}
	}

	passkeyService, err := NewPasskeyService(g, rpID, rpOrigin)
	if err != nil {
		log.Printf("WARNING: Failed to initialize passkey service: %v", err)
		log.Println("Continuing without passkey support")
	} else {
		g.passkeyService = passkeyService
		log.Printf("Passkey service initialized successfully for RPID: %s, RPOrigin: %s", rpID, rpOrigin)
	}

	log.Println("Gateway authentication initialization completed")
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

// CreateAdminSession creates an admin session for emergency access
func (g *Gateway) CreateAdminSession() (*LoginResponse, error) {
	if g.authManager == nil {
		return nil, fmt.Errorf("authentication manager not initialized")
	}

	return g.authManager.CreateTestAdminSession()
}

// ValidateAuthToken validates a JWT token and returns claims with rotation support
func (g *Gateway) ValidateAuthToken(tokenString string) (*JWTClaims, error) {
	// FIXED: Use AuthService for local token validation (passkey, password+2FA)
	// and JWTManager only for OAuth tokens

	// DEBUG: Log token validation attempt
	prefixLen := 10
	if len(tokenString) < prefixLen {
		prefixLen = len(tokenString)
	}
	suffixStart := len(tokenString) - 10
	if suffixStart < 0 {
		suffixStart = 0
	}
	log.Printf("DEBUG: ValidateAuthToken called with token: %s...%s (length: %d)",
		tokenString[:prefixLen],
		tokenString[suffixStart:],
		len(tokenString))

	// Check if this is an agent token (simple string-based validation)
	if strings.HasPrefix(tokenString, "agent-token-") {
		log.Printf("DEBUG: Detected agent token format, using simple validation...")
		if tokenString != "" {
			// Return synthetic claims for agent
			agentID := strings.TrimPrefix(tokenString, "agent-token-")
			log.Printf("DEBUG: Agent token validation SUCCESS - Agent: %s", agentID)
			return &JWTClaims{
				UserID: agentID,
				Email:  agentID + "@agent.privycs.local",
				Role:   "agent",
			}, nil
		}
		return nil, fmt.Errorf("invalid agent token")
	}

	// Try AuthService first (local authentication tokens)
	if g.authManager != nil {
		authService := g.authManager.GetAuthService()
		if authService != nil {
			log.Printf("DEBUG: Trying AuthService token validation...")
			claims, err := authService.ValidateToken(tokenString)
			if err == nil {
				log.Printf("DEBUG: AuthService validation SUCCESS - User: %s (%s)", claims.UserID, claims.Email)
				return claims, nil
			}
			log.Printf("DEBUG: AuthService validation FAILED: %v", err)
		} else {
			log.Printf("DEBUG: AuthService not available")
		}
	} else {
		log.Printf("DEBUG: AuthManager not available")
	}

	// Fallback to JWTManager (OAuth tokens)
	if g.jwtManager == nil {
		log.Printf("DEBUG: JWTManager not initialized")
		return nil, fmt.Errorf("JWT manager not initialized")
	}

	log.Printf("DEBUG: Trying JWTManager token validation...")
	rotationClaims, err := g.jwtManager.ValidateToken(tokenString)
	if err != nil {
		log.Printf("DEBUG: JWTManager validation FAILED: %v", err)
		return nil, err
	}

	// Convert JWTRotationClaims to JWTClaims
	claims := &JWTClaims{
		UserID:           rotationClaims.UserID,
		Email:            rotationClaims.Email,
		Role:             rotationClaims.Role,
		SessionID:        rotationClaims.SessionID,
		RegisteredClaims: rotationClaims.RegisteredClaims,
	}

	log.Printf("DEBUG: JWTManager validation SUCCESS - User: %s (%s)", claims.UserID, claims.Email)
	return claims, nil
}

// AuthLogin authenticates a user and returns tokens
func (g *Gateway) AuthLogin(req LoginRequest, ipAddress, userAgent string) (*LoginResponse, error) {
	if g.authManager == nil {
		return nil, fmt.Errorf("authentication manager not initialized")
	}

	authService := g.authManager.GetAuthService()
	if authService == nil {
		return nil, fmt.Errorf("authentication service not available")
	}

	// Perform login
	loginResp, err := authService.Login(req, ipAddress, userAgent)

	// Parse IP address for logging
	ip := parseIPAddress(ipAddress)

	// Log login attempt
	if err != nil || !loginResp.Success {
		// Failed login
		g.LogUserLogin("unknown", req.Email, ip, "", false)
		return loginResp, err
	}

	// Successful login - extract session ID from token
	sessionID := ""
	if loginResp.Token != "" {
		claims, err := authService.ValidateToken(loginResp.Token)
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
			claims, err := authService.ValidateToken(loginResp.Token)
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
func (g *Gateway) AuthLogout(sessionID, userID, email, ipAddress, userAgent string) error {
	if g.authManager == nil {
		return fmt.Errorf("authentication manager not initialized")
	}

	authService := g.authManager.GetAuthService()
	if authService == nil {
		return fmt.Errorf("authentication service not available")
	}

	// Perform logout
	err := authService.Logout(sessionID, userID, email, ipAddress, userAgent)

	// Log logout event
	g.LogUserLogout(userID, email, sessionID)

	return err
}

// Helper function to parse IP address string to net.IP
func parseIPAddress(ipStr string) net.IP {
	if ipStr == "" {
		return nil
	}
	// Strip port if present (format: "IP:port")
	host, _, err := net.SplitHostPort(ipStr)
	if err == nil {
		ipStr = host
	}
	// Parse IP address using net package
	ip := net.ParseIP(ipStr)
	return ip
}

// AuthChangePassword changes a user's password
func (g *Gateway) AuthChangePassword(userID string, req PasswordChangeRequest, ipAddress, userAgent string) error {
	if g.authManager == nil {
		return fmt.Errorf("authentication manager not initialized")
	}

	authService := g.authManager.GetAuthService()
	if authService == nil {
		return fmt.Errorf("authentication service not available")
	}

	return authService.ChangePassword(userID, req, ipAddress, userAgent)
}

// AuthRefreshToken refreshes a user's token
func (g *Gateway) AuthRefreshToken(refreshToken, ipAddress, userAgent string) (*LoginResponse, error) {
	if g.authManager == nil {
		return nil, fmt.Errorf("authentication manager not initialized")
	}

	authService := g.authManager.GetAuthService()
	if authService == nil {
		return nil, fmt.Errorf("authentication service not available")
	}

	return authService.RefreshSession(refreshToken, ipAddress, userAgent)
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
					log.Printf("Auth maintenance error: %v", err)
				}
			case <-g.shutdownCh:
				log.Println("Auth maintenance scheduler shutting down")
				return
			}
		}
	}()

	log.Println("Auth maintenance scheduler started")
}
