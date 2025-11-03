package main

import (
	"time"
)

// OAuthConfig contains OAuth service configuration
type OAuthConfig struct {
	BaseURL          string
	StateExpiry      time.Duration
	CallbackTimeout  time.Duration
	MaxProviders     int
	AllowedRedirects []string
}

// OAuthProvider represents an OAuth provider configuration
type OAuthProvider struct {
	ID                       string                 `json:"id"`
	Name                     string                 `json:"name"`
	ProviderType             string                 `json:"provider_type"`
	ClientID                 string                 `json:"client_id"`
	ClientSecret             string                 `json:"client_secret,omitempty"` // Use proper JSON mapping
	AuthURL                  string                 `json:"auth_url"`
	TokenURL                 string                 `json:"token_url"`
	UserInfoURL              string                 `json:"user_info_url"`
	Scopes                   []string               `json:"scopes"`
	AdditionalParams         map[string]interface{} `json:"additional_params,omitempty"`
	ButtonText               string                 `json:"button_text"`
	ButtonColor              string                 `json:"button_color"`
	ButtonOpacity            int                    `json:"button_opacity"`
	ButtonTextColor          string                 `json:"button_text_color"`
	ButtonTextColorDark      string                 `json:"button_text_color_dark"`
	IconURL                  string                 `json:"icon_url,omitempty"`
	IconDarkURL              string                 `json:"icon_dark_url,omitempty"`
	DisplayOrder             int                    `json:"display_order"`
	Enabled                  bool                   `json:"enabled"`
	AllowRegistration        bool                   `json:"allow_registration"`
	AutoLinkAccounts         bool                   `json:"auto_link_accounts"`
	RequireEmailVerification bool                   `json:"require_email_verification"`
	PKCEEnabled              bool                   `json:"pkce_enabled"`
	StateVerification        bool                   `json:"state_verification"`
	CreatedAt                time.Time              `json:"created_at"`
	UpdatedAt                time.Time              `json:"updated_at"`
	CreatedBy                string                 `json:"created_by,omitempty"`
}

// OAuthUserAccount represents a user's linked OAuth account
type OAuthUserAccount struct {
	ID                  string                 `json:"id"`
	UserID              string                 `json:"user_id"`
	ProviderID          string                 `json:"provider_id"`
	ProviderUserID      string                 `json:"provider_user_id"`
	ProviderUsername    string                 `json:"provider_username,omitempty"`
	ProviderEmail       string                 `json:"provider_email,omitempty"`
	ProviderDisplayName string                 `json:"provider_display_name,omitempty"`
	ProviderAvatarURL   string                 `json:"provider_avatar_url,omitempty"`
	ProviderData        map[string]interface{} `json:"provider_data,omitempty"`
	AccountStatus       string                 `json:"account_status"`
	LastLoginAt         *time.Time             `json:"last_login_at,omitempty"`
	LoginCount          int                    `json:"login_count"`
	LinkedAt            time.Time              `json:"linked_at"`
	UpdatedAt           time.Time              `json:"updated_at"`
}

// OAuthState represents temporary OAuth state for CSRF protection
type OAuthState struct {
	ID                  string    `json:"id"`
	StateToken          string    `json:"state_token"`
	ProviderID          string    `json:"provider_id"`
	CodeVerifier        string    `json:"code_verifier,omitempty"`
	CodeChallenge       string    `json:"code_challenge,omitempty"`
	CodeChallengeMethod string    `json:"code_challenge_method,omitempty"`
	OriginalURL         string    `json:"original_url,omitempty"`
	UserAgent           string    `json:"user_agent,omitempty"`
	IPAddress           string    `json:"ip_address,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	ExpiresAt           time.Time `json:"expires_at"`
}

// OAuthUserInfo represents user information from OAuth provider
type OAuthUserInfo struct {
	ID        string                 `json:"id"`
	Email     string                 `json:"email"`
	Username  string                 `json:"username,omitempty"`
	Name      string                 `json:"name,omitempty"`
	FirstName string                 `json:"first_name,omitempty"`
	LastName  string                 `json:"last_name,omitempty"`
	AvatarURL string                 `json:"avatar_url,omitempty"`
	Verified  bool                   `json:"verified"`
	RawData   map[string]interface{} `json:"raw_data,omitempty"`
}
