package use_cases

import (
	"context"
	"net"
	"time"
)

// OAuth2LoginRequest represents an OAuth2 login request
type OAuth2LoginRequest struct {
	Provider       string         `json:"provider" validate:"required"`
	AuthCode       string         `json:"auth_code" validate:"required"`
	State          string         `json:"state" validate:"required"`
	RedirectURI    string         `json:"redirect_uri" validate:"required,url"`
	IPAddress      net.IP         `json:"-"`
	UserAgent      string         `json:"-"`
	DeviceInfo     DeviceInfo     `json:"-"`
	RequestContext RequestContext `json:"-"`
}

// OAuth2RegisterRequest represents OAuth2 user registration
type OAuth2RegisterRequest struct {
	Provider       string         `json:"provider" validate:"required"`
	AuthCode       string         `json:"auth_code" validate:"required"`
	State          string         `json:"state" validate:"required"`
	RedirectURI    string         `json:"redirect_uri" validate:"required"`
	AcceptTerms    bool           `json:"accept_terms" validate:"required"`
	IPAddress      net.IP         `json:"-"`
	UserAgent      string         `json:"-"`
	RequestContext RequestContext `json:"-"`
}

// OAuth2LinkRequest represents linking OAuth2 provider to existing account
type OAuth2LinkRequest struct {
	UserID         string         `json:"user_id" validate:"required"`
	Provider       string         `json:"provider" validate:"required"`
	AuthCode       string         `json:"auth_code" validate:"required"`
	State          string         `json:"state" validate:"required"`
	RedirectURI    string         `json:"redirect_uri" validate:"required"`
	IPAddress      net.IP         `json:"-"`
	UserAgent      string         `json:"-"`
	RequestContext RequestContext `json:"-"`
}

// OAuth2UnlinkRequest represents unlinking OAuth2 provider
type OAuth2UnlinkRequest struct {
	UserID         string         `json:"user_id" validate:"required"`
	Provider       string         `json:"provider" validate:"required"`
	IPAddress      net.IP         `json:"-"`
	UserAgent      string         `json:"-"`
	RequestContext RequestContext `json:"-"`
}

// OAuth2AuthResponse represents OAuth2 authentication response
type OAuth2AuthResponse struct {
	Success        bool             `json:"success"`
	User           *UserResponse    `json:"user,omitempty"`
	Session        *SessionResponse `json:"session,omitempty"`
	AccessToken    string           `json:"access_token,omitempty"`
	RefreshToken   string           `json:"refresh_token,omitempty"`
	ExpiresIn      time.Duration    `json:"expires_in,omitempty"`
	RequiresMFA    bool             `json:"requires_mfa,omitempty"`
	MFAChallenge   string           `json:"mfa_challenge,omitempty"`
	RiskAssessment RiskAssessment   `json:"risk_assessment,omitempty"`
	Error          string           `json:"error,omitempty"`
}

// OAuth2UserInfo represents user information from OAuth2 provider
type OAuth2UserInfo struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Username    string `json:"username,omitempty"`
	FirstName   string `json:"first_name,omitempty"`
	LastName    string `json:"last_name,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
	Avatar      string `json:"avatar,omitempty"`
	Verified    bool   `json:"verified"`
}

// OAuth2TokenResponse represents token response from provider
type OAuth2TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	Scope        string `json:"scope,omitempty"`
}

// DeviceInfo represents device information for security tracking
type DeviceInfo struct {
	DeviceID    string `json:"device_id"`
	Platform    string `json:"platform"`
	OS          string `json:"os"`
	Browser     string `json:"browser"`
	Fingerprint string `json:"fingerprint"`
}

// RequestContext represents the context of the request for security analysis
type RequestContext struct {
	RequestID       string            `json:"request_id"`
	Timestamp       time.Time         `json:"timestamp"`
	Headers         map[string]string `json:"headers"`
	GeolocationData GeolocationData   `json:"geolocation"`
}

// GeolocationData represents geographical location data
type GeolocationData struct {
	Country     string  `json:"country"`
	Region      string  `json:"region"`
	City        string  `json:"city"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	ISP         string  `json:"isp"`
	Timezone    string  `json:"timezone"`
	VPNDetected bool    `json:"vpn_detected"`
}

// RiskAssessment represents security risk analysis
type RiskAssessment struct {
	RiskLevel   string               `json:"risk_level"`
	Score       float64              `json:"score"`
	Factors     []string             `json:"factors"`
	Actions     []string             `json:"actions"`
	Geolocation GeolocationData      `json:"geolocation"`
	DeviceRisk  DeviceRiskAssessment `json:"device_risk"`
}

// DeviceRiskAssessment represents device-specific risk factors
type DeviceRiskAssessment struct {
	IsNewDevice       bool   `json:"is_new_device"`
	TrustLevel        string `json:"trust_level"`
	LastSeenLocation  string `json:"last_seen_location"`
	AnomalousActivity bool   `json:"anomalous_activity"`
}

// UserResponse represents user data in API responses
type UserResponse struct {
	ID              string               `json:"id"`
	Email           string               `json:"email"`
	Username        string               `json:"username,omitempty"`
	FirstName       string               `json:"first_name,omitempty"`
	LastName        string               `json:"last_name,omitempty"`
	DisplayName     string               `json:"display_name,omitempty"`
	Avatar          string               `json:"avatar,omitempty"`
	Status          string               `json:"status"`
	Roles           []string             `json:"roles"`
	Permissions     []string             `json:"permissions"`
	MFAEnabled      bool                 `json:"mfa_enabled"`
	OAuth2Providers []OAuth2ProviderInfo `json:"oauth2_providers"`
	CreatedAt       time.Time            `json:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at"`
	LastLoginAt     *time.Time           `json:"last_login_at,omitempty"`
}

// OAuth2ProviderInfo represents linked OAuth2 provider information
type OAuth2ProviderInfo struct {
	Provider   string     `json:"provider"`
	ProviderID string     `json:"provider_id"`
	Email      string     `json:"email,omitempty"`
	LinkedAt   time.Time  `json:"linked_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

// SessionResponse represents session data in API responses
type SessionResponse struct {
	ID           string              `json:"id"`
	Type         string              `json:"type"`
	Status       string              `json:"status"`
	IPAddress    string              `json:"ip_address"`
	UserAgent    string              `json:"user_agent"`
	Location     GeolocationData     `json:"location"`
	DeviceInfo   DeviceInfo          `json:"device_info"`
	CreatedAt    time.Time           `json:"created_at"`
	ExpiresAt    time.Time           `json:"expires_at"`
	LastActivity time.Time           `json:"last_activity"`
	Security     SessionSecurityInfo `json:"security"`
}

// SessionSecurityInfo represents security information for sessions
type SessionSecurityInfo struct {
	RiskScore   float64 `json:"risk_score"`
	ThreatLevel string  `json:"threat_level"`
	MFAVerified bool    `json:"mfa_verified"`
	CSRFToken   string  `json:"csrf_token"`
	Encrypted   bool    `json:"encrypted"`
}

// Service interfaces for OAuth2 functionality

// OAuth2Service interface for OAuth2/OIDC provider integration
type OAuth2Service interface {
	GetAuthorizationURL(provider, state, redirectURI string) (string, error)
	ExchangeCodeForToken(provider, code, redirectURI string) (*OAuth2TokenResponse, error)
	GetUserInfo(provider, accessToken string) (*OAuth2UserInfo, error)
	RefreshToken(provider, refreshToken string) (*OAuth2TokenResponse, error)
	RevokeToken(provider, token string) error
}

// GeoLocationService interface for geographical security analysis
type GeoLocationService interface {
	GetLocationData(ctx context.Context, ipAddress net.IP) (*GeolocationData, error)
	AnalyzeLocationRisk(ctx context.Context, userID string, location *GeolocationData) (*RiskAssessment, error)
	IsVPNOrProxy(ctx context.Context, ipAddress net.IP) (bool, error)
}

// EventPublisher interface for domain events
type EventPublisher interface {
	PublishUserRegistered(ctx context.Context, userID string, data map[string]interface{}) error
	PublishUserLoggedIn(ctx context.Context, userID string, data map[string]interface{}) error
	PublishOAuth2Linked(ctx context.Context, userID string, provider string, data map[string]interface{}) error
	PublishOAuth2Unlinked(ctx context.Context, userID string, provider string, data map[string]interface{}) error
	PublishSecurityEvent(ctx context.Context, eventType string, data map[string]interface{}) error
}

// Validator interface for input validation
type Validator interface {
	Validate(ctx context.Context, data interface{}) error
	ValidateOAuth2State(ctx context.Context, state, expectedState string) error
	ValidateRedirectURI(ctx context.Context, uri, allowedURI string) error
}
