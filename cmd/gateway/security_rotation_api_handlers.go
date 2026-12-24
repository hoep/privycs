package main

import (
	"context"
	"encoding/json"
	"errors"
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
	markAudited(r.Context())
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

	// ALTER USER, a real connection test with the new password, the pool
	// switch and the configuration file -- together, with the role set back to
	// the old password if a later step fails.
	if err := api.rotateDatabasePasswordSafely(r.Context(), req.Username, req.NewPassword); err != nil {
		logger.Error("Database password rotation failed: %v", err)
		severity := EventSeverityCritical
		if errors.Is(err, errDBRotationRolledBack) {
			severity = EventSeverityError
		}
		auditFailure("rotation_failed", severity, err)
		respondWithError(w, http.StatusInternalServerError, "Database password rotation failed: "+err.Error(), nil)
		return
	}
	logger.Info("Database password successfully rotated for user %s", req.Username)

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

	if req.Generate && req.NewSecret == "" {
		secret, gerr := api.generateValidJWTSecret()
		if gerr != nil {
			logger.Error("Failed to generate a JWT secret: %v", gerr)
			respondWithError(w, http.StatusInternalServerError, "Failed to generate a JWT secret", nil)
			return
		}
		req.NewSecret = secret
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

	revoked, err := api.applyJWTSecretRotation(r.Context(), req.NewSecret)
	if err != nil {
		logger.Error("Failed to rotate JWT secret: %v", err)
		auditFailure("store_failure", EventSeverityError, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to rotate JWT secret: "+err.Error(), nil)
		return
	}
	logger.Info("JWT secret successfully rotated (sessions revoked: %t)", revoked)

	severity := EventSeverityCritical
	if !revoked {
		severity = EventSeverityError
	}
	api.recordSecurityAudit(
		api.newRotationAuditEvent(r, claims, auditEventJWTSecretRotation, severity, true).
			WithResource(auditResourceJWTSecret, "", "").
			WithMetadata("status", "success").
			WithMetadata("sessions_revoked", revoked).
			WithMetadata("server_generated", req.Generate))

	message := "JWT secret successfully rotated. All users will be logged out and must re-authenticate."
	if !revoked {
		message = "JWT secret rotated, but existing sessions could not be revoked; see the gateway log."
	}
	// Return success response
	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, SecurityRotationResponse{
		Success:   true,
		Message:   message,
		Operation: "jwt_secret_rotation",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}

// generateValidJWTSecret returns a random secret that passes the strength
// policy (a random string can, rarely, contain a forbidden word).
func (api *SecurityRotationAPI) generateValidJWTSecret() (string, error) {
	for i := 0; i < 10; i++ {
		secret, err := generateJWTSecret()
		if err != nil {
			return "", err
		}
		if api.securityValidator == nil || api.securityValidator.validateJWTSecretStrength(secret).Valid {
			return secret, nil
		}
	}
	return "", fmt.Errorf("no generated secret passed the strength policy")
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
