package main

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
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
	var profile UserProfile
	var avatar sql.NullString
	err := repository.NewUserSQL(api.getDB()).GetUserProfileRow(r.Context(), userID).Scan(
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
	var profile struct {
		UserProfile
		CurrentPassword string `json:"current_password"` // needed for a new address
	}
	if err := json.NewDecoder(r.Body).Decode(&profile); err != nil {
		logger.Error("Failed to decode profile data: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Update user profile in database (only fields that exist)
	email, err := checkOwnEmail(r.Context(), api.getDB(), userID, profile.Email, profile.CurrentPassword)
	if err == nil && email == "" {
		err = &profileInputError{message: "The email address must not be empty"}
	}
	if err == nil {
		err = repository.NewUserSQL(api.getDB()).UpdateUserProfile(r.Context(),
			profile.FirstName,
			profile.LastName,
			email,
			userID,
		)
	}
	if err != nil {
		respondProfileError(w, userID, err)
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
