package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// OAuth API Handlers for provider management and authentication flow

// GetOAuthProvidersHandler returns all OAuth providers (public endpoint for login page)

func (g *Gateway) GetOAuthProvidersHandler(w http.ResponseWriter, r *http.Request) {
	// This endpoint is public to show available providers on login page
	enabledOnly := r.URL.Query().Get("enabled_only") == "true"

	providers, err := g.oauthService.GetProviders(enabledOnly)
	if err != nil {
		logger.Info("Failed to get OAuth providers: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	// Remove sensitive information for public endpoint
	publicProviders := make([]map[string]interface{}, len(providers))
	for i, provider := range providers {
		publicProviders[i] = map[string]interface{}{
			"id":                     provider.ID,
			"name":                   provider.Name,
			"provider_type":          provider.ProviderType,
			"button_text":            provider.ButtonText,
			"button_color":           provider.ButtonColor,
			"button_opacity":         provider.ButtonOpacity,
			"button_text_color":      provider.ButtonTextColor,
			"button_text_color_dark": provider.ButtonTextColorDark,
			"icon_url":               provider.IconURL,
			"icon_dark_url":          provider.IconDarkURL,
			"display_order":          provider.DisplayOrder,
			"enabled":                provider.Enabled,
		}
	}

	response := map[string]interface{}{
		"success":   true,
		"providers": publicProviders,
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// GetOAuthProviderHandler returns a specific OAuth provider (admin only)
func (g *Gateway) GetOAuthProviderHandler(w http.ResponseWriter, r *http.Request) {
	// Already validated by RequireUserOrAdmin middleware
	vars := mux.Vars(r)
	providerID := vars["id"]

	provider, err := g.oauthService.GetProvider(providerID)
	if err != nil {
		if err.Error() == "OAuth provider not found" {
			respondWithError(w, http.StatusNotFound, "Provider not found", nil)
			return
		}
		logger.Info("Failed to get OAuth provider %s: %v", providerID, err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	// Remove client secret from response
	provider.ClientSecret = ""

	response := map[string]interface{}{
		"success":  true,
		"provider": provider,
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// GetOAuthProviderConfigHandler returns OAuth provider configuration (admin only)
func (g *Gateway) GetOAuthProviderConfigHandler(w http.ResponseWriter, r *http.Request) {
	// Already validated by RequireUserOrAdmin middleware

	providers, err := g.oauthService.GetProviders(false)
	if err != nil {
		logger.Info("Failed to get OAuth providers: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	// Remove client secrets from response
	for _, provider := range providers {
		provider.ClientSecret = ""
	}
	if providers == nil {
		providers = []*OAuthProvider{} // a list, not null
	}

	response := map[string]interface{}{
		"success":   true,
		"providers": providers,
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// CreateOAuthProviderHandler creates a new OAuth provider (admin only)
func (g *Gateway) CreateOAuthProviderHandler(w http.ResponseWriter, r *http.Request) {
	// Already validated by RequireUserOrAdmin middleware
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve user claims", nil)
		return
	}

	var provider OAuthProvider
	if err := json.NewDecoder(r.Body).Decode(&provider); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON", nil)
		return
	}

	// Validate required fields
	if provider.Name == "" {
		respondWithError(w, http.StatusBadRequest, "Provider name is required", nil)
		return
	}
	if provider.ProviderType == "" {
		respondWithError(w, http.StatusBadRequest, "Provider type is required", nil)
		return
	}
	if provider.ClientID == "" {
		respondWithError(w, http.StatusBadRequest, "Client ID is required", nil)
		return
	}
	if provider.ClientSecret == "" {
		respondWithError(w, http.StatusBadRequest, "Client secret is required", nil)
		return
	}
	if err := validateOAuthProviderURLs(&provider); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	if provider.AuthURL == "" {
		respondWithError(w, http.StatusBadRequest, "Authorization URL is required", nil)
		return
	}
	if provider.TokenURL == "" {
		respondWithError(w, http.StatusBadRequest, "Token URL is required", nil)
		return
	}
	if provider.UserInfoURL == "" {
		respondWithError(w, http.StatusBadRequest, "User info URL is required", nil)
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
	if provider.ButtonOpacity == 0 {
		provider.ButtonOpacity = 100
	}

	err := g.oauthService.CreateProvider(&provider, claims.UserID)
	if err != nil {
		if err.Error() == "name, provider_type, and client_id are required" {
			respondWithError(w, http.StatusBadRequest, err.Error(), err)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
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
	g.respondJSON(w, response)
}

// UpdateOAuthProviderHandler updates an OAuth provider (admin only)
func (g *Gateway) UpdateOAuthProviderHandler(w http.ResponseWriter, r *http.Request) {
	// Already validated by RequireUserOrAdmin middleware
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve user claims", nil)
		return
	}

	vars := mux.Vars(r)
	providerID := vars["id"]

	var updates OAuthProvider
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON", nil)
		return
	}
	if err := validateOAuthProviderURLs(&updates); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	err := g.oauthService.UpdateProvider(providerID, &updates, claims.UserID)
	if err != nil {
		if err.Error() == "OAuth provider not found" {
			respondWithError(w, http.StatusNotFound, "Provider not found", nil)
			return
		}
		logger.Info("Failed to update OAuth provider %s: %v", providerID, err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "OAuth provider updated successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// DeleteOAuthProviderHandler deletes an OAuth provider (admin only)
func (g *Gateway) DeleteOAuthProviderHandler(w http.ResponseWriter, r *http.Request) {
	// Already validated by RequireUserOrAdmin middleware
	vars := mux.Vars(r)
	providerID := vars["id"]

	err := g.oauthService.DeleteProvider(providerID)
	if err != nil {
		if err.Error() == "OAuth provider not found" {
			respondWithError(w, http.StatusNotFound, "Provider not found", nil)
			return
		}
		var inUse errOAuthProviderInUse
		if errors.As(err, &inUse) {
			respondWithError(w, http.StatusConflict, fmt.Sprintf(
				"Cannot delete the provider: %d user account(s) are linked to it. Turn it off instead, or delete those users first.",
				inUse.linked), nil)
			return
		}
		logger.Info("Failed to delete OAuth provider %s: %v", providerID, err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "OAuth provider deleted successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// TestOAuthProviderHandler tests OAuth provider configuration (admin only)
func (g *Gateway) TestOAuthProviderHandler(w http.ResponseWriter, r *http.Request) {
	// Already validated by RequireUserOrAdmin middleware
	vars := mux.Vars(r)
	providerID := vars["id"]

	err := g.oauthService.TestProvider(providerID)
	if err != nil {
		response := map[string]interface{}{
			"success": false,
			"message": "Provider test failed",
			"error":   err.Error(),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		g.respondJSON(w, response)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Provider configuration is valid",
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// StartOAuthHandler initiates OAuth authentication flow (public endpoint)
func (g *Gateway) StartOAuthHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	providerID := vars["provider"]

	// Get provider
	provider, err := g.oauthService.GetProvider(providerID)
	if err != nil {
		logger.Info("OAuth provider %s not found: %v", providerID, err)
		respondWithError(w, http.StatusNotFound, "Provider not found", nil)
		return
	}

	if !provider.Enabled {
		respondWithError(w, http.StatusForbidden, "Provider is disabled", nil)
		return
	}

	// Get original URL for redirect after authentication
	originalURL := r.URL.Query().Get("redirect_uri")
	if originalURL == "" {
		originalURL = "/dashboard" // Default redirect
	}

	// Check if this is a signup flow (requires prompt=login for OAuth providers)
	mode := r.URL.Query().Get("mode")
	isSignup := mode == "signup"

	// Get client info for security
	userAgent := r.Header.Get("User-Agent")
	ipAddress := getClientIP(r)

	// Create OAuth state
	state, err := g.oauthService.CreateOAuthState(providerID, originalURL, userAgent, ipAddress)
	if err != nil {
		logger.Info("Failed to create OAuth state: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	// Build authorization URL (with prompt=login for signup flow)
	authURL := g.oauthService.BuildAuthURL(provider, state, isSignup)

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
		logger.Info("OAuth error from provider %s: %s - %s", providerID, errorParam, errorDescription)

		redirectURL := fmt.Sprintf("/login?error=oauth_error&message=%s", errorParam)
		http.Redirect(w, r, redirectURL, http.StatusTemporaryRedirect)
		return
	}

	if code == "" {
		logger.Info("OAuth callback missing authorization code for provider %s", providerID)
		http.Redirect(w, r, "/login?error=oauth_error&message=missing_code", http.StatusTemporaryRedirect)
		return
	}

	if stateToken == "" {
		logger.Info("OAuth callback missing state token for provider %s", providerID)
		http.Redirect(w, r, "/login?error=oauth_error&message=missing_state", http.StatusTemporaryRedirect)
		return
	}

	// Get client info for security verification
	userAgent := r.Header.Get("User-Agent")
	ipAddress := getClientIP(r)

	// Validate and consume OAuth state
	state, err := g.oauthService.ValidateAndConsumeOAuthState(stateToken, userAgent, ipAddress)
	if err != nil {
		logger.Info("Invalid OAuth state for provider %s: %v", providerID, err)
		http.Redirect(w, r, "/login?error=oauth_error&message=invalid_state", http.StatusTemporaryRedirect)
		return
	}

	// Get provider
	provider, err := g.oauthService.GetProvider(providerID)
	if err != nil {
		logger.Info("OAuth provider %s not found during callback: %v", providerID, err)
		http.Redirect(w, r, "/login?error=oauth_error&message=provider_not_found", http.StatusTemporaryRedirect)
		return
	}

	// Exchange code for token
	tokenResponse, err := g.oauthService.ExchangeCodeForToken(provider, code, state)
	if err != nil {
		logger.Info("Failed to exchange code for token with provider %s: %v", providerID, err)
		http.Redirect(w, r, "/login?error=oauth_error&message=token_exchange_failed", http.StatusTemporaryRedirect)
		return
	}

	accessToken, ok := tokenResponse["access_token"].(string)
	if !ok || accessToken == "" {
		logger.Info("No access token received from provider %s", providerID)
		http.Redirect(w, r, "/login?error=oauth_error&message=no_access_token", http.StatusTemporaryRedirect)
		return
	}

	// Get user info from provider
	userInfo, err := g.oauthService.GetUserInfo(provider, accessToken)
	if err != nil {
		logger.Info("Failed to get user info from provider %s: %v", providerID, err)
		http.Redirect(w, r, "/login?error=oauth_error&message=user_info_failed", http.StatusTemporaryRedirect)
		return
	}

	if userInfo.Email == "" {
		logger.Info("No email received from OAuth provider %s", providerID)
		http.Redirect(w, r, "/login?error=oauth_error&message=no_email", http.StatusTemporaryRedirect)
		return
	}

	// Process OAuth authentication
	jwtToken, user, err := g.processOAuthAuthentication(provider, userInfo, tokenResponse, ipAddress, userAgent)
	if err != nil {
		logger.Info("Failed to process OAuth authentication: %v", err)
		switch {
		case errors.Is(err, errOAuthRegistrationNotAllowed):
			http.Redirect(w, r, "/login?error=oauth_error&message="+url.QueryEscape("No account exists for this address, and "+provider.Name+" may not create new accounts."), http.StatusTemporaryRedirect)
			return
		case errors.Is(err, errOAuthEmailNotVerified):
			http.Redirect(w, r, "/login?error=oauth_error&message="+url.QueryEscape(provider.Name+" has not confirmed this email address."), http.StatusTemporaryRedirect)
			return
		case errors.Is(err, errOAuthAccountNotLinked):
			http.Redirect(w, r, "/login?error=oauth_error&message="+url.QueryEscape("An account with this email address exists, but it is not linked to "+provider.Name+". Sign in with your password."), http.StatusTemporaryRedirect)
			return
		}
		if err.Error() == "user account is disabled" {
			http.Redirect(w, r, "/login?error=account_disabled&message=user+account+is+disabled", http.StatusTemporaryRedirect)
			return
		}
		if err.Error() == "user account is pending approval" {
			// Redirect to OAuth callback view with pending approval status
			frontendURL := g.getFrontendURLFromConfig()
			callbackURL := fmt.Sprintf("%s/oauth/callback?error=pending_approval", frontendURL)
			logger.Info("OAuth Pending Approval: Redirecting to %s", callbackURL)
			http.Redirect(w, r, callbackURL, http.StatusTemporaryRedirect)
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
	if user.sessionRefreshToken != "" {
		http.SetCookie(w, &http.Cookie{
			Name:     "refresh-token",
			Value:    user.sessionRefreshToken,
			Path:     "/api/v1/auth/refresh",
			Domain:   cookieDomain,
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteStrictMode,
			MaxAge:   604800,
		})
	}

	// Log successful OAuth login
	logger.Info("Successful OAuth login for user %s via provider %s", user.Email, provider.Name)

	// Redirect to frontend OAuth callback with JWT token as query parameter
	// This allows the frontend to receive and store the token
	frontendURL := g.getFrontendURLFromConfig()
	callbackURL := fmt.Sprintf("%s/oauth/callback?token=%s&auth_method=oauth&provider=%s",
		frontendURL, jwtToken, providerID)

	// Add original redirect URL if present
	if state.OriginalURL != "" {
		callbackURL += fmt.Sprintf("&redirect=%s", state.OriginalURL)
	}

	logger.Info("OAuth Success: Redirecting to frontend callback URL: %s", callbackURL)
	http.Redirect(w, r, callbackURL, http.StatusTemporaryRedirect)
}

// GetUserOAuthAccountsHandler returns user's linked OAuth accounts (authenticated users)
func (g *Gateway) GetUserOAuthAccountsHandler(w http.ResponseWriter, r *http.Request) {
	// Already validated by RequireUserOrAdmin middleware
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve user claims", nil)
		return
	}

	// Get user's OAuth accounts
	accounts, err := g.getUserOAuthAccounts(claims.UserID)
	if err != nil {
		logger.Info("Failed to get OAuth accounts for user %s: %v", claims.UserID, err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	response := map[string]interface{}{
		"success":  true,
		"accounts": accounts,
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// UnlinkOAuthAccountHandler unlinks an OAuth account (authenticated users)
func (g *Gateway) UnlinkOAuthAccountHandler(w http.ResponseWriter, r *http.Request) {
	// Already validated by RequireUserOrAdmin middleware
	claims, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve user claims", nil)
		return
	}

	vars := mux.Vars(r)
	accountID := vars["account_id"]

	err := g.unlinkOAuthAccount(claims.UserID, accountID)
	if err != nil {
		if err.Error() == "OAuth account not found" {
			respondWithError(w, http.StatusNotFound, "Account not found", nil)
			return
		}
		logger.Info("Failed to unlink OAuth account %s for user %s: %v", accountID, claims.UserID, err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "OAuth account unlinked successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// getCookieDomainFromConfig reads the domain from config/privycs.json for OAuth cookie domain
func (g *Gateway) getCookieDomainFromConfig() string {
	// No configured domain -> empty = host-only cookie (works on any deployment).
	// Baking a brand domain here would set cookies for the wrong domain elsewhere.
	defaultDomain := ""

	// Read domain configuration from privycs.json
	configData, err := os.ReadFile(privycsConfigPath())
	if err != nil {
		logger.Warning("Could not read config/privycs.json for cookie domain: %v", err)
		return defaultDomain
	}

	var config map[string]interface{}
	if err := json.Unmarshal(configData, &config); err != nil {
		logger.Warning("Could not parse config/privycs.json for cookie domain: %v", err)
		return defaultDomain
	}

	if systemConfig, exists := config["system_config"].(map[string]interface{}); exists {
		if domain, ok := systemConfig["domain"].(string); ok && domain != "" {
			// Add leading dot for subdomain compatibility (app.privycs.com, gateway.privycs.com)
			cookieDomain := "." + domain
			logger.Info("Using cookie domain from config: %s (for subdomain compatibility)", cookieDomain)
			return cookieDomain
		}
	}

	logger.Info("Using default cookie domain: %s", defaultDomain)
	return defaultDomain
}

// getFrontendURLFromConfig reads the frontend URL from config/privycs.json for OAuth redirects
func (g *Gateway) getFrontendURLFromConfig() string {
	// Default fallback URL -- derive from the host, never a hardcoded brand domain.
	defaultURL := "https://" + getHostname()

	// Read frontend configuration from privycs.json
	configData, err := os.ReadFile(privycsConfigPath())
	if err != nil {
		logger.Warning("Could not read config/privycs.json for frontend URL: %v", err)
		return defaultURL
	}

	var config map[string]interface{}
	if err := json.Unmarshal(configData, &config); err != nil {
		logger.Warning("Could not parse config/privycs.json for frontend URL: %v", err)
		return defaultURL
	}

	if frontendConfig, exists := config["frontend"].(map[string]interface{}); exists {
		if apiBaseURL, ok := frontendConfig["api_base_url"].(string); ok && apiBaseURL != "" {
			logger.Info("Using frontend URL from config: %s", apiBaseURL)
			return apiBaseURL
		}
	}

	logger.Info("Using default frontend URL: %s", defaultURL)
	return defaultURL
}

// validateOAuthProviderURLs requires https for the provider endpoints. The
// token request carries the client secret; over http it would cross the
// network in the clear. localhost stays allowed for local test providers.
// Empty URLs are left to the required-field checks.
func validateOAuthProviderURLs(p *OAuthProvider) error {
	for _, f := range []struct{ label, value string }{
		{"Authorization URL", p.AuthURL},
		{"Token URL", p.TokenURL},
		{"User info URL", p.UserInfoURL},
	} {
		if f.value == "" {
			continue
		}
		u, err := url.Parse(f.value)
		if err != nil || u.Host == "" {
			return fmt.Errorf("%s is not a valid URL", f.label)
		}
		if u.Scheme == "https" {
			continue
		}
		host := u.Hostname()
		if u.Scheme == "http" && (host == "localhost" || host == "127.0.0.1" || host == "::1") {
			continue
		}
		return fmt.Errorf("%s must use https://", f.label)
	}
	return nil
}
