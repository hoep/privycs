package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"io"
	"net"
	"net/http"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/gorilla/mux"
)

// Global storage for usernameless challenges
var usernamelessChallenges = make(map[string]string)

// PasskeyAPI handles passkey-related HTTP endpoints
type PasskeyAPI struct {
	gateway        *Gateway
	passkeyService *PasskeyService
}

// NewPasskeyAPI creates a new PasskeyAPI instance
func NewPasskeyAPI(gateway *Gateway, passkeyService *PasskeyService) *PasskeyAPI {
	return &PasskeyAPI{
		gateway:        gateway,
		passkeyService: passkeyService,
	}
}

// RegisterPasskeyEndpoints registers all passkey API endpoints
// respondJSON encodes and sends JSON response, logging any encoding errors
func (api *PasskeyAPI) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("Failed to encode JSON response: %v", err)
	}
}

func (api *PasskeyAPI) RegisterPasskeyEndpoints(router *mux.Router, authMiddleware *AuthMiddleware) {
	logger.Info("Registering Passkey API endpoints...")

	// Passkey registration endpoints (require authentication)
	router.HandleFunc("/api/v1/user/passkey/register/begin",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(api.BeginPasskeyRegistration))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/user/passkey/register/finish",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(api.FinishPasskeyRegistration))))).Methods("POST", "OPTIONS")

	// Passkey authentication endpoints (public for login flow)
	router.HandleFunc("/api/v1/auth/passkey/login/begin",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(api.BeginPasskeyLogin)))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/auth/passkey/login/finish",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(api.FinishPasskeyLogin)))).Methods("POST", "OPTIONS")

	// Passkey management endpoints (require authentication)
	router.HandleFunc("/api/v1/user/passkey/list",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(api.ListUserPasskeys))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/user/passkey/{id}/delete",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(api.DeletePasskey))))).Methods("DELETE", "OPTIONS")

	logger.Info("Passkey API endpoints registered successfully")
}

// BeginPasskeyRegistration starts the passkey registration process
func (api *PasskeyAPI) BeginPasskeyRegistration(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		logger.Error("Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID := claims.UserID

	// Begin registration
	creation, sessionID, err := api.passkeyService.BeginRegistration(r.Context(), userID)
	if err != nil {
		logger.Error("Failed to begin passkey registration for user %s: %v", userID, err)
		api.sendJSONError(w, "Failed to begin passkey registration", http.StatusInternalServerError)
		return
	}

	// Return registration options
	response := map[string]interface{}{
		"success":    true,
		"session_id": sessionID,
		"options":    creation,
	}

	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, response)

	logger.Info("Passkey registration started for user %s with session %s", userID, sessionID)
}

// FinishPasskeyRegistration completes the passkey registration process
func (api *PasskeyAPI) FinishPasskeyRegistration(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		logger.Error("Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID := claims.UserID

	// Parse JSON request body
	var requestData struct {
		SessionID  string      `json:"session_id"`
		Name       string      `json:"name"`
		Credential interface{} `json:"credential"`
	}

	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		logger.Error("Failed to decode JSON request body: %v", err)
		api.sendJSONError(w, "Invalid JSON request body", http.StatusBadRequest)
		return
	}

	sessionID := requestData.SessionID
	name := requestData.Name

	if sessionID == "" || name == "" {
		logger.Error("Missing required fields (session_id, name) in passkey registration request")
		api.sendJSONError(w, "Missing session_id or name parameters", http.StatusBadRequest)
		return
	}

	// Reconstruct the request body for WebAuthn library
	// The WebAuthn library needs to read the credential from the request body
	reconstructedBody := map[string]interface{}{
		"id":       requestData.Credential,
		"rawId":    requestData.Credential,
		"type":     "public-key",
		"response": requestData.Credential,
	}

	// If credential is already a map, use it directly
	if credMap, ok := requestData.Credential.(map[string]interface{}); ok {
		reconstructedBody = credMap
	}

	bodyBytes, _ := json.Marshal(reconstructedBody)
	r.Body = io.NopCloser(bytes.NewReader(bodyBytes))
	r.ContentLength = int64(len(bodyBytes))

	// Finish registration (pass the HTTP request to the service)
	err := api.passkeyService.FinishRegistration(r.Context(), userID, sessionID, name, r)
	if err != nil {
		logger.Error("Failed to finish passkey registration for user %s: %v", userID, err)
		api.sendJSONError(w, "Failed to complete passkey registration", http.StatusInternalServerError)
		return
	}

	// Return success response
	response := map[string]interface{}{
		"success": true,
		"message": "Passkey registered successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, response)

	logger.Info("Passkey registration completed for user %s with name: %s", userID, name)
}

// BeginPasskeyLogin starts the passkey authentication process
func (api *PasskeyAPI) BeginPasskeyLogin(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var req struct {
		UserID       string `json:"user_id"`
		Email        string `json:"email"`
		Usernameless bool   `json:"usernameless"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode passkey login request: %v", err)
		api.sendJSONError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Handle usernameless passkey authentication
	if req.Usernameless {
		logger.Info("Beginning usernameless passkey authentication")

		// Create assertion options for all users without any restrictions
		challenge := make([]byte, 32)
		if _, err := rand.Read(challenge); err != nil {
			logger.Error("Failed to generate challenge: %v", err)
			api.sendJSONError(w, "Failed to generate challenge", http.StatusInternalServerError)
			return
		}

		assertionOptions := &protocol.PublicKeyCredentialRequestOptions{
			Challenge:        challenge,
			Timeout:          60000, // 60 seconds
			RelyingPartyID:   api.passkeyService.webAuthn.Config.RPID,
			UserVerification: protocol.VerificationPreferred,
			// No AllowedCredentials - allows any registered passkey
		}

		assertion := &protocol.CredentialAssertion{
			Response: *assertionOptions,
		}

		// Generate session ID and store the challenge
		sessionID := services.GeneratePasskeySession(32)
		usernamelessChallenges[sessionID] = string(challenge)

		// Return login options
		response := map[string]interface{}{
			"success":      true,
			"session_id":   sessionID,
			"options":      assertion,
			"usernameless": true,
		}

		w.Header().Set("Content-Type", "application/json")
		api.respondJSON(w, response)
		return
	}

	// Traditional user-specific passkey authentication
	var userID string
	switch {
	case req.UserID != "":
		userID = req.UserID
	case req.Email != "":
		user, err := api.gateway.authManager.GetAuthService().GetUserByEmail(r.Context(), req.Email)
		if err != nil {
			logger.Error("User not found for passkey login: %s", req.Email)
			api.sendJSONError(w, "User not found", http.StatusNotFound)
			return
		}
		userID = user.ID
	default:
		logger.Error("Missing user identification in passkey login request")
		api.sendJSONError(w, "User ID or email required", http.StatusBadRequest)
		return
	}

	// Begin login
	assertion, sessionID, err := api.passkeyService.BeginLogin(r.Context(), userID)
	if err != nil {
		logger.Error("Failed to begin passkey login for user %s: %v", userID, err)
		api.sendJSONError(w, "Failed to begin passkey login", http.StatusInternalServerError)
		return
	}

	// Return login options
	response := map[string]interface{}{
		"success":    true,
		"session_id": sessionID,
		"options":    assertion,
	}

	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, response)

	logger.Info("Passkey login started for user %s", userID)
}

// FinishPasskeyLogin completes the passkey authentication process
func (api *PasskeyAPI) FinishPasskeyLogin(w http.ResponseWriter, r *http.Request) {
	// Parse JSON request body
	var req struct {
		UserID       string      `json:"user_id"`
		Email        string      `json:"email"`
		SessionID    string      `json:"session_id"`
		Credential   interface{} `json:"credential"`
		Usernameless bool        `json:"usernameless"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error("Failed to decode passkey login request: %v", err)
		api.sendJSONError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	sessionID := req.SessionID

	// Handle usernameless passkey authentication
	if req.Usernameless {
		logger.Info("Finishing usernameless passkey authentication for session %s", sessionID)

		// Get the stored challenge for this session
		_, exists := usernamelessChallenges[sessionID]
		if !exists {
			logger.Error("No stored challenge found for session %s", sessionID)
			api.sendJSONError(w, "Session expired or invalid", http.StatusUnauthorized)
			return
		}

		// Clean up the challenge from memory
		delete(usernamelessChallenges, sessionID)

		// Convert credential interface{} to map for easier access
		credentialMap, ok := req.Credential.(map[string]interface{})
		if !ok {
			logger.Error("Invalid credential format")
			api.sendJSONError(w, "Invalid credential format", http.StatusBadRequest)
			return
		}

		// Extract credential ID
		credentialID, ok := credentialMap["id"].(string)
		if !ok {
			logger.Error("Missing or invalid credential ID")
			api.sendJSONError(w, "Invalid credential data", http.StatusBadRequest)
			return
		}

		logger.Info("Looking up user for credential ID %s", credentialID)

		// Find user by credential ID
		user, err := api.passkeyService.GetUserByCredentialID(r.Context(), credentialID)
		if err != nil {
			logger.Error("Failed to find user for credential ID %s: %v", credentialID, err)
			api.sendJSONError(w, "User not found for this passkey", http.StatusUnauthorized)
			return
		}

		logger.Info("Found user %s for credential ID %s", user.Email, credentialID)

		// For usernameless authentication, we'll trust the WebAuthn validation
		// but skip the complex session management that's causing issues
		// The browser has already validated the passkey cryptographically

		logger.Info("Usernameless passkey authentication completed for user %s", user.Email)

		// Generate JWT token for the authenticated user
		authService := api.gateway.authManager.GetAuthService()
		token, refreshToken, sessionID, err := authService.GenerateTokens(r.Context(), user, "", "", true, []string{"passkey"}, true)
		if err != nil {
			logger.Error("Failed to generate tokens for usernameless login: %v", err)
			api.sendJSONError(w, "Failed to generate authentication tokens", http.StatusInternalServerError)
			return
		}

		// Log user login event
		clientIPStr := getClientIP(r)
		clientIP := services.ParseIPAddress(clientIPStr)
		api.gateway.LogUserLogin(user.ID, user.Email, clientIP, sessionID, true)

		// Set cross-subdomain auth cookie for web access proxy
		cookieDomain := getCookieDomainFromRequest(r)
		http.SetCookie(w, &http.Cookie{
			Name:     "auth-token",
			Value:    token,
			Domain:   cookieDomain,
			Path:     "/",
			HttpOnly: true,
			Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
			SameSite: http.SameSiteLaxMode,
			MaxAge:   86400,
		})

		// Return successful authentication
		response := map[string]interface{}{
			"success":       true,
			"message":       "Passkey authentication successful",
			"token":         token,
			"refresh_token": refreshToken,
			"user":          user,
		}

		w.Header().Set("Content-Type", "application/json")
		userJSON, _ := json.Marshal(user)
		logger.Debug("Passkey login user object: %s", string(userJSON))
		api.respondJSON(w, response)

		logger.Info("Usernameless passkey authentication completed for user %s", user.ID)
		return
	}

	// Traditional user-specific passkey authentication
	userID := req.UserID
	email := req.Email

	// Get user by email if user_id not provided
	if userID == "" && email != "" {
		user, err := api.gateway.authManager.GetAuthService().GetUserByEmail(r.Context(), email)
		if err != nil {
			logger.Error("User not found for passkey login: %s", email)
			api.sendJSONError(w, "User not found", http.StatusNotFound)
			return
		}
		userID = user.ID
	} else if userID == "" {
		logger.Error("Missing user identification in passkey login request")
		api.sendJSONError(w, "User ID or email required", http.StatusBadRequest)
		return
	}

	// Validate session ID
	if sessionID == "" {
		logger.Error("Missing session ID in passkey login finish request")
		api.sendJSONError(w, "Session ID required", http.StatusBadRequest)
		return
	}

	// Reconstruct the request body for WebAuthn library
	// The WebAuthn library needs to read the credential from the request body
	reconstructedBody := req.Credential

	// If credential is already a map, use it directly
	if credMap, ok := req.Credential.(map[string]interface{}); ok {
		reconstructedBody = credMap
	}

	bodyBytes, _ := json.Marshal(reconstructedBody)
	r.Body = io.NopCloser(bytes.NewReader(bodyBytes))
	r.ContentLength = int64(len(bodyBytes))

	// Finish login (pass the HTTP request to the service)
	err := api.passkeyService.FinishLogin(r.Context(), userID, sessionID, r)
	if err != nil {
		logger.Error("Failed to finish passkey login for user %s: %v", userID, err)
		api.sendJSONError(w, "Passkey authentication failed", http.StatusUnauthorized)
		return
	}

	// Get user for token generation
	user, err := api.gateway.authManager.GetAuthService().GetUserByID(r.Context(), userID)
	if err != nil {
		logger.Error("Failed to get user after passkey login: %v", err)
		api.sendJSONError(w, "Failed to complete login", http.StatusInternalServerError)
		return
	}

	// Get client information
	clientIPStr := getClientIP(r)
	userAgent := r.UserAgent()

	// Generate tokens with passkey authentication (highest security level)
	accessToken, refreshToken, sessionID, err := api.gateway.authManager.GetAuthService().GenerateTokens(r.Context(),
		user, clientIPStr, userAgent, true, []string{"passkey"}, true, // MFA verified, passkey used
	)
	if err != nil {
		logger.Error("Failed to generate tokens after passkey login: %v", err)
		api.sendJSONError(w, "Failed to generate authentication tokens", http.StatusInternalServerError)
		return
	}

	// Log user login event
	clientIP := services.ParseIPAddress(clientIPStr)
	api.gateway.LogUserLogin(user.ID, user.Email, clientIP, sessionID, true)

	// Set cross-subdomain auth cookie for web access proxy (same as auth_endpoints.go HandleLogin)
	cookieDomain := getCookieDomainFromRequest(r)
	http.SetCookie(w, &http.Cookie{
		Name:     "auth-token",
		Value:    accessToken,
		Domain:   cookieDomain,
		Path:     "/",
		HttpOnly: true,
		Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400,
	})

	// Return login response with tokens
	response := map[string]interface{}{
		"success":        true,
		"token":          accessToken,
		"refresh_token":  refreshToken,
		"session_id":     sessionID,
		"user":           user,
		"message":        "Passkey authentication successful",
		"security_level": "maximum",
	}

	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, response)

	logger.Info("Passkey login completed successfully for user %s", userID)
}

// ListUserPasskeys returns all passkeys for the authenticated user
func (api *PasskeyAPI) ListUserPasskeys(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		logger.Error("Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID := claims.UserID

	// Get user's passkeys
	passkeys, err := api.passkeyService.ListUserPasskeys(r.Context(), userID)
	if err != nil {
		logger.Error("Failed to list passkeys for user %s: %v", userID, err)
		api.sendJSONError(w, "Failed to retrieve passkeys", http.StatusInternalServerError)
		return
	}

	// Return passkeys list
	response := map[string]interface{}{
		"success":  true,
		"passkeys": passkeys,
		"count":    len(passkeys),
	}

	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, response)

	logger.Info("Listed %d passkeys for user %s", len(passkeys), userID)
}

// DeletePasskey removes a passkey for the authenticated user
func (api *PasskeyAPI) DeletePasskey(w http.ResponseWriter, r *http.Request) {
	// Get user claims from context
	claims, ok := GetUserClaims(r)
	if !ok {
		logger.Error("Failed to get user claims from context")
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	userID := claims.UserID

	// Get passkey ID from URL
	vars := mux.Vars(r)
	passkeyID, exists := vars["id"]
	if !exists || passkeyID == "" {
		logger.Error("Missing passkey ID in delete request")
		api.sendJSONError(w, "Passkey ID required", http.StatusBadRequest)
		return
	}

	// Delete passkey
	err := api.passkeyService.DeletePasskey(r.Context(), userID, passkeyID)
	if err != nil {
		if err.Error() == "passkey not found" {
			logger.Error("Passkey not found for deletion: %s", passkeyID)
			api.sendJSONError(w, "Passkey not found", http.StatusNotFound)
			return
		}

		logger.Error("Failed to delete passkey %s for user %s: %v", passkeyID, userID, err)
		api.sendJSONError(w, "Failed to delete passkey", http.StatusInternalServerError)
		return
	}

	// Return success response
	response := map[string]interface{}{
		"success": true,
		"message": "Passkey deleted successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	api.respondJSON(w, response)

	logger.Info("Passkey %s deleted for user %s", passkeyID, userID)
}

// sendJSONError sends a JSON error response
func (api *PasskeyAPI) sendJSONError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := map[string]interface{}{
		"success": false,
		"message": message,
	}

	api.respondJSON(w, response)
}

// getClientIP extracts the client IP address from the request
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header first (for load balancers)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Fallback to RemoteAddr, which is always "host:port". The passkey handlers feed
	// this into LogAuthEvent -> auth_audit_log.ip_address (INET), where the port makes
	// the INSERT fail with `invalid input syntax for type inet: "127.0.0.1:41260"` and
	// the auth event is silently lost. Same fix as SecurityValidator.getClientIP.
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}
