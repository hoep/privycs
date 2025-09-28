package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
)

// OAuth API Handlers for provider management and authentication flow

// GetOAuthProvidersHandler returns all OAuth providers (public endpoint for login page)
func (g *Gateway) GetOAuthProvidersHandler(w http.ResponseWriter, r *http.Request) {
	// This endpoint is public to show available providers on login page
	enabledOnly := r.URL.Query().Get("enabled_only") == "true"

	providers, err := g.oauthService.GetProviders(enabledOnly)
	if err != nil {
		log.Printf("Failed to get OAuth providers: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Remove sensitive information for public endpoint
	publicProviders := make([]map[string]interface{}, len(providers))
	for i, provider := range providers {
		publicProviders[i] = map[string]interface{}{
			"id":            provider.ID,
			"name":          provider.Name,
			"provider_type": provider.ProviderType,
			"button_text":   provider.ButtonText,
			"button_color":  provider.ButtonColor,
			"icon_url":      provider.IconURL,
			"display_order": provider.DisplayOrder,
			"enabled":       provider.Enabled,
		}
	}

	response := map[string]interface{}{
		"success":   true,
		"providers": publicProviders,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetOAuthProviderHandler returns a specific OAuth provider (admin only)
func (g *Gateway) GetOAuthProviderHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Admin only
	if claims.Role != "admin" {
		http.Error(w, "Forbidden: admin access required", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	providerID := vars["id"]

	provider, err := g.oauthService.GetProvider(providerID)
	if err != nil {
		if err.Error() == "OAuth provider not found" {
			http.Error(w, "Provider not found", http.StatusNotFound)
			return
		}
		log.Printf("Failed to get OAuth provider %s: %v", providerID, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Remove client secret from response
	provider.ClientSecret = ""

	response := map[string]interface{}{
		"success":  true,
		"provider": provider,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetOAuthProviderConfigHandler returns OAuth provider configuration (admin only)
func (g *Gateway) GetOAuthProviderConfigHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Admin only
	if claims.Role != "admin" {
		http.Error(w, "Forbidden: admin access required", http.StatusForbidden)
		return
	}

	providers, err := g.oauthService.GetProviders(false)
	if err != nil {
		log.Printf("Failed to get OAuth providers: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Remove client secrets from response
	for _, provider := range providers {
		provider.ClientSecret = ""
	}

	response := map[string]interface{}{
		"success":   true,
		"providers": providers,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// CreateOAuthProviderHandler creates a new OAuth provider (admin only)
func (g *Gateway) CreateOAuthProviderHandler(w http.ResponseWriter, r *http.Request) {

	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}


	// Admin only
	if claims.Role != "admin" {
		http.Error(w, "Forbidden: admin access required", http.StatusForbidden)
		return
	}

	var provider OAuthProvider
	if err := json.NewDecoder(r.Body).Decode(&provider); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}


	// Validate required fields
	if provider.Name == "" {
		http.Error(w, "Provider name is required", http.StatusBadRequest)
		return
	}
	if provider.ProviderType == "" {
		http.Error(w, "Provider type is required", http.StatusBadRequest)
		return
	}
	if provider.ClientID == "" {
		http.Error(w, "Client ID is required", http.StatusBadRequest)
		return
	}
	if provider.ClientSecret == "" {
		http.Error(w, "Client secret is required", http.StatusBadRequest)
		return
	}
	if provider.AuthURL == "" {
		http.Error(w, "Authorization URL is required", http.StatusBadRequest)
		return
	}
	if provider.TokenURL == "" {
		http.Error(w, "Token URL is required", http.StatusBadRequest)
		return
	}
	if provider.UserInfoURL == "" {
		http.Error(w, "User info URL is required", http.StatusBadRequest)
		return
	}
	if len(provider.Scopes) == 0 {
		provider.Scopes = []string{"openid", "profile", "email"}
	}


	// Set defaults
	if provider.ButtonText == "" {
		provider.ButtonText = fmt.Sprintf("Sign in with %s", provider.Name)
	}
	if provider.ButtonColor == "" {
		provider.ButtonColor = "#000000"
	}

	err = g.oauthService.CreateProvider(&provider, claims.UserID)
	if err != nil {
		if err.Error() == "name, provider_type, and client_id are required" {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}


	// Remove client secret from response
	provider.ClientSecret = ""

	response := map[string]interface{}{
		"success":  true,
		"message":  "OAuth provider created successfully",
		"provider": provider,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// UpdateOAuthProviderHandler updates an OAuth provider (admin only)
func (g *Gateway) UpdateOAuthProviderHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Admin only
	if claims.Role != "admin" {
		http.Error(w, "Forbidden: admin access required", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	providerID := vars["id"]

	var updates OAuthProvider
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	err = g.oauthService.UpdateProvider(providerID, &updates, claims.UserID)
	if err != nil {
		if err.Error() == "OAuth provider not found" {
			http.Error(w, "Provider not found", http.StatusNotFound)
			return
		}
		log.Printf("Failed to update OAuth provider %s: %v", providerID, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "OAuth provider updated successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// DeleteOAuthProviderHandler deletes an OAuth provider (admin only)
func (g *Gateway) DeleteOAuthProviderHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Admin only
	if claims.Role != "admin" {
		http.Error(w, "Forbidden: admin access required", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	providerID := vars["id"]

	err = g.oauthService.DeleteProvider(providerID)
	if err != nil {
		if err.Error() == "OAuth provider not found" {
			http.Error(w, "Provider not found", http.StatusNotFound)
			return
		}
		if err.Error() == fmt.Sprintf("cannot delete provider: %d user accounts are linked to this provider", 0) {
			http.Error(w, "Cannot delete provider: user accounts are linked to this provider", http.StatusConflict)
			return
		}
		log.Printf("Failed to delete OAuth provider %s: %v", providerID, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "OAuth provider deleted successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// TestOAuthProviderHandler tests OAuth provider configuration (admin only)
func (g *Gateway) TestOAuthProviderHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Admin only
	if claims.Role != "admin" {
		http.Error(w, "Forbidden: admin access required", http.StatusForbidden)
		return
	}

	vars := mux.Vars(r)
	providerID := vars["id"]

	err = g.oauthService.TestProvider(providerID)
	if err != nil {
		response := map[string]interface{}{
			"success": false,
			"message": "Provider test failed",
			"error":   err.Error(),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Provider configuration is valid",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// StartOAuthHandler initiates OAuth authentication flow (public endpoint)
func (g *Gateway) StartOAuthHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	providerID := vars["provider"]

	// Get provider
	provider, err := g.oauthService.GetProvider(providerID)
	if err != nil {
		log.Printf("OAuth provider %s not found: %v", providerID, err)
		http.Error(w, "Provider not found", http.StatusNotFound)
		return
	}

	if !provider.Enabled {
		http.Error(w, "Provider is disabled", http.StatusForbidden)
		return
	}

	// Get original URL for redirect after authentication
	originalURL := r.URL.Query().Get("redirect_uri")
	if originalURL == "" {
		originalURL = "/dashboard" // Default redirect
	}

	// Get client info for security
	userAgent := r.Header.Get("User-Agent")
	ipAddress := getClientIP(r)

	// Create OAuth state
	state, err := g.oauthService.CreateOAuthState(providerID, originalURL, userAgent, ipAddress)
	if err != nil {
		log.Printf("Failed to create OAuth state: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Build authorization URL
	authURL := g.oauthService.BuildAuthURL(provider, state)

	// Redirect to OAuth provider
	http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
}

// OAuthCallbackHandler handles OAuth callback (public endpoint)
func (g *Gateway) OAuthCallbackHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	providerID := vars["provider"]

	// Get OAuth parameters
	code := r.URL.Query().Get("code")
	stateToken := r.URL.Query().Get("state")
	errorParam := r.URL.Query().Get("error")

	// Check for OAuth errors
	if errorParam != "" {
		errorDescription := r.URL.Query().Get("error_description")
		log.Printf("OAuth error from provider %s: %s - %s", providerID, errorParam, errorDescription)

		redirectURL := fmt.Sprintf("/login?error=oauth_error&message=%s", errorParam)
		http.Redirect(w, r, redirectURL, http.StatusTemporaryRedirect)
		return
	}

	if code == "" {
		log.Printf("OAuth callback missing authorization code for provider %s", providerID)
		http.Redirect(w, r, "/login?error=oauth_error&message=missing_code", http.StatusTemporaryRedirect)
		return
	}

	if stateToken == "" {
		log.Printf("OAuth callback missing state token for provider %s", providerID)
		http.Redirect(w, r, "/login?error=oauth_error&message=missing_state", http.StatusTemporaryRedirect)
		return
	}

	// Get client info for security verification
	userAgent := r.Header.Get("User-Agent")
	ipAddress := getClientIP(r)

	// Validate and consume OAuth state
	state, err := g.oauthService.ValidateAndConsumeOAuthState(stateToken, userAgent, ipAddress)
	if err != nil {
		log.Printf("Invalid OAuth state for provider %s: %v", providerID, err)
		http.Redirect(w, r, "/login?error=oauth_error&message=invalid_state", http.StatusTemporaryRedirect)
		return
	}

	// Get provider
	provider, err := g.oauthService.GetProvider(providerID)
	if err != nil {
		log.Printf("OAuth provider %s not found during callback: %v", providerID, err)
		http.Redirect(w, r, "/login?error=oauth_error&message=provider_not_found", http.StatusTemporaryRedirect)
		return
	}

	// Exchange code for token
	tokenResponse, err := g.oauthService.ExchangeCodeForToken(provider, code, state)
	if err != nil {
		log.Printf("Failed to exchange code for token with provider %s: %v", providerID, err)
		http.Redirect(w, r, "/login?error=oauth_error&message=token_exchange_failed", http.StatusTemporaryRedirect)
		return
	}

	accessToken, ok := tokenResponse["access_token"].(string)
	if !ok || accessToken == "" {
		log.Printf("No access token received from provider %s", providerID)
		http.Redirect(w, r, "/login?error=oauth_error&message=no_access_token", http.StatusTemporaryRedirect)
		return
	}

	// Get user info from provider
	userInfo, err := g.oauthService.GetUserInfo(provider, accessToken)
	if err != nil {
		log.Printf("Failed to get user info from provider %s: %v", providerID, err)
		http.Redirect(w, r, "/login?error=oauth_error&message=user_info_failed", http.StatusTemporaryRedirect)
		return
	}

	if userInfo.Email == "" {
		log.Printf("No email received from OAuth provider %s", providerID)
		http.Redirect(w, r, "/login?error=oauth_error&message=no_email", http.StatusTemporaryRedirect)
		return
	}

	// Process OAuth authentication
	jwtToken, user, err := g.processOAuthAuthentication(provider, userInfo, tokenResponse, ipAddress, userAgent)
	if err != nil {
		log.Printf("Failed to process OAuth authentication: %v", err)
		if err.Error() == "user registration not allowed" {
			http.Redirect(w, r, "/login?error=oauth_error&message=registration_not_allowed", http.StatusTemporaryRedirect)
			return
		}
		if err.Error() == "email verification required" {
			http.Redirect(w, r, "/login?error=oauth_error&message=email_verification_required", http.StatusTemporaryRedirect)
			return
		}
		http.Redirect(w, r, "/login?error=oauth_error&message=authentication_failed", http.StatusTemporaryRedirect)
		return
	}

	// Get domain from configuration for cookie domain
	cookieDomain := g.getCookieDomainFromConfig()

	// Set JWT token in cookie for backend API authentication
	cookie := &http.Cookie{
		Name:     "auth-token",
		Value:    jwtToken,
		Path:     "/",
		Domain:   cookieDomain, // Set domain dynamically from config
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,              // Lax mode for OAuth cross-site redirects
		MaxAge:   int(24 * time.Hour / time.Second), // 24 hours
	}
	http.SetCookie(w, cookie)

	// Log successful OAuth login
	log.Printf("Successful OAuth login for user %s via provider %s", user.Email, provider.Name)

	// Redirect to frontend OAuth callback with JWT token as query parameter
	// This allows the frontend to receive and store the token
	frontendURL := g.getFrontendURLFromConfig()
	callbackURL := fmt.Sprintf("%s/oauth/callback?token=%s&auth_method=oauth&provider=%s", 
		frontendURL, jwtToken, providerID)
	
	// Add original redirect URL if present
	if state.OriginalURL != "" {
		callbackURL += fmt.Sprintf("&redirect=%s", state.OriginalURL)
	}

	log.Printf("OAuth Success: Redirecting to frontend callback URL: %s", callbackURL)
	http.Redirect(w, r, callbackURL, http.StatusTemporaryRedirect)
}

// GetUserOAuthAccountsHandler returns user's linked OAuth accounts (authenticated users)
func (g *Gateway) GetUserOAuthAccountsHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get user's OAuth accounts
	accounts, err := g.getUserOAuthAccounts(claims.UserID)
	if err != nil {
		log.Printf("Failed to get OAuth accounts for user %s: %v", claims.UserID, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success":  true,
		"accounts": accounts,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// UnlinkOAuthAccountHandler unlinks an OAuth account (authenticated users)
func (g *Gateway) UnlinkOAuthAccountHandler(w http.ResponseWriter, r *http.Request) {
	// Authentication required
	claims, err := g.validateJWTFromRequest(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	accountID := vars["account_id"]

	err = g.unlinkOAuthAccount(claims.UserID, accountID)
	if err != nil {
		if err.Error() == "OAuth account not found" {
			http.Error(w, "Account not found", http.StatusNotFound)
			return
		}
		log.Printf("Failed to unlink OAuth account %s for user %s: %v", accountID, claims.UserID, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "OAuth account unlinked successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// getCookieDomainFromConfig reads the domain from config/privycs.json for OAuth cookie domain
func (g *Gateway) getCookieDomainFromConfig() string {
	// Default fallback domain
	defaultDomain := "privycs.com"

	// Read domain configuration from privycs.json
	configData, err := os.ReadFile("config/privycs.json")
	if err != nil {
		log.Printf("WARNING: Could not read config/privycs.json for cookie domain: %v", err)
		return defaultDomain
	}

	var config map[string]interface{}
	if err := json.Unmarshal(configData, &config); err != nil {
		log.Printf("WARNING: Could not parse config/privycs.json for cookie domain: %v", err)
		return defaultDomain
	}

	if systemConfig, exists := config["system_config"].(map[string]interface{}); exists {
		if domain, ok := systemConfig["domain"].(string); ok && domain != "" {
			// Add leading dot for subdomain compatibility (app.privycs.com, gateway.privycs.com)
			cookieDomain := "." + domain
			log.Printf("Using cookie domain from config: %s (for subdomain compatibility)", cookieDomain)
			return cookieDomain
		}
	}

	log.Printf("Using default cookie domain: %s", defaultDomain)
	return defaultDomain
}

// getFrontendURLFromConfig reads the frontend URL from config/privycs.json for OAuth redirects
func (g *Gateway) getFrontendURLFromConfig() string {
	// Default fallback URL
	defaultURL := "https://app.privycs.com"

	// Read frontend configuration from privycs.json
	configData, err := os.ReadFile("config/privycs.json")
	if err != nil {
		log.Printf("WARNING: Could not read config/privycs.json for frontend URL: %v", err)
		return defaultURL
	}

	var config map[string]interface{}
	if err := json.Unmarshal(configData, &config); err != nil {
		log.Printf("WARNING: Could not parse config/privycs.json for frontend URL: %v", err)
		return defaultURL
	}

	if frontendConfig, exists := config["frontend"].(map[string]interface{}); exists {
		if apiBaseURL, ok := frontendConfig["api_base_url"].(string); ok && apiBaseURL != "" {
			log.Printf("Using frontend URL from config: %s", apiBaseURL)
			return apiBaseURL
		}
	}

	log.Printf("Using default frontend URL: %s", defaultURL)
	return defaultURL
}
