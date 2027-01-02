package main

import (
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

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
		logger.Info("Login JSON decode error: %v", err)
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
	loginResp, err := ae.gateway.AuthLogin(r.Context(), loginReq, clientIP, userAgent)
	if err != nil {
		logger.Info("Login error for %s: %v", loginReq.Email, err)
		ae.sendUnauthorized(w, "Authentication failed")
		return
	}

	// Set httpOnly cookies for browser authentication (secure, cross-subdomain).
	// Not while MFA is pending: the intermediate token goes to the client in
	// the body for the MFA challenge only, and a cookie would make the browser
	// send it everywhere.
	if loginResp.Success && loginResp.Token != "" && !loginResp.RequiresMFA {
		cookieDomain := ae.getCookieDomain(r)
		isSecure := r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
		http.SetCookie(w, &http.Cookie{
			Name:     "auth-token",
			Value:    loginResp.Token,
			Domain:   cookieDomain,
			Path:     "/",
			HttpOnly: true,
			Secure:   isSecure,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   86400, // 24 hours
		})
		// Also set refresh token as httpOnly cookie
		if loginResp.RefreshToken != "" {
			http.SetCookie(w, &http.Cookie{
				Name:     "refresh-token",
				Value:    loginResp.RefreshToken,
				Domain:   cookieDomain,
				Path:     "/api/v1/auth/refresh",
				HttpOnly: true,
				Secure:   isSecure,
				SameSite: http.SameSiteStrictMode,
				MaxAge:   604800, // 7 days
			})
		}
	}

	// Return login response
	w.Header().Set("Content-Type", "application/json")
	if loginResp.Success {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusUnauthorized)
	}
	ae.respondJSON(w, loginResp)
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

	// The session row is keyed by the token itself (user_sessions.session_token);
	// the session_id claim is a separate random value that matches no row, so
	// revoking by it ended nothing and a signed-out session kept working.
	// (The token is not passed on: AuthLogout writes its session id to the
	// logout log.)
	if token := requestAuthToken(r); token != "" && ae.gateway.authManager != nil {
		if as := ae.gateway.authManager.GetAuthService(); as != nil {
			if err := as.RevokeSession(r.Context(), token); err != nil {
				logger.Info("Logout: failed to revoke the session of %s: %v", claims.UserID, err)
				ae.sendInternalError(w, "Logout failed")
				return
			}
		}
	}

	// Perform logout
	err := ae.gateway.AuthLogout(r.Context(), sessionID, claims.UserID, claims.Email, clientIP, userAgent)
	if err != nil {
		logger.Info("Logout error for user %s: %v", claims.Email, err)
		ae.sendInternalError(w, "Logout failed")
		return
	}

	// Clear cross-subdomain auth cookie
	cookieDomain := ae.getCookieDomain(r)
	http.SetCookie(w, &http.Cookie{
		Name:     "auth-token",
		Value:    "",
		Domain:   cookieDomain,
		Path:     "/",
		HttpOnly: true,
		Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1, // Delete cookie
	})

	// Return success response
	response := map[string]interface{}{
		"success": true,
		"message": "Logged out successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	ae.respondJSON(w, response)
}

// requestAuthToken returns the token the request authenticated with: the
// Bearer header, else the auth-token cookie (the order RequireAuthentication
// uses).
func requestAuthToken(r *http.Request) string {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return strings.TrimPrefix(h, "Bearer ")
	}
	if c, err := r.Cookie("auth-token"); err == nil {
		return c.Value
	}
	return ""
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

	// Body is optional during the cookie migration (plan 0.5) -- a missing or
	// empty body is fine if the refresh-token cookie is present.
	if r.ContentLength > 0 {
		if err := json.NewDecoder(r.Body).Decode(&refreshReq); err != nil {
			ae.sendBadRequest(w, "Invalid JSON format")
			return
		}
	}

	// Fallback: read refresh-token from the httpOnly cookie that HandleLogin sets.
	if refreshReq.RefreshToken == "" {
		if cookie, err := r.Cookie("refresh-token"); err == nil && cookie.Value != "" {
			refreshReq.RefreshToken = cookie.Value
		}
	}

	if refreshReq.RefreshToken == "" {
		ae.sendBadRequest(w, "Refresh token is required (body refresh_token field or refresh-token cookie)")
		return
	}

	// Get client IP and User Agent for audit logging
	clientIP := ae.getClientIP(r)
	userAgent := r.UserAgent()

	// Refresh token
	loginResp, err := ae.gateway.AuthRefreshToken(r.Context(), refreshReq.RefreshToken, clientIP, userAgent)
	if err != nil {
		logger.Info("Token refresh error: %v", err)
		ae.sendUnauthorized(w, "Invalid refresh token")
		return
	}

	// Rotate httpOnly cookies on successful refresh (plan 0.5).
	if loginResp.Success && loginResp.Token != "" {
		cookieDomain := ae.getCookieDomain(r)
		isSecure := r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
		http.SetCookie(w, &http.Cookie{
			Name:     "auth-token",
			Value:    loginResp.Token,
			Domain:   cookieDomain,
			Path:     "/",
			HttpOnly: true,
			Secure:   isSecure,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   86400,
		})
		if loginResp.RefreshToken != "" {
			http.SetCookie(w, &http.Cookie{
				Name:     "refresh-token",
				Value:    loginResp.RefreshToken,
				Domain:   cookieDomain,
				Path:     "/api/v1/auth/refresh",
				HttpOnly: true,
				Secure:   isSecure,
				SameSite: http.SameSiteStrictMode,
				MaxAge:   604800,
			})
		}
	}

	// Return refresh response
	w.Header().Set("Content-Type", "application/json")
	if loginResp.Success {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusUnauthorized)
	}
	ae.respondJSON(w, loginResp)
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
	err := ae.gateway.AuthChangePassword(r.Context(), claims.UserID, changeReq, clientIP, userAgent)
	if err != nil {
		logger.Info("Password change error for user %s: %v", claims.Email, err)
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
	ae.respondJSON(w, response)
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

	user, err := authService.GetUserByID(r.Context(), claims.UserID)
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
	ae.respondJSON(w, map[string]interface{}{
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
	ae.respondJSON(w, response)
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

	user, err := authService.GetUserByID(r.Context(), claims.UserID)
	if err != nil {
		logger.Info("Failed to get user %s for /me endpoint: %v", claims.UserID, err)
		ae.sendInternalError(w, "Failed to retrieve user information")
		return
	}

	// How long this session lasts and after how much inactivity the console
	// signs out (0: never).
	session := map[string]interface{}{}
	if claims.ExpiresAt != nil {
		session["expires_at"] = claims.ExpiresAt.Time
	}
	if claims.SessionID != "" {
		session["timeout_minutes"] = authService.sessionTimeoutMinutes(r.Context(), user.ID, user.Role)
	}

	// Return user information
	response := map[string]interface{}{
		"success": true,
		"session": session,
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
			"oauth_enabled":   ae.gateway.connectionPool != nil && ae.gateway.userHasLinkedOAuth(r.Context(), user.ID),
			"created_at":      user.CreatedAt,
			"updated_at":      user.UpdatedAt,
		},
		"message": "User authenticated via cookie",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	ae.respondJSON(w, response)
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
	ae.respondJSON(w, health)
}

// RegisterAuthRoutes registers all authentication routes with Gorilla Mux
func (ae *AuthEndpoints) RegisterAuthRoutes(router *mux.Router) {
	// Create authentication middleware
	authMiddleware := NewAuthMiddleware(ae.gateway)

	// Public endpoints (no authentication required, rate-limited against brute force)
	router.HandleFunc("/api/v1/auth/login",
		authMiddleware.CORSMiddleware(
			authMiddleware.AuthRateLimitMiddleware(
				authMiddleware.SecurityHeadersMiddleware(
					authMiddleware.LoggingMiddleware(ae.HandleLogin))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/auth/refresh",
		authMiddleware.CORSMiddleware(
			authMiddleware.AuthRateLimitMiddleware(
				authMiddleware.SecurityHeadersMiddleware(
					authMiddleware.LoggingMiddleware(ae.HandleRefreshToken))))).Methods("POST", "OPTIONS")

	// Self-registration creates an inactive user row without any authentication,
	// so it needs the same brute-force ceiling as login. It was the only public
	// auth endpoint here without one.
	router.HandleFunc("/api/v1/auth/register",
		authMiddleware.CORSMiddleware(
			authMiddleware.AuthRateLimitMiddleware(
				authMiddleware.SecurityHeadersMiddleware(
					authMiddleware.LoggingMiddleware(ae.HandleRegister))))).Methods("POST", "OPTIONS")

	// Self-service password reset (public, rate-limited against abuse).
	router.HandleFunc("/api/v1/auth/forgot-password",
		authMiddleware.CORSMiddleware(
			authMiddleware.AuthRateLimitMiddleware(
				authMiddleware.SecurityHeadersMiddleware(
					authMiddleware.LoggingMiddleware(ae.HandleForgotPassword))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/auth/reset-password",
		authMiddleware.CORSMiddleware(
			authMiddleware.AuthRateLimitMiddleware(
				authMiddleware.SecurityHeadersMiddleware(
					authMiddleware.LoggingMiddleware(ae.HandleResetPassword))))).Methods("POST", "OPTIONS")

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

	// Protected endpoints (authentication required)
	router.HandleFunc("/api/v1/auth/logout",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAnyRole(ae.HandleLogout))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/auth/profile",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAnyRole(ae.HandleUserProfile))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/auth/change-password",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAnyRole(authMiddleware.SessionOnly(ae.HandleChangePassword)))))).Methods("POST", "OPTIONS")
}

// Helper methods

// respondJSON encodes and sends JSON response, logging any encoding errors
func (ae *AuthEndpoints) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("Failed to encode JSON response: %v", err)
	}
}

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

	// Fallback to RemoteAddr, which is ALWAYS "host:port" ("127.0.0.1:41260",
	// "[::1]:52104"). The value goes straight into auth_audit_log.ip_address and
	// user_sessions.ip_address, both INET, so the port made every audit INSERT fail:
	//
	//	ERROR:  invalid input syntax for type inet: "127.0.0.1:41260"
	//
	// LogAuthEvent's error is not surfaced to the caller, so the login still
	// succeeded and the audit row was simply never written -- for exactly those
	// requests that did not pass through nginx (no X-Forwarded-For / X-Real-IP),
	// i.e. anything talking to the gateway port directly. SecurityValidator.getClientIP
	// already splits the port off; this is the same fix.
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

// getCookieDomain extracts the base domain for cross-subdomain cookies
// e.g., "app.privycs.com" -> ".privycs.com" so the cookie works on *.privycs.com
func (ae *AuthEndpoints) getCookieDomain(r *http.Request) string {
	host := r.Host
	// Strip port
	if idx := strings.LastIndex(host, ":"); idx != -1 {
		host = host[:idx]
	}

	// Split by dots
	parts := strings.Split(host, ".")
	if len(parts) >= 3 {
		// app.vpn.privycs.com -> .vpn.privycs.com
		// app.privycs.com -> .privycs.com
		return "." + strings.Join(parts[1:], ".")
	}
	if len(parts) == 2 {
		// privycs.com -> .privycs.com
		return "." + host
	}
	// localhost or single-label hostname - no domain prefix
	return ""
}

// getCookieDomainFromRequest extracts cookie domain from request (standalone version for use outside AuthEndpoints)
func getCookieDomainFromRequest(r *http.Request) string {
	host := r.Host
	if idx := strings.LastIndex(host, ":"); idx != -1 {
		host = host[:idx]
	}
	parts := strings.Split(host, ".")
	if len(parts) >= 3 {
		return "." + strings.Join(parts[1:], ".")
	}
	if len(parts) == 2 {
		return "." + host
	}
	return ""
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
	ae.respondJSON(w, response)
}

// HandleRegister processes user self-registration
func (ae *AuthEndpoints) HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		ae.sendMethodNotAllowed(w)
		return
	}

	var registerReq struct {
		Email     string `json:"email"`
		Password  string `json:"password"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&registerReq); err != nil {
		logger.Info("Register JSON decode error: %v", err)
		ae.sendBadRequest(w, "Invalid JSON format")
		return
	}

	// Validate input
	if registerReq.Email == "" || registerReq.Password == "" || registerReq.FirstName == "" || registerReq.LastName == "" {
		ae.sendBadRequest(w, "All fields are required")
		return
	}
	if err := validateAccountPassword(registerReq.Password); err != nil {
		ae.sendBadRequest(w, "Password does not meet requirements: "+err.Error())
		return
	}

	// Check if user already exists
	db := ae.gateway.connectionPool.GetDB()
	existingCount, err := repository.NewAuthSQL(db).CountUsersByEmail(r.Context(), registerReq.Email)
	if err != nil {
		logger.Info("Database error checking existing user: %v", err)
		ae.sendInternalError(w, "Registration failed")
		return
	}
	if existingCount > 0 {
		ae.sendBadRequest(w, "User with this email already exists")
		return
	}

	// Hash password
	hashedPassword, err := ae.gateway.authManager.GetAuthService().HashPassword(registerReq.Password)
	if err != nil {
		logger.Info("Password hashing error: %v", err)
		ae.sendInternalError(w, "Registration failed")
		return
	}

	// Generate user ID
	userID := strings.ToLower(strings.ReplaceAll(registerReq.FirstName+"_"+registerReq.LastName, " ", "_"))

	// Check for ID conflicts and append a number if needed.
	//
	// A query error must NOT be read as "the ID is free". It used to share a
	// branch with count == 0, so a database hiccup let the loop fall through
	// with the colliding ID still in hand and pushed it into the INSERT below,
	// which then failed on the primary key and told the caller "Registration
	// failed" -- an error whose real cause was two steps upstream.
	//
	// The suffix search is bounded as well. Without a ceiling a pathological
	// case (or a stuck count) would spin against the database indefinitely on
	// an endpoint anyone can call.
	const maxUserIDSuffix = 100
	originalID := userID
	userRepo := repository.NewUserSQL(db)
	for counter := 2; ; counter++ {
		count, err := userRepo.CountByID(r.Context(), userID)
		if err != nil {
			logger.Info("Failed to check user ID availability for %s: %v", userID, err)
			ae.sendInternalError(w, "Registration failed")
			return
		}
		if count == 0 {
			break
		}
		if counter > maxUserIDSuffix {
			logger.Info("Exhausted user ID suffixes for base %s", originalID)
			ae.sendInternalError(w, "Registration failed")
			return
		}
		userID = originalID + "_" + strconv.Itoa(counter)
	}

	// Create user as inactive (admin must activate)
	err = repository.NewAuthSQL(db).RegisterInactiveUser(r.Context(),
		userID, registerReq.Email, hashedPassword, registerReq.FirstName, registerReq.LastName)

	if err != nil {
		logger.Info("Failed to create user: %v", err)
		ae.sendInternalError(w, "Registration failed")
		return
	}

	logger.Info("New user registered: %s (inactive - requires admin activation)", registerReq.Email)

	// Tell the admins. Nobody gets in this way -- the account is inactive --
	// but an unnoticed row in /users is how three uninvited accounts sat around
	// until they were found by hand.
	ae.gateway.notifyUserSelfRegistered("the registration form", registerReq.Email, userID, getClientIP(r))

	// Success response
	response := map[string]interface{}{
		"success": true,
		"message": "Account created successfully! An admin will activate your account shortly.",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	ae.respondJSON(w, response)
}
