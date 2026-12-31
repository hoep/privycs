package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// TOTPChallenge handles TOTP challenge during login
func (api *TOTPApi) TOTPChallenge(w http.ResponseWriter, r *http.Request) {
	// Parse TOTP challenge request
	var req TOTPChallengeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode TOTP challenge request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.Code == "" {
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, TOTPResponse{
			Success: false,
			Message: "TOTP code is required",
		})
		return
	}

	// Manually extract and validate JWT token for MFA challenge
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		logger.Error("Missing or invalid Authorization header in TOTP challenge")
		respondWithError(w, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	if token == "" {
		logger.Error("Empty Bearer token in TOTP challenge")
		respondWithError(w, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	// Get gateway instance for token validation
	gateway, ok := api.gateway.(*Gateway)
	if !ok {
		logger.Error("Failed to get gateway instance for token validation")
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	// Validate JWT token
	ctx := r.Context()
	claims, err := gateway.ValidateAuthToken(ctx, token)
	if err != nil {
		logger.Error("JWT token validation failed in TOTP challenge: %v", err)
		respondWithError(w, http.StatusUnauthorized, "Invalid or expired token", nil)
		return
	}

	logger.Info("TOTP challenge token validated successfully for user %s", claims.UserID)

	if api.wrongCodes.blocked(claims.UserID, time.Now()) {
		logger.Warning("SECURITY: too many wrong second-factor codes for user %s", claims.UserID)
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, TOTPResponse{Success: false, Message: "Too many wrong codes. Try again in 15 minutes."})
		return
	}

	// Validate TOTP code
	valid, err := api.totpService.ValidateTOTPCode(ctx, claims.UserID, req.Code)
	if err != nil {
		logger.Error("TOTP validation failed for user %s: %v", claims.UserID, err)
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, TOTPResponse{
			Success: false,
			Message: "TOTP validation failed",
		})
		return
	}

	if !valid {
		api.wrongCodes.failed(claims.UserID, time.Now())
		logger.Info("Invalid TOTP code provided by user %s during login challenge", claims.UserID)
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, TOTPResponse{
			Success: false,
			Message: "Invalid TOTP code",
		})
		return
	}

	// TOTP code is valid - generate new MFA-verified token
	api.wrongCodes.clear(claims.UserID)
	logger.Info("TOTP challenge successful for user %s", claims.UserID)

	// Get user from database for complete auth response
	user, err := gateway.authManager.GetAuthService().GetUserByID(ctx, claims.UserID)
	if err != nil {
		logger.Error("Failed to get user for MFA completion: %v", err)
		respondWithError(w, http.StatusUnauthorized, "User not found", nil)
		return
	}

	// Generate full MFA-verified tokens
	ipAddress := getClientIP(r)
	userAgent := r.Header.Get("User-Agent")
	accessToken, refreshToken, _, err := gateway.authManager.GetAuthService().GenerateTokens(ctx,
		user, ipAddress, userAgent, true, []string{"totp"}, false)
	if err != nil {
		logger.Error("Failed to generate MFA-verified tokens: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Token generation failed", nil)
		return
	}

	// Update last login
	if err := gateway.authManager.GetAuthService().UpdateLastLogin(ctx, user.ID); err != nil {
		logger.Warning("Failed to update last login time: %v", err)
	}
	gateway.authManager.GetAuthService().LogAuthEvent(ctx, user.ID, user.Email, "mfa_login", ipAddress, userAgent, true, "TOTP MFA login successful")

	// Complete login response for frontend
	loginResponse := LoginResponse{
		Success:      true,
		Token:        accessToken,
		RefreshToken: refreshToken,
		User:         user,
		Message:      "TOTP verification successful",
	}

	setSessionCookies(w, r, accessToken, refreshToken)
	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, loginResponse)
}

// BackupCodeChallenge handles backup code challenge during login
func (api *TOTPApi) BackupCodeChallenge(w http.ResponseWriter, r *http.Request) {
	// Parse backup code challenge request
	var req TOTPChallengeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode backup code challenge request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.Code == "" {
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, TOTPResponse{
			Success: false,
			Message: "Backup code is required",
		})
		return
	}

	// Manually extract and validate JWT token for backup code challenge
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		logger.Error("Missing or invalid Authorization header in backup code challenge")
		respondWithError(w, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	if token == "" {
		logger.Error("Empty Bearer token in backup code challenge")
		respondWithError(w, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	// Get gateway instance for token validation
	gateway, ok := api.gateway.(*Gateway)
	if !ok {
		logger.Error("Failed to get gateway instance for backup code token validation")
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	// Validate JWT token
	ctx := r.Context()
	claims, err := gateway.ValidateAuthToken(ctx, token)
	if err != nil {
		logger.Error("JWT token validation failed in backup code challenge: %v", err)
		respondWithError(w, http.StatusUnauthorized, "Invalid or expired token", nil)
		return
	}

	logger.Info("Backup code challenge token validated successfully for user %s", claims.UserID)

	if api.wrongCodes.blocked(claims.UserID, time.Now()) {
		logger.Warning("SECURITY: too many wrong second-factor codes for user %s", claims.UserID)
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, TOTPResponse{Success: false, Message: "Too many wrong codes. Try again in 15 minutes."})
		return
	}

	// Validate backup code
	valid, err := api.totpService.ValidateBackupCode(r.Context(), claims.UserID, req.Code)
	if err != nil {
		logger.Error("Backup code validation failed for user %s: %v", claims.UserID, err)
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, TOTPResponse{
			Success: false,
			Message: "Backup code validation failed",
		})
		return
	}

	if !valid {
		api.wrongCodes.failed(claims.UserID, time.Now())
		logger.Info("Invalid backup code provided by user %s during login challenge", claims.UserID)
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, TOTPResponse{
			Success: false,
			Message: "Invalid backup code",
		})
		return
	}

	// Backup code is valid - generate new MFA-verified token
	api.wrongCodes.clear(claims.UserID)
	logger.Info("Backup code challenge successful for user %s", claims.UserID)

	// Get user from database for complete auth response
	user, err := gateway.authManager.GetAuthService().GetUserByID(ctx, claims.UserID)
	if err != nil {
		logger.Error("Failed to get user for backup code MFA completion: %v", err)
		respondWithError(w, http.StatusUnauthorized, "User not found", nil)
		return
	}

	// Generate full MFA-verified tokens
	ipAddress := getClientIP(r)
	userAgent := r.Header.Get("User-Agent")
	accessToken, refreshToken, _, err := gateway.authManager.GetAuthService().GenerateTokens(ctx,
		user, ipAddress, userAgent, true, []string{"backup-code"}, false)
	if err != nil {
		logger.Error("Failed to generate MFA-verified tokens for backup code: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Token generation failed", nil)
		return
	}

	// Update last login
	if err := gateway.authManager.GetAuthService().UpdateLastLogin(ctx, user.ID); err != nil {
		logger.Warning("Failed to update last login time: %v", err)
	}
	gateway.authManager.GetAuthService().LogAuthEvent(ctx, user.ID, user.Email, "mfa_login", ipAddress, userAgent, true, "Backup code MFA login successful")

	// Complete login response for frontend
	loginResponse := LoginResponse{
		Success:      true,
		Token:        accessToken,
		RefreshToken: refreshToken,
		User:         user,
		Message:      "Backup code verification successful",
	}

	setSessionCookies(w, r, accessToken, refreshToken)
	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, loginResponse)
}
