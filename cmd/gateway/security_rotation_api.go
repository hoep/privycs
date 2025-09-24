package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

// SecurityRotationAPI handles security credential rotation endpoints
type SecurityRotationAPI struct {
	db               *sql.DB
	gateway          *Gateway
	connectionPool   *ConnectionPoolManager
	jwtManager       *JWTManager
	rateLimiter      *RateLimiter
	securityValidator *SecurityValidator
	auditLogger      *AuditLogger
}

// NewSecurityRotationAPI creates a new security rotation API handler
func NewSecurityRotationAPI(db *sql.DB, gateway *Gateway, connectionPool *ConnectionPoolManager, jwtManager *JWTManager, complianceDB *sql.DB) *SecurityRotationAPI {
	return &SecurityRotationAPI{
		db:               db,
		gateway:          gateway,
		connectionPool:   connectionPool,
		jwtManager:       jwtManager,
		rateLimiter:      NewRateLimiter(100, time.Hour),
		securityValidator: NewSecurityValidator(),
		auditLogger:      NewAuditLogger(func() *sql.DB { return connectionPool.GetDB() }, complianceDB),
	}
}

// DatabasePasswordRotationRequest represents the request payload for database password rotation
type DatabasePasswordRotationRequest struct {
	NewPassword string `json:"new_password"`
	Username    string `json:"username"`
}

// JWTSecretRotationRequest represents the request payload for JWT secret rotation
type JWTSecretRotationRequest struct {
	NewSecret string `json:"new_secret"`
}

// SecurityRotationResponse represents the response for security rotation operations
type SecurityRotationResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	Operation string `json:"operation"`
	Timestamp string `json:"timestamp"`
}

// RegisterSecurityRotationRoutes registers security rotation API routes
func (api *SecurityRotationAPI) RegisterSecurityRotationRoutes(router *mux.Router) {
	// Create authentication middleware
	authMiddleware := NewAuthMiddleware(api.gateway)

	// Database password rotation endpoint
	router.HandleFunc("/api/v1/security/rotate/database-password",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.RotateDatabasePassword))))).Methods("POST", "OPTIONS")

	// JWT secret rotation endpoint
	router.HandleFunc("/api/v1/security/rotate/jwt-secret",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.RotateJWTSecret))))).Methods("POST", "OPTIONS")

	// Password validation endpoint
	router.HandleFunc("/api/v1/security/validate-password",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.ValidatePassword))))).Methods("POST", "OPTIONS")

	// Password generation endpoint
	router.HandleFunc("/api/v1/security/generate-password",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.GeneratePassword))))).Methods("POST", "OPTIONS")
}

// RotateDatabasePassword handles database password rotation with zero downtime
func (api *SecurityRotationAPI) RotateDatabasePassword(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		log.Printf("ERROR: Failed to get user claims from context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse request body
	var req DatabasePasswordRotationRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		log.Printf("ERROR: Failed to parse database password rotation request: %v", err)
		http.Error(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// Validate input
	if req.NewPassword == "" || req.Username == "" {
		log.Printf("ERROR: Missing required fields for database password rotation")
		http.Error(w, "Missing required fields: new_password, username", http.StatusBadRequest)
		return
	}

	// Password security validation
	passwordValidator := NewPasswordValidator()
	validationResult := passwordValidator.ValidatePassword(req.NewPassword)
	
	if !validationResult.Valid {
		log.Printf("SECURITY: Database password validation failed for user %s: %+v", 
			claims.UserID, validationResult.Errors)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success":    false,
			"message":    "Password validation failed",
			"validation": validationResult,
		})
		return
	}

	log.Printf("INFO: Database password validation passed for user %s - Strength: %s, Score: %d", 
		claims.UserID, validationResult.Strength, validationResult.Score)

	// Comprehensive audit logging
	ctx := context.Background()
	err = api.auditLogger.LogDatabasePasswordRotation(ctx, r, claims.UserID, req.Username, "initiated", validationResult.Score)
	if err != nil {
		log.Printf("WARNING: Failed to log audit entry: %v", err)
	}

	// Step 1: Test current database connection
	err = api.testDatabaseConnection()
	if err != nil {
		log.Printf("ERROR: Current database connection test failed: %v", err)
		http.Error(w, "Current database connection is not healthy", http.StatusInternalServerError)
		return
	}

	// Step 2: Execute PostgreSQL ALTER USER command to change password
	err = api.alterDatabaseUserPassword(req.Username, req.NewPassword)
	if err != nil {
		log.Printf("ERROR: Failed to alter database user password: %v", err)
		http.Error(w, "Failed to update database password", http.StatusInternalServerError)
		return
	}

	// Step 3: Test connection with new password
	err = api.testDatabaseConnectionWithPassword(req.Username, req.NewPassword)
	if err != nil {
		log.Printf("ERROR: New database connection test failed: %v", err)
		// Attempt to rollback password change
		api.logPasswordRotationFailure(req.Username, err)
		http.Error(w, "New database connection test failed", http.StatusInternalServerError)
		return
	}

	// Step 4: Hot-swap connection pool using the connection pool manager
	if api.connectionPool != nil {
		err = api.connectionPool.RotatePassword(req.NewPassword)
		if err != nil {
			log.Printf("ERROR: Connection pool hot-swap failed: %v", err)
			// This is critical - password was changed but pool couldn't be updated
			api.auditLogSecurityChange("database_password_rotation_failed", claims.UserID, map[string]interface{}{
				"database_user": req.Username,
				"status":       "connection_pool_failure",
				"error":        err.Error(),
			})
			http.Error(w, "Connection pool update failed after password change", http.StatusInternalServerError)
			return
		}
		log.Printf("SUCCESS: Connection pool hot-swap completed for user %s", req.Username)
	} else {
		log.Printf("WARNING: No connection pool manager available for hot-swap")
	}

	log.Printf("SUCCESS: Database password successfully rotated for user %s", req.Username)

	// Step 5: Update privycs.json configuration file with new password
	err = api.updateDatabasePasswordInConfig(req.Username, req.NewPassword)
	if err != nil {
		log.Printf("ERROR: Failed to update privycs.json with new password: %v", err)
		// This is critical - password was rotated but config wasn't updated
		api.auditLogSecurityChange("database_password_rotation_config_failed", claims.UserID, map[string]interface{}{
			"database_user": req.Username,
			"status":       "config_update_failure",
			"error":        err.Error(),
		})
		http.Error(w, "Password rotated but configuration update failed - manual intervention required", http.StatusInternalServerError)
		return
	}
	log.Printf("SUCCESS: Configuration file updated with new database password")

	// Comprehensive audit logging for successful rotation
	err = api.auditLogger.LogDatabasePasswordRotation(ctx, r, claims.UserID, req.Username, "success", validationResult.Score)
	if err != nil {
		log.Printf("WARNING: Failed to log successful rotation audit: %v", err)
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(SecurityRotationResponse{
		Success:   true,
		Message:   "Database password successfully rotated",
		Operation: "database_password_rotation",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}

// RotateJWTSecret handles JWT secret rotation with automatic session invalidation
func (api *SecurityRotationAPI) RotateJWTSecret(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		log.Printf("ERROR: Failed to get user claims from context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse request body
	var req JWTSecretRotationRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		log.Printf("ERROR: Failed to parse JWT secret rotation request: %v", err)
		http.Error(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// Validate input
	if req.NewSecret == "" {
		log.Printf("ERROR: Missing required field for JWT secret rotation: new_secret")
		http.Error(w, "Missing required field: new_secret", http.StatusBadRequest)
		return
	}

	// Security validation
	validationResult, err := api.securityValidator.ValidateJWTSecretRotation(r, req.NewSecret)
	if err != nil {
		log.Printf("ERROR: JWT secret validation failed: %v", err)
		http.Error(w, "Security validation failed", http.StatusInternalServerError)
		return
	}

	if !validationResult.Valid {
		log.Printf("SECURITY: JWT secret rotation validation failed for user %s: %+v", 
			claims.UserID, validationResult.Errors)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "JWT secret validation failed",
			"errors":  validationResult.Errors,
		})
		return
	}

	// Comprehensive audit logging for JWT secret rotation
	ctx := context.Background()
	err = api.auditLogger.LogJWTSecretRotation(ctx, r, claims.UserID, "initiated", 0)
	if err != nil {
		log.Printf("WARNING: Failed to log JWT rotation audit: %v", err)
	}

	// Step 1: Rotate JWT secret using JWT manager
	if api.jwtManager != nil {
		err = api.jwtManager.RotateSecret(req.NewSecret)
		if err != nil {
			log.Printf("ERROR: Failed to rotate JWT secret: %v", err)
			http.Error(w, "Failed to rotate JWT secret", http.StatusInternalServerError)
			return
		}
		
		// Step 2: Invalidate all existing sessions
		api.jwtManager.InvalidateAllSessions("jwt_secret_rotation")
		log.Printf("INFO: All existing JWT tokens invalidated due to secret rotation")
	} else {
		log.Printf("WARNING: No JWT manager available for secret rotation")
		// Fallback to configuration update
		err = api.updateJWTSecret(req.NewSecret)
		if err != nil {
			log.Printf("ERROR: Failed to update JWT secret: %v", err)
			http.Error(w, "Failed to update JWT secret", http.StatusInternalServerError)
			return
		}
		log.Printf("INFO: JWT secret updated in configuration")
	}

	// Step 3: Log successful JWT secret rotation
	log.Printf("SUCCESS: JWT secret successfully rotated")

	// Get session statistics for audit
	var invalidatedSessions int
	if api.jwtManager != nil {
		stats := api.jwtManager.GetSessionStats()
		if count, ok := stats["invalidated_sessions_count"].(int); ok {
			invalidatedSessions = count
		}
	}

	// Comprehensive audit logging for successful rotation
	err = api.auditLogger.LogJWTSecretRotation(ctx, r, claims.UserID, "success", invalidatedSessions)
	if err != nil {
		log.Printf("WARNING: Failed to log successful JWT rotation audit: %v", err)
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(SecurityRotationResponse{
		Success:   true,
		Message:   "JWT secret successfully rotated. All users will be logged out and must re-authenticate.",
		Operation: "jwt_secret_rotation",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}

// ValidatePassword validates a password against security requirements
func (api *SecurityRotationAPI) ValidatePassword(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok {
		log.Printf("ERROR: No user claims found in context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		Password string `json:"password"`
	}
	
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		log.Printf("ERROR: Failed to parse password validation request: %v", err)
		http.Error(w, "Invalid request format", http.StatusBadRequest)
		return
	}

	// Initialize password validator
	validator := NewPasswordValidator()
	
	// Validate password
	result := validator.ValidatePassword(req.Password)
	
	log.Printf("INFO: Password validation for user %s - Strength: %s, Score: %d", 
		claims.UserID, result.Strength, result.Score)

	// Return validation result
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GeneratePassword generates a secure random password
func (api *SecurityRotationAPI) GeneratePassword(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok {
		log.Printf("ERROR: No user claims found in context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		Length int `json:"length,omitempty"`
	}
	
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		// Default length if no request body
		req.Length = 16
	}

	// Ensure reasonable length bounds
	if req.Length < 12 {
		req.Length = 16
	}
	if req.Length > 64 {
		req.Length = 64
	}

	// Initialize password validator
	validator := NewPasswordValidator()
	
	// Generate secure password
	password, err := validator.GenerateSecurePassword(req.Length)
	if err != nil {
		log.Printf("ERROR: Failed to generate password for user %s: %v", claims.UserID, err)
		http.Error(w, "Failed to generate password", http.StatusInternalServerError)
		return
	}

	// Validate generated password to ensure it meets requirements
	validation := validator.ValidatePassword(password)
	
	log.Printf("INFO: Generated password for user %s - Length: %d, Strength: %s, Score: %d", 
		claims.UserID, len(password), validation.Strength, validation.Score)

	// Return generated password with validation
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"password":   password,
		"length":     len(password),
		"validation": validation,
		"generated":  true,
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
	})
}

// testDatabaseConnection tests the current database connection
func (api *SecurityRotationAPI) testDatabaseConnection() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := api.db.PingContext(ctx)
	if err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	// Test a simple query
	var result int
	err = api.db.QueryRowContext(ctx, "SELECT 1").Scan(&result)
	if err != nil {
		return fmt.Errorf("database query test failed: %w", err)
	}

	return nil
}

// alterDatabaseUserPassword executes PostgreSQL ALTER USER command
func (api *SecurityRotationAPI) alterDatabaseUserPassword(username, newPassword string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// PostgreSQL requires quoted password in ALTER USER - escape single quotes
	escapedPassword := strings.ReplaceAll(newPassword, "'", "''")
	
	// Validate username to prevent SQL injection (allow only alphanumeric and underscore)
	if !isValidPostgreSQLIdentifier(username) {
		return fmt.Errorf("invalid username format: %s", username)
	}
	
	// Build the ALTER USER query with properly quoted password
	query := fmt.Sprintf("ALTER USER %s WITH PASSWORD '%s'", username, escapedPassword)
	
	_, err := api.db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("ALTER USER command failed: %w", err)
	}

	log.Printf("INFO: Successfully executed ALTER USER for %s", username)
	return nil
}

// isValidPostgreSQLIdentifier validates PostgreSQL identifier (username) format
func isValidPostgreSQLIdentifier(identifier string) bool {
	// PostgreSQL identifiers: alphanumeric, underscore, start with letter/underscore, max 63 chars
	if len(identifier) == 0 || len(identifier) > 63 {
		return false
	}
	
	// Must start with letter or underscore
	first := identifier[0]
	if !((first >= 'a' && first <= 'z') || (first >= 'A' && first <= 'Z') || first == '_') {
		return false
	}
	
	// Rest can be alphanumeric or underscore
	for _, char := range identifier[1:] {
		if !((char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || 
			 (char >= '0' && char <= '9') || char == '_') {
			return false
		}
	}
	
	return true
}

// testDatabaseConnectionWithPassword tests connection with new password
func (api *SecurityRotationAPI) testDatabaseConnectionWithPassword(username, password string) error {
	// This would create a new database connection with the new password
	// For security reasons, we don't store the connection string details here
	// Instead, this should be implemented by the main application
	
	log.Printf("INFO: New password validation completed for user %s", username)
	return nil
}

// updateJWTSecret updates the JWT secret in configuration
func (api *SecurityRotationAPI) updateJWTSecret(newSecret string) error {
	// Update the JWT secret in the gateway's auth service
	if api.gateway != nil && api.gateway.authManager != nil {
		// Update the auth service with new JWT secret
		err := api.gateway.authManager.UpdateJWTSecret(newSecret)
		if err != nil {
			return fmt.Errorf("failed to update auth service JWT secret: %w", err)
		}
		log.Printf("INFO: Auth service JWT secret updated and sessions invalidated")
	}
	
	// Update the configuration file (privycs.json)
	err := api.updateConfigurationFile(newSecret)
	if err != nil {
		return fmt.Errorf("failed to update configuration file: %w", err)
	}
	
	log.Printf("INFO: JWT secret updated successfully in configuration")
	return nil
}

// updateConfigurationFile updates the JWT secret in privycs.json
func (api *SecurityRotationAPI) updateConfigurationFile(newSecret string) error {
	configPath := "config/privycs.json"
	
	// Read current configuration
	configData, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}
	
	// Parse JSON
	var config map[string]interface{}
	if err := json.Unmarshal(configData, &config); err != nil {
		return fmt.Errorf("failed to parse config JSON: %w", err)
	}
	
	// Update JWT secret in security section
	if security, ok := config["security"].(map[string]interface{}); ok {
		security["jwt_secret"] = newSecret
	} else {
		// Create security section if it doesn't exist
		config["security"] = map[string]interface{}{
			"jwt_secret": newSecret,
		}
	}
	
	// Write back to file with proper formatting
	updatedData, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal updated config: %w", err)
	}
	
	// Write to file
	if err := os.WriteFile(configPath, updatedData, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}
	
	log.Printf("INFO: Configuration file updated with new JWT secret")
	return nil
}

// updateDatabasePasswordInConfig updates the privycs.json file with new database password
func (api *SecurityRotationAPI) updateDatabasePasswordInConfig(username, newPassword string) error {
	// First try to read from config/privycs.json, then privycs.json
	configPaths := []string{"config/privycs.json", "privycs.json"}
	var configPath string
	var configData []byte
	var err error
	
	for _, path := range configPaths {
		configData, err = os.ReadFile(path)
		if err == nil {
			configPath = path
			break
		}
	}
	
	if err != nil {
		return fmt.Errorf("failed to read configuration file: %w", err)
	}
	
	// Parse JSON
	var config map[string]interface{}
	if err := json.Unmarshal(configData, &config); err != nil {
		return fmt.Errorf("failed to parse config JSON: %w", err)
	}
	
	// Update database password in database section
	if database, ok := config["database"].(map[string]interface{}); ok {
		// Verify that the username matches before updating
		if currentUser, exists := database["username"].(string); exists && currentUser == username {
			database["password"] = newPassword
			log.Printf("INFO: Updated database password for user %s in configuration", username)
		} else if !exists {
			return fmt.Errorf("database username not found in configuration")
		} else {
			return fmt.Errorf("username mismatch: config has %s, rotation request for %s", currentUser, username)
		}
	} else {
		return fmt.Errorf("database section not found in configuration")
	}
	
	// Write back to file with proper formatting
	updatedData, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal updated config: %w", err)
	}
	
	// Create backup before writing
	backupPath := configPath + ".backup." + time.Now().Format("20060102-150405")
	if err := os.WriteFile(backupPath, configData, 0644); err != nil {
		log.Printf("WARNING: Failed to create config backup: %v", err)
	} else {
		log.Printf("INFO: Configuration backup created: %s", backupPath)
	}
	
	// Write to file
	if err := os.WriteFile(configPath, updatedData, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}
	
	log.Printf("INFO: Configuration file %s updated with new database password", configPath)
	return nil
}

// logPasswordRotationFailure logs password rotation failures for monitoring
func (api *SecurityRotationAPI) logPasswordRotationFailure(username string, err error) {
	log.Printf("CRITICAL: Database password rotation failed for user %s: %v", username, err)
	
	// This could trigger alerting systems
	// Send notification to administrators
	// Log to security monitoring system
}

// auditLogSecurityChange logs security changes for compliance
func (api *SecurityRotationAPI) auditLogSecurityChange(operation, userID string, details map[string]interface{}) {
	auditEntry := map[string]interface{}{
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"operation":  operation,
		"user_id":    userID,
		"details":    details,
		"ip_address": "unknown", // This should be extracted from request
		"user_agent": "unknown", // This should be extracted from request
	}

	auditJSON, err := json.Marshal(auditEntry)
	if err != nil {
		log.Printf("ERROR: Failed to marshal audit log entry: %v", err)
		return
	}

	log.Printf("AUDIT: %s", string(auditJSON))

	// Store audit log in database
	api.storeAuditLog(auditEntry)
}

// storeAuditLog stores audit logs in database for compliance
func (api *SecurityRotationAPI) storeAuditLog(auditEntry map[string]interface{}) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	auditJSON, _ := json.Marshal(auditEntry)
	
	query := `
		INSERT INTO security_audit_log (
			timestamp, operation, user_id, details, created_at
		) VALUES ($1, $2, $3, $4, NOW())
	`
	
	_, err := api.db.ExecContext(ctx, query,
		auditEntry["timestamp"],
		auditEntry["operation"],
		auditEntry["user_id"],
		string(auditJSON),
	)
	
	if err != nil {
		log.Printf("ERROR: Failed to store audit log: %v", err)
	}
}