package main

import (
	"encoding/json"
	"log"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

// ChangePassword handles user password change
// respondJSON encodes and sends JSON response, logging any encoding errors
func (api *UserSettingsAPI) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("ERROR: Failed to encode JSON response: %v", err)
	}
}

func (api *UserSettingsAPI) ChangePassword(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		log.Printf("ERROR: Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID := claims.UserID

	// Parse request body
	var req ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("ERROR: Failed to decode password change request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate request
	if req.CurrentPassword == "" || req.NewPassword == "" {
		log.Printf("ERROR: Missing required fields in password change request")
		respondWithError(w, http.StatusBadRequest, "Current password and new password are required", nil)
		return
	}

	// Validate new password strength (basic validation)
	if len(req.NewPassword) < 8 {
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": "New password must be at least 8 characters long",
		})
		return
	}

	// Get current password hash from database
	var currentHashedPassword string
	query := `SELECT password_hash FROM users WHERE id = $1`
	err := api.getDB().QueryRowContext(r.Context(), query, userID).Scan(&currentHashedPassword)

	if err != nil {
		log.Printf("ERROR: Failed to retrieve user password for verification: %v", err)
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
		log.Printf("ERROR: Failed to hash new password: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to process new password", nil)
		return
	}

	// Update password in database with hashed password
	updateQuery := `
		UPDATE users
		SET password_hash = $1, password_changed_at = NOW(), updated_at = NOW()
		WHERE id = $2
	`

	_, err = api.getDB().ExecContext(r.Context(), updateQuery, string(hashedNewPassword), userID)

	if err != nil {
		log.Printf("ERROR: Failed to update user password: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update password", nil)
		return
	}

	// Log successful password change (without logging the actual passwords)
	log.Printf("Password successfully changed for user %s", userID)

	// Return success
	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Password changed successfully",
	})
}
