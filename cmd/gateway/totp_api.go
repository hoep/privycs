package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
)

// TOTPApi handles TOTP API endpoints
type TOTPApi struct {
	totpService *TOTPService
	getDB       func() *sql.DB
	gateway     interface{} // Gateway reference for middleware access
}

// NewTOTPApi creates a new TOTP API handler
func NewTOTPApi(getDB func() *sql.DB, gateway interface{}) *TOTPApi {
	return &TOTPApi{
		totpService: NewTOTPService(getDB),
		getDB:       getDB,
		gateway:     gateway,
	}
}

// TOTP API Request/Response structures
type TOTPSetupRequest struct {
	Email string `json:"email"`
}

type TOTPSetupResponse struct {
	Success     bool     `json:"success"`
	QRCodeURL   string   `json:"qr_code_url"`
	ManualKey   string   `json:"manual_entry_key"`
	BackupCodes []string `json:"backup_codes"`
	Message     string   `json:"message,omitempty"`
}

type TOTPVerifyRequest struct {
	Code string `json:"code"`
}

type TOTPChallengeRequest struct {
	Code string `json:"code"`
}

type TOTPResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Token   string `json:"token,omitempty"`
}

type TOTPStatusResponse struct {
	Success        bool `json:"success"`
	TOTPEnabled    bool `json:"totp_enabled"`
	MFAEnabled     bool `json:"mfa_enabled"`
	HasBackupCodes bool `json:"has_backup_codes"`
}

type BackupCodesResponse struct {
	Success     bool     `json:"success"`
	BackupCodes []string `json:"backup_codes"`
	Message     string   `json:"message,omitempty"`
}

// RegisterTOTPRoutes registers all TOTP-related routes
// respondJSON encodes and sends JSON response, logging any encoding errors
func (api *TOTPApi) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("ERROR: Failed to encode JSON response: %v", err)
	}
}

func (api *TOTPApi) RegisterTOTPRoutes(router *mux.Router) {
	// Get authentication middleware from gateway
	// Note: This will need to be adapted to your existing auth middleware
	authMiddleware := api.getAuthMiddleware()

	// TOTP Setup Routes (require authentication)
	router.HandleFunc("/api/v1/user/mfa/totp/setup",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.SetupTOTP))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/user/mfa/totp/verify",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.VerifyTOTP))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/user/mfa/totp/disable",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.DisableTOTP))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/user/mfa/totp/status",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.GetTOTPStatus))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/user/mfa/backup-codes",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.GetBackupCodes))))).Methods("GET", "OPTIONS")

	// TOTP Challenge Routes (public during login flow but parse intermediate tokens)
	router.HandleFunc("/api/v1/auth/mfa/totp",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.OptionalAuthentication(api.TOTPChallenge))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/auth/mfa/backup-code",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.OptionalAuthentication(api.BackupCodeChallenge))))).Methods("POST", "OPTIONS")
}

// SetupTOTP initializes TOTP for a user
func (api *TOTPApi) SetupTOTP(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := api.getUserClaims(r)
	if !ok {
		log.Printf("ERROR: Failed to get user claims from context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userID := claims.UserID

	// Parse request
	var req TOTPSetupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("ERROR: Failed to decode TOTP setup request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Use email from claims if not provided
	if req.Email == "" {
		req.Email = claims.Email
	}

	// Generate TOTP secret
	totpSecret, err := api.totpService.GenerateTOTPSecret(userID, req.Email)
	if err != nil {
		log.Printf("ERROR: Failed to generate TOTP secret for user %s: %v", userID, err)
		http.Error(w, "Failed to generate TOTP secret", http.StatusInternalServerError)
		return
	}

	log.Printf("TOTP secret generated for user %s", userID)

	// Return setup information
	response := TOTPSetupResponse{
		Success:     true,
		QRCodeURL:   totpSecret.QRCodeURL,
		ManualKey:   totpSecret.ManualKey,
		BackupCodes: totpSecret.BackupCodes,
		Message:     "TOTP secret generated. Scan QR code with your authenticator app.",
	}

	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, response)
}

// VerifyTOTP verifies the initial TOTP setup
func (api *TOTPApi) VerifyTOTP(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := api.getUserClaims(r)
	if !ok {
		log.Printf("ERROR: Failed to get user claims from context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userID := claims.UserID

	// Parse request
	var req TOTPVerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("ERROR: Failed to decode TOTP verify request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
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

	// Verify TOTP code
	valid, err := api.totpService.VerifyTOTPSetup(userID, req.Code)
	if err != nil {
		log.Printf("ERROR: Failed to verify TOTP setup for user %s: %v", userID, err)
		http.Error(w, "Failed to verify TOTP", http.StatusInternalServerError)
		return
	}

	if valid {
		log.Printf("TOTP setup verified successfully for user %s", userID)
		response := TOTPResponse{
			Success: true,
			Message: "TOTP setup verified successfully. Two-factor authentication is now enabled.",
		}
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, response)
	} else {
		log.Printf("Invalid TOTP code provided by user %s during setup", userID)
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, TOTPResponse{
			Success: false,
			Message: "Invalid TOTP code. Please check your authenticator app and try again.",
		})
	}
}

// DisableTOTP disables TOTP for a user
func (api *TOTPApi) DisableTOTP(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := api.getUserClaims(r)
	if !ok {
		log.Printf("ERROR: Failed to get user claims from context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userID := claims.UserID

	// Disable TOTP
	err := api.totpService.DisableTOTP(userID)
	if err != nil {
		log.Printf("ERROR: Failed to disable TOTP for user %s: %v", userID, err)
		http.Error(w, "Failed to disable TOTP", http.StatusInternalServerError)
		return
	}

	log.Printf("TOTP disabled successfully for user %s", userID)

	response := TOTPResponse{
		Success: true,
		Message: "TOTP has been disabled successfully.",
	}

	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, response)
}

// GetTOTPStatus returns the current TOTP status
func (api *TOTPApi) GetTOTPStatus(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := api.getUserClaims(r)
	if !ok {
		log.Printf("ERROR: Failed to get user claims from context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userID := claims.UserID

	// Get TOTP status
	totpEnabled, mfaEnabled, err := api.totpService.GetTOTPStatus(userID)
	if err != nil {
		log.Printf("ERROR: Failed to get TOTP status for user %s: %v", userID, err)
		http.Error(w, "Failed to get TOTP status", http.StatusInternalServerError)
		return
	}

	// Check if user has backup codes
	backupCodes, err := api.totpService.getBackupCodes(userID)
	hasBackupCodes := err == nil && len(backupCodes) > 0

	response := TOTPStatusResponse{
		Success:        true,
		TOTPEnabled:    totpEnabled,
		MFAEnabled:     mfaEnabled,
		HasBackupCodes: hasBackupCodes,
	}

	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, response)
}

// GetBackupCodes returns the user's backup codes
func (api *TOTPApi) GetBackupCodes(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := api.getUserClaims(r)
	if !ok {
		log.Printf("ERROR: Failed to get user claims from context")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userID := claims.UserID

	// Get backup codes
	backupCodes, err := api.totpService.getBackupCodes(userID)
	if err != nil {
		log.Printf("ERROR: Failed to get backup codes for user %s: %v", userID, err)
		http.Error(w, "Failed to get backup codes", http.StatusInternalServerError)
		return
	}

	response := BackupCodesResponse{
		Success:     true,
		BackupCodes: backupCodes,
		Message:     "Save these backup codes in a secure location. Each code can only be used once.",
	}

	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, response)
}

// TOTPChallenge handles TOTP challenge during login
func (api *TOTPApi) TOTPChallenge(w http.ResponseWriter, r *http.Request) {
	// Parse TOTP challenge request
	var req TOTPChallengeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("ERROR: Failed to decode TOTP challenge request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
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
		log.Printf("ERROR: Missing or invalid Authorization header in TOTP challenge")
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	if token == "" {
		log.Printf("ERROR: Empty Bearer token in TOTP challenge")
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	// Get gateway instance for token validation
	gateway, ok := api.gateway.(*Gateway)
	if !ok {
		log.Printf("ERROR: Failed to get gateway instance for token validation")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Validate JWT token
	claims, err := gateway.ValidateAuthToken(token)
	if err != nil {
		log.Printf("ERROR: JWT token validation failed in TOTP challenge: %v", err)
		http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
		return
	}

	log.Printf("INFO: TOTP challenge token validated successfully for user %s", claims.UserID)

	// Validate TOTP code
	valid, err := api.totpService.ValidateTOTPCode(claims.UserID, req.Code)
	if err != nil {
		log.Printf("ERROR: TOTP validation failed for user %s: %v", claims.UserID, err)
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, TOTPResponse{
			Success: false,
			Message: "TOTP validation failed",
		})
		return
	}

	if !valid {
		log.Printf("Invalid TOTP code provided by user %s during login challenge", claims.UserID)
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, TOTPResponse{
			Success: false,
			Message: "Invalid TOTP code",
		})
		return
	}

	// TOTP code is valid - generate new MFA-verified token
	log.Printf("TOTP challenge successful for user %s", claims.UserID)

	// Get user from database for complete auth response
	user, err := gateway.authManager.GetAuthService().GetUserByID(claims.UserID)
	if err != nil {
		log.Printf("ERROR: Failed to get user for MFA completion: %v", err)
		http.Error(w, "User not found", http.StatusUnauthorized)
		return
	}

	// Generate full MFA-verified tokens
	ipAddress := r.RemoteAddr
	userAgent := r.Header.Get("User-Agent")
	accessToken, refreshToken, _, err := gateway.authManager.GetAuthService().GenerateTokens(
		user, ipAddress, userAgent, true, []string{"totp"}, false)
	if err != nil {
		log.Printf("ERROR: Failed to generate MFA-verified tokens: %v", err)
		http.Error(w, "Token generation failed", http.StatusInternalServerError)
		return
	}

	// Update last login
	if err := gateway.authManager.GetAuthService().UpdateLastLogin(user.ID); err != nil {
		log.Printf("Warning: Failed to update last login time: %v", err)
	}
	gateway.authManager.GetAuthService().LogAuthEvent(user.ID, user.Email, "mfa_login", ipAddress, userAgent, true, "TOTP MFA login successful")

	// Complete login response for frontend
	loginResponse := LoginResponse{
		Success:      true,
		Token:        accessToken,
		RefreshToken: refreshToken,
		User:         user,
		Message:      "TOTP verification successful",
	}

	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, loginResponse)
}

// BackupCodeChallenge handles backup code challenge during login
func (api *TOTPApi) BackupCodeChallenge(w http.ResponseWriter, r *http.Request) {
	// Parse backup code challenge request
	var req TOTPChallengeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("ERROR: Failed to decode backup code challenge request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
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
		log.Printf("ERROR: Missing or invalid Authorization header in backup code challenge")
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	if token == "" {
		log.Printf("ERROR: Empty Bearer token in backup code challenge")
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	// Get gateway instance for token validation
	gateway, ok := api.gateway.(*Gateway)
	if !ok {
		log.Printf("ERROR: Failed to get gateway instance for backup code token validation")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Validate JWT token
	claims, err := gateway.ValidateAuthToken(token)
	if err != nil {
		log.Printf("ERROR: JWT token validation failed in backup code challenge: %v", err)
		http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
		return
	}

	log.Printf("INFO: Backup code challenge token validated successfully for user %s", claims.UserID)

	// Validate backup code
	valid, err := api.totpService.ValidateBackupCode(claims.UserID, req.Code)
	if err != nil {
		log.Printf("ERROR: Backup code validation failed for user %s: %v", claims.UserID, err)
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, TOTPResponse{
			Success: false,
			Message: "Backup code validation failed",
		})
		return
	}

	if !valid {
		log.Printf("Invalid backup code provided by user %s during login challenge", claims.UserID)
		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, TOTPResponse{
			Success: false,
			Message: "Invalid backup code",
		})
		return
	}

	// Backup code is valid - generate new MFA-verified token
	log.Printf("Backup code challenge successful for user %s", claims.UserID)

	// Get user from database for complete auth response
	user, err := gateway.authManager.GetAuthService().GetUserByID(claims.UserID)
	if err != nil {
		log.Printf("ERROR: Failed to get user for backup code MFA completion: %v", err)
		http.Error(w, "User not found", http.StatusUnauthorized)
		return
	}

	// Generate full MFA-verified tokens
	ipAddress := r.RemoteAddr
	userAgent := r.Header.Get("User-Agent")
	accessToken, refreshToken, _, err := gateway.authManager.GetAuthService().GenerateTokens(
		user, ipAddress, userAgent, true, []string{"backup-code"}, false)
	if err != nil {
		log.Printf("ERROR: Failed to generate MFA-verified tokens for backup code: %v", err)
		http.Error(w, "Token generation failed", http.StatusInternalServerError)
		return
	}

	// Update last login
	if err := gateway.authManager.GetAuthService().UpdateLastLogin(user.ID); err != nil {
		log.Printf("Warning: Failed to update last login time: %v", err)
	}
	gateway.authManager.GetAuthService().LogAuthEvent(user.ID, user.Email, "mfa_login", ipAddress, userAgent, true, "Backup code MFA login successful")

	// Complete login response for frontend
	loginResponse := LoginResponse{
		Success:      true,
		Token:        accessToken,
		RefreshToken: refreshToken,
		User:         user,
		Message:      "Backup code verification successful",
	}

	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, loginResponse)
}

// Helper methods for middleware and user claims access
// Adapted to work with existing Gateway authentication infrastructure

func (api *TOTPApi) getAuthMiddleware() *AuthMiddleware {
	// Cast the gateway interface to the actual Gateway type
	if gateway, ok := api.gateway.(*Gateway); ok {
		// Create AuthMiddleware instance using the gateway
		return NewAuthMiddleware(gateway)
	}
	return nil
}

// JWTClaims is already defined in auth_service.go - using gateway's version
// No need to redefine UserClaims - using JWTClaims from main package

func (api *TOTPApi) getUserClaims(r *http.Request) (*JWTClaims, bool) {
	// Use the existing GetUserClaims helper function from auth_middleware.go
	return GetUserClaims(r)
}
