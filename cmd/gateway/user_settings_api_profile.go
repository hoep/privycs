package main

import (
	"database/sql"
	"encoding/json"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
)

// GetUserProfile retrieves user profile information

func (api *UserSettingsAPI) GetUserProfile(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		logger.Error("Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID := claims.UserID

	// Query user profile from database (include all fields needed by frontend)
	query := `
		SELECT u.id, u.email, u.first_name, u.last_name, u.avatar, u.role, u.is_active,
		       u.mfa_enabled, u.totp_enabled, u.passkey_enabled,
		       (SELECT COUNT(*) FROM user_oauth_accounts WHERE user_id = u.id AND account_status = 'active') > 0 as oauth_enabled,
		       u.created_at, u.updated_at
		FROM users u
		WHERE u.id = $1
	`

	var profile UserProfile
	var avatar sql.NullString
	err := api.getDB().QueryRowContext(r.Context(), query, userID).Scan(
		&profile.ID,
		&profile.Email,
		&profile.FirstName,
		&profile.LastName,
		&avatar,
		&profile.Role,
		&profile.IsActive,
		&profile.MFAEnabled,
		&profile.TOTPEnabled,
		&profile.PasskeyEnabled,
		&profile.OAuthEnabled,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)

	// Handle nullable avatar
	if avatar.Valid {
		profile.Avatar = avatar.String
	}

	// Set default values for fields not in database
	profile.Username = "" // Username not stored in users table
	profile.JobTitle = "" // Job title not stored in users table

	if err != nil {
		logger.Error("Failed to query user profile: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load profile", nil)
		return
	}

	// Return profile data
	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, map[string]interface{}{
		"success": true,
		"profile": profile,
	})
}

// UpdateUserProfile updates user profile information
func (api *UserSettingsAPI) UpdateUserProfile(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		logger.Error("Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID := claims.UserID

	// Parse request body
	var profile UserProfile
	if err := json.NewDecoder(r.Body).Decode(&profile); err != nil {
		logger.Error("Failed to decode profile data: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Update user profile in database (only fields that exist)
	query := `
		UPDATE users
		SET first_name = $1, last_name = $2, email = $3, updated_at = NOW()
		WHERE id = $4
	`

	_, err := api.getDB().ExecContext(r.Context(), query,
		profile.FirstName,
		profile.LastName,
		profile.Email,
		userID,
	)

	if err != nil {
		logger.Error("Failed to update user profile: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update profile", nil)
		return
	}

	// Log successful update
	logger.Info("Updated profile for user %s", userID)

	// Return success
	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Profile updated successfully",
	})
}
