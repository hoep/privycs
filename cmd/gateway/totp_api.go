package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// TOTPApi handles TOTP API endpoints
type TOTPApi struct {
	totpService *TOTPService
	getDB       func() *sql.DB
	gateway     interface{} // Gateway reference for middleware access
	wrongCodes  secondFactorLimiter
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
		logger.Error("Failed to encode JSON response: %v", err)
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
					authMiddleware.RequireUserOrAdmin(api.SetupTOTP))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/user/mfa/totp/verify",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(api.VerifyTOTP))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/user/mfa/totp/disable",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(api.DisableTOTP))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/user/mfa/totp/status",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(api.GetTOTPStatus))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/user/mfa/backup-codes",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(api.GetBackupCodes))))).Methods("GET", "OPTIONS")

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
		logger.Error("Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID := claims.UserID

	// Parse request
	var req TOTPSetupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode TOTP setup request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Use email from claims if not provided
	if req.Email == "" {
		req.Email = claims.Email
	}

	// A new secret replaces the one in use before it is confirmed: a setup
	// that was started again and cancelled locked the user out.
	enabled, _, err := repository.NewUserSQL(api.totpService.getDB()).GetTOTPStatus(r.Context(), userID)
	if err != nil {
		logger.Error("Failed to read TOTP status of user %s: %v", userID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to read the two-factor status", nil)
		return
	}
	if enabled {
		respondWithError(w, http.StatusConflict, "An authenticator app is already set up. Disable it first to set up a new one.", nil)
		return
	}

	// Generate TOTP secret
	totpSecret, err := api.totpService.GenerateTOTPSecret(r.Context(), userID, req.Email)
	if err != nil {
		logger.Error("Failed to generate TOTP secret for user %s: %v", userID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate TOTP secret", nil)
		return
	}

	logger.Info("TOTP secret generated for user %s", userID)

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

// sendTOTPResponse sends a TOTP response as JSON
func (api *TOTPApi) sendTOTPResponse(w http.ResponseWriter, success bool, message string) {
	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, TOTPResponse{
		Success: success,
		Message: message,
	})
}

// VerifyTOTP verifies the initial TOTP setup
func (api *TOTPApi) VerifyTOTP(w http.ResponseWriter, r *http.Request) {
	claims, ok := api.getUserClaims(r)
	if !ok {
		logger.Error("Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	var req TOTPVerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode TOTP verify request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.Code == "" {
		api.sendTOTPResponse(w, false, "TOTP code is required")
		return
	}

	valid, err := api.totpService.VerifyTOTPSetup(r.Context(), claims.UserID, req.Code)
	if err != nil {
		logger.Error("Failed to verify TOTP setup for user %s: %v", claims.UserID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to verify TOTP", nil)
		return
	}

	if valid {
		logger.Info("TOTP setup verified successfully for user %s", claims.UserID)
		api.logSecondFactorChange(r, claims, "mfa_enabled")
		api.sendTOTPResponse(w, true, "TOTP setup verified successfully. Two-factor authentication is now enabled.")
	} else {
		logger.Info("Invalid TOTP code provided by user %s during setup", claims.UserID)
		api.sendTOTPResponse(w, false, "Invalid TOTP code. Please check your authenticator app and try again.")
	}
}

// logSecondFactorChange records that the user switched the second factor on or
// off; the owner of the account is notified of it.
func (api *TOTPApi) logSecondFactorChange(r *http.Request, claims *JWTClaims, action string) {
	g, ok := api.gateway.(*Gateway)
	if !ok || g == nil || g.authManager == nil || g.authManager.GetAuthService() == nil {
		return
	}
	g.authManager.GetAuthService().LogAuthEvent(r.Context(), claims.UserID, claims.Email, action, getClientIP(r), r.UserAgent(), true, "")
}

// DisableTOTP disables TOTP for a user
func (api *TOTPApi) DisableTOTP(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := api.getUserClaims(r)
	if !ok {
		logger.Error("Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID := claims.UserID

	var req struct {
		CurrentPassword string `json:"current_password"`
		Code            string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if err := api.confirmOwner(r.Context(), userID, req.CurrentPassword, req.Code); err != nil {
		var input *profileInputError
		if errors.As(err, &input) {
			respondWithError(w, http.StatusBadRequest, input.message, nil)
			return
		}
		logger.Error("Failed to disable TOTP for user %s: %v", userID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to disable TOTP", nil)
		return
	}

	// Disable TOTP
	err := api.totpService.DisableTOTP(r.Context(), userID)
	if err != nil {
		logger.Error("Failed to disable TOTP for user %s: %v", userID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to disable TOTP", nil)
		return
	}

	logger.Info("TOTP disabled successfully for user %s", userID)
	api.logSecondFactorChange(r, claims, "mfa_disabled")

	response := TOTPResponse{
		Success: true,
		Message: "TOTP has been disabled successfully.",
	}

	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, response)
}

// confirmOwner asks for proof before the second factor is switched off: the
// password, or a current code where a directory or single sign-on service holds
// the password.
func (api *TOTPApi) confirmOwner(ctx context.Context, userID, password, code string) error {
	var external bool
	var hash string
	if err := api.getDB().QueryRowContext(ctx, `
		SELECT COALESCE(u.ldap_source, false)
		       OR EXISTS (SELECT 1 FROM user_oauth_accounts o WHERE o.user_id = u.id),
		       COALESCE(u.password_hash, '')
		FROM users u WHERE u.id = $1`, userID).Scan(&external, &hash); err != nil {
		return err
	}
	if !external {
		return checkOwnPassword(userID, hash, password)
	}
	if ownerChecks.blocked(userID, time.Now()) {
		return &profileInputError{message: "Too many wrong codes. Try again in 15 minutes."}
	}
	if code == "" {
		return &profileInputError{message: "Please enter a code from your authenticator app"}
	}
	valid, err := api.totpService.ValidateTOTPCode(ctx, userID, code)
	if err != nil {
		return err
	}
	if !valid {
		ownerChecks.failed(userID, time.Now())
		return &profileInputError{message: "Invalid TOTP code"}
	}
	ownerChecks.clear(userID)
	return nil
}

// GetTOTPStatus returns the current TOTP status
func (api *TOTPApi) GetTOTPStatus(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := api.getUserClaims(r)
	if !ok {
		logger.Error("Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID := claims.UserID

	// Get TOTP status
	totpEnabled, mfaEnabled, err := api.totpService.GetTOTPStatus(r.Context(), userID)
	if err != nil {
		logger.Error("Failed to get TOTP status for user %s: %v", userID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get TOTP status", nil)
		return
	}

	// Check if user has backup codes
	backupCodes, err := api.totpService.getBackupCodes(r.Context(), userID)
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
		logger.Error("Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID := claims.UserID

	// Get backup codes
	backupCodes, err := api.totpService.getBackupCodes(r.Context(), userID)
	if err != nil {
		logger.Error("Failed to get backup codes for user %s: %v", userID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get backup codes", nil)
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
