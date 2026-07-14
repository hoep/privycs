package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// Audit event types and resource types for credential rotation operations.
const (
	auditEventDatabasePasswordRotation = "database_password_rotation"
	auditEventJWTSecretRotation        = "jwt_secret_rotation"

	auditResourceDatabaseCredential = "database_credential"
	auditResourceJWTSecret          = "jwt_secret"

	// securityAuditTimeout bounds the audit write so a slow database cannot
	// stall the HTTP response after the credential has already been rotated.
	securityAuditTimeout = 5 * time.Second
)

// newRotationAuditEvent builds a security-category audit event for a credential
// rotation, capturing the real client IP and user agent from the request rather
// than the literal "unknown" the previous stub hardcoded.
//
// extractClientIP is used deliberately over getClientIP: audit_events.user_ip is
// varchar(45), and getClientIP returns the raw X-Forwarded-For chain (and a
// RemoteAddr complete with port), which overflows that column and makes the
// INSERT fail outright. extractClientIP yields a bare, port-stripped address.
func (api *SecurityRotationAPI) newRotationAuditEvent(
	r *http.Request,
	claims *JWTClaims,
	eventType string,
	severity EventSeverity,
	success bool,
) *AuditEvent {
	// audit_events.username is NOT NULL and AuditEvent.Validate() requires it,
	// but JWTClaims carries no username field -- fall back to the user ID.
	username := claims.Email
	if username == "" {
		username = claims.UserID
	}

	return NewAuditEvent(
		eventType,
		EventCategorySecurityEvent,
		severity,
		claims.UserID,
		username,
		success,
	).WithUserContext(extractClientIP(r), r.UserAgent())
}

// recordSecurityAudit persists a security audit event.
//
// An audit failure never fails the request: by the time most of these fire the
// credential has already been rotated, and reporting an error would tell the
// operator to retry a rotation that in fact succeeded. The failure is logged
// loudly instead. A detached context is used so that a client disconnecting
// mid-rotation cannot cancel the audit write.
func (api *SecurityRotationAPI) recordSecurityAudit(event *AuditEvent) {
	if api.auditLogger == nil {
		logger.Error("SECURITY: no audit logger configured, event %s not persisted",
			event.EventType)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), securityAuditTimeout)
	defer cancel()

	if err := api.auditLogger.LogSecurityEvent(ctx, event); err != nil {
		logger.Error("SECURITY: failed to persist audit event %s: %v",
			event.EventType, err)
	}
}

// RotateDatabasePassword handles database password rotation with zero downtime
// respondJSON encodes and sends JSON response, logging any encoding errors
func (api *SecurityRotationAPI) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("Failed to encode JSON response: %v", err)
	}
}

func (api *SecurityRotationAPI) RotateDatabasePassword(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		logger.Error("Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	// Parse request body
	var req DatabasePasswordRotationRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		logger.Error("Failed to parse database password rotation request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request format", nil)
		return
	}

	// Validate input
	if req.NewPassword == "" || req.Username == "" {
		logger.Error("Missing required fields for database password rotation")
		respondWithError(w, http.StatusBadRequest, "Missing required fields: new_password, username", nil)
		return
	}

	// auditFailure records a failed rotation attempt. The new password itself is
	// never written to the audit trail, only the database user it was meant for.
	auditFailure := func(status string, severity EventSeverity, cause error) {
		api.recordSecurityAudit(
			api.newRotationAuditEvent(r, claims, auditEventDatabasePasswordRotation, severity, false).
				WithResource(auditResourceDatabaseCredential, req.Username, req.Username).
				WithMetadata("status", status).
				WithError(cause))
	}

	// Password security validation
	passwordValidator := NewPasswordValidator()
	validationResult := passwordValidator.ValidatePassword(req.NewPassword)

	if !validationResult.Valid {
		logger.Info("SECURITY: Database password validation failed for user %s: %+v",
			claims.UserID, validationResult.Errors)
		auditFailure("validation_failed", EventSeverityWarning,
			fmt.Errorf("password validation failed: %v", validationResult.Errors))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		api.respondJSON(w, map[string]interface{}{
			"success":    false,
			"message":    "Password validation failed",
			"validation": validationResult,
		})
		return
	}

	logger.Info("Database password validation passed for user %s - Strength: %s, Score: %d",
		claims.UserID, validationResult.Strength, validationResult.Score)

	// Step 1: Test current database connection
	err = api.testDatabaseConnection()
	if err != nil {
		logger.Error("Current database connection test failed: %v", err)
		auditFailure("precheck_connection_failure", EventSeverityError, err)
		respondWithError(w, http.StatusInternalServerError, "Current database connection is not healthy", nil)
		return
	}

	// Step 2: Execute PostgreSQL ALTER USER command to change password
	err = api.alterDatabaseUserPassword(req.Username, req.NewPassword)
	if err != nil {
		logger.Error("Failed to alter database user password: %v", err)
		auditFailure("alter_user_failure", EventSeverityError, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update database password", nil)
		return
	}

	// Step 3: Test connection with new password
	err = api.testDatabaseConnectionWithPassword(req.Username, req.NewPassword)
	if err != nil {
		logger.Error("New database connection test failed: %v", err)
		// Attempt to rollback password change
		api.logPasswordRotationFailure(req.Username, err)
		// Critical: the password was already altered but is not usable.
		auditFailure("post_rotation_connection_failure", EventSeverityCritical, err)
		respondWithError(w, http.StatusInternalServerError, "New database connection test failed", nil)
		return
	}

	// Step 4: Hot-swap connection pool using the connection pool manager
	if api.connectionPool != nil {
		err = api.connectionPool.RotatePassword(req.NewPassword)
		if err != nil {
			logger.Error("Connection pool hot-swap failed: %v", err)
			// This is critical - password was changed but pool couldn't be updated
			auditFailure("connection_pool_failure", EventSeverityCritical, err)
			respondWithError(w, http.StatusInternalServerError, "Connection pool update failed after password change", nil)
			return
		}
		logger.Info("Connection pool hot-swap completed for user %s", req.Username)
	} else {
		logger.Warning("No connection pool manager available for hot-swap")
	}

	logger.Info("Database password successfully rotated for user %s", req.Username)

	// Step 5: Update privycs.json configuration file with new password
	err = api.updateDatabasePasswordInConfig(req.Username, req.NewPassword)
	if err != nil {
		logger.Error("Failed to update privycs.json with new password: %v", err)
		// This is critical - password was rotated but config wasn't updated
		auditFailure("config_update_failure", EventSeverityCritical, err)
		respondWithError(w, http.StatusInternalServerError, "Password rotated but configuration update failed - manual intervention required", nil)
		return
	}
	logger.Info("Configuration file updated with new database password")

	// Audit the successful rotation. Previously a success was never recorded at
	// all: only two error branches were, and those to a table that never existed.
	api.recordSecurityAudit(
		api.newRotationAuditEvent(r, claims, auditEventDatabasePasswordRotation, EventSeverityInfo, true).
			WithResource(auditResourceDatabaseCredential, req.Username, req.Username).
			WithMetadata("status", "success").
			WithMetadata("password_score", validationResult.Score).
			WithMetadata("password_strength", validationResult.Strength).
			WithMetadata("connection_pool_swapped", api.connectionPool != nil))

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
		logger.Error("Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	// Parse request body
	var req JWTSecretRotationRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		logger.Error("Failed to parse JWT secret rotation request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request format", nil)
		return
	}

	// Validate input
	if req.NewSecret == "" {
		logger.Error("Missing required field for JWT secret rotation: new_secret")
		respondWithError(w, http.StatusBadRequest, "Missing required field: new_secret", nil)
		return
	}

	// auditFailure records a failed rotation attempt. The secret is never written
	// to the audit trail.
	auditFailure := func(status string, severity EventSeverity, cause error) {
		api.recordSecurityAudit(
			api.newRotationAuditEvent(r, claims, auditEventJWTSecretRotation, severity, false).
				WithResource(auditResourceJWTSecret, "", "").
				WithMetadata("status", status).
				WithError(cause))
	}

	// Security validation
	validationResult, err := api.securityValidator.ValidateJWTSecretRotation(r, req.NewSecret)
	if err != nil {
		logger.Error("JWT secret validation failed: %v", err)
		auditFailure("validation_error", EventSeverityError, err)
		respondWithError(w, http.StatusInternalServerError, "Security validation failed", nil)
		return
	}

	if !validationResult.Valid {
		logger.Info("SECURITY: JWT secret rotation validation failed for user %s: %+v",
			claims.UserID, validationResult.Errors)
		auditFailure("validation_failed", EventSeverityWarning,
			fmt.Errorf("jwt secret validation failed: %v", validationResult.Errors))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		api.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "JWT secret validation failed",
			"errors":  validationResult.Errors,
		})
		return
	}

	// Step 1: Rotate JWT secret using JWT manager
	if api.jwtManager != nil {
		err = api.jwtManager.RotateSecret(req.NewSecret)
		if err != nil {
			logger.Error("Failed to rotate JWT secret: %v", err)
			auditFailure("rotate_secret_failure", EventSeverityError, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to rotate JWT secret", nil)
			return
		}

		// Step 2: Invalidate all existing sessions
		api.jwtManager.InvalidateAllSessions("jwt_secret_rotation")
		logger.Info("All existing JWT tokens invalidated due to secret rotation")
	} else {
		logger.Warning("No JWT manager available for secret rotation")
		// Fallback to configuration update
		err = api.updateJWTSecret(req.NewSecret)
		if err != nil {
			logger.Error("Failed to update JWT secret: %v", err)
			auditFailure("config_update_failure", EventSeverityError, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to update JWT secret", nil)
			return
		}
		logger.Info("JWT secret updated in configuration")
	}

	// Step 3: Log successful JWT secret rotation
	logger.Info("JWT secret successfully rotated")

	// Get session statistics for audit
	var invalidatedSessions int
	if api.jwtManager != nil {
		stats := api.jwtManager.GetSessionStats()
		if count, ok := stats["invalidated_sessions_count"].(int); ok {
			invalidatedSessions = count
		}
	}

	// Audit the successful rotation, including how many sessions it invalidated.
	api.recordSecurityAudit(
		api.newRotationAuditEvent(r, claims, auditEventJWTSecretRotation, EventSeverityInfo, true).
			WithResource(auditResourceJWTSecret, "", "").
			WithMetadata("status", "success").
			WithMetadata("invalidated_sessions", invalidatedSessions).
			WithMetadata("jwt_manager_available", api.jwtManager != nil))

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
	claims, ok := r.Context().Value(ctxKeyUserClaims).(*JWTClaims)
	if !ok {
		logger.Error("No user claims found in context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	var req struct {
		Password string `json:"password"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		logger.Error("Failed to parse password validation request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request format", nil)
		return
	}

	// Initialize password validator
	validator := NewPasswordValidator()

	// Validate password
	result := validator.ValidatePassword(req.Password)

	logger.Info("Password validation for user %s - Strength: %s, Score: %d",
		claims.UserID, result.Strength, result.Score)

	// Return validation result
	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, result)
}

// GeneratePassword generates a secure random password
func (api *SecurityRotationAPI) GeneratePassword(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := r.Context().Value(ctxKeyUserClaims).(*JWTClaims)
	if !ok {
		logger.Error("No user claims found in context")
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
		logger.Error("Failed to generate password for user %s: %v", claims.UserID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate password", nil)
		return
	}

	// Validate generated password to ensure it meets requirements
	validation := validator.ValidatePassword(password)

	logger.Info("Generated password for user %s - Length: %d, Strength: %s, Score: %d",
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
