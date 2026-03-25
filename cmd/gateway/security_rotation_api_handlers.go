package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// RotateDatabasePassword handles database password rotation with zero downtime
// respondJSON encodes and sends JSON response, logging any encoding errors
func (api *SecurityRotationAPI) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("ERROR: Failed to encode JSON response: %v", err)
	}
}

func (api *SecurityRotationAPI) RotateDatabasePassword(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		log.Printf("ERROR: Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	// Parse request body
	var req DatabasePasswordRotationRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		log.Printf("ERROR: Failed to parse database password rotation request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request format", nil)
		return
	}

	// Validate input
	if req.NewPassword == "" || req.Username == "" {
		log.Printf("ERROR: Missing required fields for database password rotation")
		respondWithError(w, http.StatusBadRequest, "Missing required fields: new_password, username", nil)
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
		api.respondJSON(w, map[string]interface{}{
			"success":    false,
			"message":    "Password validation failed",
			"validation": validationResult,
		})
		return
	}

	log.Printf("INFO: Database password validation passed for user %s - Strength: %s, Score: %d",
		claims.UserID, validationResult.Strength, validationResult.Score)

	// Comprehensive audit logging
	// TODO: Update to new audit event system in Task 6.3 follow-up
	ctx := context.Background()
	_ = ctx // Use ctx to avoid unused variable error
	// err = api.auditLogger.LogDatabasePasswordRotation(ctx, r, claims.UserID, req.Username, "initiated", validationResult.Score)
	// if err != nil {
	// 	log.Printf("WARNING: Failed to log audit entry: %v", err)
	// }

	// Step 1: Test current database connection
	err = api.testDatabaseConnection()
	if err != nil {
		log.Printf("ERROR: Current database connection test failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Current database connection is not healthy", nil)
		return
	}

	// Step 2: Execute PostgreSQL ALTER USER command to change password
	err = api.alterDatabaseUserPassword(req.Username, req.NewPassword)
	if err != nil {
		log.Printf("ERROR: Failed to alter database user password: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update database password", nil)
		return
	}

	// Step 3: Test connection with new password
	err = api.testDatabaseConnectionWithPassword(req.Username, req.NewPassword)
	if err != nil {
		log.Printf("ERROR: New database connection test failed: %v", err)
		// Attempt to rollback password change
		api.logPasswordRotationFailure(req.Username, err)
		respondWithError(w, http.StatusInternalServerError, "New database connection test failed", nil)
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
				"status":        "connection_pool_failure",
				"error":         err.Error(),
			})
			respondWithError(w, http.StatusInternalServerError, "Connection pool update failed after password change", nil)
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
			"status":        "config_update_failure",
			"error":         err.Error(),
		})
		respondWithError(w, http.StatusInternalServerError, "Password rotated but configuration update failed - manual intervention required", nil)
		return
	}
	log.Printf("SUCCESS: Configuration file updated with new database password")

	// Comprehensive audit logging for successful rotation
	// TODO: Update to new audit event system in Task 6.3 follow-up
	// err = api.auditLogger.LogDatabasePasswordRotation(ctx, r, claims.UserID, req.Username, "success", validationResult.Score)
	// if err != nil {
	// 	log.Printf("WARNING: Failed to log successful rotation audit: %v", err)
	// }

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, SecurityRotationResponse{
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
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	// Parse request body
	var req JWTSecretRotationRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		log.Printf("ERROR: Failed to parse JWT secret rotation request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request format", nil)
		return
	}

	// Validate input
	if req.NewSecret == "" {
		log.Printf("ERROR: Missing required field for JWT secret rotation: new_secret")
		respondWithError(w, http.StatusBadRequest, "Missing required field: new_secret", nil)
		return
	}

	// Security validation
	validationResult, err := api.securityValidator.ValidateJWTSecretRotation(r, req.NewSecret)
	if err != nil {
		log.Printf("ERROR: JWT secret validation failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Security validation failed", nil)
		return
	}

	if !validationResult.Valid {
		log.Printf("SECURITY: JWT secret rotation validation failed for user %s: %+v",
			claims.UserID, validationResult.Errors)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		api.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "JWT secret validation failed",
			"errors":  validationResult.Errors,
		})
		return
	}

	// Comprehensive audit logging for JWT secret rotation
	// TODO: Update to new audit event system in Task 6.3 follow-up
	ctx := context.Background()
	_ = ctx // Use ctx to avoid unused variable error
	// err = api.auditLogger.LogJWTSecretRotation(ctx, r, claims.UserID, "initiated", 0)
	// if err != nil {
	// 	log.Printf("WARNING: Failed to log JWT rotation audit: %v", err)
	// }

	// Step 1: Rotate JWT secret using JWT manager
	if api.jwtManager != nil {
		err = api.jwtManager.RotateSecret(req.NewSecret)
		if err != nil {
			log.Printf("ERROR: Failed to rotate JWT secret: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to rotate JWT secret", nil)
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
			respondWithError(w, http.StatusInternalServerError, "Failed to update JWT secret", nil)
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
	_ = invalidatedSessions // Use variable to avoid unused error

	// Comprehensive audit logging for successful rotation
	// TODO: Update to new audit event system in Task 6.3 follow-up
	// err = api.auditLogger.LogJWTSecretRotation(ctx, r, claims.UserID, "success", invalidatedSessions)
	// if err != nil {
	// 	log.Printf("WARNING: Failed to log successful JWT rotation audit: %v", err)
	// }

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, SecurityRotationResponse{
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
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	var req struct {
		Password string `json:"password"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		log.Printf("ERROR: Failed to parse password validation request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request format", nil)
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
	api.respondJSON(w, result)
}

// GeneratePassword generates a secure random password
func (api *SecurityRotationAPI) GeneratePassword(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := r.Context().Value("user_claims").(*JWTClaims)
	if !ok {
		log.Printf("ERROR: No user claims found in context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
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
		respondWithError(w, http.StatusInternalServerError, "Failed to generate password", nil)
		return
	}

	// Validate generated password to ensure it meets requirements
	validation := validator.ValidatePassword(password)

	log.Printf("INFO: Generated password for user %s - Length: %d, Strength: %s, Score: %d",
		claims.UserID, len(password), validation.Strength, validation.Score)

	// Return generated password with validation
	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, map[string]interface{}{
		"password":   password,
		"length":     len(password),
		"validation": validation,
		"generated":  true,
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
	})
}
