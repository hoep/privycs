package main

import (
	"encoding/json"
	"net/http"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
	"golang.org/x/crypto/bcrypt"
)

// ChangePassword handles user password change
// respondJSON encodes and sends JSON response, logging any encoding errors
func (api *UserSettingsAPI) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("Failed to encode JSON response: %v", err)
	}
}

func (api *UserSettingsAPI) ChangePassword(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		logger.Error("Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID := claims.UserID

	// Parse request body
	var req ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode password change request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate request
	if req.CurrentPassword == "" || req.NewPassword == "" {
		logger.Error("Missing required fields in password change request")
		respondWithError(w, http.StatusBadRequest, "Current password and new password are required", nil)
		return
	}

	// Same password policy as an admin reset and user creation; this path
	// only checked for 8 characters.
	if res := NewPasswordValidator().ValidatePassword(req.NewPassword); !res.Valid {
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": (&passwordPolicyError{errs: res.Errors}).Error(),
		})
		return
	}

	// An LDAP user's password lives in the directory (see SetUserPassword).
	var ldapSource bool
	if err := api.getDB().QueryRowContext(r.Context(),
		`SELECT COALESCE(ldap_source, false) FROM users WHERE id = $1`, userID).Scan(&ldapSource); err == nil && ldapSource {
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": errLDAPManagedPassword.Error(),
		})
		return
	}

	if api.gateway != nil && api.gateway.connectionPool != nil && api.gateway.userHasLinkedOAuth(r.Context(), userID) {
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "You sign in with single sign-on. Your password is managed there.",
		})
		return
	}

	// Get current password hash from database
	currentHashedPassword, err := repository.NewUserSQL(api.getDB()).GetPasswordHash(r.Context(), userID)
	if err != nil {
		logger.Error("Failed to retrieve user password for verification: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to verify current password", nil)
		return
	}

	// Verify current password using bcrypt
	err = bcrypt.CompareHashAndPassword([]byte(currentHashedPassword), []byte(req.CurrentPassword))
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "Current password is incorrect",
		})
		return
	}

	// Hash the new password with bcrypt
	hashedNewPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		logger.Error("Failed to hash new password: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to process new password", nil)
		return
	}

	// Update password in database with hashed password
	err = repository.NewUserSQL(api.getDB()).UpdatePasswordHash(r.Context(), string(hashedNewPassword), userID)
	if err != nil {
		logger.Error("Failed to update user password: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update password", nil)
		return
	}

	if api.gateway != nil {
		api.gateway.afterPasswordChange(r, claims)
	}

	// Log successful password change (without logging the actual passwords)
	logger.Info("Password successfully changed for user %s", userID)

	// Return success
	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Password changed. All other sessions have been signed out.",
	})
}
