package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/gorilla/mux"
)

// AuthEndpoints handles authentication API endpoints
type AuthEndpoints struct {
	gateway *Gateway
}

// NewAuthEndpoints creates a new auth endpoints handler
func NewAuthEndpoints(gateway *Gateway) *AuthEndpoints {
	return &AuthEndpoints{
		gateway: gateway,
	}
}

// HandleLogin processes user login requests
func (ae *AuthEndpoints) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		ae.sendMethodNotAllowed(w)
		return
	}

	var loginReq LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&loginReq); err != nil {
		log.Printf("Login JSON decode error: %v", err)
		ae.sendBadRequest(w, "Invalid JSON format")
		return
	}

	// Validate input
	if loginReq.Email == "" || loginReq.Password == "" {
		ae.sendBadRequest(w, "Email and password are required")
		return
	}

	// Get client IP and User Agent for audit logging
	clientIP := ae.getClientIP(r)
	userAgent := r.UserAgent()

	// Attempt login
	loginResp, err := ae.gateway.AuthLogin(loginReq, clientIP, userAgent)
	if err != nil {
		log.Printf("Login error for %s: %v", loginReq.Email, err)
		ae.sendUnauthorized(w, "Authentication failed")
		return
	}

	// Return login response
	w.Header().Set("Content-Type", "application/json")
	if loginResp.Success {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusUnauthorized)
	}
	json.NewEncoder(w).Encode(loginResp)
}

// HandleLogout processes user logout requests
func (ae *AuthEndpoints) HandleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		ae.sendMethodNotAllowed(w)
		return
	}

	// Get user claims from context (requires authentication middleware)
	claims, ok := GetUserClaims(r)
	if !ok {
		ae.sendUnauthorized(w, "Invalid session")
		return
	}

	// Get session ID from token claims
	sessionID := claims.SessionID
	if sessionID == "" {
		ae.sendBadRequest(w, "Invalid session token")
		return
	}

	// Get client IP and User Agent for audit logging
	clientIP := ae.getClientIP(r)
	userAgent := r.UserAgent()

	// Perform logout
	err := ae.gateway.AuthLogout(sessionID, claims.UserID, claims.Email, clientIP, userAgent)
	if err != nil {
		log.Printf("Logout error for user %s: %v", claims.Email, err)
		ae.sendInternalError(w, "Logout failed")
		return
	}

	// Return success response
	response := map[string]interface{}{
		"success": true,
		"message": "Logged out successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// HandleRefreshToken processes token refresh requests
func (ae *AuthEndpoints) HandleRefreshToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		ae.sendMethodNotAllowed(w)
		return
	}

	var refreshReq struct {
		RefreshToken string `json:"refresh_token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&refreshReq); err != nil {
		ae.sendBadRequest(w, "Invalid JSON format")
		return
	}

	if refreshReq.RefreshToken == "" {
		ae.sendBadRequest(w, "Refresh token is required")
		return
	}

	// Get client IP and User Agent for audit logging
	clientIP := ae.getClientIP(r)
	userAgent := r.UserAgent()

	// Refresh token
	loginResp, err := ae.gateway.AuthRefreshToken(refreshReq.RefreshToken, clientIP, userAgent)
	if err != nil {
		log.Printf("Token refresh error: %v", err)
		ae.sendUnauthorized(w, "Invalid refresh token")
		return
	}

	// Return refresh response
	w.Header().Set("Content-Type", "application/json")
	if loginResp.Success {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusUnauthorized)
	}
	json.NewEncoder(w).Encode(loginResp)
}

// HandleChangePassword processes password change requests
func (ae *AuthEndpoints) HandleChangePassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		ae.sendMethodNotAllowed(w)
		return
	}

	// Get user claims from context (requires authentication middleware)
	claims, ok := GetUserClaims(r)
	if !ok {
		ae.sendUnauthorized(w, "Authentication required")
		return
	}

	var changeReq PasswordChangeRequest
	if err := json.NewDecoder(r.Body).Decode(&changeReq); err != nil {
		ae.sendBadRequest(w, "Invalid JSON format")
		return
	}

	// Validate input
	if changeReq.CurrentPassword == "" || changeReq.NewPassword == "" {
		ae.sendBadRequest(w, "Current password and new password are required")
		return
	}

	// Get client IP and User Agent for audit logging
	clientIP := ae.getClientIP(r)
	userAgent := r.UserAgent()

	// Change password
	err := ae.gateway.AuthChangePassword(claims.UserID, changeReq, clientIP, userAgent)
	if err != nil {
		log.Printf("Password change error for user %s: %v", claims.Email, err)
		ae.sendBadRequest(w, "Password change failed: "+err.Error())
		return
	}

	// Return success response
	response := map[string]interface{}{
		"success": true,
		"message": "Password changed successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// HandleUserProfile returns current user profile information
func (ae *AuthEndpoints) HandleUserProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		ae.sendMethodNotAllowed(w)
		return
	}

	// Get user claims from context (requires authentication middleware)
	claims, ok := GetUserClaims(r)
	if !ok {
		ae.sendUnauthorized(w, "Authentication required")
		return
	}

	// Get user details from auth service
	authService := ae.gateway.GetAuthService()
	if authService == nil {
		ae.sendInternalError(w, "Authentication service unavailable")
		return
	}

	user, err := authService.GetUserByID(claims.UserID)
	if err != nil {
		ae.sendInternalError(w, "Failed to retrieve user profile")
		return
	}

	// Return user profile (excluding sensitive data)
	profile := map[string]interface{}{
		"id":              user.ID,
		"email":           user.Email,
		"first_name":      user.FirstName,
		"last_name":       user.LastName,
		"avatar":          user.Avatar,
		"role":            user.Role,
		"is_active":       user.IsActive,
		"mfa_enabled":     user.MFAEnabled,
		"totp_enabled":    user.TOTPEnabled,
		"passkey_enabled": user.PasskeyEnabled,
		"created_at":      user.CreatedAt,
		"updated_at":      user.UpdatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    profile,
	})
}

// HandleAuthStatus checks authentication status and returns user info
func (ae *AuthEndpoints) HandleAuthStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		ae.sendMethodNotAllowed(w)
		return
	}

	// Check if user is authenticated (optional authentication)
	claims, authenticated := GetUserClaims(r)

	response := map[string]interface{}{
		"authenticated": authenticated,
	}

	if authenticated {
		response["user"] = map[string]interface{}{
			"id":             claims.UserID,
			"email":          claims.Email,
			"role":           claims.Role,
			"mfa_verified":   claims.MFAVerified,
			"mfa_methods":    claims.MFAMethods,
			"security_level": claims.SecurityLevel,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// HandleCreateAdminSession creates emergency admin session (development only)
func (ae *AuthEndpoints) HandleCreateAdminSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		ae.sendMethodNotAllowed(w)
		return
	}

	// Only allow in development mode
	if ae.gateway.config.LogLevel != "debug" {
		ae.sendForbidden(w, "Admin session creation only available in debug mode")
		return
	}

	// Create admin session
	loginResp, err := ae.gateway.CreateAdminSession()
	if err != nil {
		log.Printf("Admin session creation failed: %v", err)
		ae.sendInternalError(w, "Failed to create admin session")
		return
	}

	// Return session response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(loginResp)
}

// HandleMe returns current authenticated user info for OAuth cookie detection
func (ae *AuthEndpoints) HandleMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		ae.sendMethodNotAllowed(w)
		return
	}

	// Check if user is authenticated via JWT cookie
	claims, authenticated := GetUserClaims(r)
	if !authenticated {
		ae.sendUnauthorized(w, "Authentication required")
		return
	}

	// Get user details from auth service
	authService := ae.gateway.GetAuthService()
	if authService == nil {
		ae.sendInternalError(w, "Authentication service unavailable")
		return
	}

	user, err := authService.GetUserByID(claims.UserID)
	if err != nil {
		log.Printf("Failed to get user %s for /me endpoint: %v", claims.UserID, err)
		ae.sendInternalError(w, "Failed to retrieve user information")
		return
	}

	// Return user information
	response := map[string]interface{}{
		"success": true,
		"user": map[string]interface{}{
			"id":              user.ID,
			"email":           user.Email,
			"first_name":      user.FirstName,
			"last_name":       user.LastName,
			"role":            user.Role,
			"is_active":       user.IsActive,
			"mfa_enabled":     user.MFAEnabled,
			"totp_enabled":    user.TOTPEnabled,
			"passkey_enabled": user.PasskeyEnabled,
			"created_at":      user.CreatedAt,
			"updated_at":      user.UpdatedAt,
		},
		"message": "User authenticated via cookie",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// HandleAuthHealthCheck returns authentication system health status
func (ae *AuthEndpoints) HandleAuthHealthCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		ae.sendMethodNotAllowed(w)
		return
	}

	// Get authentication health status
	health := ae.gateway.AuthHealthCheck()

	// Set appropriate HTTP status based on health
	statusCode := http.StatusOK
	if status, ok := health["status"].(string); ok && status != "healthy" {
		statusCode = http.StatusServiceUnavailable
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(health)
}

// RegisterAuthRoutes registers all authentication routes with Gorilla Mux
func (ae *AuthEndpoints) RegisterAuthRoutes(router *mux.Router) {
	// Create authentication middleware
	authMiddleware := NewAuthMiddleware(ae.gateway)

	// Public endpoints (no authentication required)
	router.HandleFunc("/api/v1/auth/login",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(ae.HandleLogin)))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/auth/refresh",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(ae.HandleRefreshToken)))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/auth/status",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.OptionalAuthentication(ae.HandleAuthStatus)))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/auth/me",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.OptionalAuthentication(ae.HandleMe)))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/auth/health",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(ae.HandleAuthHealthCheck))).Methods("GET", "OPTIONS")

	// Development-only endpoints
	router.HandleFunc("/api/v1/auth/admin/session",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(ae.HandleCreateAdminSession)))).Methods("POST", "OPTIONS")

	// Protected endpoints (authentication required)
	router.HandleFunc("/api/v1/auth/logout",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(ae.HandleLogout))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/auth/profile",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(ae.HandleUserProfile))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/auth/change-password",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(ae.HandleChangePassword))))).Methods("POST", "OPTIONS")
}

// Helper methods

func (ae *AuthEndpoints) getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (proxy/load balancer)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// Take first IP from comma-separated list
		ips := strings.Split(xff, ",")
		return strings.TrimSpace(ips[0])
	}

	// Check X-Real-IP header (nginx)
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}

	// Fallback to RemoteAddr
	return r.RemoteAddr
}

func (ae *AuthEndpoints) sendMethodNotAllowed(w http.ResponseWriter) {
	ae.sendErrorResponse(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
}

func (ae *AuthEndpoints) sendBadRequest(w http.ResponseWriter, message string) {
	ae.sendErrorResponse(w, http.StatusBadRequest, "bad_request", message)
}

func (ae *AuthEndpoints) sendUnauthorized(w http.ResponseWriter, message string) {
	ae.sendErrorResponse(w, http.StatusUnauthorized, "unauthorized", message)
}

func (ae *AuthEndpoints) sendForbidden(w http.ResponseWriter, message string) {
	ae.sendErrorResponse(w, http.StatusForbidden, "forbidden", message)
}

func (ae *AuthEndpoints) sendInternalError(w http.ResponseWriter, message string) {
	ae.sendErrorResponse(w, http.StatusInternalServerError, "internal_error", message)
}

func (ae *AuthEndpoints) sendErrorResponse(w http.ResponseWriter, statusCode int, errorType, message string) {
	response := map[string]interface{}{
		"success": false,
		"error":   errorType,
		"message": message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}
