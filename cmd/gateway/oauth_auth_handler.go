package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// BuildAuthURL builds the OAuth authorization URL
func (s *OAuthProviderService) BuildAuthURL(provider *OAuthProvider, state *OAuthState, forcePrompt bool) string {
	params := url.Values{}
	params.Set("response_type", "code")
	params.Set("client_id", provider.ClientID)
	params.Set("redirect_uri", fmt.Sprintf("%s/api/v1/oauth/callback/%s", s.config.BaseURL, provider.ID))
	params.Set("scope", strings.Join(provider.Scopes, " "))
	params.Set("state", state.StateToken)

	// Add prompt=login for signup flow to force re-authentication
	// This prevents automatic re-authentication when user wants to sign up with a different account
	if forcePrompt {
		params.Set("prompt", "login")
		// Also add max_age=0 to force fresh authentication
		params.Set("max_age", "0")
	}

	// Add PKCE parameters
	if state.CodeChallenge != "" {
		params.Set("code_challenge", state.CodeChallenge)
		params.Set("code_challenge_method", state.CodeChallengeMethod)
	}

	// Add additional provider-specific parameters
	if provider.AdditionalParams != nil {
		for key, value := range provider.AdditionalParams {
			if strValue, ok := value.(string); ok {
				params.Set(key, strValue)
			}
		}
	}

	return provider.AuthURL + "?" + params.Encode()
}

// ExchangeCodeForToken exchanges authorization code for access token
func (s *OAuthProviderService) ExchangeCodeForToken(provider *OAuthProvider, code string, state *OAuthState) (map[string]interface{}, error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("client_id", provider.ClientID)
	data.Set("client_secret", provider.ClientSecret)
	data.Set("code", code)
	data.Set("redirect_uri", fmt.Sprintf("%s/api/v1/oauth/callback/%s", s.config.BaseURL, provider.ID))

	// Add PKCE verifier
	if state.CodeVerifier != "" {
		data.Set("code_verifier", state.CodeVerifier)
	}

	req, err := http.NewRequest("POST", provider.TokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create token request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Privycs-OAuth-Client/1.0")

	client := &http.Client{Timeout: s.config.CallbackTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code for token: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read token response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token exchange failed with status %d: %s", resp.StatusCode, string(body))
	}

	var tokenResponse map[string]interface{}
	if err := json.Unmarshal(body, &tokenResponse); err != nil {
		return nil, fmt.Errorf("failed to parse token response: %w", err)
	}

	return tokenResponse, nil
}

// GetUserInfo retrieves user information from OAuth provider
func (s *OAuthProviderService) GetUserInfo(provider *OAuthProvider, accessToken string) (*OAuthUserInfo, error) {
	req, err := http.NewRequest("GET", provider.UserInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create user info request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Privycs-OAuth-Client/1.0")

	client := &http.Client{Timeout: s.config.CallbackTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read user info response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user info request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var rawUserInfo map[string]interface{}
	if err := json.Unmarshal(body, &rawUserInfo); err != nil {
		return nil, fmt.Errorf("failed to parse user info response: %w", err)
	}

	// For GitHub, also fetch email addresses if not present
	if provider.ProviderType == "github" {
		if email, ok := rawUserInfo["email"]; !ok || email == nil || email.(string) == "" {
			emails, err := s.getGitHubUserEmails(accessToken)
			if err == nil && len(emails) > 0 {
				// Use primary email or first verified email
				for _, emailInfo := range emails {
					if primary, ok := emailInfo["primary"].(bool); ok && primary {
						if email, ok := emailInfo["email"].(string); ok {
							rawUserInfo["email"] = email
							break
						}
					}
				}
				// Fallback to first verified email if no primary found
				if rawUserInfo["email"] == nil || rawUserInfo["email"].(string) == "" {
					for _, emailInfo := range emails {
						if verified, ok := emailInfo["verified"].(bool); ok && verified {
							if email, ok := emailInfo["email"].(string); ok {
								rawUserInfo["email"] = email
								break
							}
						}
					}
				}
			}
		}
	}

	// Normalize user info based on provider type
	userInfo := s.normalizeUserInfo(provider, rawUserInfo)
	userInfo.RawData = rawUserInfo

	return userInfo, nil
}

// getGitHubUserEmails fetches user email addresses from GitHub API
func (s *OAuthProviderService) getGitHubUserEmails(accessToken string) ([]map[string]interface{}, error) {
	req, err := http.NewRequest("GET", "https://api.github.com/user/emails", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create GitHub emails request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("User-Agent", "Privycs-OAuth-Client/1.0")

	client := &http.Client{Timeout: s.config.CallbackTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get GitHub emails: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read GitHub emails response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub emails request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var emails []map[string]interface{}
	if err := json.Unmarshal(body, &emails); err != nil {
		return nil, fmt.Errorf("failed to parse GitHub emails response: %w", err)
	}

	return emails, nil
}

// normalizeUserInfo normalizes user info from different providers
func (s *OAuthProviderService) normalizeUserInfo(provider *OAuthProvider, data map[string]interface{}) *OAuthUserInfo {
	userInfo := &OAuthUserInfo{}

	switch provider.ProviderType {
	case "google":
		if id, ok := data["sub"].(string); ok {
			userInfo.ID = id
		}
		if email, ok := data["email"].(string); ok {
			userInfo.Email = email
		}
		if name, ok := data["name"].(string); ok {
			userInfo.Name = name
		}
		if firstName, ok := data["given_name"].(string); ok {
			userInfo.FirstName = firstName
		}
		if lastName, ok := data["family_name"].(string); ok {
			userInfo.LastName = lastName
		}
		if picture, ok := data["picture"].(string); ok {
			userInfo.AvatarURL = picture
		}
		if verified, ok := data["email_verified"].(bool); ok {
			userInfo.Verified = verified
		}

	case "microsoft":
		if id, ok := data["id"].(string); ok {
			userInfo.ID = id
		}
		if email, ok := data["mail"].(string); ok {
			userInfo.Email = email
		} else if email, ok := data["userPrincipalName"].(string); ok {
			userInfo.Email = email
		}
		if name, ok := data["displayName"].(string); ok {
			userInfo.Name = name
		}
		if firstName, ok := data["givenName"].(string); ok {
			userInfo.FirstName = firstName
		}
		if lastName, ok := data["surname"].(string); ok {
			userInfo.LastName = lastName
		}
		// Graph's mail / userPrincipalName are set by the tenant's admin and
		// prove nothing: any tenant can put someone else's address there
		// ("nOAuth"). Without a verification claim the address is unverified,
		// so auto-linking by e-mail with verification required refuses it.
		userInfo.Verified = false

	case "github":
		if id, ok := data["id"].(float64); ok {
			userInfo.ID = fmt.Sprintf("%.0f", id)
		}
		if email, ok := data["email"].(string); ok && email != "" {
			userInfo.Email = email
		}
		if login, ok := data["login"].(string); ok {
			userInfo.Username = login
		}
		if name, ok := data["name"].(string); ok {
			userInfo.Name = name
		}
		if avatar, ok := data["avatar_url"].(string); ok {
			userInfo.AvatarURL = avatar
		}
		// /user's email is the public profile address, and GitHub accepts
		// only a confirmed address as public.
		userInfo.Verified = userInfo.Email != ""

	case "gitlab":
		if id, ok := data["id"].(float64); ok {
			userInfo.ID = fmt.Sprintf("%.0f", id)
		}
		if email, ok := data["email"].(string); ok {
			userInfo.Email = email
		}
		if username, ok := data["username"].(string); ok {
			userInfo.Username = username
		}
		if name, ok := data["name"].(string); ok {
			userInfo.Name = name
		}
		if avatar, ok := data["avatar_url"].(string); ok {
			userInfo.AvatarURL = avatar
		}
		userInfo.Verified = gitlabEmailVerified(data, provider.AuthURL)

	case "discord":
		if id, ok := data["id"].(string); ok {
			userInfo.ID = id
		}
		if email, ok := data["email"].(string); ok {
			userInfo.Email = email
		}
		if username, ok := data["username"].(string); ok {
			userInfo.Username = username
		}
		if globalName, ok := data["global_name"].(string); ok {
			userInfo.Name = globalName
		}
		if avatar, ok := data["avatar"].(string); ok && avatar != "" {
			userInfo.AvatarURL = fmt.Sprintf("https://cdn.discordapp.com/avatars/%s/%s.png", userInfo.ID, avatar)
		}
		if verified, ok := data["verified"].(bool); ok {
			userInfo.Verified = verified
		}

	default:
		// Generic normalization for custom providers
		if id, ok := data["id"].(string); ok {
			userInfo.ID = id
		} else if id, ok := data["sub"].(string); ok {
			userInfo.ID = id
		}
		if email, ok := data["email"].(string); ok {
			userInfo.Email = email
		}
		if name, ok := data["name"].(string); ok {
			userInfo.Name = name
		}
		if username, ok := data["username"].(string); ok {
			userInfo.Username = username
		}
		if avatar, ok := data["avatar_url"].(string); ok {
			userInfo.AvatarURL = avatar
		} else if avatar, ok := data["picture"].(string); ok {
			userInfo.AvatarURL = avatar
		}
		// OpenID Connect providers say whether the address is confirmed. One
		// that does not say so is NOT taken as confirmed: that default made
		// "require email verification" meaningless for such providers.
		verified, _ := data["email_verified"].(bool)
		userInfo.Verified = verified
	}

	return userInfo
}

// gitlabEmailVerified reports whether a GitLab /user response proves the
// address: confirmed_at when present, otherwise only gitlab.com, which
// requires a confirmed primary address. A self-managed instance's admin can
// set any address, so without confirmed_at it proves nothing.
func gitlabEmailVerified(data map[string]interface{}, authURL string) bool {
	if confirmed, ok := data["confirmed_at"].(string); ok {
		return confirmed != ""
	}
	u, err := url.Parse(authURL)
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Hostname(), "gitlab.com")
}
